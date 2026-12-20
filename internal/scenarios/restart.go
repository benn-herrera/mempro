package scenarios

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"mempro/internal/crashpoint"
	"mempro/internal/memops"
	"mempro/internal/metrics"
	"mempro/internal/turn"
)

// StoreOpener opens the store a crash scenario runs against, as a new
// process opens it before its Reconcile, and returns it with the function
// that closes it.
type StoreOpener func() (memops.MemoryOps, func(context.Context) error)

// RestartWithCrash is the crash-injection sibling of the clean-relaunch
// model (Step.RestartSession + turn.LoadSession, whose congruence
// AssertSessionRestored checks). It arms a named crashpoint, runs drive —
// which MUST reach that point and panic with a *crashpoint.Crash — then
// models a hard process kill + relaunch: it calls closeCrashed to close the
// store the drive ran against, opens the store afresh through open, and
// drives that store's Reconcile against whatever state the crash left,
// closing it after. The returned
// RecoveryReport is what the crash matrix asserts on (via AssertPostRecovery).
//
// opts thread crashpoint.ArmOnHit for a point crossed several times per
// operation — e.g. the kth turn.betweenCanonicalRenames. A drive that does
// NOT fire the armed point fails the test: an un-fired crashpoint means the
// scenario no longer reaches the window it claims, which is exactly the
// silent-rot the mechanical coverage gate exists to catch.
//
// It is the convergent-path helper: Reconcile completing is the expected
// outcome, so a Reconcile error is fatal. The two persistent-verify-failure
// fixtures whose designed terminal is refuse-to-open drive Reconcile
// directly and assert the error themselves.
func RestartWithCrash(t testing.TB, closeCrashed func(context.Context) error, open StoreOpener, point string, drive func(), opts ...crashpoint.ArmOption) memops.RecoveryReport {
	t.Helper()
	func() {
		disarm := crashpoint.Arm(point, opts...)
		defer disarm()
		defer func() {
			r := recover()
			if r == nil {
				t.Fatalf("RestartWithCrash: armed crashpoint %q did not fire — the drive no longer reaches that window", point)
			}
			if _, ok := r.(*crashpoint.Crash); !ok {
				panic(r) // a real bug, never swallow it as if it were the injected kill
			}
		}()
		drive()
	}()
	ctx := context.Background()
	if err := closeCrashed(ctx); err != nil {
		t.Fatalf("RestartWithCrash: Close the crashed store at %q: %v", point, err)
	}
	// Relaunch: a fresh open of the same store, nothing carried across the
	// (simulated) process boundary.
	rep, err := reconcileOnce(open)
	if err != nil {
		t.Fatalf("RestartWithCrash: Reconcile after crash at %q: %v", point, err)
	}
	return rep
}

// reconcileOnce opens the store through open, reconciles it and closes it.
func reconcileOnce(open StoreOpener) (memops.RecoveryReport, error) {
	ctx := context.Background()
	ops, closeOps := open()
	rep, err := ops.Reconcile(ctx)
	return rep, errors.Join(err, closeOps(ctx))
}

// TurnOracle is a pre-crash canonical snapshot used to bound structural
// loss to ≤1 turn across a crash+recovery (the design's durability bar).
type TurnOracle struct {
	// SpineLen is the thread registry's record count at snapshot time.
	SpineLen int
}

// SnapshotTurnOracle captures the pre-crash canonical state a crash matrix
// scenario measures loss against. Cheap: one registry read.
func SnapshotTurnOracle(t testing.TB, ops memops.MemoryOps) TurnOracle {
	t.Helper()
	recs, err := ops.ListThreads(context.Background(), memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("SnapshotTurnOracle: list threads: %v", err)
	}
	return TurnOracle{SpineLen: len(recs)}
}

