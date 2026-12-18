package opencodehook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter"
	"mempro/internal/model"
	"mempro/internal/store"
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

type harness struct {
	t     *testing.T
	svc   *Service
	h     http.Handler
	rec   *recordingOps
	paths store.MemproPaths
	dir   string
	seq   int64
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	return newEmbeddingHarness(t, Embedding{})
}

func newEmbeddingHarness(t *testing.T, embedding Embedding) *harness {
	t.Helper()
	paths := store.PathsForHome(t.TempDir())
	if err := store.Init(paths, store.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("store.Init: %v", err)
	}
	rec := &recordingOps{MemoryOps: fileadapter.NewFileAdapter(paths)}
	svc := New(rec, embedding)
	return &harness{t: t, svc: svc, h: svc.Handler(), rec: rec, paths: paths, dir: t.TempDir()}
}

// post sends input to the hook path in the plugin's envelope and returns
// the answer body; a refusal fails the test.
func (h *harness) post(path string, input any, limit modelLimit) []byte {
	h.t.Helper()
	raw, ok := input.([]byte)
	if !ok {
		var err error
		if raw, err = json.Marshal(input); err != nil {
			h.t.Fatalf("marshal input: %v", err)
		}
	}
	h.seq++
	return h.postEnvelope(path, envelope{Seq: h.seq, Directory: h.dir, Limit: limit, Input: raw})
}

