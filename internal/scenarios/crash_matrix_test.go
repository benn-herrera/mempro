package scenarios

// The crash-injection matrix's mechanical coverage gate and its
// integration-grade W-TURN / morning-init arming scenarios.
//
// The matrix is split by grade, on purpose:
//
//   - UNIT grade (synthetic homes, adapter/recovery driven directly) lives
//     in the OWNING packages, where the fine per-window assertions belong:
//     internal/memops/fileadapter (TestBarrier_CrashWalk arms all 8 barrier
//     + 7 archiveBatch points; the archival + barrier fixtures;
//     TestTurnCrash_ReconcileConverges names the cells a recovered turn
//     must never re-enter),
//     internal/memops/fileadapter/internal/recovery (the cell walks + the
//     reentry arming loop),
//     internal/memops/fileadapter/internal/store (the WriteFileAtomic
//     torn-write/pre-rename arming).
//   - INTEGRATION grade lives HERE: the W-TURN family driven through the
//     real turn pipeline (turn.RunWithInfo), which is the only way to prove
//     the turn/journal/commit crashpoints are correctly PLACED — that a real
//     kill at point X leaves the on-disk state the recovery cells assume —
//     plus the ≤1-turn-loss-vs-oracle and recall-completeness dimensions the
//     unit walks omit; the two morning-init points; and the SQLite
//     backend's points, each walked under that backend.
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
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/crashpoint"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/fileadapter/fileadaptertest"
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
	// W-TURN family — armed here through the real turn pipeline.
	"turn.postJournalPreCanonical":                 "scenarios.TestCrashMatrix_WTurn, scenarios.TestCrashMatrix_SQLiteTurn",
	"turn.betweenCanonicalRenames":                 "scenarios.TestCrashMatrix_WTurn (ArmOnHit k-sweep), scenarios.TestCrashMatrix_SQLiteTurn",
	"fileadapter.JournalTurn.preAppend":            "scenarios.TestCrashMatrix_WTurn",
	"fileadapter.CommitTurn.postAddPreCommit":      "scenarios.TestCrashMatrix_WTurn",
	"fileadapter.CommitTurn.postCommitPreTruncate": "scenarios.TestCrashMatrix_WTurn",

	// store atomic-write torn windows — armed precisely in the owning
	// package; also crossed by the W-TURN turn (torn canonical write).
	"store.WriteFileAtomic.preRename": "store.TestWriteFileAtomicPreRenameCrash (also scenarios.TestCrashMatrix_WTurn)",
	"store.WriteFileAtomic.tornWrite": "store.TestWriteFileAtomicTornWriteCrash (also scenarios.TestCrashMatrix_WTurn)",

	// Excerpt-tier settle windows — armed inside a live barrier's B1b and
	// in the owning package.
	"folio.settle.midLooseWrite":                 "fileadapter.TestBarrier_CrashWalk (also store.TestFolioSettleCrashConverges)",
	"folio.settle.postLooseWrite.preFolioWrite":  "fileadapter.TestBarrier_CrashWalk (also store.TestFolioSettleCrashConverges)",
	"folio.settle.postFolioWrite.preLooseRemove": "fileadapter.TestBarrier_CrashWalk (also store.TestFolioSettleCrashConverges)",
	"folio.settle.midLooseRemove":                "fileadapter.TestBarrier_CrashWalk (also store.TestFolioSettleCrashConverges)",

	// Tracked-file prune (B1c) windows — armed inside a live barrier and,
	// for the store's own point, in the owning package.
	"barrier.prune.postIndex":        "fileadapter.TestBarrier_CrashWalk (also store.TestPruneTrackedFilesCrashAfterIndexConverges)",
	"barrier.postPrune.preDayCommit": "fileadapter.TestBarrier_CrashWalk",

	// Tracked-file turn write: between the store's blob and diff writes and
	// its index write.
	"fs.applyEvents.preIndex": "scenarios.TestCrashMatrix_WTurnFileEvents",

	// morning-init — the two R4-deferred points, armed here on a greenfield
	// home whose first Reconcile is where daily is born.
	"morninginit.preBaseline":               "scenarios.TestCrashMatrix_MorningInit",
	"morninginit.postBaseline.preWatermark": "scenarios.TestCrashMatrix_MorningInit",

	// Barrier top-level + archiveBatch sub-windows — TestBarrier_CrashWalk
	// arms every one and asserts the roll-forward terminal (F1, one
	// day-commit per day).
	"barrier.preArchival":                      "fileadapter.TestBarrier_CrashWalk",
	"barrier.postArchival.preDayCommit":        "fileadapter.TestBarrier_CrashWalk",
	"barrier.postSettle.preDayCommit":          "fileadapter.TestBarrier_CrashWalk",
	"barrier.postDayCommit.preRebuild":         "fileadapter.TestBarrier_CrashWalk",
	"barrier.postRebuild.preNuke":              "fileadapter.TestBarrier_CrashWalk",
	"barrier.midNuke":                          "fileadapter.TestBarrier_CrashWalk",
	"barrier.postNuke.preInit":                 "fileadapter.TestBarrier_CrashWalk",
	"barrier.postInit.preWatermark":            "fileadapter.TestBarrier_CrashWalk",
	"barrier.postWatermark.preMarkerClear":     "fileadapter.TestBarrier_CrashWalk",
	"barrier.postDayCommitPreTags":             "fileadapter.TestBarrier_CrashWalk (also TestBarrier_LifecycleTags)",
	"archiveBatch.postCapture.preMembership":   "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.postMembership.preRemove":    "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.midRemove":                   "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.postRemove.preSpine":         "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.postSpine.preDeletionCommit": "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.postDeletionCommit.preStamp": "fileadapter.TestBarrier_CrashWalk",
	"archiveBatch.postStamp":                   "fileadapter.TestBarrier_CrashWalk",

	// Standalone archival marker windows.
	"archival.postMarker": "fileadapter.TestArchiveMarkerCrash / TestArchiveThreads_StandaloneCrashRollsForward",
	// archival.preMarker: a kill before the marker write leaves a clean,
	// markerless home (cell 1); the standalone roll-forward test owns the
	// mid-batch windows.
	"archival.preMarker": "fileadapter.TestArchiveThreads_StandaloneCrashRollsForward (pre-marker ⇒ clean home / cell 1)",

	// Recovery reentry points — armed by the recovery cell-11 reentry loop.
	"recovery.resetDone.preSweep":      "recovery.TestCell11_CrashInsideRecoveryConverges",
	"recovery.logsRestored.preCleanup": "recovery.TestCell11_CrashInsideRecoveryConverges",
	"recovery.done.preMarkerClear":     "recovery.TestCell11_CrashInsideRecoveryConverges",
	// stamp / adopt reentry: their crash re-detects the unstamped/greenfield
	// state and re-completes idempotently, exercised by the cell fixtures.
	"recovery.stampRepair.preCommit": "recovery.TestCell9_ReentryAbsorbsStampIntoDaily (idempotent stamp re-drive)",
	"recovery.adopt.preCommit":       "recovery.TestCell12_VerifyGateRefusesThenRetryConverges (idempotent adopt re-drive)",

	// SQLite backend — each walked under the SQLite backend: the turn points
	// through the real turn pipeline, the transaction points through the port.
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
		"store.WriteFileAtomic.tornWrite",
		"turn.betweenCanonicalRenames",
		"fileadapter.CommitTurn.postAddPreCommit",
		"barrier.midNuke",
		"archiveBatch.postStamp",
		"recovery.done.preMarkerClear",
		"morninginit.preBaseline",
		"sqliteadapter.CommitTurn.postCommitPreTruncate",
	} {
		if !regSet[want] {
			t.Errorf("crashpoint %q not registered at gate time — the scenarios package no "+
				"longer links its package; enumeration is incomplete and the gate is vacuous", want)
		}
	}
}

