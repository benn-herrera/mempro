// Package memservice is the memory service: the loopback HTTP + JSON
// handlers the opencode plugin calls, which drive the internal/turn phases
// for one session's turns at a time.
package memservice

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/recall/measure"
	"mempro/internal/turn"
)

// DefaultAddr is the address the service listens on and the plugin calls
// when MEMPRO_SERVICE_ADDR is unset.
const DefaultAddr = "127.0.0.1:47820"

// SupportedOpencode is the opencode release the hook shapes were read from.
const SupportedOpencode = "2.6.3"

// checkpointCadence is how many closed turns of a session make its next
// checkpoint compaction due.
const checkpointCadence = 8

// checkpointSummary is the fixed summary a checkpoint compaction stores;
// composition never replays it.
const checkpointSummary = "mempro checkpoint compaction"

const maxBodyBytes = 64 << 20

// slowHook is half the plugin's per-RPC timeout: a call handled slower
// than this is close to failing open at the plugin.
const slowHook = 5 * time.Second

// CheckLoopback refuses an address whose host is not a loopback IP or
// "localhost".
func CheckLoopback(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("service address %q: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("service address %q is not a loopback address", addr)
}

// Service holds the per-session correlation state and the one session
// State the phases run on. Every call holds one lock, so phase calls are
// serialized.
type Service struct {
	ops       memops.MemoryOps
	embedding Embedding
	host      *hostChannel // nil when no embedding model is configured

	mu        sync.Mutex
	state     *turn.State
	sessions  map[string]*session
	open      *openTurn
	recaller  *measure.Service // the embedding recaller once its index is built
	eventSeq  map[string]int64 // highest event seq applied, by plugin load
	connected map[string]bool  // plugin loads with an answered connect call
	// restartAdvised is set once the restart-required warning is logged.
	restartAdvised bool
	registered     int64           // prompts registered so far; orders them across plugin loads
	versionWarned  map[string]bool // reported opencode versions already warned unsupported

	upkeepMu   sync.Mutex
	upkeeping  bool          // upkeepRecall is running
	stopping   bool          // Stop has begun; no upkeep starts
	upkeepWake chan struct{} // an attach while upkeepRecall runs; buffered 1
	upkeepStop chan struct{} // closed by Stop
	upkeepWG   sync.WaitGroup
}

// The backoff between index upkeep runs while threads remain unindexed.
const (
	upkeepFirstRetry = 30 * time.Second
	upkeepMaxRetry   = 10 * time.Minute
)

// session is what the service keeps of one opencode session.
type session struct {
	id        string
	directory string
	prompts   map[string]*registeredPrompt // by user message id
	opened    map[string]bool              // user message ids that opened a turn
	closed    map[string]bool              // assistant message ids of closed turns
	sinceCkpt int                          // turns closed since the last compaction or session-mark
}

type registeredPrompt struct {
	text    string
	order   int64 // registration order within the service run
	refusal error // why its turn did not open; nil while it may still open
}

type openTurn struct {
	session    *session
	t          *turn.Turn
	userMsgID  string
	held       []heldTool
	bounded    map[string]string // call id → the output the request carries
	texts      []string          // session.text.ended texts in event order
	assistants map[string]bool
	handed     map[string]bool // assistant ids whose text a composition gave the turn
	usage      model.Usage     // the usage of the turn's step with the most prompt tokens
}

type heldTool struct {
	seq   int64
	id    string
	delta memops.Delta
}

// New returns a service over ops, which must already be open and
// reconciled, requesting embeddings from embedding's model through the
// plugin where one is named.
func New(ops memops.MemoryOps, embedding Embedding) *Service {
	s := &Service{
		ops: ops, embedding: embedding, sessions: map[string]*session{}, eventSeq: map[string]int64{},
		connected: map[string]bool{}, versionWarned: map[string]bool{}, upkeepWake: make(chan struct{}, 1), upkeepStop: make(chan struct{}),
	}
	if embedding.Model != "" {
		s.host = newHostChannel(ops, embedding, s.pluginAttached)
	}
	return s
}

// pluginAttached starts the embedding index upkeep, or wakes the run in
// progress so it runs again at once.
func (s *Service) pluginAttached() {
	s.upkeepMu.Lock()
	defer s.upkeepMu.Unlock()
	if s.stopping {
		return
	}
	if s.upkeeping {
		select {
		case s.upkeepWake <- struct{}{}:
		default:
		}
		return
	}
	s.upkeeping = true
	s.upkeepWG.Add(1)
	go s.upkeepRecall()
}

// upkeepRecall builds the embedding index, or catches it up once built,
// off the service lock. While embedding is available and threads remain
// unindexed it runs again on a doubling backoff; it ends when none
// remain, when embedding is unavailable (the next attach starts it
// again), or at Stop.
func (s *Service) upkeepRecall() {
	defer s.upkeepWG.Done()
	ctx := context.Background()
	retry := upkeepFirstRetry
	for {
		if s.host.observe(ctx) != "" || !s.indexRecall(ctx) {
			if s.endUpkeep() {
				return
			}
			continue
		}
		timer := time.NewTimer(retry)
		select {
		case <-timer.C:
			retry = min(2*retry, upkeepMaxRetry)
		case <-s.upkeepWake:
			timer.Stop()
		case <-s.upkeepStop:
			timer.Stop()
			return
		}
	}
}

// endUpkeep ends the upkeep run unless an attach woke it meanwhile.
func (s *Service) endUpkeep() bool {
	s.upkeepMu.Lock()
	defer s.upkeepMu.Unlock()
	select {
	case <-s.upkeepWake:
		if !s.stopping {
			return false
		}
	default:
	}
	s.upkeeping = false
	return true
}

// indexRecall builds the embedding index and installs its recaller, or,
// once one is installed, enqueues the threads it lacks. It reports
// whether threads may remain unindexed.
func (s *Service) indexRecall(ctx context.Context) bool {
	s.mu.Lock()
	r := s.recaller
	s.mu.Unlock()
	if r != nil {
		return r.CatchUp(ctx) > 0
	}
	r = measure.NewService(s.ops, hostEmbedder{s.host})
	if err := r.Prepare(ctx); err != nil {
		_ = r.Close()
		_ = s.ops.Log(ctx, memops.LogCategoryRecall, "index-error", "prepare: "+memops.SanitizeDetail(err.Error()))
		return true
	}
	s.mu.Lock()
	s.recaller = r
	if s.state != nil {
		s.state.Recaller = r
	}
	s.mu.Unlock()
	return true
}

// CloseHostChannel ends the plugin's held long-poll and fails host
// requests at once from then on. A server shutdown calls it so the held
// long-poll does not hold the shutdown.
func (s *Service) CloseHostChannel() {
	if s.host != nil {
		s.host.close()
	}
}

// Handler routes the plugin's calls, one path per hook or event kind,
// and the host channel's long-poll and result post where embedding is
// configured.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	routes := map[string]func(context.Context, envelope) (any, error){
		"setup":      s.setup,
		"prompt":     s.prompt,
		"context":    s.compose,
		"tool":       s.tool,
		"event":      s.event,
		"idle":       s.idle,
		"compaction": s.compaction,
		"title":      s.title,
	}
	for name, h := range routes {
		mux.Handle("POST /"+name, s.endpoint(name, h))
	}
	if s.host != nil {
		mux.HandleFunc("POST /host/poll", s.host.poll)
		mux.HandleFunc("POST /host/result", s.host.result)
	}
	return mux
}

