package turn

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
	"mempro/internal/recall/measure"
)

// seedThreadWithBody creates a thread whose excerpts are caller-controlled
// — the embedding tests need the embedded text to be exactly what they
// specify, free of the boilerplate seedThreadWithAnchors injects. Excerpt
// i is turn i+1, stored with a trailing newline.
func seedThreadWithBody(t *testing.T, home testHome, project, thrID string, excerpts ...string) {
	t.Helper()
	rec := memops.SpineRecord{
		ID:           thrID,
		Project:      project,
		Anchors:      []string{thrID},
		Summary:      thrID,
		State:        memops.ThreadActive,
		Created:      "2026-04-01T00:00:00Z",
		LastEngaged:  "2026-04-01T00:00:00Z",
		StateChanged: "2026-04-01T00:00:00Z",
	}
	for i, excerpt := range excerpts {
		if !strings.HasSuffix(excerpt, "\n") {
			excerpt += "\n"
		}
		rec.TurnCount = i + 1
		if i == 0 {
			createThread(t, home.ops, rec, excerpt)
			continue
		}
		if err := home.ops.EngageThread(context.Background(), memopstest.SpineWrite(rec, excerpt)); err != nil {
			t.Fatalf("seed EngageThread %s turn %d: %v", thrID, rec.TurnCount, err)
		}
	}
}

// embeddingState builds a turn State whose Recaller is embedding-enabled
// (a measure.Service over a MockEmbedder), with its index prepared.
func embeddingState(t *testing.T, home testHome, meta memops.ProjectMeta) *State {
	t.Helper()
	ops := home.ops
	state := NewState(ops, meta, model.NewScriptedMock(nil))
	state.Recaller = measure.NewService(ops, model.NewMockEmbedder(), "test/mock", 0)
	if err := state.Recaller.Prepare(context.Background()); err != nil {
		t.Fatalf("Recaller.Prepare: %v", err)
	}
	return state
}

// TestSurfaceRecall_EmbeddingFires covers the embedding-layer turn-close
// recall hook through the Recaller: surfaceRecallCandidates logs
// spine.embed-match-fire for a cosine-similar thread and stays silent
// for a dissimilar one.
func TestSurfaceRecall_EmbeddingFires(t *testing.T) {
	home, meta := newTestHome(t)
	// Disjoint topic vocabularies — the mock embedder is a feature
	// hasher, so token overlap drives cosine.
	seedThreadWithBody(t, home, meta.ID, "thr_1", "trefoil knot topology invariant chirality")
	seedThreadWithBody(t, home, meta.ID, "thr_2", "neutrino oscillation flavor lepton boson")
	state := embeddingState(t, home, meta)

	if err := surfaceRecallCandidates(context.Background(), state,
		"trefoil knot topology invariant", map[string]struct{}{}, ""); err != nil {
		t.Fatalf("surfaceRecallCandidates: %v", err)
	}

	log := readDayLog(t, home)
	if !strings.Contains(log, "spine.embed-match-fire thr_1") {
		t.Errorf("expected embed-match-fire for thr_1; log:\n%s", log)
	}
	if strings.Contains(log, "spine.embed-match-fire thr_2") {
		t.Errorf("thr_2 (disjoint topic) should not fire; log:\n%s", log)
	}
}

