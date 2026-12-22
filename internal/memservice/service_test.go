package memservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
	"mempro/internal/prompt"
)

// recordingOps records the deltas the hook chain hands the store, in
// chain order, and the event log lines written; failCommit fails every
// CommitTurn before the store sees it.
type recordingOps struct {
	memops.MemoryOps
	emitted    []memops.Delta
	failCommit bool

	mu     sync.Mutex
	logged []string // "<category>.<action> <details>"; guarded by mu
}

func (r *recordingOps) EmitDelta(ctx context.Context, d memops.Delta) error {
	r.emitted = append(r.emitted, d)
	return r.MemoryOps.EmitDelta(ctx, d)
}

func (r *recordingOps) Log(ctx context.Context, category, action, details string) error {
	r.mu.Lock()
	r.logged = append(r.logged, category+"."+action+" "+details)
	r.mu.Unlock()
	return r.MemoryOps.Log(ctx, category, action, details)
}

// RecallCacheDir exposes the wrapped store's recall cache, so recall in the
// harness runs on the persisted cache as it does over the bare store.
func (r *recordingOps) RecallCacheDir() string {
	return r.MemoryOps.(interface{ RecallCacheDir() string }).RecallCacheDir()
}

func (r *recordingOps) CommitTurn(ctx context.Context, turnID, reason string) error {
	if r.failCommit {
		return errors.New("commit failed")
	}
	return r.MemoryOps.CommitTurn(ctx, turnID, reason)
}

// loggedWith returns the logged lines that begin with prefix.
func (r *recordingOps) loggedWith(prefix string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, l := range r.logged {
		if strings.HasPrefix(l, prefix) {
			out = append(out, l)
		}
	}
	return out
}

// harness drives one service through its protocol calls (h), with h's
// load connected.
type harness struct {
	t   *testing.T
	svc *Service
	h   http.Handler
	rec *recordingOps
	// storeDir is the store's directory; dir is the host's project
	// directory.
	storeDir string
	dir      string
	load     string
	seq      int64
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	return newEmbeddingHarness(t, Embedding{})
}

func newEmbeddingHarness(t *testing.T, embedding Embedding) *harness {
	t.Helper()
	ops, storeDir := memopstest.Open(t)
	return newEmbeddingHarnessOn(t, embedding, ops, storeDir)
}

// newEmbeddingHarnessOn is newEmbeddingHarness over the store ops, opened
// in storeDir.
func newEmbeddingHarnessOn(t *testing.T, embedding Embedding, ops memops.MemoryOps, storeDir string) *harness {
	t.Helper()
	if _, ok := ops.(interface{ RecallCacheDir() string }); !ok {
		t.Fatalf("%T has no RecallCacheDir() string; recordingOps forwards it", ops)
	}
	rec := &recordingOps{MemoryOps: ops}
	svc := New(rec, embedding, DefaultAddr)
	h := &harness{t: t, svc: svc, h: svc.Handler(), rec: rec, storeDir: storeDir, dir: t.TempDir(), load: "load-1"}
	h.post("connect", map[string]any{"hostVersion": "2.6.4"})
	return h
}

// post sends body to the call path with the harness's load and next seq
// and returns the answer body; a refusal fails the test.
func (h *harness) post(path string, body map[string]any) []byte {
	h.t.Helper()
	h.seq++
	body["load"], body["seq"] = h.load, h.seq
	return h.postEnvelope(path, body)
}

// serve sends body to the call path as given, with the headers the plugin
// sends, and returns the response.
func (h *harness) serve(path string, body map[string]any) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.serveWith(path, body, DefaultAddr, "application/json")
}