func (s *Service) endpoint(name string, h func(context.Context, envelope) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A plugin timeout must not cancel a phase midway.
		ctx := context.WithoutCancel(r.Context())
		start := clock.Profiling()
		var env envelope
		refused := func(err error) {
			s.log(ctx, "hook-refused", fmt.Sprintf("hook=%s seq=%d version=%s error=%s",
				name, env.Seq, memops.SanitizeDetail(env.Version), memops.SanitizeDetail(err.Error())))
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&env)
		if err == nil && len(env.Input) == 0 {
			err = errors.New("no input")
		}
		var out any
		if err == nil {
			s.mu.Lock()
			out, err = h(ctx, env)
			s.mu.Unlock()
		}
		if took := clock.Since(start); took > slowHook {
			s.log(ctx, "hook-slow", fmt.Sprintf("hook=%s ms=%d", name, took.Milliseconds()))
		}
		if err != nil {
			refused(err)
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(out); err != nil {
			refused(err)
		}
	})
}

// Stop closes the host channel, waits for the index upkeep to end,
// aborts a turn still open, stops the embedding recaller, then takes the
// clean-stop checkpoint.
func (s *Service) Stop(ctx context.Context) error {
	s.upkeepMu.Lock()
	if !s.stopping {
		s.stopping = true
		close(s.upkeepStop)
	}
	s.upkeepMu.Unlock()
	s.CloseHostChannel()
	s.upkeepWG.Wait()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open != nil {
		s.abort(ctx)
	}
	if s.recaller != nil {
		_ = s.recaller.Close()
	}
	if err := s.ops.Checkpoint(ctx, "clean-stop"); err != nil {
		s.log(ctx, "checkpoint-error", memops.SanitizeDetail(err.Error()))
		return fmt.Errorf("memservice: clean-stop checkpoint: %w", err)
	}
	return nil
}

