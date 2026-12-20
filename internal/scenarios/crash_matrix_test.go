package scenarios

// The crash-injection matrix's mechanical coverage gate and its
// integration-grade arming scenarios: the turn points driven through the
// real turn pipeline (turn.RunWithInfo), which is the only way to prove
// the turn/journal/commit crashpoints are correctly PLACED — that a real
// kill at point X leaves the on-disk state recovery assumes — plus the
// ≤1-turn-loss-vs-oracle dimension; and the adapter's transaction points,
// driven through the port.
//
// crashScenarioCoverage below is the greppable registry the coverage gate
// enforces: every crashpoint.Register'd name MUST map to the scenario that
// covers its crash. A future wave that registers a point and forgets the
// scenario fails TestCrashPointCoverageGate — the design's
// registered-point-without-scenario safety net.

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/crashpoint"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
	"mempro/internal/turn"
)

// crashScenarioCoverage maps each registered crashpoint to the crash
// scenario that covers it (arming walk, or the recovery cell whose fixture
// reproduces the crash's on-disk state where arming is a degenerate
// clean-home case). Values are fully-qualified test names so a human/CI can
// grep them. This is the single source of truth the coverage gate enforces
// for completeness; adding a crashpoint without an entry here fails the gate.
var crashScenarioCoverage = map[string]string{
	// Turn points — armed here through the real turn pipeline.
	"turn.postJournalPreCanonical": "scenarios.TestCrashMatrix_SQLiteTurn",
	"turn.betweenCanonicalRenames": "scenarios.TestCrashMatrix_SQLiteTurn (ArmOnHit k-sweep)",

	// The adapter's points: the turn points through the real turn
	// pipeline, the transaction points through the port.
	"sqliteadapter.JournalTurn.preAppend":            "scenarios.TestCrashMatrix_SQLiteTurn",
	"sqliteadapter.CommitTurn.postCommitPreTruncate": "scenarios.TestCrashMatrix_SQLiteTurn",
	"sqliteadapter.MaybeDayBarrier.preCommit":        "scenarios.TestCrashMatrix_SQLiteTransactions",
	"sqliteadapter.archive.preCommit":                "scenarios.TestCrashMatrix_SQLiteTransactions",
	"sqliteadapter.RecoverThread.preCommit":          "scenarios.TestCrashMatrix_SQLiteTransactions",
}

// TestCrashPointCoverageGate is the mechanical coverage gate: it fails the suite if any
// registered crashpoint lacks a crash scenario, or if the coverage map
// names a point that is not registered (a stale entry that would silently
// stop protecting anything). Enumeration is complete because the scenarios
// package links the whole substrate stack (turn, and through
// memops/backend every adapter and the packages beneath it), so every
// package-var Register call has run by test time.
func TestCrashPointCoverageGate(t *testing.T) {
	registered := crashpoint.RegisteredNames()
	regSet := make(map[string]bool, len(registered))
	for _, n := range registered {
		regSet[n] = true
	}

	for _, n := range registered {
		if _, ok := crashScenarioCoverage[n]; !ok {
			t.Errorf("registered crashpoint %q has NO crash scenario — add an entry to "+
				"crashScenarioCoverage naming the test that kills there (or reproduces its "+
				"on-disk state) before this point can ship", n)
		}
	}
	for n := range crashScenarioCoverage {
		if !regSet[n] {
			t.Errorf("crashScenarioCoverage names %q, which is not a registered crashpoint — "+
				"stale entry: the point was renamed or removed, so the map no longer protects it", n)
		}
	}

	// Guard against an import regression silently emptying enumeration (a
	// vacuously-green gate is worse than a red one). One canonical point per
	// registering package must be present.
	for _, want := range []string{
		"turn.betweenCanonicalRenames",
		"sqliteadapter.CommitTurn.postCommitPreTruncate",
	} {
		if !regSet[want] {
			t.Errorf("crashpoint %q not registered at gate time — the scenarios package no "+
				"longer links its package; enumeration is incomplete and the gate is vacuous", want)
		}
	}
}

