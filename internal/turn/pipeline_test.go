package turn

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/opstate"
)

// Crash-stability turn-pipeline tests: journal-before-
// model-call ordering, pre-canonical abort semantics, CommitTurn-failure
// journal semantics + the first end-to-end crash→Reconcile→continue
// cycle, and the archival re-sequencing.

// assertNoTurnInFlight fails unless the store's turn journal holds no
// turn: a committed or aborted turn leaves none.
func assertNoTurnInFlight(t *testing.T, home testHome, when string) {
	t.Helper()
	if recs, torn, err := opstate.ScanJournal(opstate.JournalPath(home.dir)); err != nil || torn != 0 || len(recs) != 0 {
		t.Fatalf("journal %s: records=%d torn=%d err=%v", when, len(recs), torn, err)
	}
}

// opsRecorder wraps the real adapter, appending one token per observed
// call to a shared sequence log so tests can assert cross-boundary
// ordering (journal vs model consult vs canonical write vs commit). It
// can also inject failures at the two seams the crash-stability contract
// defines distinct behavior for: a JournalTurn append and CommitTurn.
type opsRecorder struct {
	memops.MemoryOps
	calls *[]string

	failJournalKind memops.TurnContentKind // fail JournalTurn for this kind (without delegating)
	failCommit      bool                   // fail CommitTurn (without delegating)
}

func (r *opsRecorder) JournalTurn(ctx context.Context, turnID string, kind memops.TurnContentKind, content []byte) error {
	*r.calls = append(*r.calls, "journal:"+string(kind))
	if r.failJournalKind != "" && r.failJournalKind == kind {
		return errors.New("injected journal failure")
	}
	return r.MemoryOps.JournalTurn(ctx, turnID, kind, content)
}

func (r *opsRecorder) CommitTurn(ctx context.Context, turnID, reason string) error {
	*r.calls = append(*r.calls, "commit-turn")
	if r.failCommit {
		return errors.New("injected commit failure")
	}
	return r.MemoryOps.CommitTurn(ctx, turnID, reason)
}

func (r *opsRecorder) CreateThread(ctx context.Context, w memops.ThreadWrite) error {
	*r.calls = append(*r.calls, "canonical:create")
	return r.MemoryOps.CreateThread(ctx, w)
}

func (r *opsRecorder) EngageThread(ctx context.Context, w memops.ThreadWrite) error {
	*r.calls = append(*r.calls, "canonical:engage")
	return r.MemoryOps.EngageThread(ctx, w)
}

func (r *opsRecorder) ArchiveThreads(ctx context.Context, ids []string) (memops.ArchiveResult, error) {
	*r.calls = append(*r.calls, "archive-threads")
	return r.MemoryOps.ArchiveThreads(ctx, ids)
}

func (r *opsRecorder) MaybeDayBarrier(ctx context.Context) (memops.DayBarrierResult, error) {
	*r.calls = append(*r.calls, "day-barrier")
	return r.MemoryOps.MaybeDayBarrier(ctx)
}

// consultRecorder wraps a model client, logging each ConsultStream into
// the same shared sequence log the opsRecorder writes.
type consultRecorder struct {
	model.Client
	calls *[]string
}

func (c consultRecorder) ConsultStream(ctx context.Context, req model.Request) (model.StreamReader, error) {
	*c.calls = append(*c.calls, "consult")
	return c.Client.ConsultStream(ctx, req)
}

// indexOf returns the first index of tok in calls, or -1.
func indexOf(calls []string, tok string) int {
	for i, c := range calls {
		if c == tok {
			return i
		}
	}
	return -1
}

// assertOrdered fails unless every token appears in calls in the given
// relative order.
func assertOrdered(t *testing.T, calls []string, tokens ...string) {
	t.Helper()
	prev := -1
	for _, tok := range tokens {
		i := indexOf(calls, tok)
		if i < 0 {
			t.Fatalf("call sequence missing %q: %v", tok, calls)
		}
		if i <= prev {
			t.Fatalf("call %q out of order (index %d, want after %d): %v", tok, i, prev, calls)
		}
		prev = i
	}
}