func (s *Service) log(ctx context.Context, action, details string) {
	_ = s.ops.Log(ctx, memops.LogCategorySession, action, details)
}

func (s *Service) sessionFor(id, directory string) *session {
	sess := s.sessions[id]
	if sess == nil {
		sess = &session{id: id, prompts: map[string]*registeredPrompt{}, opened: map[string]bool{}, closed: map[string]bool{}}
		s.sessions[id] = sess
	}
	if directory != "" {
		sess.directory = directory
	}
	return sess
}

func (s *Service) setup(ctx context.Context, env envelope) (any, error) {
	var in struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("setup input: %w", err)
	}
	if v := strings.TrimPrefix(in.Version, "v"); v != SupportedOpencode && !s.versionWarned[in.Version] {
		s.versionWarned[in.Version] = true
		s.log(ctx, "warning", "reason=unsupported-opencode version="+memops.SanitizeDetail(in.Version)+" supported="+SupportedOpencode)
	}
	return setupAnswer{Embedding: s.setupEmbedding()}, nil
}

// setupAnswer names the embedding model the plugin embeds with, when one
// is configured.
type setupAnswer struct {
	Embedding *setupEmbedding `json:"embedding,omitempty"`
}

type setupEmbedding struct {
	Model        string `json:"model"`
	VectorLength int    `json:"vectorLength,omitempty"`
}

func (s *Service) setupEmbedding() *setupEmbedding {
	if s.embedding.Model == "" {
		return nil
	}
	return &setupEmbedding{Model: s.embedding.Model, VectorLength: s.embedding.VectorLength}
}

// prompt registers a prompt; its turn opens at the first context call
// whose input holds its message. Queued delivery keeps it out of a
// running turn.
func (s *Service) prompt(_ context.Context, env envelope) (any, error) {
	var in promptInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("prompt input: %w", err)
	}
	if in.SessionID == "" || in.MessageID == "" {
		return nil, errors.New("prompt input: no sessionID or messageID")
	}
	s.registerPrompt(in.SessionID, env.Directory, in.MessageID, in.Prompt.Text)
	return struct {
		Delivery string `json:"delivery"`
	}{"queue"}, nil
}

func (s *Service) registerPrompt(sessionID, directory, msgID, text string) {
	s.registered++
	s.sessionFor(sessionID, directory).prompts[msgID] = &registeredPrompt{text: text, order: s.registered}
}

