package memservice

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"strings"

	"mempro/internal/clock"
	"mempro/internal/memops"
)

// callHead is what every protocol call body carries: the plugin load that
// drew it, and the plugin's sequence number within that load.
type callHead struct {
	Load string `json:"load"`
	Seq  int64  `json:"seq"`
}

// modelLimit is the requesting model's limits from the host's model
// domain. An absent field is not reported. A reported context is checked
// against the output reserve, however small; a reported output at or
// below zero leaves no room for a response and is refused.
type modelLimit struct {
	Context *int `json:"context"`
	Output  *int `json:"output"`
}

// protocolCall is one protocol call: the body fields it requires beyond
// load and seq, and its handler, which reads the whole body.
type protocolCall struct {
	required []string
	handle   func(context.Context, callHead, json.RawMessage) (any, error)
}

// Handler routes the protocol calls, one path per call, and the host
// channel's long-poll and result post where embedding is configured.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	calls := map[string]protocolCall{
		"connect":        {[]string{"hostVersion"}, s.connectCall},
		"prompt":         {[]string{"session", "directory", "messageID", "text"}, s.promptCall},
		"compose":        {[]string{"session", "directory", "limit", "transcript"}, s.composeCall},
		"tool":           {[]string{"session", "callID", "source", "text"}, s.toolCall},
		"event":          {[]string{"kind"}, s.eventCall},
		"session-status": {[]string{"session"}, s.sessionStatusCall},
		"session-mark":   {[]string{"session"}, s.sessionMarkCall},
	}
	for name, c := range calls {
		mux.Handle("POST /"+name, s.pluginOnly(name, s.callEndpoint(name, c)))
	}
	if s.host != nil {
		mux.Handle("POST /host/poll", s.pluginOnly("host/poll", http.HandlerFunc(s.host.poll)))
		mux.Handle("POST /host/result", s.pluginOnly("host/result", http.HandlerFunc(s.host.result)))
	}
	return mux
}

// pluginOnly refuses, before next reads the body, with 403 a request whose
// Host is not the service's address (a browser page reaching it through
// DNS rebinding) and with 415 one not declared application/json (a page's
// cross-origin POST, which needs no preflight).
func (s *Service) pluginOnly(route string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		code := http.StatusForbidden
		if r.Host != s.addr {
			err = fmt.Errorf("host %q is not the service address", r.Host)
		} else if mt, _, perr := mime.ParseMediaType(r.Header.Get("Content-Type")); perr != nil || mt != "application/json" {
			err = fmt.Errorf("content type %q is not application/json", r.Header.Get("Content-Type"))
			code = http.StatusUnsupportedMediaType
		}
		if err != nil {
			s.log(context.WithoutCancel(r.Context()), "call-refused", fmt.Sprintf("call=%s error=%s", route, memops.SanitizeDetail(err.Error())))
			http.Error(w, err.Error(), code)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// callEndpoint refuses with 422 a body that fails the call's checks, and
// with 409 any call but connect whose load has no answered connect.
func (s *Service) callEndpoint(name string, c protocolCall) http.Handler {
	required := append([]string{"load", "seq"}, c.required...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A plugin timeout must not cancel a phase midway.
		ctx := context.WithoutCancel(r.Context())
		start := clock.Profiling()
		var head callHead
		refused := func(err error) {
			s.log(ctx, "call-refused", fmt.Sprintf("call=%s seq=%d error=%s", name, head.Seq, memops.SanitizeDetail(err.Error())))
		}
		var body json.RawMessage
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body)
		if err == nil {
			err = json.Unmarshal(body, &head)
		}
		if err == nil {
			err = requireFields(body, required...)
		}
		code := http.StatusUnprocessableEntity
		var out any
		if err == nil {
			s.mu.Lock()
			if name != "connect" && !s.connected[head.Load] {
				err, code = fmt.Errorf("load %q has no answered connect", head.Load), http.StatusConflict
			} else {
				out, err = c.handle(ctx, head, body)
			}
			s.mu.Unlock()
		}
		if took := clock.Since(start); took > slowHook {
			s.log(ctx, "call-slow", fmt.Sprintf("call=%s ms=%d", name, took.Milliseconds()))
		}
		if err != nil {
			refused(err)
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(out); err != nil {
			refused(err)
		}
	})
}

// requireFields refuses a JSON object that lacks any of names.
func requireFields(raw json.RawMessage, names ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for _, n := range names {
		if _, ok := fields[n]; !ok {
			return fmt.Errorf("no %s", n)
		}
	}
	return nil
}

// decodeCall decodes a call body into v and wraps a failure with the call.
func decodeCall(call string, raw json.RawMessage, v any) error {
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s body: %w", call, err)
	}
	return nil
}