// TestPipeline_JournalModelCommitOrdering asserts the R3 write ordering:
// the prompt is journaled BEFORE the model call, the response is
// journaled BEFORE any canonical write, and CommitTurn lands after the
// canonical writes.
func TestPipeline_JournalModelCommitOrdering(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))

	var calls []string
	rec := &opsRecorder{MemoryOps: home.ops, calls: &calls}
	mock := model.NewScriptedMock([]model.Response{
		{Content: "*topic: *new-topic* [foo, bar, baz, qux]*\nHello."},
	})
	state := NewState(rec, meta, consultRecorder{Client: mock, calls: &calls})

	if _, err := Run(context.Background(), state, "prompt one", io.Discard); err != nil {
		t.Fatalf("Run: %v", err)
	}

	assertOrdered(t, calls,
		"journal:prompt", "consult", "journal:response", "canonical:create", "commit-turn")

	// Post-condition of a committed turn: the journal is empty.
	assertNoTurnInFlight(t, home, "after committed turn")
}

// TestPipeline_JournalFailureAbortsPreCanonical: a journal-append failure
// (prompt or response) aborts the turn BEFORE any canonical write, with a
// clean error to the caller and the turn scope released (no journal left
// in flight to wedge the next turn).
func TestPipeline_JournalFailureAbortsPreCanonical(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind memops.TurnContentKind
		want string
	}{
		{"prompt", memops.TurnContentPrompt, "journal prompt"},
		{"response", memops.TurnContentResponse, "journal response"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, meta := newTestHome(t)
			pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))

			var calls []string
			rec := &opsRecorder{
				MemoryOps:       home.ops,
				calls:           &calls,
				failJournalKind: tc.kind,
			}
			mock := model.NewScriptedMock([]model.Response{
				{Content: "*topic: *new-topic* [foo, bar, baz, qux]*\nHello."},
			})
			state := NewState(rec, meta, mock)

			commitsBefore := turnCommits(t, home)
			_, err := Run(context.Background(), state, "doomed prompt", io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run error = %v, want %q", err, tc.want)
			}
			if after := turnCommits(t, home); after != commitsBefore {
				t.Errorf("aborted turn logged %d turn commits, want %d", after, commitsBefore)
			}

			// Nothing canonical happened.
			if i := indexOf(calls, "canonical:create"); i >= 0 {
				t.Fatalf("canonical write after journal failure: %v", calls)
			}
			recs, rerr := home.ops.ListThreads(context.Background(), memops.ThreadFilter{})
			if rerr != nil {
				t.Fatalf("ListThreads: %v", rerr)
			}
			if len(recs) != 0 {
				t.Fatalf("spine has %d records after aborted turn, want 0", len(recs))
			}
			// The scope was released: no journal survives to wedge the next turn.
			assertNoTurnInFlight(t, home, "after pre-canonical abort")
		})
	}
}

// TestPipeline_CommitFailureLeavesJournalThenRecovers is the first
// end-to-end crash→recover→continue cycle: a CommitTurn failure leaves
// the journal non-empty (never half-released) so the turn fails loudly
// into the ≤1-loss recovery path; Reconcile then rolls the torn turn
// back, preserves the journaled bytes as a surfaced artifact, and a
// fresh session continues cleanly on the repaired substrate.
func TestPipeline_CommitFailureLeavesJournalThenRecovers(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))

	adapter := home.ops
	var calls []string
	rec := &opsRecorder{MemoryOps: adapter, calls: &calls, failCommit: true}
	mock := model.NewScriptedMock([]model.Response{
		{Content: "*topic: *new-topic* [foo, bar, baz, qux]*\nDoomed reply body."},
	})
	state := NewState(rec, meta, mock)

	_, err := Run(context.Background(), state, "doomed user prompt", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("Run error = %v, want commit failure", err)
	}

	// The scope is LEFT OPEN (the journal is not truncated — never
	// half-release) and the canonical writes sit uncommitted — exactly
	// the torn-turn shape.
	owner, inFlight, jerr := opstate.JournalOwner(opstate.JournalPath(home.dir))
	if jerr != nil || !inFlight || owner == "" {
		t.Fatalf("scope after commit failure: owner=%q inFlight=%v err=%v (want an in-flight turn)", owner, inFlight, jerr)
	}
	if _, found, ferr := adapter.FindThread(context.Background(), "thr_1"); ferr != nil || !found {
		t.Fatalf("uncommitted canonical write missing pre-recovery: found=%v err=%v", found, ferr)
	}

	// Recover — the relaunch path.
	rep, rerr := adapter.Reconcile(context.Background())
	if rerr != nil {
		t.Fatalf("Reconcile: %v", rerr)
	}
	if rep.PreservedTurn != owner {
		t.Fatalf("Reconcile rolled back turn %q, want the torn turn %q; report=%+v", rep.PreservedTurn, owner, rep)
	}
	if rep.PreservedContentPath == "" {
		t.Fatalf("Reconcile preserved no journal content; report=%+v", rep)
	}
	artifact, aerr := os.ReadFile(rep.PreservedContentPath)
	if aerr != nil {
		t.Fatalf("read preserved artifact: %v", aerr)
	}
	for _, want := range []string{"doomed user prompt", "Doomed reply body."} {
		if !strings.Contains(string(artifact), want) {
			t.Errorf("preserved artifact missing %q", want)
		}
	}
	// The torn turn was rolled back: ≤1 turn lost, spine back to empty.
	if recs, serr := adapter.ListThreads(context.Background(), memops.ThreadFilter{}); serr != nil || len(recs) != 0 {
		t.Fatalf("spine after recovery: %d records err=%v, want 0", len(recs), serr)
	}
	assertNoTurnInFlight(t, home, "after recovery")

	// Continue: a fresh session on the repaired substrate runs a turn
	// end-to-end and commits it.
	mock2 := model.NewScriptedMock([]model.Response{
		{Content: "*topic: *new-topic* [foo, bar, baz, qux]*\nBack in business."},
	})
	state2 := NewState(adapter, meta, mock2)
	if _, _, err := RunWithInfo(context.Background(), state2, nil, "post-recovery prompt", io.Discard); err != nil {
		t.Fatalf("post-recovery Run: %v", err)
	}
	assertNoTurnInFlight(t, home, "after the post-recovery turn")
	if recs, err := adapter.ListThreads(context.Background(), memops.ThreadFilter{}); err != nil || len(recs) != 1 {
		t.Fatalf("registry after the post-recovery turn: %d records err=%v, want 1", len(recs), err)
	}
}