type contextAnswer struct {
	Composed  bool                       `json:"composed"`
	System    []textPart                 `json:"system"`
	Messages  []json.RawMessage          `json:"messages"`
	Tools     map[string]json.RawMessage `json:"tools"`
	MaxTokens int                        `json:"maxTokens,omitempty"`
}

// compose answers a session.context call: the transcript of its messages
// drives the turn, and the answer carries the request in opencode's shape.
func (s *Service) compose(ctx context.Context, env envelope) (any, error) {
	var in contextInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("context input: %w", err)
	}
	if in.SessionID == "" {
		return nil, errors.New("context input: no sessionID")
	}
	msgs, err := decodeMessages(in.Messages)
	if err != nil {
		return nil, fmt.Errorf("context input: %w", err)
	}
	c, err := s.composeTranscript(ctx, in.SessionID, env.Directory, env.Limit, transcriptOf(msgs))
	if err != nil {
		return nil, err
	}
	if c == nil {
		return contextAnswer{}, nil
	}
	return answer(in, c.workingSet, c.history, msgs[c.from:], c.bounded, c.reserve)
}

// composition is a composed request: the working set, the transcript
// tail, the index of the first transcript entry the request carries, the
// output each bounded tool result carries by call id, and the output
// reserve.
type composition struct {
	workingSet string
	history    []model.Message
	from       int
	bounded    map[string]string
	reserve    int
}

// composeTranscript opens and closes turns as the transcript's prompts
// show, applies held tool results in tool-call order and composes the
// request. It returns nil where the request stays as the host built it.
func (s *Service) composeTranscript(ctx context.Context, sessionID, directory string, limit modelLimit, msgs []transcriptEntry) (*composition, error) {
	tokenCeiling, reserve, err := ceilingFor(limit)
	if err != nil {
		return nil, err
	}
	sess := s.sessionFor(sessionID, directory)
	if s.open != nil && s.open.session != sess {
		s.logUncaptured(ctx, sess, msgs, "other-session", nil, "no")
		return nil, nil
	}

	next := -1
	for i, m := range msgs {
		if p := sess.prompts[m.ID]; m.Role == "user" && p != nil && p.refusal == nil {
			next = i
			break
		}
	}
	if s.open != nil && next >= 0 {
		if err := s.closeAtNextTurn(ctx, msgs[:next]); err != nil {
			return nil, err
		}
	}
	if s.open == nil {
		var refusal error
		if next >= 0 {
			if err := s.begin(ctx, sess, msgs[next].ID, tokenCeiling); err != nil {
				return nil, err
			}
			if s.open == nil {
				refusal = sess.prompts[msgs[next].ID].refusal
			}
		} else {
			refusal = refusalIn(sess, msgs)
		}
		if s.open == nil {
			reason := "no-prompt"
			if refusal != nil {
				reason = "turn-not-opened"
			}
			return s.composeWithoutTurn(ctx, sess, msgs, reason, refusal, tokenCeiling, reserve)
		}
	}

	from := indexOfMessage(msgs, s.open.userMsgID)
	if from < 0 {
		return s.composeWithoutTurn(ctx, sess, msgs, "prompt-not-found", nil, tokenCeiling, reserve)
	}
	own := msgs[from:]
	var fresh []transcriptEntry
	for _, m := range own {
		if m.Role == "assistant" && m.ID != "" {
			s.open.assistants[m.ID] = true
			if !s.open.handed[m.ID] {
				s.open.handed[m.ID] = true
				fresh = append(fresh, m)
			}
		}
	}
	if err := s.applyHeld(ctx, toolCallIDs(own)); err != nil {
		return nil, err
	}
	s.open.t.AddModelText(assistantText(fresh))
	composed, err := turn.ComposeRequest(ctx, s.open.t)
	if err != nil {
		s.abort(ctx)
		return nil, fmt.Errorf("compose: %w", err)
	}
	return &composition{workingSet: composed[0].Content, history: composed[1 : len(composed)-1], from: from, bounded: s.open.bounded, reserve: reserve}, nil
}