func (s *Service) connectCall(ctx context.Context, head callHead, raw json.RawMessage) (any, error) {
	var in struct {
		HostVersion string `json:"hostVersion"`
	}
	if err := decodeCall("connect", raw, &in); err != nil {
		return nil, err
	}
	// A newer load replaces the plugin loads before it.
	for load := range s.connected {
		if load != head.Load {
			delete(s.connected, load)
			delete(s.eventSeq, load)
		}
	}
	s.connected[head.Load] = true
	s.log(ctx, "plugin-connected", "host_version="+memops.SanitizeDetail(in.HostVersion))
	return setupAnswer{Embedding: s.setupEmbedding()}, nil
}

// promptCall registers a prompt; its turn opens at the first compose
// whose transcript holds its message.
func (s *Service) promptCall(_ context.Context, _ callHead, raw json.RawMessage) (any, error) {
	var in struct {
		Session   string `json:"session"`
		Directory string `json:"directory"`
		MessageID string `json:"messageID"`
		Text      string `json:"text"`
	}
	if err := decodeCall("prompt", raw, &in); err != nil {
		return nil, err
	}
	s.registerPrompt(in.Session, in.Directory, in.MessageID, in.Text)
	return struct{}{}, nil
}

// transcriptEntry is one message of the request the host built.
type transcriptEntry struct {
	ID        string   `json:"id"`
	Role      string   `json:"role"` // user, assistant or other
	Text      string   `json:"text"` // an assistant message's text; empty for other roles
	ToolCalls []string `json:"toolCalls"`
}

type historyEntry struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type composeAnswer struct {
	Composed   bool              `json:"composed"`
	WorkingSet string            `json:"workingSet"`
	History    []historyEntry    `json:"history"`
	From       int               `json:"from"`
	Bounded    map[string]string `json:"bounded"`
	MaxTokens  int               `json:"maxTokens"`
}

// composeCall answers the composed request for the transcript, or
// composed: false where the request stays as the host built it. The
// answer copies what it holds of the service's state: it is encoded
// after the lock is released.
func (s *Service) composeCall(ctx context.Context, _ callHead, raw json.RawMessage) (any, error) {
	var in struct {
		Session    string            `json:"session"`
		Directory  string            `json:"directory"`
		Limit      modelLimit        `json:"limit"`
		Transcript []json.RawMessage `json:"transcript"`
	}
	if err := decodeCall("compose", raw, &in); err != nil {
		return nil, err
	}
	msgs := make([]transcriptEntry, len(in.Transcript))
	for i, e := range in.Transcript {
		if err := requireFields(e, "id", "role", "text", "toolCalls"); err != nil {
			return nil, fmt.Errorf("compose transcript entry %d: %w", i, err)
		}
		if err := decodeCall("compose", e, &msgs[i]); err != nil {
			return nil, err
		}
	}
	c, err := s.composeTranscript(ctx, in.Session, in.Directory, in.Limit, msgs)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return struct {
			Composed bool `json:"composed"`
		}{}, nil
	}
	history := make([]historyEntry, len(c.history))
	for i, m := range c.history {
		history[i] = historyEntry{Role: m.Role, Text: m.Content}
	}
	bounded := map[string]string{}
	maps.Copy(bounded, c.bounded)
	return composeAnswer{Composed: true, WorkingSet: c.workingSet, History: history, From: c.from, Bounded: bounded, MaxTokens: c.reserve}, nil
}

// toolCall holds a tool result for the session's open turn until the
// next compose or the turn's close applies it.
func (s *Service) toolCall(_ context.Context, head callHead, raw json.RawMessage) (any, error) {
	var in struct {
		Session string `json:"session"`
		CallID  string `json:"callID"`
		Source  string `json:"source"`
		Path    string `json:"path"`
		Text    string `json:"text"`
	}
	if err := decodeCall("tool", raw, &in); err != nil {
		return nil, err
	}
	switch in.Source {
	case memops.SourceFSRead, memops.SourceFSWrite:
		if in.Path == "" {
			return nil, fmt.Errorf("tool body: source %s with no path", in.Source)
		}
	case memops.SourceToolResult:
	default:
		return nil, fmt.Errorf("tool body: unknown source %q", in.Source)
	}
	if o := s.openTurnOf(in.Session); o != nil {
		o.held = append(o.held, heldTool{seq: head.Seq, id: in.CallID, delta: sourceDelta(o.session.directory, in.Source, in.Path, in.Text)})
	}
	return struct{}{}, nil
}