// serveWith sends body to the call path as given, naming host and
// contentType, and returns the response.
func (h *harness) serveWith(path string, body map[string]any, host, contentType string) *httptest.ResponseRecorder {
	h.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		h.t.Fatalf("marshal body: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, "/"+path, bytes.NewReader(raw))
	r.Host = host
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	return w
}

// postEnvelope sends body to the call path as given and returns the
// answer body; a refusal fails the test.
func (h *harness) postEnvelope(path string, body map[string]any) []byte {
	h.t.Helper()
	w := h.serve(path, body)
	if w.Code != http.StatusOK {
		h.t.Fatalf("POST /%s: %d %s", path, w.Code, w.Body.String())
	}
	return w.Body.Bytes()
}

func (h *harness) compose(msgs ...transcriptEntry) composeAnswer {
	h.t.Helper()
	var ans composeAnswer
	body := h.post("compose", map[string]any{"session": "ses_1", "directory": h.dir, "limit": map[string]any{}, "transcript": msgs})
	if err := json.Unmarshal(body, &ans); err != nil {
		h.t.Fatalf("decode answer: %v", err)
	}
	return ans
}

func (h *harness) prompt(msgID, text string) {
	h.t.Helper()
	h.post("prompt", map[string]any{"session": "ses_1", "directory": h.dir, "messageID": msgID, "text": text})
}

// event posts an event of kind for ses_1 carrying fields.
func (h *harness) event(kind string, fields map[string]any) {
	h.t.Helper()
	fields["kind"], fields["session"] = kind, "ses_1"
	h.post("event", fields)
}

func (h *harness) text(assistantID, text string) {
	h.t.Helper()
	h.event("response-text", map[string]any{"messageID": assistantID, "text": text})
}

func (h *harness) ended(outcome string) {
	h.t.Helper()
	h.event("ended", map[string]any{"outcome": outcome})
}

// step posts a usage event carrying one model request's token counts.
func (h *harness) step(assistantID string, input, cacheRead, cacheWrite, output int) {
	h.t.Helper()
	h.event("usage", map[string]any{"messageID": assistantID, "input": input, "cacheRead": cacheRead, "cacheWrite": cacheWrite, "output": output})
}

// twoStepTurn runs one turn of two steps, the first over the default
// ceiling and the second under it, and closes it.
func twoStepTurn(h *harness) {
	h.t.Helper()
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.step("a1", memops.DefaultTokenCeiling, 2000, 300, 40)
	h.step("a2", 1000, 200, 30, 4)
	h.text("a2", "first answer")
	h.ended("completed")
}

func user(id string) transcriptEntry {
	return transcriptEntry{ID: id, Role: "user", ToolCalls: []string{}}
}

func assistant(id, text string, calls ...string) transcriptEntry {
	return transcriptEntry{ID: id, Role: "assistant", Text: text, ToolCalls: append([]string{}, calls...)}
}

// toolResults is a message carrying tool results, which the transcript
// holds as role other.
func toolResults() transcriptEntry {
	return transcriptEntry{Role: "other", ToolCalls: []string{}}
}

func (h *harness) history() []model.Message {
	h.t.Helper()
	if h.svc.state == nil {
		h.t.Fatal("no session state")
	}
	return h.svc.state.History
}

// TestTurnBoundaryAtNextPrompt fails when turn N's response is missing or
// merged into turn N+1.
func TestTurnBoundaryAtNextPrompt(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.prompt("u2", "second prompt")
	h.compose(user("u1"), assistant("a1", "first answer"), user("u2"))
	h.text("a2", "second answer")
	h.ended("completed")

	want := []model.Message{
		{Role: "user", Content: "first prompt"},
		{Role: "assistant", Content: "first answer"},
		{Role: "user", Content: "second prompt"},
		{Role: "assistant", Content: "second answer"},
	}
	if got := h.history(); !slices.Equal(got, want) {
		t.Errorf("history = %+v\nwant %+v", got, want)
	}
}

// TestComposeRecallsFromModelText fails when the service does not pass the
// model's newest text to the open turn: a thread whose symbols appear only
// in that text must be fetched before the request is composed.
func TestComposeRecallsFromModelText(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "why does the build fail")
	h.compose(user("u1"))

	anchors := []string{"src/widget/render.go", "src/widget/layout.go"}
	rec := memops.SpineRecord{
		ID: "thr_7", Project: h.svc.state.ActiveProject.ID, Anchors: anchors, Summary: "thr_7",
		State: memops.ThreadActive, Created: "2026-04-01T00:00:00Z", LastEngaged: "2026-04-01T00:00:00Z",
		StateChanged: "2026-04-01T00:00:00Z", TurnCount: 1,
	}
	w := memops.ThreadWrite{
		Spine: rec,
		Meta: memops.ThreadMeta{ID: rec.ID, Project: rec.Project, Anchors: rec.Anchors, Summary: rec.Summary,
			State: rec.State, Created: rec.Created, LastEngaged: rec.LastEngaged, StateChanged: rec.StateChanged,
			TurnCount: rec.TurnCount},
		TurnExcerpt: "## Turn 1 · 2026-04-01T00:00:00Z · [src/widget/render.go, src/widget/layout.go]\n\n**user:** seed\n\n**agent:** seed reply\n",
	}
	if err := h.rec.MemoryOps.CreateThread(context.Background(), w); err != nil {
		t.Fatalf("seed thread: %v", err)
	}

	h.compose(user("u1"),
		assistant("a1", "The error points at src/widget/render.go and src/widget/layout.go."))
	if active := h.svc.state.ActiveThreads; !slices.Contains(active, "thr_7") {
		t.Errorf("thr_7 not fetched from the model's text; active = %v", active)
	}
}