// buildThreeThreadHome runs a fresh scenario that creates thr_1..thr_3 via
// *new-topic* turns and returns the settled harness, ready for one more
// (crashing) turn. Each turn case builds its own so the crash always lands
// on the identical pre-crash baseline.
func buildThreeThreadHome(t *testing.T) *Harness {
	t.Helper()
	sc := Scenario{
		Name: "crash-matrix-wturn-base",
		Steps: []Step{
			{
				UserInput: "first topic",
				MockResponse: NewMockResponseWithTag(
					[]string{"*new-topic*"}, []string{"alpha", "one", "seed"}, "first."),
			},
			{
				UserInput: "second topic",
				MockResponse: NewMockResponseWithTag(
					[]string{"*new-topic*"}, []string{"beta", "two", "seed"}, "second."),
			},
			{
				UserInput: "third topic",
				MockResponse: NewMockResponseWithTag(
					[]string{"*new-topic*"}, []string{"gamma", "three", "seed"}, "third."),
			},
		},
	}
	h := RunScenario(t, sc)
	// Settle the home before injecting a crash: a Checkpoint, then a
	// Reconcile that rebuilds the derived records, so the crash lands on a
	// clean store.
	ctx := context.Background()
	if err := h.Ops.Checkpoint(ctx, "crash-matrix settle"); err != nil {
		t.Fatalf("settle Checkpoint: %v", err)
	}
	if _, err := reconcileOnce(storeOpener(t, h.RunHome)); err != nil {
		t.Fatalf("settle Reconcile: %v", err)
	}
	return h
}

// storeOpener opens the store in dir afresh on each call; the end of the
// test closes each store not already closed.
func storeOpener(t *testing.T, dir string) StoreOpener {
	return func() (memops.MemoryOps, func(context.Context) error) {
		return memopstest.ReopenClosable(t, backend.Default, dir)
	}
}

// threeThreadResponse engages thr_1..thr_3, so turn.betweenCanonicalRenames is
// crossed three times.
func threeThreadResponse() model.Response {
	return NewMockResponseWithTag(
		[]string{"thr_1", "thr_2", "thr_3"},
		[]string{"alpha", "beta", "gamma", "probe"},
		"engaging three threads at once.")
}

func oneThreadResponse() model.Response {
	return NewMockResponseWithTag(
		[]string{"thr_1"}, []string{"alpha", "probe"}, "engaging one thread.")
}

// TestCrashMatrix_SQLiteTurn kills a real turn (turn.RunWithInfo) under the
// SQLite backend at the adapter's turn crash points, then models the
// restart and runs the post-recovery suite. A kill before the response is
// journaled leaves the prompt journaled, and its bytes come back as the
// recovered-journal artifact; a kill before the prompt is journaled, or
// after the turn's commit, preserves nothing. A kill after the response is
// journaled and before the turn's canonical writes complete (the
// turn.postJournalPreCanonical and turn.betweenCanonicalRenames rows) rolls
// the turn back whole and preserves the journal. Fails on a Reconcile that
// drops a torn turn's journaled bytes, one that treats a committed turn as
// torn, or a write that commits each turn write on its own after the first
// (rows k2 and k3 leave a partial turn behind).
func TestCrashMatrix_SQLiteTurn(t *testing.T) {
	const prompt = "crash-probe turn"
	cases := []struct {
		name      string
		point     string
		hit       int // ArmOnHit(hit); 0 ⇒ fire on next crossing
		response  func() model.Response
		preserved bool
	}{
		{"journalPromptPreAppend", "sqliteadapter.JournalTurn.preAppend", 0, oneThreadResponse, false},
		{"journalResponsePreAppend", "sqliteadapter.JournalTurn.preAppend", 2, oneThreadResponse, true},
		{"commitPostCommitPreTruncate", "sqliteadapter.CommitTurn.postCommitPreTruncate", 0, oneThreadResponse, false},
		{"postJournalPreCanonical", "turn.postJournalPreCanonical", 0, oneThreadResponse, true},
		{"betweenRenames.k1", "turn.betweenCanonicalRenames", 1, threeThreadResponse, true},
		{"betweenRenames.k2", "turn.betweenCanonicalRenames", 2, threeThreadResponse, true},
		{"betweenRenames.k3", "turn.betweenCanonicalRenames", 3, threeThreadResponse, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := buildThreeThreadHome(t)
			h.Mock.SetResponse(c.response())
			oracle := SnapshotTurnOracle(t, h.Ops)
			drive := func() {
				_, _, _ = turn.RunWithInfo(context.Background(), h.State, nil, prompt, io.Discard)
			}
			var opts []crashpoint.ArmOption
			if c.hit > 0 {
				opts = append(opts, crashpoint.ArmOnHit(c.hit))
			}
			open := storeOpener(t, h.RunHome)
			rep := RestartWithCrash(t, h.closeOps, open, c.point, drive, opts...)
			if got := rep.PreservedContentPath != ""; got != c.preserved {
				t.Errorf("recovery preserved journaled content: %v, want %v (report %+v)", got, c.preserved, rep)
			}
			if c.preserved {
				data, err := os.ReadFile(rep.PreservedContentPath)
				if err != nil {
					t.Fatalf("read recovered journal: %v", err)
				}
				if !bytes.Contains(data, []byte(prompt)) {
					t.Errorf("recovered journal %s lacks the journaled prompt %q", rep.PreservedContentPath, prompt)
				}
			}
			AssertPostRecovery(t, open, &oracle)
		})
	}
}