// TestSurfaceRecall_IntraThreadFires covers the turn-close emission of
// spine.intra-match-fire: when the engaged thread has a scrolled-out
// early-content chunk that matches the query, surfaceRecallCandidates logs
// the additive intra-match-fire line for it (the sim oracle's observable).
// It drives the real Recaller end-to-end — the engaged thread is passed as
// engagedOwner, so the fine-tier pass admits its chunks by ID.
func TestSurfaceRecall_IntraThreadFires(t *testing.T) {
	home, meta := newTestHome(t)
	// Per-turn excerpts: an early turn topically distinct from the rest,
	// so a probe for it retrieves that scrolled-out chunk.
	seedThreadWithBody(t, home, meta.ID, "thr_1",
		"## Turn 1\ntrefoil knot topology invariant chirality",
		"## Turn 2\nmonsoon humidity precipitation tropics",
		"## Turn 3\nledger reconciliation accrual depreciation")

	ops := home.ops
	svc := measure.NewService(ops, model.NewMockEmbedder(), "test/mock", 0)
	if err := svc.Prepare(context.Background()); err != nil {
		t.Fatalf("Recaller.Prepare: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	state := NewState(ops, meta, model.NewScriptedMock(nil))
	state.Recaller = svc

	// Flush the thread's chunks into the fine tier and wait for the async
	// indexer to publish a snapshot that surfaces the early chunk — a stuck
	// indexer is a real defect, not flakiness.
	svc.EnqueueFlush("thr_1", 3)
	start := clock.Profiling()
	for clock.Since(start) < 5*time.Second {
		results, err := svc.Recall(context.Background(), measure.Request{
			QueryText: "trefoil knot topology invariant chirality",
			Engaged:   "thr_1",
			Exclude:   map[string]struct{}{"thr_1": {}},
		})
		if err != nil {
			t.Fatalf("Recall: %v", err)
		}
		if r, ok := findResultByID(results, "thr_1"); ok && r.IntraThread != nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Now run the turn-close emission path with the engaged thread excluded
	// at the thread level but passed as engagedOwner, which lets its own
	// chunks bypass that exclusion.
	if err := surfaceRecallCandidates(context.Background(), state,
		"trefoil knot topology invariant chirality",
		map[string]struct{}{"thr_1": {}}, "thr_1"); err != nil {
		t.Fatalf("surfaceRecallCandidates: %v", err)
	}

	log := readDayLog(t, home)
	if !strings.Contains(log, "spine.intra-match-fire thr_1") {
		t.Errorf("expected intra-match-fire for thr_1; log:\n%s", log)
	}
}

// TestRecall_IntraHitIsNotFetched — an intra-thread hit names the engaged
// thread, already active, so even above its auto-fetch bar it is not
// fetched: no recall.accept, no recall_fires bump; its intra-match-fire line
// stays.
func TestRecall_IntraHitIsNotFetched(t *testing.T) {
	home, meta := newTestHome(t)
	seedThreadWithBody(t, home, meta.ID, "thr_1",
		"## Turn 1\ntrefoil knot topology invariant chirality",
		"## Turn 2\nmonsoon humidity precipitation tropics",
		"## Turn 3\nledger reconciliation accrual depreciation")

	ops := home.ops
	svc := measure.NewService(ops, model.NewMockEmbedder(), "test/mock", 0)
	if err := svc.Prepare(context.Background()); err != nil {
		t.Fatalf("Recaller.Prepare: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	state := NewState(ops, meta, model.NewScriptedMock(nil))
	state.Recaller = svc

	const query = "trefoil knot topology invariant chirality"
	// Publish the fine tier and wait for the async indexer, as the other
	// intra tests do — a stuck indexer is a defect, not flakiness.
	svc.EnqueueFlush("thr_1", 3)
	var hit measure.Result
	start := clock.Profiling()
	for clock.Since(start) < 5*time.Second {
		results, err := svc.Recall(context.Background(), measure.Request{
			QueryText: query, Engaged: "thr_1",
			Exclude: map[string]struct{}{"thr_1": {}},
		})
		if err != nil {
			t.Fatalf("Recall: %v", err)
		}
		if r, ok := findResultByID(results, "thr_1"); ok && r.IntraThread != nil {
			hit = r
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if hit.IntraThread == nil || !autoAccepts(hit) {
		t.Fatalf("precondition: want an intra hit above its bar, got %+v", hit)
	}

	state.ActiveThreads = []string{"thr_1"}
	if err := surfaceRecallCandidates(context.Background(), state, query,
		map[string]struct{}{"thr_1": {}}, "thr_1"); err != nil {
		t.Fatalf("surfaceRecallCandidates: %v", err)
	}

	log := readDayLog(t, home)
	if !strings.Contains(log, "spine.intra-match-fire thr_1 ") {
		t.Errorf("intra hit left no match-fire line; log:\n%s", log)
	}
	if strings.Contains(log, "recall.accept") {
		t.Errorf("intra hit was fetched; log:\n%s", log)
	}
	if got := recallFires(t, home, "thr_1"); got != 0 {
		t.Errorf("thr_1 recall_fires = %d, want 0", got)
	}
}

// findResultByID returns the result for threadID among results.
func findResultByID(results []measure.Result, threadID string) (measure.Result, bool) {
	for _, r := range results {
		if r.ThreadID == threadID {
			return r, true
		}
	}
	return measure.Result{}, false
}

// TestSurfaceRecall_NoEmbedder confirms graceful absence: the default
// symbolic-only Recaller produces no embedding matches. With an empty
// coalesce buffer there is no symbolic match either, so nothing logs.
func TestSurfaceRecall_NoEmbedder(t *testing.T) {
	home, meta := newTestHome(t)
	seedThreadWithBody(t, home, meta.ID, "thr_1", "trefoil knot topology")
	ops := home.ops

	state := NewState(ops, meta, model.NewScriptedMock(nil))
	if err := surfaceRecallCandidates(context.Background(), state,
		"trefoil knot topology", map[string]struct{}{}, ""); err != nil {
		t.Fatalf("surfaceRecallCandidates: %v", err)
	}

	entries, err := os.ReadDir(eventlog.Dir(home.dir))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read logs dir: %v", err)
	}
	for _, e := range entries {
		data, _ := os.ReadFile(filepath.Join(eventlog.Dir(home.dir), e.Name()))
		if strings.Contains(string(data), "embed-match-fire") {
			t.Errorf("embedding recall ran without an embedder:\n%s", data)
		}
	}
}