// refusalIn returns the refusal of the first refused prompt in msgs, or
// nil when msgs holds none.
func refusalIn(sess *session, msgs []transcriptEntry) error {
	for _, m := range msgs {
		if p := sess.prompts[m.ID]; p != nil && p.refusal != nil {
			return p.refusal
		}
	}
	return nil
}

// logUncaptured logs a model request no turn records, with the input's
// message count and its last user message's registration state. A
// refusal's cause goes last on the line, since it holds spaces.
func (s *Service) logUncaptured(ctx context.Context, sess *session, msgs []transcriptEntry, reason string, refusal error, composed string) {
	lastUser, state := "", "unregistered"
	if i := lastUserIndex(msgs); i < len(msgs) {
		lastUser = msgs[i].ID
		switch p := sess.prompts[lastUser]; {
		case p != nil && p.refusal != nil:
			state = "refused"
		case p != nil:
			state = "registered"
		case sess.opened[lastUser]:
			state = "opened"
		}
	}
	details := fmt.Sprintf("session=%s reason=%s messages=%d last_user=%s last_user_state=%s composed=%s",
		memops.SanitizeDetail(sess.id), reason, len(msgs), memops.SanitizeDetail(lastUser), state, composed)
	if refusal != nil {
		details += " cause=" + memops.SanitizeDetail(refusal.Error())
	}
	s.log(ctx, "uncaptured-request", details)
}

// ceilingFor turns the model's limits into the token ceiling and the
// output reserve: the reserve is the smaller of the default and the
// model's output limit, the ceiling the smaller of the default and the
// context limit less that reserve. A context limit at or below the
// reserve leaves no room for a request and is an error.
func ceilingFor(limit modelLimit) (tokenCeiling, reserve int, err error) {
	reserve = memops.DefaultResponseReserveTokens
	if limit.Output > 0 {
		reserve = min(reserve, limit.Output)
	}
	tokenCeiling = memops.DefaultTokenCeiling
	if limit.Context > 0 {
		if limit.Context <= reserve {
			return 0, 0, fmt.Errorf("model context limit %d is at or below the output reserve %d", limit.Context, reserve)
		}
		tokenCeiling = min(tokenCeiling, limit.Context-reserve)
	}
	return tokenCeiling, reserve, nil
}

// loadState resolves the session directory's project and returns the
// State the phases run on, loading it on first use.
func (s *Service) loadState(ctx context.Context, directory string, tokenCeiling int) (*turn.State, error) {
	res, err := s.ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: directory})
	if err != nil {
		return nil, err
	}
	switch {
	case s.state == nil:
		state, err := turn.LoadSession(ctx, s.ops, res.Project, nil)
		if err != nil {
			return nil, err
		}
		if s.recaller != nil {
			state.Recaller = s.recaller
		}
		s.state = state
	case s.state.ActiveProject.ID != res.Project.ID:
		s.state.ActiveProject = res.Project
		if err := turn.ScopeWorkingSet(ctx, s.state); err != nil {
			return nil, err
		}
	}
	s.state.Budget = memops.BudgetForCeiling(tokenCeiling)
	return s.state, nil
}