// TestCrashMatrix_SQLiteTransactions kills the SQLite backend's day seal,
// archival and restore before their commits, through the port: crash,
// close, reopen, Reconcile, then the post-recovery suite. After it the
// registry and the archive entries read as they did before the operation,
// and the operation run again completes, the seal sealing the day exactly
// once. Fails on a seal, archival or restore that writes outside its
// transaction.
func TestCrashMatrix_SQLiteTransactions(t *testing.T) {
	ctx := context.Background()
	seeded := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		point string
		// archived archives the thread before the operation runs.
		archived bool
		// op runs the operation on the thread and reports whether it
		// completed.
		op func(ops memops.MemoryOps, id string) error
	}{
		{"daySeal", "sqliteadapter.MaybeDayBarrier.preCommit", false, func(ops memops.MemoryOps, _ string) error {
			res, err := ops.MaybeDayBarrier(ctx)
			if err != nil {
				return err
			}
			if want := []int{memops.DayIndexOf(seeded)}; !slices.Equal(res.DaysSealed, want) {
				return fmt.Errorf("sealed %v, want %v", res.DaysSealed, want)
			}
			return nil
		}},
		{"archive", "sqliteadapter.archive.preCommit", false, func(ops memops.MemoryOps, id string) error {
			res, err := ops.ArchiveThreads(ctx, []string{id})
			if err != nil {
				return err
			}
			if len(res.Outcomes) != 1 || !res.Outcomes[0].Archived {
				return fmt.Errorf("outcomes %+v, want %s archived", res.Outcomes, id)
			}
			return nil
		}},
		{"restore", "sqliteadapter.RecoverThread.preCommit", true, func(ops memops.MemoryOps, id string) error {
			_, err := ops.RecoverThread(ctx, id)
			return err
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := seeded
			t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
			dir := t.TempDir()
			ops, closeOps := memopstest.OpenInClosable(t, backend.SQLite, dir)
			id := memopstest.SeedThread(t, ops, memops.DefaultProjectID, "first", "second").Spine.ID
			memopstest.SeedThread(t, ops, memops.DefaultProjectID, "other")
			if c.archived {
				if _, err := ops.ArchiveThreads(ctx, []string{id}); err != nil {
					t.Fatalf("ArchiveThreads %s: %v", id, err)
				}
			}
			// The morning after the seeded day, when its seal is due.
			now = seeded.Add(21 * time.Hour)
			recsBefore, entriesBefore := registryAndArchive(t, ops)
			oracle := SnapshotTurnOracle(t, ops)
			open := storeOpener(t, dir)
			RestartWithCrash(t, closeOps, open, c.point, func() { _ = c.op(ops, id) })
			AssertPostRecovery(t, open, &oracle)

			reopened, _ := open()
			recs, entries := registryAndArchive(t, reopened)
			if !reflect.DeepEqual(recs, recsBefore) {
				t.Errorf("registry changed by an operation killed before its commit\n got %+v\nwant %+v", recs, recsBefore)
			}
			if !reflect.DeepEqual(entries, entriesBefore) {
				t.Errorf("archive entries changed by an operation killed before its commit\n got %+v\nwant %+v", entries, entriesBefore)
			}
			if err := c.op(reopened, id); err != nil {
				t.Errorf("%s run again after recovery: %v", c.name, err)
			}
		})
	}
}

// registryAndArchive reads the thread registry and the archive entries.
func registryAndArchive(t *testing.T, ops memops.MemoryOps) ([]memops.SpineRecord, []memops.ArchiveEntry) {
	t.Helper()
	ctx := context.Background()
	recs, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	entries, err := ops.ListArchivedThreads(ctx)
	if err != nil {
		t.Fatalf("ListArchivedThreads: %v", err)
	}
	return recs, entries
}