// eventCall applies one session event. A retried duplicate is dropped; an
// event about a closed turn's assistant message is dropped; any other
// attaches to the session's open turn.
func (s *Service) eventCall(ctx context.Context, head callHead, raw json.RawMessage) (any, error) {
	var ev struct {
		Kind       string `json:"kind"`
		Session    string `json:"session"`
		MessageID  string `json:"messageID"`
		Text       string `json:"text"`
		Input      int    `json:"input"`
		CacheRead  int    `json:"cacheRead"`
		CacheWrite int    `json:"cacheWrite"`
		Output     int    `json:"output"`
		Outcome    string `json:"outcome"`
	}
	if err := decodeCall("event", raw, &ev); err != nil {
		return nil, err
	}
	var required []string
	switch ev.Kind {
	case "response-text":
		required = []string{"session", "messageID", "text"}
	case "usage":
		required = []string{"session", "messageID", "input", "cacheRead", "cacheWrite", "output"}
	case "ended":
		required = []string{"session", "outcome"}
	default:
		return nil, fmt.Errorf("event body: unknown kind %q", ev.Kind)
	}
	if err := requireFields(raw, required...); err != nil {
		return nil, fmt.Errorf("event body: %s: %w", ev.Kind, err)
	}
	if ev.Kind == "ended" && ev.Outcome != "completed" && ev.Outcome != "failed" && ev.Outcome != "interrupted" {
		return nil, fmt.Errorf("event body: unknown outcome %q", ev.Outcome)
	}
	if s.retriedEvent(head.Load, head.Seq) {
		return struct{}{}, nil
	}
	o := s.openTurnOf(ev.Session)
	if o == nil {
		return struct{}{}, nil
	}
	switch {
	case ev.Kind == "response-text":
		if o.attach(ev.MessageID) {
			o.texts = append(o.texts, ev.Text)
		}
	case ev.Kind == "usage":
		if o.attach(ev.MessageID) {
			s.recordUsage(ctx, o, ev.Input, ev.CacheRead, ev.CacheWrite, ev.Output)
		}
	case ev.Outcome == "completed":
		if err := s.closeTurn(ctx, strings.Join(o.texts, "")); err != nil {
			return nil, err
		}
	default:
		s.abort(ctx)
	}
	return struct{}{}, nil
}

type sessionBody struct {
	Session string `json:"session"`
}

// sessionStatusCall answers how many of the session's turns closed since
// its last session-mark, and the user message id of its earliest turn not
// yet closed: its open turn's, else its earliest registered prompt's, a
// refused one included; empty where it has neither.
func (s *Service) sessionStatusCall(_ context.Context, _ callHead, raw json.RawMessage) (any, error) {
	var in sessionBody
	if err := decodeCall("session-status", raw, &in); err != nil {
		return nil, err
	}
	sess := s.sessionFor(in.Session, "")
	unclosed := ""
	if o := s.openTurnOf(sess.id); o != nil {
		unclosed = o.userMsgID
	} else {
		var earliest *registeredPrompt
		for id, p := range sess.prompts {
			if earliest == nil || p.order < earliest.order {
				unclosed, earliest = id, p
			}
		}
	}
	return struct {
		TurnsSinceMark int    `json:"turnsSinceMark"`
		TurnMessageID  string `json:"turnMessageID"`
	}{sess.sinceMark, unclosed}, nil
}

func (s *Service) sessionMarkCall(_ context.Context, _ callHead, raw json.RawMessage) (any, error) {
	var in sessionBody
	if err := decodeCall("session-mark", raw, &in); err != nil {
		return nil, err
	}
	s.sessionFor(in.Session, "").sinceMark = 0
	return struct{}{}, nil
}

func indexOfMessage(msgs []transcriptEntry, id string) int {
	for i, m := range msgs {
		if m.ID != "" && m.ID == id {
			return i
		}
	}
	return -1
}

// lastUserIndex is the index of msgs' last user message, or len(msgs)
// where it holds none.
func lastUserIndex(msgs []transcriptEntry) int {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" {
			return i
		}
	}
	return len(msgs)
}

// toolCallIDs lists msgs' tool-call ids in message order.
func toolCallIDs(msgs []transcriptEntry) []string {
	var ids []string
	for _, m := range msgs {
		ids = append(ids, m.ToolCalls...)
	}
	return ids
}

// assistantText joins msgs' assistant texts in message order.
func assistantText(msgs []transcriptEntry) string {
	var b strings.Builder
	for _, m := range msgs {
		if m.Role == "assistant" {
			b.WriteString(m.Text)
		}
	}
	return b.String()
}