// begin opens the turn of the registered prompt whose message is msgID. A
// turn that refuses to open leaves s.open nil and the refusal on its
// prompt. A turn that opens retires its prompt and every prompt of the
// session registered before it.
func (s *Service) begin(ctx context.Context, sess *session, msgID string, tokenCeiling int) error {
	state, err := s.loadState(ctx, sess.directory, tokenCeiling)
	if err != nil {
		return fmt.Errorf("load session: %w", err)
	}
	p := sess.prompts[msgID]
	t, err := turn.BeginTurn(ctx, state, nil, p.text)
	if err != nil {
		turn.AbortTurn(ctx, t)
		p.refusal = err
		// A recovery marker left by a failed commit refuses every turn
		// until a restart reconciles it.
		if errors.Is(err, memops.ErrConflictingMarker) && !s.restartAdvised {
			s.restartAdvised = true
			s.log(ctx, "warning", "reason=restart-required")
		}
		return nil
	}
	for id, q := range sess.prompts {
		if id == msgID || q.order < p.order {
			delete(sess.prompts, id)
		}
	}
	sess.opened[msgID] = true
	s.open = &openTurn{session: sess, t: t, userMsgID: msgID, bounded: map[string]string{}, assistants: map[string]bool{}, handed: map[string]bool{}}
	return nil
}

// composeWithoutTurn composes a request no turn records; it carries the
// transcript from its last user message on.
func (s *Service) composeWithoutTurn(ctx context.Context, sess *session, msgs []transcriptEntry, reason string, refusal error, tokenCeiling, reserve int) (*composition, error) {
	if s.open == nil {
		if _, err := s.loadState(ctx, sess.directory, tokenCeiling); err != nil {
			return nil, fmt.Errorf("load session: %w", err)
		}
	}
	sp, tail, err := turn.ComposeContext(ctx, s.state)
	if err != nil {
		return nil, fmt.Errorf("compose: %w", err)
	}
	s.logUncaptured(ctx, sess, msgs, reason, refusal, "yes")
	return &composition{workingSet: sp, history: tail, from: lastUserIndex(msgs), reserve: reserve}, nil
}

func answer(in contextInput, workingSet string, tail []model.Message, own []message, bounded map[string]string, reserve int) (contextAnswer, error) {
	system, err := systemPart(in.System, workingSet)
	if err != nil {
		return contextAnswer{}, err
	}
	history, err := historyMessages(tail)
	if err != nil {
		return contextAnswer{}, err
	}
	current, err := turnMessages(own, bounded)
	if err != nil {
		return contextAnswer{}, err
	}
	tools := make(map[string]json.RawMessage, len(in.Tools))
	for name, def := range in.Tools {
		if name != "subagent" {
			tools[name] = def
		}
	}
	return contextAnswer{
		Composed:  true,
		System:    system,
		Messages:  append(history, current...),
		Tools:     tools,
		MaxTokens: reserve,
	}, nil
}

func (s *Service) tool(_ context.Context, env envelope) (any, error) {
	var in toolInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("tool input: %w", err)
	}
	if in.SessionID == "" || in.ID == "" {
		return nil, errors.New("tool input: no sessionID or call id")
	}
	if o := s.openTurnOf(in.SessionID); o != nil {
		o.held = append(o.held, heldTool{seq: env.Seq, id: in.ID, delta: toolDelta(o.session.directory, in)})
	}
	return struct{}{}, nil
}

// openTurnOf returns the open turn when it is the session's, else nil.
func (s *Service) openTurnOf(sessionID string) *openTurn {
	if s.open == nil || s.open.session.id != sessionID {
		return nil
	}
	return s.open
}

// toolDelta maps a tool result to its delta: a successful read is
// fs.read and a successful write or edit fs.write, of the path its input
// names; anything else is tool.result.
func toolDelta(directory string, in toolInput) memops.Delta {
	source := map[string]string{"read": memops.SourceFSRead, "write": memops.SourceFSWrite, "edit": memops.SourceFSWrite}[in.Tool]
	var args struct {
		Path string `json:"path"`
	}
	if in.Status != "completed" || source == "" || json.Unmarshal(in.Input, &args) != nil {
		source = memops.SourceToolResult
	}
	return sourceDelta(directory, source, args.Path, toolText(in))
}

