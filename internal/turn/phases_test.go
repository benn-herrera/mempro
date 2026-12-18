package turn

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter"
	"mempro/internal/model"
)

// TestPhasesRunWithoutClient drives a whole turn through the phases on a
// State with no model client, as the memory service does: no phase may
// read State.Client.
func TestPhasesRunWithoutClient(t *testing.T) {
	paths, meta := newTestHome(t)
	state := NewState(fileadapter.NewFileAdapter(paths), meta, nil)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	ctx := context.Background()

	tr, err := BeginTurn(ctx, state, nil, "test prompt")
	if err != nil {
		t.Fatalf("BeginTurn: %v", err)
	}
	messages, err := ComposeRequest(ctx, tr)
	if err != nil {
		t.Fatalf("ComposeRequest: %v", err)
	}
	if last := messages[len(messages)-1]; last.Role != "user" || last.Content != "test prompt" {
		t.Errorf("last composed message = %+v; want the user prompt", last)
	}
	const content = "*topic: *new-topic* [foo, bar, baz, qux]*\nHello world."
	if err := IngestModelResponse(ctx, tr, content, model.Usage{PromptTokens: 42}); err != nil {
		t.Fatalf("IngestModelResponse: %v", err)
	}
	body, info, err := CloseTurn(ctx, tr)
	if err != nil {
		t.Fatalf("CloseTurn: %v", err)
	}
	if body != "Hello world." {
		t.Errorf("body = %q; want %q", body, "Hello world.")
	}
	if info.PromptTokens != 42 {
		t.Errorf("TurnInfo.PromptTokens = %d; want 42", info.PromptTokens)
	}
}

// TestComposeContextMatchesComposeRequest: a request no open turn accounts
// for is composed from ComposeContext, so it must carry exactly what
// ComposeRequest puts ahead of the turn's user message.
func TestComposeContextMatchesComposeRequest(t *testing.T) {
	paths, meta := newTestHome(t)
	state := NewState(fileadapter.NewFileAdapter(paths), meta, nil)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	ctx := context.Background()

	first, err := BeginTurn(ctx, state, nil, "first prompt")
	if err != nil {
		t.Fatalf("BeginTurn: %v", err)
	}
	if err := IngestModelResponse(ctx, first, "*topic: *new-topic* [alpha, beta, gamma]*\nFirst answer.", model.Usage{}); err != nil {
		t.Fatalf("IngestModelResponse: %v", err)
	}
	if _, _, err := CloseTurn(ctx, first); err != nil {
		t.Fatalf("CloseTurn: %v", err)
	}

	second, err := BeginTurn(ctx, state, nil, "second prompt")
	if err != nil {
		t.Fatalf("BeginTurn: %v", err)
	}
	messages, err := ComposeRequest(ctx, second)
	if err != nil {
		t.Fatalf("ComposeRequest: %v", err)
	}
	sp, tail, err := ComposeContext(ctx, state)
	if err != nil {
		t.Fatalf("ComposeContext: %v", err)
	}
	if len(tail) == 0 {
		t.Fatal("history tail is empty; the first turn should be replayed")
	}
	want := append([]model.Message{{Role: "system", Content: sp}}, tail...)
	want = append(want, model.Message{Role: "user", Content: "second prompt"})
	if !reflect.DeepEqual(messages, want) {
		t.Errorf("ComposeRequest = %+v\nComposeContext + user = %+v", messages, want)
	}
}

// TestIngestToolResultReturnsBoundedDeltas: the service puts the returned
// content into the request's tool results, so it must be the bounded
// content and the same content the hook chain received.
func TestIngestToolResultReturnsBoundedDeltas(t *testing.T) {
	paths, meta := newTestHome(t)
	rec := &recordingOps{MemoryOps: fileadapter.NewFileAdapter(paths)}
	state := NewState(rec, meta, nil)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	ctx := context.Background()

	tr, err := BeginTurn(ctx, state, nil, "run the tool")
	if err != nil {
		t.Fatalf("BeginTurn: %v", err)
	}
	_, _, share := liveTurnShares(state.Budget)
	raw := strings.Repeat("output line\n", 2*share/len("output line\n"))
	rec.emitted = nil
	got, err := IngestToolResult(ctx, tr, []Delta{{Source: memops.SourceToolResult, Content: raw}})
	if err != nil {
		t.Fatalf("IngestToolResult: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("returned %d deltas; want 1", len(got))
	}
	content := got[0].Content
	if len(content) > share || !strings.Contains(content, "[output truncated") {
		t.Errorf("returned content is %d bytes (share %d) and carries no truncation marker", len(content), share)
	}
	if len(rec.emitted) != 1 {
		t.Fatalf("hook chain emitted %d deltas; want 1", len(rec.emitted))
	}
	if wantBytes := "bytes=" + strconv.Itoa(len(content)); !strings.HasSuffix(rec.emitted[0].Content, wantBytes) {
		t.Errorf("hook chain received %q; want the returned content's %s", rec.emitted[0].Content, wantBytes)
	}
}
