// Package memservice is the memory service: the loopback HTTP + JSON
// handlers the host's plugin calls, which drive the internal/turn phases
// for one session's turns at a time.
package memservice

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/recall/measure"
	"mempro/internal/turn"
)

// DefaultAddr is the address the service listens on and the plugin calls
// when MEMPRO_SERVICE_ADDR is unset.
const DefaultAddr = "127.0.0.1:47820"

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
	addr      string       // the address the service listens on; every call's Host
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
	registered     int64 // prompts registered so far; orders them across plugin loads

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

// session is what the service keeps of one host session.
type session struct {
	id        string
	directory string
	prompts   map[string]*registeredPrompt // by user message id
	opened    map[string]bool              // user message ids that opened a turn
	closed    map[string]bool              // assistant message ids of the latest closed turn
	sinceMark int                          // turns closed since the last session-mark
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
	texts      []string          // response-text event texts in event order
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
// plugin where one is named. addr is the address the service listens on;
// a protocol call naming any other Host is refused.
func New(ops memops.MemoryOps, embedding Embedding, addr string) *Service {
	s := &Service{
		ops: ops, embedding: embedding, addr: addr, sessions: map[string]*session{}, eventSeq: map[string]int64{},
		connected: map[string]bool{}, upkeepWake: make(chan struct{}, 1), upkeepStop: make(chan struct{}),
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
	r = measure.NewService(s.ops, hostEmbedder{s.host}, s.embedding.Model, s.embedding.VectorLength)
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

func (s *Service) registerPrompt(sessionID, directory, msgID, text string) {
	s.registered++
	s.sessionFor(sessionID, directory).prompts[msgID] = &registeredPrompt{text: text, order: s.registered}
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
	workingSet, history, err := turn.ComposeRequest(ctx, s.open.t)
	if err != nil {
		s.abort(ctx)
		return nil, fmt.Errorf("compose: %w", err)
	}
	return &composition{workingSet: workingSet, history: history, from: from, bounded: s.open.bounded, reserve: reserve}, nil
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
// context limit less that reserve. An output limit at or below zero, or a
// context limit at or below the reserve, is an error.
func ceilingFor(limit modelLimit) (tokenCeiling, reserve int, err error) {
	reserve = memops.DefaultResponseReserveTokens
	if o := limit.Output; o != nil {
		if *o <= 0 {
			return 0, 0, fmt.Errorf("model output limit %d is at or below zero", *o)
		}
		reserve = min(reserve, *o)
	}
	tokenCeiling = memops.DefaultTokenCeiling
	if c := limit.Context; c != nil {
		if *c <= reserve {
			return 0, 0, fmt.Errorf("model context limit %d is at or below the output reserve %d", *c, reserve)
		}
		tokenCeiling = min(tokenCeiling, *c-reserve)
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
		// A turn journal left by a failed commit refuses every turn
		// until a restart reconciles it.
		if errors.Is(err, memops.ErrJournalConflict) && !s.restartAdvised {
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

// openTurnOf returns the open turn when it is the session's, else nil.
func (s *Service) openTurnOf(sessionID string) *openTurn {
	if s.open == nil || s.open.session.id != sessionID {
		return nil
	}
	return s.open
}

// sourceDelta is the delta of a tool result of source. A file source
// carries the bytes of the file at path as they are on disk now, and only
// a text file's inside the session directory; any other result, a file
// source whose path names a missing, non-text or outside file included,
// is tool.result carrying text.
func sourceDelta(directory, source, path, text string) memops.Delta {
	if (source == memops.SourceFSRead || source == memops.SourceFSWrite) && path != "" {
		if rel, b, err := readSessionFile(directory, path); err == nil && utf8.Valid(b) && !bytes.Contains(b, []byte{0}) {
			return memops.Delta{Source: source, Content: string(b), Meta: map[string]string{"path": filepath.ToSlash(rel)}}
		}
	}
	return memops.Delta{Source: memops.SourceToolResult, Content: text}
}

// readSessionFile reads the file path names, relative to directory or
// absolute, and returns its name relative to directory. os.Root refuses a
// path, or a symlink on it, that leads outside directory.
func readSessionFile(directory, path string) (string, []byte, error) {
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(directory, abs)
	}
	rel, err := filepath.Rel(directory, abs)
	if err != nil {
		return "", nil, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return "", nil, err
	}
	b, err := root.ReadFile(rel)
	return rel, b, errors.Join(err, root.Close())
}

// applyHeld applies the held results whose call ids order names, in that
// order. The ones applied leave the held set.
func (s *Service) applyHeld(ctx context.Context, order []string) error {
	o := s.open
	var batch []heldTool
	for _, id := range order {
		if i := slices.IndexFunc(o.held, func(h heldTool) bool { return h.id == id }); i >= 0 {
			batch = append(batch, o.held[i])
			o.held = slices.Delete(o.held, i, i+1)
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
	if err := s.applyHeld(ctx, o.heldInSeqOrder()); err != nil {
		return err
	}
	if err := turn.IngestModelResponse(ctx, o.t, response, o.usage); err != nil {
		s.abort(ctx)
		return fmt.Errorf("model response: %w", err)
	}
	s.open = nil
	o.markClosed()
	o.session.sinceMark++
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

// heldInSeqOrder returns the call ids of the held results in plugin
// sequence order.
func (o *openTurn) heldInSeqOrder() []string {
	held := slices.SortedStableFunc(slices.Values(o.held), func(a, b heldTool) int { return cmp.Compare(a.seq, b.seq) })
	ids := make([]string, len(held))
	for i, h := range held {
		ids[i] = h.id
	}
	return ids
}

// markClosed replaces the session's closed ids with the turn's assistant
// ids: a late event can only belong to the turn that ended last.
func (o *openTurn) markClosed() {
	o.session.closed = o.assistants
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