// TestPipeline_BarrierRunsBeforeTurnScope asserts the sequencing
// (barrier-only archival): the day barrier — and the archival drain it
// homes — fires strictly BEFORE the turn's recovery scope opens (the
// prompt journal append).
func TestPipeline_BarrierRunsBeforeTurnScope(t *testing.T) {
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	home, meta := newTestHome(t)

	// Push the spine over the archival high-water mark with retired
	// threads so the barrier's B1 drain fires.
	for i := 0; i < memops.ArchiveHighWater+5; i++ {
		seedArchivalThread(t, home, meta.ID, fmt.Sprintf("thr_%d", i+1),
			memops.ThreadResolved, monotonicTS(i))
	}

	var calls []string
	rec := &opsRecorder{MemoryOps: home.ops, calls: &calls}
	mock := model.NewScriptedMock([]model.Response{
		{Content: "plain reply, no topic tag"},
	})
	state := NewState(rec, meta, mock)

	// Cross the day boundary so the pre-turn poll fires the barrier.
	pinClock(t, time.Date(2026, 5, 10, 9, 0, 0, 0, time.UTC))
	if _, err := Run(context.Background(), state, "hello", io.Discard); err != nil {
		t.Fatalf("Run: %v", err)
	}

	assertOrdered(t, calls, "day-barrier", "journal:prompt", "commit-turn")

	// The barrier ran and drained, and the turn committed: no journal
	// survives the turn.
	assertNoTurnInFlight(t, home, "after barrier turn")
	recs, err := home.ops.ListThreads(context.Background(), memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	if len(recs) > memops.ArchiveHighWater {
		t.Fatalf("spine not drained: %d records (high water %d)", len(recs), memops.ArchiveHighWater)
	}
}

// TestTurnID_DistinctUnderPinnedTimeline (R3 review F2): turn-id
// uniqueness must not depend on clock.Timeline — the sim pins Timeline,
// and RestartSession resets TurnNumber, so a Timeline-suffixed id
// repeated across sessions (t1-<pinned> == t1-<pinned>), defeating
// recovery's journal-turn == last-committed-turn equality. The suffix is minted from the real
// clock (clock.Profiling), so ids stay distinct even when Timeline is
// frozen. The retry loop tolerates a coarse platform clock: with the
// old Timeline suffix no number of retries could ever differ.
func TestTurnID_DistinctUnderPinnedTimeline(t *testing.T) {
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))

	id1 := newTurnID(1)
	if !strings.HasPrefix(id1, "t1-") {
		t.Fatalf("turn id %q lost its human-readable t<N>- prefix", id1)
	}
	distinct := false
	for i := 0; i < 10000; i++ {
		if newTurnID(1) != id1 {
			distinct = true
			break
		}
	}
	if !distinct {
		t.Fatalf("newTurnID(1) repeats under a pinned Timeline: %q", id1)
	}
}
