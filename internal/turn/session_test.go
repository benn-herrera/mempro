package turn

import (
	"context"
	"io"
	"slices"
	"testing"
	"time"

	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
)

// TestLoadSessionRestoresWorkingSet drives several turns that build up
// Layer B/C membership, then simulates a clean shutdown→relaunch via
// LoadSession and asserts the working set was reconstructed from the
// substrate rather than cold-starting empty.
func TestLoadSessionRestoresWorkingSet(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	ops := home.ops

	// Four new-topic turns. With Budget.BTopK defaulting to 3, the fourth
	// turn overflows Layer B, demoting the oldest thread into Layer C —
	// so both lists are non-empty when we restart.
	responses := []model.Response{
		{Content: "*topic: *new-topic* [alpha, beta, gamma, delta]*\nFirst."},
		{Content: "*topic: *new-topic* [epsilon, zeta, eta, theta]*\nSecond."},
		{Content: "*topic: *new-topic* [iota, kappa, lambda, mu]*\nThird."},
		{Content: "*topic: *new-topic* [nu, xi, omicron, pi]*\nFourth."},
	}
	mock := model.NewScriptedMock(nil)

	state := NewState(ops, meta, mock)
	for i := 0; i < 4; i++ {
		mock.SetResponse(responses[i])
		if _, err := Run(context.Background(), state, "prompt", io.Discard); err != nil {
			t.Fatalf("turn %d: Run: %v", i+1, err)
		}
	}

	wantActive := append([]string(nil), state.ActiveThreads...)
	wantDormant := append([]string(nil), state.DormantThreads...)
	if len(wantActive) == 0 || len(wantDormant) == 0 {
		t.Fatalf("precondition: expected non-empty Layer B and C; got active=%v dormant=%v",
			wantActive, wantDormant)
	}

	// Simulate a clean relaunch: discard the in-memory State, rebuild
	// from the substrate exactly as a fresh process launch would.
	rebuilt, err := LoadSession(context.Background(), ops, meta, mock)
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}

	if !equalStrs(rebuilt.ActiveThreads, wantActive) {
		t.Errorf("ActiveThreads not restored: got %v want %v", rebuilt.ActiveThreads, wantActive)
	}
	if !equalStrs(rebuilt.DormantThreads, wantDormant) {
		t.Errorf("DormantThreads not restored: got %v want %v", rebuilt.DormantThreads, wantDormant)
	}

	// Session-volatile state must NOT survive: TurnNumber resets to zero.
	if rebuilt.TurnNumber != 0 {
		t.Errorf("TurnNumber should reset on relaunch: got %d want 0", rebuilt.TurnNumber)
	}
}

// TestLoadSessionFreshHome confirms LoadSession on a home that never
// completed a turn yields an empty working set and no error — the
// fresh-launch path.
func TestLoadSessionFreshHome(t *testing.T) {
	home, meta := newTestHome(t)

	state, err := LoadSession(context.Background(), home.ops, meta, nil)
	if err != nil {
		t.Fatalf("LoadSession on fresh home: %v", err)
	}
	if len(state.ActiveThreads) != 0 || len(state.DormantThreads) != 0 {
		t.Errorf("fresh home should yield empty working set; got active=%v dormant=%v",
			state.ActiveThreads, state.DormantThreads)
	}
}

// TestLoadSessionDropsUnregisteredIDs: a saved working set that names ids
// with no registry record loads without them.
func TestLoadSessionDropsUnregisteredIDs(t *testing.T) {
	ctx := context.Background()
	home, meta := newTestHome(t)
	seeded := memopstest.SeedThread(t, home.ops, meta.ID, "excerpt").Spine.ID
	if err := home.ops.SaveWorkingSet(ctx, []string{seeded, "thr_999"}, []string{"thr_998"}); err != nil {
		t.Fatalf("SaveWorkingSet: %v", err)
	}
	active, dormant, err := home.ops.LoadWorkingSet(ctx)
	if err != nil {
		t.Fatalf("LoadWorkingSet: %v", err)
	}
	if !slices.Contains(active, "thr_999") || !slices.Contains(dormant, "thr_998") {
		t.Fatalf("precondition: saved working set active=%v dormant=%v, want thr_999 and thr_998 named", active, dormant)
	}

	state, err := LoadSession(ctx, home.ops, meta, nil)
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}
	if !equalStrs(state.ActiveThreads, []string{seeded}) || len(state.DormantThreads) != 0 {
		t.Errorf("active=%v dormant=%v, want active=[%s] and no dormant", state.ActiveThreads, state.DormantThreads, seeded)
	}
}

func equalStrs(a, b []string) bool {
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