// TestLateTextOfClosedTurnDropped fails when a late session.text.ended for
// a closed turn's assistant message attaches to the next turn.
func TestLateTextOfClosedTurnDropped(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.prompt("u2", "second prompt")
	h.compose(user("u1"), assistant("a1", "first answer"), user("u2"))
	h.text("a1", "first answer")
	h.text("a2", "second answer")
	h.ended("completed")

	got := h.history()
	if last := got[len(got)-1]; last.Content != "second answer" {
		t.Errorf("turn 2 response = %q; want %q", last.Content, "second answer")
	}
}

// TestClosedIDsPrunedAfterLaterClose fails when a session keeps the
// assistant ids of every turn it closed, not only its latest turn's.
func TestClosedIDsPrunedAfterLaterClose(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.prompt("u2", "second prompt")
	h.compose(user("u1"), assistant("a1", "first answer"), user("u2"))
	h.text("a2", "second answer")
	h.ended("completed")
	h.prompt("u3", "third prompt")
	h.compose(user("u1"), assistant("a1", "first answer"), user("u2"), assistant("a2", "second answer"), user("u3"))
	h.text("a1", "late first answer")

	if got, want := h.svc.sessions["ses_1"].closed, map[string]bool{"a2": true}; !maps.Equal(got, want) {
		t.Errorf("closed ids = %v; want %v", got, want)
	}
	if h.svc.open == nil || !h.svc.open.assistants["a1"] {
		t.Error("late event for turn 1's assistant message was dropped as closed")
	}
}

// TestToolResultsApplyInToolCallOrder fails when arrival order decides
// memory state, or when a compose whose transcript names no tool call
// applies held results mid-turn rather than leaving them for the close.
func TestToolResultsApplyInToolCallOrder(t *testing.T) {
	// start opens a turn and posts c2 (b.txt) then c1 (a.txt).
	start := func(t *testing.T) *harness {
		h := newHarness(t)
		for _, name := range []string{"a.txt", "b.txt"} {
			if err := os.WriteFile(filepath.Join(h.dir, name), []byte(name+" body\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		h.prompt("u1", "read both")
		h.compose(user("u1"))
		for _, c := range []struct{ id, path string }{{"c2", "b.txt"}, {"c1", "a.txt"}} {
			h.post("tool", map[string]any{"session": "ses_1", "callID": c.id, "source": memops.SourceFSRead, "path": c.path, "text": "page"})
		}
		h.rec.emitted = nil
		return h
	}
	appliedPaths := func(h *harness) []string {
		var paths []string
		for _, d := range h.rec.emitted {
			if d.Source == memops.SourceFSRead {
				paths = append(paths, d.Meta["path"])
			}
		}
		return paths
	}

	t.Run("compose names the calls", func(t *testing.T) {
		h := start(t)
		h.compose(user("u1"), assistant("a1", "", "c1", "c2"), toolResults(), toolResults())
		if got, want := appliedPaths(h), []string{"a.txt", "b.txt"}; !slices.Equal(got, want) {
			t.Errorf("applied paths = %v; want tool-call order %v", got, want)
		}
	})
	t.Run("compose names no call", func(t *testing.T) {
		h := start(t)
		h.compose(user("u1"), assistant("a1", "thinking"))
		if got := appliedPaths(h); len(got) != 0 {
			t.Errorf("applied mid-turn = %v; want every result held", got)
		}
		h.ended("completed")
		if got, want := appliedPaths(h), []string{"b.txt", "a.txt"}; !slices.Equal(got, want) {
			t.Errorf("applied at close = %v; want posting order %v", got, want)
		}
	})
}

// TestFileDeltaCarriesDiskBytes fails when the write tool's confirmation
// line is stored as the file.
func TestFileDeltaCarriesDiskBytes(t *testing.T) {
	dir := t.TempDir()
	const onDisk = "formatted file body\n"
	if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte(onDisk), 0o644); err != nil {
		t.Fatal(err)
	}
	const confirmation = "Wrote file successfully."

	d := sourceDelta(dir, memops.SourceFSWrite, "out.txt", confirmation)
	if d.Source != memops.SourceFSWrite || d.Content != onDisk || d.Meta["path"] != "out.txt" {
		t.Errorf("delta = %+v; want fs.write of out.txt carrying %q", d, onDisk)
	}

	if d := sourceDelta(dir, memops.SourceFSRead, "missing.txt", confirmation); d.Source != memops.SourceToolResult {
		t.Errorf("read of a missing file = %s; want tool.result", d.Source)
	}
}

// TestFileDeltaOutsideSessionDirIsToolResult fails when a file source
// whose path, or a symlink on it, leads outside the session directory
// stores that file's bytes.
func TestFileDeltaOutsideSessionDirIsToolResult(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "session")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const secret = "bytes outside the session directory\n"
	outside := filepath.Join(parent, "outside.txt")
	if err := os.WriteFile(outside, []byte(secret), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link.txt")); err != nil {
		t.Fatal(err)
	}
	const text = "tool output"

	for _, tc := range []struct{ name, path string }{
		{"absolute path outside", outside},
		{"relative path up", "../outside.txt"},
		{"symlink inside to a file outside", "link.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := sourceDelta(dir, memops.SourceFSRead, tc.path, text)
			if d.Source != memops.SourceToolResult || d.Content != text {
				t.Errorf("delta = %+v; want tool.result carrying %q", d, text)
			}
		})
	}
}