// sourceDelta is the delta of a tool result of source. A file source
// carries the bytes of the file at path as they are on disk now, and only
// a text file's; any other result, a file source whose path names a
// missing or non-text file included, is tool.result carrying text.
func sourceDelta(directory, source, path, text string) memops.Delta {
	if (source == memops.SourceFSRead || source == memops.SourceFSWrite) && path != "" {
		abs := path
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(directory, abs)
		}
		if b, err := os.ReadFile(abs); err == nil && utf8.Valid(b) && !bytes.Contains(b, []byte{0}) {
			return memops.Delta{Source: source, Content: string(b), Meta: map[string]string{"path": storedPath(directory, abs)}}
		}
	}
	return memops.Delta{Source: memops.SourceToolResult, Content: text}
}

// storedPath names a file relative to the session directory when it lies
// inside it.
func storedPath(directory, abs string) string {
	if directory == "" {
		return abs
	}
	rel, err := filepath.Rel(directory, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return abs
	}
	return filepath.ToSlash(rel)
}

// applyHeld applies the held results whose call ids order names, in that
// order; a nil order applies every held result in plugin sequence order.
// The ones applied leave the held set.
func (s *Service) applyHeld(ctx context.Context, order []string) error {
	o := s.open
	var batch []heldTool
	if order == nil {
		batch = o.held
		o.held = nil
		slices.SortStableFunc(batch, func(a, b heldTool) int { return cmp.Compare(a.seq, b.seq) })
	} else {
		for _, id := range order {
			if i := slices.IndexFunc(o.held, func(h heldTool) bool { return h.id == id }); i >= 0 {
				batch = append(batch, o.held[i])
				o.held = slices.Delete(o.held, i, i+1)
			}
		}
	}
	if len(batch) == 0 {
		return nil
	}
	deltas := make([]memops.Delta, len(batch))
	for i, h := range batch {
		deltas[i] = h.delta
	}
	bounded, err := turn.IngestToolResult(ctx, o.t, deltas)
	if err != nil {
		s.abort(ctx)
		return fmt.Errorf("tool results: %w", err)
	}
	for i, h := range batch {
		if bounded[i].Content != deltas[i].Content {
			o.bounded[h.id] = bounded[i].Content
		}
	}
	return nil
}

// closeAtNextTurn closes the open turn when the next turn's prompt reaches
// a compose; before holds the transcript's entries ahead of that prompt.
// The response is the assistant text after the open turn's user message,
// or the turn's text events where the transcript lacks that message.
func (s *Service) closeAtNextTurn(ctx context.Context, before []transcriptEntry) error {
	o := s.open
	from := indexOfMessage(before, o.userMsgID)
	if from < 0 {
		return s.closeTurn(ctx, strings.Join(o.texts, ""))
	}
	for _, m := range before[from+1:] {
		if m.Role == "assistant" && m.ID != "" {
			o.assistants[m.ID] = true
		}
	}
	return s.closeTurn(ctx, assistantText(before[from+1:]))
}

func (s *Service) closeTurn(ctx context.Context, response string) error {
	o := s.open
	if err := s.applyHeld(ctx, nil); err != nil {
		return err
	}
	if err := turn.IngestModelResponse(ctx, o.t, response, o.usage); err != nil {
		s.abort(ctx)
		return fmt.Errorf("model response: %w", err)
	}
	s.open = nil
	o.markClosed()
	o.session.sinceCkpt++
	if _, _, err := turn.CloseTurn(ctx, o.t); err != nil {
		return fmt.Errorf("close turn: %w", err)
	}
	return nil
}

func (s *Service) abort(ctx context.Context) {
	o := s.open
	s.open = nil
	o.markClosed()
	turn.AbortTurn(ctx, o.t)
}

func (o *openTurn) markClosed() {
	for id := range o.assistants {
		o.session.closed[id] = true
	}
}