// buildThreeThreadHome runs a fresh scenario on the named backend that
// creates thr_1..thr_3 via *new-topic* turns and returns the settled
// harness, ready for one more (crashing) turn. Each W-TURN case builds its
// own so the crash always lands on the identical pre-crash baseline.
func buildThreeThreadHome(t *testing.T, storeBackend string) *Harness {
	t.Helper()
	sc := Scenario{
		Name:         "crash-matrix-wturn-base",
		StoreBackend: storeBackend,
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
	// Settle the home into a clean R3b state before injecting a crash: a
	// full-sweep Checkpoint commits the setup-time project meta and every
	// thread into daily (per-turn staging is scoped, so setup state is not
	// otherwise in daily HEAD), and a Reconcile stamps the derived watermark
	// against daily HEAD. Without this a torn-turn reset to daily HEAD would
	// sweep the never-committed project meta as in-flight debris — a
	// test-substrate artifact, not a recovery defect.
	ctx := context.Background()
	if err := h.Ops.Checkpoint(ctx, "crash-matrix settle"); err != nil {
		t.Fatalf("settle Checkpoint: %v", err)
	}
	if _, err := reconcileOnce(storeOpener(t, storeBackend, h.RunHome)); err != nil {
		t.Fatalf("settle Reconcile: %v", err)
	}
	return h
}

// storeOpener opens the named backend's store in dir afresh on each call;
// the end of the test closes each store not already closed.
func storeOpener(t *testing.T, storeBackend, dir string) StoreOpener {
	return func() (memops.MemoryOps, func(context.Context) error) {
		return memopstest.ReopenClosable(t, storeBackend, dir)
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

// TestCrashMatrix_WTurn is the integration-grade W-TURN matrix: it kills a
// real turn (turn.RunWithInfo) at each turn/journal/commit/atomic-write
// crashpoint, then models the restart (fresh store open, Reconcile) and runs the
// full post-recovery assertion suite, including the ≤1-turn structural-loss
// bound against a pre-crash oracle. turn.betweenCanonicalRenames is swept
// with ArmOnHit(k) over a 3-thread engagement so every torn prefix of the
// turn's canonical write set is exercised.
func TestCrashMatrix_WTurn(t *testing.T) {
	type wcase struct {
		name  string
		point string
		hit   int // ArmOnHit(hit); 0 ⇒ fire on next crossing
	}
	cases := []wcase{
		{"journalPreAppend", "fileadapter.JournalTurn.preAppend", 0},
		{"postJournalPreCanonical", "turn.postJournalPreCanonical", 0},
		{"atomicPreRename", "store.WriteFileAtomic.preRename", 0},
		{"atomicTornWrite", "store.WriteFileAtomic.tornWrite", 0},
		{"betweenRenames.k1", "turn.betweenCanonicalRenames", 1},
		{"betweenRenames.k2", "turn.betweenCanonicalRenames", 2},
		{"betweenRenames.k3", "turn.betweenCanonicalRenames", 3},
		{"commitPostAddPreCommit", "fileadapter.CommitTurn.postAddPreCommit", 0},
		{"commitPostCommitPreTruncate", "fileadapter.CommitTurn.postCommitPreTruncate", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := buildThreeThreadHome(t, backend.Default)
			// Engage all three threads so betweenCanonicalRenames is crossed
			// three times; the single-fire points still fire at their spot.
			h.Mock.SetResponse(threeThreadResponse())
			oracle := SnapshotTurnOracle(t, h.Ops)

			drive := func() {
				_, _, _ = turn.RunWithInfo(context.Background(), h.State, nil, "crash-probe turn", io.Discard)
			}
			var opts []crashpoint.ArmOption
			if c.hit > 0 {
				opts = append(opts, crashpoint.ArmOnHit(c.hit))
			}
			open := storeOpener(t, backend.Default, h.RunHome)
			RestartWithCrash(t, h.closeOps, open, c.point, drive, opts...)

			// A fresh open of the recovered store; in-memory state is gone.
			AssertPostRecovery(t, open, &oracle)
		})
	}
}

// TestCrashMatrix_WTurnFileEvents kills a turn that carries fs.read and
// fs.write deltas. After recovery the owner's excerpts and tracked-file
// store match daily HEAD byte for byte, and they agree with each other: the
// turn's identifier line and its store entry are both present (committed)
// or both absent (torn). AssertPostRecovery's verify pass covers the
// tracked-file findings.
func TestCrashMatrix_WTurnFileEvents(t *testing.T) {
	const path = "src/crash.go"
	cases := []struct {
		name      string
		point     string
		hit       int
		committed bool
	}{
		{"applyEventsPreIndex", "fs.applyEvents.preIndex", 0, false},
		{"postJournalPreCanonical", "turn.postJournalPreCanonical", 0, false},
		{"betweenRenames.k1", "turn.betweenCanonicalRenames", 1, false},
		{"commitPostAddPreCommit", "fileadapter.CommitTurn.postAddPreCommit", 0, false},
		{"commitPostCommitPreTruncate", "fileadapter.CommitTurn.postCommitPreTruncate", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := buildThreeThreadHome(t, backend.Default)
			h.Mock.SetResponse(NewMockResponseWithTag(
				[]string{"thr_1", "thr_2", "thr_3"},
				[]string{"alpha", "beta", "gamma", "probe"},
				"editing a file."))
			oracle := SnapshotTurnOracle(t, h.Ops)
			pre := []turn.Delta{
				{Source: memops.SourceFSRead, Content: "v0\n", Meta: map[string]string{"path": path}},
				{Source: memops.SourceFSWrite, Content: "v1\n", Meta: map[string]string{"path": path}},
			}
			drive := func() {
				_, _, _ = turn.RunWithInfo(context.Background(), h.State, pre, "crash-probe file turn", io.Discard)
			}
			var opts []crashpoint.ArmOption
			if c.hit > 0 {
				opts = append(opts, crashpoint.ArmOnHit(c.hit))
			}
			open := storeOpener(t, backend.Default, h.RunHome)
			RestartWithCrash(t, h.closeOps, open, c.point, drive, opts...)
			AssertPostRecovery(t, open, &oracle)

			worktree, daily, err := fileadaptertest.ThreadStoreAtDailyHead(h.RunHome, "thr_1")
			if err != nil {
				t.Fatalf("thr_1 store against daily HEAD: %v", err)
			}
			if !maps.Equal(worktree, daily) {
				t.Errorf("thr_1 excerpts and store differ from daily HEAD:\nworktree %v\ndaily    %v", slices.Sorted(maps.Keys(worktree)), slices.Sorted(maps.Keys(daily)))
			}
			ops, _ := open()
			ctx := context.Background()
			entries, err := ops.LoadTrackedFiles(ctx, "thr_1")
			if err != nil {
				t.Fatalf("read thr_1 tracked files: %v", err)
			}
			excerpts, err := ops.LoadThreadExcerpts(ctx, "thr_1")
			if err != nil {
				t.Fatalf("read thr_1 excerpts: %v", err)
			}
			hasEntry := slices.ContainsFunc(entries, func(e memops.TrackedFileEntry) bool { return e.Path == path })
			hasLine := slices.ContainsFunc(excerpts, func(e memops.ThreadExcerpt) bool {
				return strings.Contains(e.TrimmedText()+"\n", "] "+path+"\n")
			})
			if hasEntry != c.committed || hasLine != c.committed {
				t.Errorf("store entry %v, identifier line %v; want both %v", hasEntry, hasLine, c.committed)
			}
		})
	}
}

// TestCrashMatrix_MorningInit arms the two R4-deferred morning-init points
// on a greenfield home, whose FIRST Reconcile is where the daily DB is born
// (B5+B6 in isolation). A kill mid-morning-init must roll forward on the
// next open to a clean, daily-present, watermark-stamped home.
func TestCrashMatrix_MorningInit(t *testing.T) {
	for _, point := range []string{
		"morninginit.preBaseline",
		"morninginit.postBaseline.preWatermark",
	} {
		t.Run(point, func(t *testing.T) {
			dir := t.TempDir()
			ctx := context.Background()
			// Init births daily alongside a fresh primary, so a first Reconcile
			// is clean, not a morning-init. Settle (Init + Reconcile stamps the
			// watermark), then delete daily: absent-marker + missing-daily +
			// present-watermark is the benign-morning row, whose recovery
			// action IS morning-init — the window we want to crash in.
			_, closeSettled := memopstest.OpenInClosable(t, backend.Default, dir)
			if err := closeSettled(ctx); err != nil {
				t.Fatalf("Close settled store: %v", err)
			}
			if err := fileadaptertest.RemoveDaily(dir); err != nil {
				t.Fatal(err)
			}
			// The crash lands inside the benign-morning Reconcile's morning-init;
			// the restart's Reconcile completes it.
			open := storeOpener(t, backend.Default, dir)
			crashed, closeCrashed := open()
			drive := func() {
				_, _ = crashed.Reconcile(ctx)
			}
			RestartWithCrash(t, closeCrashed, open, point, drive)
			AssertPostRecovery(t, open, nil)
		})
	}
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
			h := buildThreeThreadHome(t, backend.SQLite)
			h.Mock.SetResponse(c.response())
			oracle := SnapshotTurnOracle(t, h.Ops)
			drive := func() {
				_, _, _ = turn.RunWithInfo(context.Background(), h.State, nil, prompt, io.Discard)
			}
			var opts []crashpoint.ArmOption
			if c.hit > 0 {
				opts = append(opts, crashpoint.ArmOnHit(c.hit))
			}
			open := storeOpener(t, backend.SQLite, h.RunHome)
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
			open := storeOpener(t, backend.SQLite, dir)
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