// TestCallRefusesForeignRequest fails when a call naming a Host other
// than the service's address, or a body not declared application/json,
// is answered, or when the plugin's own request is refused.
func TestCallRefusesForeignRequest(t *testing.T) {
	const foreign = "rebound.example:47820"
	for _, tc := range []struct {
		name, path, host, contentType string
		answered                      bool
	}{
		{"connect, plugin's request", "connect", DefaultAddr, "application/json", true},
		{"connect, foreign host", "connect", foreign, "application/json", false},
		{"connect, text/plain", "connect", DefaultAddr, "text/plain", false},
		{"prompt, plugin's request", "prompt", DefaultAddr, "application/json", true},
		{"prompt, foreign host", "prompt", foreign, "application/json", false},
		{"prompt, text/plain", "prompt", DefaultAddr, "text/plain", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			var body map[string]any
			if tc.path == "connect" {
				body = map[string]any{"load": "load-2", "seq": 1, "hostVersion": "2.6.4"}
			} else {
				h.seq++
				body = map[string]any{"load": h.load, "seq": h.seq, "session": "ses_1", "directory": h.dir, "messageID": "u1", "text": "a prompt"}
			}
			w := h.serveWith(tc.path, body, tc.host, tc.contentType)
			if got := w.Code == http.StatusOK; got != tc.answered {
				t.Fatalf("POST /%s answered = %v (%d %s); want %v", tc.path, got, w.Code, w.Body.String(), tc.answered)
			}
			if tc.path == "connect" {
				if got := h.svc.connected["load-2"]; got != tc.answered {
					t.Errorf("load-2 connected = %v; want %v", got, tc.answered)
				}
				return
			}
			h.compose(user("u1"))
			if got := h.svc.open != nil; got != tc.answered {
				t.Errorf("turn open = %v; want %v", got, tc.answered)
			}
		})
	}
}

// TestRetriedEventAppliedOnce fails when a retried event duplicates
// response text.
func TestRetriedEventAppliedOnce(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.seq++
	body := map[string]any{"load": h.load, "seq": h.seq, "kind": "response-text", "session": "ses_1", "messageID": "a1", "text": "first answer"}
	h.postEnvelope("event", body)
	h.postEnvelope("event", body)
	h.ended("completed")

	got := h.history()
	if last := got[len(got)-1]; last.Content != "first answer" {
		t.Errorf("response = %q; want %q", last.Content, "first answer")
	}
}

// TestRefusedTurnLogsCause fails when a turn that refused to open logs no
// cause, at the refusal and at a later request holding the refused prompt.
func TestRefusedTurnLogsCause(t *testing.T) {
	h := newHarness(t)
	big := strings.Repeat("x", memops.BudgetForCeiling(memops.DefaultTokenCeiling).LiveTurnReserve)
	h.prompt("u1", big)
	h.compose(user("u1"))
	h.compose(user("u1"), assistant("a1", "answer"))

	lines := h.rec.loggedWith("session.uncaptured-request ")
	if len(lines) != 2 {
		t.Fatalf("uncaptured-request lines = %q; want 2", lines)
	}
	for _, l := range lines {
		_, cause, ok := strings.Cut(l, " cause=")
		if !strings.Contains(l, " reason=turn-not-opened ") || !ok || cause == "" {
			t.Errorf("line %q: want reason=turn-not-opened with a cause", l)
		}
	}
}

// TestRestartAdvisedOnceAfterCommitFailure fails when the restart advice
// is missing or repeated after a failed commit leaves the turn's marker.
func TestRestartAdvisedOnceAfterCommitFailure(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(user("u1"))
	h.text("a1", "first answer")
	h.rec.failCommit = true
	h.seq++
	if w := h.serve("event", map[string]any{"load": h.load, "seq": h.seq, "kind": "ended", "session": "ses_1", "outcome": "completed"}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("close with a failed commit answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
	}
	h.rec.failCommit = false

	msgs := []transcriptEntry{user("u1"), assistant("a1", "first answer")}
	for _, id := range []string{"u2", "u3", "u4"} {
		h.prompt(id, id+" prompt")
		msgs = append(msgs, user(id))
		h.compose(msgs...)
		if h.svc.open != nil {
			t.Fatalf("%s opened a turn over the retained marker", id)
		}
	}
	if got := h.rec.loggedWith("session.warning reason=restart-required"); len(got) != 1 {
		t.Errorf("restart-required warnings = %q; want 1", got)
	}
}

// TestStalePromptRetiresWhenNewerOpens fails when a prompt registered
// before the one that opened a turn later opens a turn from its old
// message ahead of the new one.
func TestStalePromptRetiresWhenNewerOpens(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "stale prompt")
	h.prompt("u2", "new prompt")
	h.compose(user("u2"))
	h.compose(user("u1"), user("u2"))
	if h.svc.open == nil || h.svc.open.userMsgID != "u2" {
		t.Errorf("open turn = %+v; want u2's", h.svc.open)
	}
}