// AssertPostRecovery is the shared post-recovery assertion suite every crash
// matrix scenario runs. It asserts, on a store opened afresh after recovery:
//
//   - the substrate invariant set — registry integrity and archive
//     resolvability (Verify), project references, and the STRENGTHENED
//     VerifyThreadMetaMatchesSpine (registry↔thread-metadata
//     turn_count/state agreement, the torn-turn signature the
//     id/project-only check was blind to);
//   - idempotence: further independent reconciles are routine
//     (RecoveryReport.Quiet: no reset, no cleared in-flight operation, no
//     repair) and settle to a stable fixed point — the load-bearing derived
//     assertion for an intra-day recovery;
//   - if oracle != nil, the ≤1-turn structural-loss bound: the registry
//     grew or shrank by at most one record across the crash (a torn turn is
//     rolled back whole; a committed turn survives whole).
//
// It deliberately does NOT run VerifyIndexFresh (a rebuild-and-compare):
// per-turn commits do not rebuild derived state (that is the once-a-day
// barrier's job), so intra-day derived state is legitimately stale, and
// forcing a rebuild here would dirty the store and mis-read a
// correctly-recovered store as a hand-edit. Post-barrier derived-freshness
// is asserted by the git backend's barrier tests.
//
// It reuses the invariant functions verbatim (single source of truth) via a
// minimal validator Harness bound to the reopened store.
func AssertPostRecovery(t testing.TB, open StoreOpener, oracle *TurnOracle) {
	t.Helper()
	ops, closeOps := open()
	defer func() {
		if err := closeOps(context.Background()); err != nil {
			t.Errorf("AssertPostRecovery: Close: %v", err)
		}
	}()
	h := &Harness{T: t, Ops: ops, Metrics: metrics.New(nil)}
	invariants := []struct {
		name string
		fn   InvariantCheck
	}{
		{"VerifySpineIntegrity", VerifySpineIntegrity},
		{"VerifyProjectReferences", VerifyProjectReferences},
		{"VerifyThreadMetaMatchesSpine", VerifyThreadMetaMatchesSpine},
	}
	for _, inv := range invariants {
		if err := inv.fn(h); err != nil {
			t.Errorf("AssertPostRecovery: %s: %v", inv.name, err)
		}
	}

	// Idempotence / convergence: further independent reconciles must never
	// re-run recovery of the crash, and must settle to a STABLE fixed point
	// (two identical consecutive passes). A committed-turn restart may settle
	// to a repeating classification that leaves an uncommitted derived
	// rebuild for the next full sweep; that is a correct settled state, not a
	// recovery failure, so stability is judged on what the passes report,
	// not on the store being clean.
	const maxPasses = 4
	var prevCells []string
	stable := false
	for i := 0; i < maxPasses; i++ {
		rep, err := reconcileOnce(open)
		if err != nil {
			t.Fatalf("AssertPostRecovery: convergence Reconcile %d: %v", i+1, err)
		}
		if !rep.Quiet() {
			t.Errorf("AssertPostRecovery: convergence Reconcile %d recovered again — recovery not idempotent: %+v", i+1, rep)
		}
		if prevCells != nil && equalStringSlices(prevCells, rep.CellsHit) {
			stable = true
			break
		}
		prevCells = rep.CellsHit
	}
	if !stable {
		t.Errorf("AssertPostRecovery: store did not reach a stable reconcile classification within %d passes (last: %v)",
			maxPasses, prevCells)
	}

	if oracle != nil {
		recs, err := ops.ListThreads(context.Background(), memops.ThreadFilter{})
		if err != nil {
			t.Fatalf("AssertPostRecovery: list threads for loss bound: %v", err)
		}
		if delta := len(recs) - oracle.SpineLen; delta < -1 || delta > 1 {
			t.Errorf("AssertPostRecovery: registry changed by %d records across the crash (was %d, now %d) — exceeds the ≤1-turn structural-loss bar",
				delta, oracle.SpineLen, len(recs))
		}
	}
}

// AssertSessionRestored is the canonical congruence check for a simulated
// application shutdown→relaunch: it verifies that a turn.State rebuilt
// from the substrate (via turn.LoadSession) reproduces the should-survive
// subset of the pre-shutdown State.
//
// This is the SINGLE SOURCE OF TRUTH for "what must be congruent between
// a pre-shutdown State and its reconstruction." A new persisted
// session-state field belongs in exactly one place on the check side:
// here. Do not open-code an equivalent comparison elsewhere.
//
// The should-survive subset:
//
//   - ActiveThreads — Layer B membership, equal as ordered slices.
//   - DormantThreads — Layer C membership, equal as ordered slices.
//   - ActiveProject.ID — the active project, equal.
//
// What it deliberately does NOT check: TurnNumber and the coalesce/staging
// buffers are session-volatile — they legitimately reset on restart and
// asserting on them would be wrong.
//
// On a mismatch it returns a descriptive error naming the differing field
// and both values; on full congruence it returns nil. The error is
// non-nil so callers can route it through t.Errorf (collecting every
// problem) rather than halting.
func AssertSessionRestored(before, after *turn.State) error {
	if before == nil || after == nil {
		return fmt.Errorf("AssertSessionRestored: nil State (before=%v after=%v)", before == nil, after == nil)
	}
	if !equalStringSlices(before.ActiveThreads, after.ActiveThreads) {
		return fmt.Errorf("AssertSessionRestored: ActiveThreads not restored: before=%v after=%v",
			before.ActiveThreads, after.ActiveThreads)
	}
	if !equalStringSlices(before.DormantThreads, after.DormantThreads) {
		return fmt.Errorf("AssertSessionRestored: DormantThreads not restored: before=%v after=%v",
			before.DormantThreads, after.DormantThreads)
	}
	if before.ActiveProject.ID != after.ActiveProject.ID {
		return fmt.Errorf("AssertSessionRestored: ActiveProject.ID not restored: before=%q after=%q",
			before.ActiveProject.ID, after.ActiveProject.ID)
	}
	return nil
}

// equalStringSlices reports whether two string slices are equal as
// ordered sequences. A nil slice and an empty slice compare equal — a
// fresh-launch working set may be reloaded as either.
func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
