package turn

import (
	"context"
	"testing"
	"time"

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