// TestStalePromptRetiresAcrossPluginLoads fails when a prompt registered
// under an earlier plugin load, whose seq is higher than the new load's,
// survives a newer prompt's turn and later opens one from its old message.
func TestStalePromptRetiresAcrossPluginLoads(t *testing.T) {
	h := newHarness(t)
	h.seq = 99
	h.prompt("u1", "u1 prompt")
	h.load, h.seq = "load-2", 0
	h.post("connect", map[string]any{"hostVersion": "2.6.4"})
	h.prompt("u2", "u2 prompt")
	h.compose(user("u2"))
	h.compose(user("u1"), user("u2"))
	if h.svc.open == nil || h.svc.open.userMsgID != "u2" {
		t.Errorf("open turn = %+v; want u2's", h.svc.open)
	}
}

// TestCeilingCheckReadsLargestStep fails when the ceiling check after the
// response reads only the turn's last step.
func TestCeilingCheckReadsLargestStep(t *testing.T) {
	h := newHarness(t)
	twoStepTurn(h)
	if got := h.rec.loggedWith("system.context-ceiling-breach "); len(got) != 1 {
		t.Errorf("context-ceiling-breach lines = %q; want 1", got)
	}
}

// TestStepUsageLoggedPerRequest fails when per-request usage goes
// unlogged.
func TestStepUsageLoggedPerRequest(t *testing.T) {
	h := newHarness(t)
	twoStepTurn(h)
	got := h.rec.loggedWith("model.request-usage ")
	want := []string{
		fmt.Sprintf("input=%d cache_read=2000 cache_write=300 output=40 ", memops.DefaultTokenCeiling),
		"input=1000 cache_read=200 cache_write=30 output=4 ",
	}
	if len(got) != len(want) {
		t.Fatalf("request-usage lines = %q; want %d", got, len(want))
	}
	for i, w := range want {
		if !strings.Contains(got[i], " "+w) {
			t.Errorf("line %q; want counts %q", got[i], w)
		}
	}
}

// TestCeilingFromModelLimits fails when a model with a smaller window gets
// the 200000 ceiling, or a reported window at or below the reserve, zero
// included, or a reported output limit at or below zero, is not refused.
func TestCeilingFromModelLimits(t *testing.T) {
	cases := []struct {
		name                     string
		limit                    map[string]any
		refused                  bool
		wantCeiling, wantReserve int
	}{
		{"small window", map[string]any{"context": 32000, "output": 8000}, false, 24000, 8000},
		{"no limits reported", map[string]any{}, false, memops.DefaultTokenCeiling, memops.DefaultResponseReserveTokens},
		{"large window", map[string]any{"context": 1000000, "output": 64000}, false, memops.DefaultTokenCeiling, memops.DefaultResponseReserveTokens},
		{"window at the reserve", map[string]any{"context": 8000, "output": 8000}, true, 0, 0},
		{"window below the default reserve", map[string]any{"context": memops.DefaultResponseReserveTokens - 1}, true, 0, 0},
		{"zero window reported", map[string]any{"context": 0}, true, 0, 0},
		{"zero output reported", map[string]any{"output": 0}, true, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.prompt("u1", "hello")
			w := h.serve("compose", map[string]any{"load": h.load, "seq": 99, "session": "ses_1", "directory": h.dir,
				"limit": tc.limit, "transcript": []transcriptEntry{user("u1")}})
			if tc.refused {
				if w.Code != http.StatusUnprocessableEntity {
					t.Errorf("context answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
				}
				return
			}
			if w.Code != http.StatusOK {
				t.Fatalf("context answered %d %s", w.Code, w.Body.String())
			}
			var ans composeAnswer
			if err := json.Unmarshal(w.Body.Bytes(), &ans); err != nil {
				t.Fatal(err)
			}
			if got := h.svc.state.Budget.TokenCeiling; got != tc.wantCeiling {
				t.Errorf("ceiling = %d; want %d", got, tc.wantCeiling)
			}
			if ans.MaxTokens != tc.wantReserve {
				t.Errorf("maxTokens = %d; want %d", ans.MaxTokens, tc.wantReserve)
			}
		})
	}
}