// event applies one forwarded session event. A retried duplicate is
// dropped; an envelope with no load is always applied.
func (s *Service) event(ctx context.Context, env envelope) (any, error) {
	var ev eventInput
	if err := json.Unmarshal(env.Input, &ev); err != nil {
		return nil, fmt.Errorf("event input: %w", err)
	}
	if env.Load != "" && s.retriedEvent(env.Load, env.Seq) {
		return struct{}{}, nil
	}
	o := s.openTurnOf(ev.Data.SessionID)
	if o == nil {
		return struct{}{}, nil
	}
	switch ev.Type {
	case "session.text.ended":
		if o.attach(ev.Data.AssistantMessageID) {
			o.texts = append(o.texts, ev.Data.Text)
		}
	case "session.step.ended":
		if tk := ev.Data.Tokens; o.attach(ev.Data.AssistantMessageID) && tk != nil {
			s.recordUsage(ctx, o, tk.Input, tk.Cache.Read, tk.Cache.Write, tk.Output)
		}
	case "session.execution.succeeded":
		if err := s.closeTurn(ctx, strings.Join(o.texts, "")); err != nil {
			return nil, err
		}
	case "session.execution.failed", "session.execution.interrupted":
		s.abort(ctx)
	}
	return struct{}{}, nil
}

// retriedEvent reports whether an event at seq of load is a retried
// duplicate: a load sends its events one at a time in seq order, so one
// at or below the highest seq applied for the load is. Otherwise it
// records seq as applied.
func (s *Service) retriedEvent(load string, seq int64) bool {
	if last, ok := s.eventSeq[load]; ok && seq <= last {
		return true
	}
	s.eventSeq[load] = seq
	return false
}

// attach records msgID as one of the turn's assistant messages. It
// reports false for a closed turn's message, whose event is dropped.
func (o *openTurn) attach(msgID string) bool {
	if o.session.closed[msgID] {
		return false
	}
	if msgID != "" {
		o.assistants[msgID] = true
	}
	return true
}

// recordUsage logs one model request's token counts and keeps the turn's
// usage at the request with the most prompt tokens.
func (s *Service) recordUsage(ctx context.Context, o *openTurn, input, cacheRead, cacheWrite, output int) {
	_ = s.ops.Log(ctx, memops.LogCategoryModel, "request-usage",
		fmt.Sprintf("input=%d cache_read=%d cache_write=%d output=%d ceiling=%d turn=%d",
			input, cacheRead, cacheWrite, output, s.state.Budget.TokenCeiling, s.state.TurnNumber))
	if prompt := input + cacheRead + cacheWrite; prompt > o.usage.PromptTokens {
		o.usage = model.Usage{PromptTokens: prompt, CompletionTokens: output, TotalTokens: prompt + output}
	}
}

// idle answers whether the session's checkpoint compaction is due.
func (s *Service) idle(_ context.Context, env envelope) (any, error) {
	var in sessionInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("idle input: %w", err)
	}
	return struct {
		Checkpoint bool `json:"checkpoint"`
	}{s.sessionFor(in.SessionID, env.Directory).sinceCkpt >= checkpointCadence}, nil
}

// compaction answers every compaction with the fixed summary, which skips
// the model call; it restarts the session's cadence count.
func (s *Service) compaction(_ context.Context, env envelope) (any, error) {
	var in sessionInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("compaction input: %w", err)
	}
	s.sessionFor(in.SessionID, env.Directory).sinceCkpt = 0
	type result struct {
		Summary string `json:"summary"`
	}
	return struct {
		Result result `json:"result"`
	}{result{checkpointSummary}}, nil
}

// title answers the session title with the first line of its first user
// message, which skips the model call.
func (s *Service) title(_ context.Context, env envelope) (any, error) {
	var in sessionInput
	if err := json.Unmarshal(env.Input, &in); err != nil {
		return nil, fmt.Errorf("title input: %w", err)
	}
	msgs, err := decodeMessages(in.Messages)
	if err != nil {
		return nil, fmt.Errorf("title input: %w", err)
	}
	return struct {
		Result string `json:"result"`
	}{firstUserLine(msgs)}, nil
}