// serve sends env to the hook path as given and returns the response.
func (h *harness) serve(path string, env envelope) *httptest.ResponseRecorder {
	h.t.Helper()
	body, err := json.Marshal(env)
	if err != nil {
		h.t.Fatalf("marshal envelope: %v", err)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/"+path, bytes.NewReader(body)))
	return w
}

// postEnvelope sends env to the hook path as given and returns the answer
// body; a refusal fails the test.
func (h *harness) postEnvelope(path string, env envelope) []byte {
	h.t.Helper()
	w := h.serve(path, env)
	if w.Code != http.StatusOK {
		h.t.Fatalf("POST /%s: %d %s", path, w.Code, w.Body.String())
	}
	return w.Body.Bytes()
}

func (h *harness) compose(msgs ...any) contextAnswer {
	h.t.Helper()
	var ans contextAnswer
	body := h.post("context", map[string]any{"sessionID": "ses_1", "system": []any{}, "messages": msgs, "tools": map[string]any{}}, modelLimit{})
	if err := json.Unmarshal(body, &ans); err != nil {
		h.t.Fatalf("decode answer: %v", err)
	}
	return ans
}

func (h *harness) prompt(msgID, text string) {
	h.t.Helper()
	h.post("prompt", map[string]any{"sessionID": "ses_1", "messageID": msgID, "prompt": map[string]any{"text": text}, "delivery": "steer"}, modelLimit{})
}

func (h *harness) event(typ, assistantID, text string) {
	h.t.Helper()
	h.post("event", map[string]any{"type": typ, "data": map[string]any{"sessionID": "ses_1", "assistantMessageID": assistantID, "text": text}}, modelLimit{})
}

// step posts a session.step.ended event carrying the step's token counts.
func (h *harness) step(assistantID string, input, cacheRead, cacheWrite, output int) {
	h.t.Helper()
	h.post("event", map[string]any{"type": "session.step.ended", "data": map[string]any{
		"sessionID": "ses_1", "assistantMessageID": assistantID,
		"tokens": map[string]any{"input": input, "output": output, "cache": map[string]any{"read": cacheRead, "write": cacheWrite}},
	}}, modelLimit{})
}

// twoStepTurn runs one turn of two steps, the first over the default
// ceiling and the second under it, and closes it.
func twoStepTurn(h *harness) {
	h.t.Helper()
	h.prompt("u1", "first prompt")
	h.compose(userMsg("u1", "first prompt"))
	h.step("a1", memops.DefaultTokenCeiling, 2000, 300, 40)
	h.step("a2", 1000, 200, 30, 4)
	h.event("session.text.ended", "a2", "first answer")
	h.event("session.execution.succeeded", "", "")
}

func userMsg(id, text string) map[string]any {
	return map[string]any{"id": id, "role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}
}

func assistantMsg(id, text string, calls ...map[string]any) map[string]any {
	content := []any{map[string]any{"type": "text", "text": text}}
	for _, c := range calls {
		content = append(content, c)
	}
	return map[string]any{"id": id, "role": "assistant", "content": content}
}

func toolCall(id, name, path string) map[string]any {
	return map[string]any{"type": "tool-call", "id": id, "name": name, "input": map[string]any{"path": path}}
}

func toolMsg(id, name, value string) map[string]any {
	return map[string]any{"role": "tool", "content": []any{map[string]any{"type": "tool-result", "id": id, "name": name, "result": map[string]any{"type": "text", "value": value}}}}
}

func (h *harness) history() []model.Message {
	h.t.Helper()
	if h.svc.state == nil {
		h.t.Fatal("no session state")
	}
	return h.svc.state.History
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "opencode-v2.6.3", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return b
}

// TestDecodeCapturedHookInputs drives the service with the hook inputs
// opencode v2.6.3 produced for one read-then-edit turn. It fails when the
// prompt's messageID does not locate the turn's user message in the
// session.context input, when a tool-call part's id does not match the
// tool.execute.after id, or when the turn's messages do not return as
// received.
func TestDecodeCapturedHookInputs(t *testing.T) {
	h := newHarness(t)
	var p promptInput
	if err := json.Unmarshal(readFixture(t, "0001-session.prompt.json"), &p); err != nil {
		t.Fatalf("decode prompt: %v", err)
	}
	h.post("prompt", readFixture(t, "0001-session.prompt.json"), modelLimit{})

	h.post("context", readFixture(t, "0002-session.context.json"), modelLimit{})
	if h.svc.open == nil || h.svc.open.userMsgID != p.MessageID {
		t.Fatalf("no turn opened on the prompt's message %s", p.MessageID)
	}

	var last []byte
	for _, step := range [][2]string{
		{"0003-tool.execute.after.json", "0004-session.context.json"},
		{"0005-tool.execute.after.json", "0006-session.context.json"},
	} {
		h.post("tool", readFixture(t, step[0]), modelLimit{})
		last = h.post("context", readFixture(t, step[1]), modelLimit{})
		if h.svc.open == nil {
			t.Fatalf("%s: the turn closed", step[1])
		}
		if n := len(h.svc.open.held); n != 0 {
			t.Errorf("%s: %d tool results still held; the tool-call id did not match", step[1], n)
		}
	}

	var in contextInput
	if err := json.Unmarshal(readFixture(t, "0006-session.context.json"), &in); err != nil {
		t.Fatalf("decode context: %v", err)
	}
	var ans contextAnswer
	if err := json.Unmarshal(last, &ans); err != nil {
		t.Fatalf("decode answer: %v", err)
	}
	if len(ans.Messages) != len(in.Messages) {
		t.Fatalf("answer carries %d messages; want the input's %d", len(ans.Messages), len(in.Messages))
	}
	for i := range in.Messages {
		var want, got bytes.Buffer
		if err := json.Compact(&want, in.Messages[i]); err != nil {
			t.Fatal(err)
		}
		if err := json.Compact(&got, ans.Messages[i]); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want.Bytes(), got.Bytes()) {
			t.Errorf("message %d changed in transit:\n got %s\nwant %s", i, got.Bytes(), want.Bytes())
		}
	}
}

// TestTurnBoundaryAtNextPrompt fails when turn N's response is missing or
// merged into turn N+1.
func TestTurnBoundaryAtNextPrompt(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(userMsg("u1", "first prompt"))
	h.prompt("u2", "second prompt")
	h.compose(userMsg("u1", "first prompt"), assistantMsg("a1", "first answer"), userMsg("u2", "second prompt"))
	h.event("session.text.ended", "a2", "second answer")
	h.event("session.execution.succeeded", "", "")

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
	h.compose(userMsg("u1", "why does the build fail"))

	anchors := []string{"src/widget/render.go", "src/widget/layout.go"}
	rec := memops.SpineRecord{
		ID: "thr_7", Project: h.svc.state.ActiveProject.ID, Anchors: anchors, Summary: "thr_7",
		State: memops.ThreadActive, Created: "2026-04-01T00:00:00Z", LastEngaged: "2026-04-01T00:00:00Z",
		StateChanged: "2026-04-01T00:00:00Z", TurnCount: 1,
	}
	if err := store.AppendSpineRecord(h.paths, rec); err != nil {
		t.Fatalf("seed spine: %v", err)
	}
	thr := memops.Thread{
		Meta: memops.ThreadMeta{ID: rec.ID, Project: rec.Project, Anchors: rec.Anchors, Summary: rec.Summary,
			State: rec.State, Created: rec.Created, LastEngaged: rec.LastEngaged, StateChanged: rec.StateChanged,
			TurnCount: rec.TurnCount},
		Body: "# thr_7\n\n## Turn 1 · 2026-04-01T00:00:00Z · [src/widget/render.go, src/widget/layout.go]\n\n**user:** seed\n\n**agent:** seed reply\n",
	}
	if err := store.SeedThread(h.paths, thr); err != nil {
		t.Fatalf("seed thread: %v", err)
	}

	h.compose(userMsg("u1", "why does the build fail"),
		assistantMsg("a1", "The error points at src/widget/render.go and src/widget/layout.go."))
	if active := h.svc.state.ActiveThreads; !slices.Contains(active, "thr_7") {
		t.Errorf("thr_7 not fetched from the model's text; active = %v", active)
	}
}

// TestLateTextOfClosedTurnDropped fails when a late session.text.ended for
// a closed turn's assistant message attaches to the next turn.
func TestLateTextOfClosedTurnDropped(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(userMsg("u1", "first prompt"))
	h.prompt("u2", "second prompt")
	h.compose(userMsg("u1", "first prompt"), assistantMsg("a1", "first answer"), userMsg("u2", "second prompt"))
	h.event("session.text.ended", "a1", "first answer")
	h.event("session.text.ended", "a2", "second answer")
	h.event("session.execution.succeeded", "", "")

	got := h.history()
	if last := got[len(got)-1]; last.Content != "second answer" {
		t.Errorf("turn 2 response = %q; want %q", last.Content, "second answer")
	}
}

// TestToolResultsApplyInToolCallOrder fails when arrival order decides
// memory state.
func TestToolResultsApplyInToolCallOrder(t *testing.T) {
	h := newHarness(t)
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(h.dir, name), []byte(name+" body\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h.prompt("u1", "read both")
	h.compose(userMsg("u1", "read both"))
	for _, c := range []struct{ id, path string }{{"c2", "b.txt"}, {"c1", "a.txt"}} {
		h.post("tool", map[string]any{"tool": "read", "sessionID": "ses_1", "messageID": "a1", "id": c.id,
			"input": map[string]any{"path": c.path}, "status": "completed", "result": map[string]any{"content": "page"}}, modelLimit{})
	}
	h.rec.emitted = nil
	h.compose(userMsg("u1", "read both"),
		assistantMsg("a1", "", toolCall("c1", "read", "a.txt"), toolCall("c2", "read", "b.txt")),
		toolMsg("c1", "read", "page"), toolMsg("c2", "read", "page"))

	var order []string
	for _, d := range h.rec.emitted {
		order = append(order, d.Meta["path"])
	}
	if want := []string{"a.txt", "b.txt"}; !slices.Equal(order, want) {
		t.Errorf("applied paths = %v; want tool-call order %v", order, want)
	}
}

// TestFileDeltaCarriesDiskBytes fails when the write tool's confirmation
// line is stored as the file.
func TestFileDeltaCarriesDiskBytes(t *testing.T) {
	dir := t.TempDir()
	const onDisk = "formatted file body\n"
	if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte(onDisk), 0o644); err != nil {
		t.Fatal(err)
	}
	in := toolInput{Tool: "write", Status: "completed", Input: json.RawMessage(`{"path":"out.txt","content":"unformatted"}`)}
	in.Result.Content = json.RawMessage(`[{"type":"text","text":"Wrote file successfully."}]`)

	d := toolDelta(dir, in)
	if d.Source != memops.SourceFSWrite || d.Content != onDisk || d.Meta["path"] != "out.txt" {
		t.Errorf("delta = %+v; want fs.write of out.txt carrying %q", d, onDisk)
	}

	in.Tool, in.Input = "read", json.RawMessage(`{"path":"missing.txt"}`)
	if d := toolDelta(dir, in); d.Source != memops.SourceToolResult {
		t.Errorf("read of a missing file = %s; want tool.result", d.Source)
	}
}

// TestAnswerWithholdsSubagent fails when a child session can start.
func TestAnswerWithholdsSubagent(t *testing.T) {
	h := newHarness(t)
	h.post("prompt", readFixture(t, "0001-session.prompt.json"), modelLimit{})
	var ans contextAnswer
	if err := json.Unmarshal(h.post("context", readFixture(t, "0002-session.context.json"), modelLimit{}), &ans); err != nil {
		t.Fatal(err)
	}
	if _, ok := ans.Tools["subagent"]; ok {
		t.Error("answer offers subagent")
	}
	if _, ok := ans.Tools["read"]; !ok {
		t.Error("answer dropped read along with subagent")
	}
}

// TestComposedAnswerKeepsEmptyTools fails when an empty field is dropped
// from a composed answer, which the plugin refuses.
func TestComposedAnswerKeepsEmptyTools(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	body := h.post("context", map[string]any{"sessionID": "ses_1", "system": []any{},
		"messages": []any{userMsg("u1", "first prompt")}, "tools": map[string]any{"subagent": map[string]any{}}}, modelLimit{})
	var ans map[string]json.RawMessage
	if err := json.Unmarshal(body, &ans); err != nil {
		t.Fatal(err)
	}
	if got := string(ans["tools"]); got != "{}" {
		t.Errorf("tools = %q; want {}", got)
	}
}

// TestRetriedEventAppliedOnce fails when a retried event duplicates
// response text.
func TestRetriedEventAppliedOnce(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "first prompt")
	h.compose(userMsg("u1", "first prompt"))
	raw, err := json.Marshal(map[string]any{"type": "session.text.ended",
		"data": map[string]any{"sessionID": "ses_1", "assistantMessageID": "a1", "text": "first answer"}})
	if err != nil {
		t.Fatal(err)
	}
	h.seq++
	env := envelope{Seq: h.seq, Load: "load-1", Directory: h.dir, Input: raw}
	h.postEnvelope("event", env)
	h.postEnvelope("event", env)
	h.event("session.execution.succeeded", "", "")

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
	h.compose(userMsg("u1", big))
	h.compose(userMsg("u1", big), assistantMsg("a1", "answer"))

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
	h.compose(userMsg("u1", "first prompt"))
	h.event("session.text.ended", "a1", "first answer")
	raw, err := json.Marshal(map[string]any{"type": "session.execution.succeeded", "data": map[string]any{"sessionID": "ses_1"}})
	if err != nil {
		t.Fatal(err)
	}
	h.rec.failCommit = true
	h.seq++
	if w := h.serve("event", envelope{Seq: h.seq, Directory: h.dir, Input: raw}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("close with a failed commit answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
	}
	h.rec.failCommit = false

	msgs := []any{userMsg("u1", "first prompt"), assistantMsg("a1", "first answer")}
	for _, id := range []string{"u2", "u3", "u4"} {
		h.prompt(id, id+" prompt")
		msgs = append(msgs, userMsg(id, id+" prompt"))
		h.compose(msgs...)
		if h.svc.open != nil {
			t.Fatalf("%s opened a turn over the retained marker", id)
		}
	}
	if got := h.rec.loggedWith("session.warning reason=restart-required"); len(got) != 1 {
		t.Errorf("restart-required warnings = %q; want 1", got)
	}
}

// TestUnsupportedVersionWarnedOncePerVersion fails when each re-setup
// repeats the unsupported-version warning.
func TestUnsupportedVersionWarnedOncePerVersion(t *testing.T) {
	h := newHarness(t)
	for _, v := range []string{"v2.5.0", "v2.5.0", "v2.7.0", SupportedOpencode} {
		h.post("setup", map[string]any{"version": v}, modelLimit{})
	}
	got := h.rec.loggedWith("session.warning reason=unsupported-opencode")
	if len(got) != 2 || !strings.Contains(got[0], "version=v2.5.0 ") || !strings.Contains(got[1], "version=v2.7.0 ") {
		t.Errorf("unsupported-opencode warnings = %q; want one for v2.5.0, then one for v2.7.0", got)
	}
}

// TestStalePromptRetiresWhenNewerOpens fails when a prompt registered
// before the one that opened a turn later opens a turn from its old
// message ahead of the new one.
func TestStalePromptRetiresWhenNewerOpens(t *testing.T) {
	h := newHarness(t)
	h.prompt("u1", "stale prompt")
	h.prompt("u2", "new prompt")
	h.compose(userMsg("u2", "new prompt"))
	h.compose(userMsg("u1", "stale prompt"), userMsg("u2", "new prompt"))
	if h.svc.open == nil || h.svc.open.userMsgID != "u2" {
		t.Errorf("open turn = %+v; want u2's", h.svc.open)
	}
}

// TestStalePromptRetiresAcrossPluginLoads fails when a prompt registered
// under an earlier plugin load, whose seq is higher than the new load's,
// survives a newer prompt's turn and later opens one from its old message.
func TestStalePromptRetiresAcrossPluginLoads(t *testing.T) {
	h := newHarness(t)
	for _, p := range []struct {
		id, load string
		seq      int64
	}{{"u1", "load-1", 100}, {"u2", "load-2", 1}} {
		raw, err := json.Marshal(map[string]any{"sessionID": "ses_1", "messageID": p.id, "prompt": map[string]any{"text": p.id + " prompt"}})
		if err != nil {
			t.Fatal(err)
		}
		h.postEnvelope("prompt", envelope{Seq: p.seq, Load: p.load, Directory: h.dir, Input: raw})
	}
	h.compose(userMsg("u2", "u2 prompt"))
	h.compose(userMsg("u1", "u1 prompt"), userMsg("u2", "u2 prompt"))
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

// TestRefusalCarriesEnvelope fails when a refused call's log line carries
// no envelope details.
func TestRefusalCarriesEnvelope(t *testing.T) {
	h := newHarness(t)
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/prompt", strings.NewReader(`{"seq":7,"version":"2.6.3"}`)))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("call with no input answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
	}
	got := h.rec.loggedWith("session.hook-refused ")
	if len(got) != 1 || !strings.Contains(got[0], " seq=7 ") || !strings.Contains(got[0], " version=2.6.3 ") || !strings.Contains(got[0], "error=no input") {
		t.Errorf("hook-refused lines = %q; want one for no input with seq=7 and version=2.6.3", got)
	}
}

// TestCeilingFromModelLimits fails when a model with a smaller window gets
// the 200000 ceiling, or a window at or below the reserve is not refused.
func TestCeilingFromModelLimits(t *testing.T) {
	cases := []struct {
		name                     string
		limit                    modelLimit
		refused                  bool
		wantCeiling, wantReserve int
	}{
		{"small window", modelLimit{Context: 32000, Output: 8000}, false, 24000, 8000},
		{"no limits reported", modelLimit{}, false, memops.DefaultTokenCeiling, memops.DefaultResponseReserveTokens},
		{"large window", modelLimit{Context: 1000000, Output: 64000}, false, memops.DefaultTokenCeiling, memops.DefaultResponseReserveTokens},
		{"window at the reserve", modelLimit{Context: 8000, Output: 8000}, true, 0, 0},
		{"window below the default reserve", modelLimit{Context: memops.DefaultResponseReserveTokens - 1}, true, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.prompt("u1", "hello")
			input, err := json.Marshal(map[string]any{"sessionID": "ses_1", "messages": []any{userMsg("u1", "hello")}})
			if err != nil {
				t.Fatal(err)
			}
			w := h.serve("context", envelope{Seq: 99, Directory: h.dir, Limit: tc.limit, Input: input})
			if tc.refused {
				if w.Code != http.StatusUnprocessableEntity {
					t.Errorf("context answered %d; want %d", w.Code, http.StatusUnprocessableEntity)
				}
				return
			}
			if w.Code != http.StatusOK {
				t.Fatalf("context answered %d %s", w.Code, w.Body.String())
			}
			var ans contextAnswer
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