// TestUnconnectedLoadRefused fails when the service applies a call from a
// plugin load that has no answered connect, as after a service restart.
func TestUnconnectedLoadRefused(t *testing.T) {
	h := newHarness(t)
	w := h.serve("prompt", map[string]any{"load": "load-2", "seq": 3, "session": "ses_1", "directory": h.dir, "messageID": "u1", "text": "hello"})
	if w.Code != http.StatusConflict {
		t.Errorf("prompt from an unconnected load answered %d; want %d", w.Code, http.StatusConflict)
	}
	if got := h.rec.loggedWith("session.call-refused call=prompt seq=3 "); len(got) != 1 {
		t.Errorf("call-refused lines = %q; want one for the prompt", got)
	}
	if sess := h.svc.sessions["ses_1"]; sess != nil && sess.prompts["u1"] != nil {
		t.Error("the unconnected load's prompt was registered")
	}
}

// TestMalformedCallRefused fails when a call body missing a required
// field, or naming a source, kind or outcome the protocol does not, is
// applied instead of refused.
func TestMalformedCallRefused(t *testing.T) {
	cases := []struct {
		name, call string
		body       map[string]any
	}{
		{"prompt without text", "prompt", map[string]any{"session": "ses_1", "directory": "/w", "messageID": "u1"}},
		{"tool without callID", "tool", map[string]any{"session": "ses_1", "source": memops.SourceToolResult, "text": "out"}},
		{"tool with an unknown source", "tool", map[string]any{"session": "ses_1", "callID": "c1", "source": "fs.list", "text": "out"}},
		{"file source without path", "tool", map[string]any{"session": "ses_1", "callID": "c1", "source": memops.SourceFSRead, "text": "out"}},
		{"event with an unknown kind", "event", map[string]any{"kind": "response-txt", "session": "ses_1", "messageID": "a1", "text": "out"}},
		{"ended with an unknown outcome", "event", map[string]any{"kind": "ended", "session": "ses_1", "outcome": "complete"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			tc.body["load"], tc.body["seq"] = h.load, 5
			if w := h.serve(tc.call, tc.body); w.Code != http.StatusUnprocessableEntity {
				t.Errorf("answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
			}
			if got := h.rec.loggedWith("session.call-refused call=" + tc.call + " seq=5 "); len(got) != 1 {
				t.Errorf("call-refused lines = %q; want 1", got)
			}
		})
	}
}

// TestConnectLogsEachHostVersion fails when the service's handling of a
// plugin depends on the host version it reports.
func TestConnectLogsEachHostVersion(t *testing.T) {
	h := newHarness(t)
	for _, v := range []string{"2.5.0", "2.7.0"} {
		h.post("connect", map[string]any{"hostVersion": v})
	}
	got := h.rec.loggedWith("session.plugin-connected ")
	if len(got) != 3 || !strings.HasSuffix(got[1], "host_version=2.5.0") || !strings.HasSuffix(got[2], "host_version=2.7.0") {
		t.Errorf("plugin-connected lines = %q; want the harness's, then 2.5.0, then 2.7.0", got)
	}
	if warned := h.rec.loggedWith("session.warning "); len(warned) != 0 {
		t.Errorf("warnings = %q; want none", warned)
	}
}

// TestSessionStatusCountsSinceMark fails when the turns since the last
// session-mark are miscounted, so the plugin's checkpoint compaction never
// comes due, or comes due at every idle.
func TestSessionStatusCountsSinceMark(t *testing.T) {
	h := newHarness(t)
	status := func() int {
		t.Helper()
		var ans struct {
			TurnsSinceMark int `json:"turnsSinceMark"`
		}
		if err := json.Unmarshal(h.post("session-status", map[string]any{"session": "ses_1"}), &ans); err != nil {
			t.Fatal(err)
		}
		return ans.TurnsSinceMark
	}
	h.turn(1, "first question about the cache")
	h.turn(2, "second question about the cache")
	if got := status(); got != 2 {
		t.Errorf("after two turns: turnsSinceMark = %d; want 2", got)
	}
	h.post("session-mark", map[string]any{"session": "ses_1"})
	if got := status(); got != 0 {
		t.Errorf("after the mark: turnsSinceMark = %d; want 0", got)
	}
	h.turn(3, "third question about the cache")
	if got := status(); got != 1 {
		t.Errorf("after one more turn: turnsSinceMark = %d; want 1", got)
	}
}

// TestSessionStatusNamesUnclosedTurn fails when session-status names the
// newest prompt in place of the earliest, names a turn already closed, or
// answers empty while a registered prompt has opened no turn.
func TestSessionStatusNamesUnclosedTurn(t *testing.T) {
	h := newHarness(t)
	status := func() string {
		t.Helper()
		var ans struct {
			TurnMessageID *string `json:"turnMessageID"`
		}
		if err := json.Unmarshal(h.post("session-status", map[string]any{"session": "ses_1"}), &ans); err != nil {
			t.Fatal(err)
		}
		if ans.TurnMessageID == nil {
			t.Fatal("answer has no turnMessageID")
		}
		return *ans.TurnMessageID
	}
	topic := "*topic: " + prompt.NewTopicLiteral + " [cache, retry]*\n"
	if got := status(); got != "" {
		t.Errorf("before any prompt: turnMessageID = %q; want empty", got)
	}
	h.prompt("u1", "first question about the cache")
	if got := status(); got != "u1" {
		t.Errorf("u1 registered: turnMessageID = %q; want u1", got)
	}
	h.compose(user("u1"))
	if got := status(); got != "u1" {
		t.Errorf("u1's turn open: turnMessageID = %q; want u1", got)
	}
	h.prompt("u2", "second question about the cache")
	if got := status(); got != "u1" {
		t.Errorf("u2 registered while u1's turn is open: turnMessageID = %q; want u1", got)
	}
	h.text("a1", topic+"first answer")
	h.ended("completed")
	if got := status(); got != "u2" {
		t.Errorf("u1's turn closed: turnMessageID = %q; want u2", got)
	}
	h.compose(user("u1"), assistant("a1", topic+"first answer"), user("u2"))
	h.text("a2", topic+"second answer")
	h.ended("completed")
	if got := status(); got != "" {
		t.Errorf("u2's turn closed: turnMessageID = %q; want empty", got)
	}
}

// TestNonTextFileReadIsToolResult fails when an fs.read of a non-text file
// is stored as a file delta with no usable content.
func TestNonTextFileReadIsToolResult(t *testing.T) {
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.dir, "shot.png"), []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), 0o644); err != nil {
		t.Fatal(err)
	}
	const text = "Image read successfully"
	h.prompt("u1", "look at the screenshot")
	h.compose(user("u1"))
	h.post("tool", map[string]any{"session": "ses_1", "callID": "c1", "source": memops.SourceFSRead, "path": "shot.png", "text": text})

	if held := h.svc.open.held; len(held) != 1 || held[0].delta.Source != memops.SourceToolResult || held[0].delta.Content != text {
		t.Errorf("held = %+v; want one tool.result carrying %q", held, text)
	}
}

// TestComposeFromIndexesTurnStart fails when a composed request carries an
// earlier turn's messages, or drops the current turn's own.
func TestComposeFromIndexesTurnStart(t *testing.T) {
	t.Run("open turn", func(t *testing.T) {
		h := newHarness(t)
		h.prompt("u1", "first prompt")
		// x1 is a user message the plugin never registered, after the turn's own.
		ans := h.compose(user("u0"), assistant("a0", "earlier answer"), user("u1"), assistant("a1", "working"), user("x1"))
		if h.svc.open == nil || !ans.Composed || ans.From != 2 {
			t.Errorf("composed = %v, from = %d; want a turn open on u1 and from 2", ans.Composed, ans.From)
		}
	})
	t.Run("uncaptured request", func(t *testing.T) {
		h := newHarness(t)
		ans := h.compose(user("x1"), assistant("b1", "earlier answer"), user("x2"), assistant("b2", "working"))
		if !ans.Composed || ans.From != 2 {
			t.Errorf("composed = %v, from = %d; want from 2, the last user message", ans.Composed, ans.From)
		}
	})
}

// TestPluginWireFixtures posts the bodies the plugin's own tests pin for
// one captured session, in capture order. It fails when the service
// refuses one, or reads one otherwise than the plugin meant: a turn does
// not open on its prompt's message, a compose leaves held a result its
// transcript names, a tool result is not applied as the file source it
// names, the last turn does not close, or the compose answer's fields
// differ from compose-answer.fields.json.
func TestPluginWireFixtures(t *testing.T) {
	wireDir := filepath.Join("..", "..", "opencode-plugin", "testdata", "wire")
	names, err := filepath.Glob(filepath.Join(wireDir, "[0-9]*.json"))
	if err != nil || len(names) == 0 {
		t.Fatalf("wire fixtures: %v, %d found", err, len(names))
	}
	rawFields, err := os.ReadFile(filepath.Join(wireDir, "compose-answer.fields.json"))
	if err != nil {
		t.Fatal(err)
	}
	var answerFields map[string]string
	if err := json.Unmarshal(rawFields, &answerFields); err != nil {
		t.Fatalf("compose-answer.fields.json: %v", err)
	}
	h := newHarness(t)
	// The capture project's files: a text file, and an image no file
	// source may carry.
	textFiles := map[string]bool{"data.txt": true}
	for name, b := range map[string][]byte{
		"data.txt":    []byte("alpha\nbeta\ngamma\ndelta\n"),
		"checker.png": {0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0x0d, 'I', 'H', 'D', 'R'},
	} {
		if err := os.WriteFile(filepath.Join(h.dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var captureDir, promptMsg, promptText string
	var wantFileDeltas []string // "<source> <path>"
	var lastAnswer []byte
	h.rec.emitted = nil
	for _, name := range names {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// The fixtures hold the capture machine's project directory.
		if d, ok := body["directory"].(string); ok {
			captureDir = d
			body["directory"] = h.dir
		}
		if p, ok := body["path"].(string); ok && captureDir != "" && strings.HasPrefix(p, captureDir+"/") {
			body["path"] = filepath.Join(h.dir, strings.TrimPrefix(p, captureDir+"/"))
		}
		_, route, _ := strings.Cut(strings.TrimSuffix(filepath.Base(name), ".json"), "-")
		// The held results this compose's transcript names, in its order.
		var named []heldTool
		if route == "compose" && h.svc.open != nil {
			var in struct {
				Transcript []transcriptEntry `json:"transcript"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, id := range toolCallIDs(in.Transcript) {
				if i := slices.IndexFunc(h.svc.open.held, func(ht heldTool) bool { return ht.id == id }); i >= 0 {
					named = append(named, h.svc.open.held[i])
				}
			}
		}
		emittedBefore := len(h.rec.emitted)
		w := h.serve(route, body)
		if w.Code != http.StatusOK {
			t.Fatalf("%s refused: %d %s", filepath.Base(name), w.Code, w.Body.String())
		}
		switch route {
		case "prompt":
			promptMsg, promptText = body["messageID"].(string), body["text"].(string)
		case "compose":
			if h.svc.open == nil || h.svc.open.userMsgID != promptMsg {
				t.Fatalf("%s: no turn open on the prompt's message %s", filepath.Base(name), promptMsg)
			}
			lastAnswer = w.Body.Bytes()
			var wantApplied, applied []string
			for _, ht := range named {
				wantApplied = append(wantApplied, ht.delta.Source)
				if slices.ContainsFunc(h.svc.open.held, func(still heldTool) bool { return still.id == ht.id }) {
					t.Errorf("%s: %s still held", filepath.Base(name), ht.id)
				}
			}
			for _, d := range h.rec.emitted[emittedBefore:] {
				switch d.Source {
				case memops.SourceFSRead, memops.SourceFSWrite, memops.SourceToolResult:
					applied = append(applied, d.Source)
				}
			}
			if !slices.Equal(applied, wantApplied) {
				t.Errorf("%s: applied %v; want the named held results' %v", filepath.Base(name), applied, wantApplied)
			}
		case "tool":
			source, _ := body["source"].(string)
			path, _ := body["path"].(string)
			if rel := strings.TrimPrefix(path, h.dir+string(filepath.Separator)); (source == memops.SourceFSRead || source == memops.SourceFSWrite) && textFiles[rel] {
				wantFileDeltas = append(wantFileDeltas, source+" "+rel)
			}
		}
	}

	var fileDeltas []string
	for _, d := range h.rec.emitted {
		if d.Source == memops.SourceFSRead || d.Source == memops.SourceFSWrite {
			fileDeltas = append(fileDeltas, d.Source+" "+d.Meta["path"])
		}
	}
	if len(wantFileDeltas) == 0 || !slices.Equal(fileDeltas, wantFileDeltas) {
		t.Errorf("file deltas = %v; want one per text file source %v", fileDeltas, wantFileDeltas)
	}
	if h.svc.open != nil {
		t.Fatal("the last turn did not close")
	}

	var answer map[string]any
	if err := json.Unmarshal(lastAnswer, &answer); err != nil {
		t.Fatalf("last compose answer: %v", err)
	}
	if len(answer) != len(answerFields) {
		t.Errorf("compose answer fields = %v; want exactly %v", slices.Sorted(maps.Keys(answer)), slices.Sorted(maps.Keys(answerFields)))
	}
	for field, kind := range answerFields {
		if got := jsonKind(answer[field]); got != kind {
			t.Errorf("compose answer %q is %s; want %s", field, got, kind)
		}
	}
	if !slices.ContainsFunc(h.history(), func(m model.Message) bool { return m.Role == "user" && m.Content == promptText }) {
		t.Errorf("history holds no user message %q", promptText)
	}
}

// jsonKind names the JSON kind of a value encoding/json decoded into any.
func jsonKind(v any) string {
	switch v.(type) {
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	case nil:
		return "null"
	}
	return fmt.Sprintf("%T", v)
}
