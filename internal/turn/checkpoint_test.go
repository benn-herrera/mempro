package turn

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops"
	"mempro/internal/model"
)

// turnCommits returns how many turn commits the store has logged: one
// store.turn-committed line per commit point.
func turnCommits(t *testing.T, home testHome) int {
	t.Helper()
	return storeLineCount(t, home, memops.LogCategoryStore+"."+memops.StoreTurnCommitted)
}

// storeLineCount returns how many lines of the event log have action as
// their second field.
func storeLineCount(t *testing.T, home testHome, action string) int {
	t.Helper()
	n := 0
	for _, line := range strings.Split(readArchivalEventLog(t, home), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 && fields[1] == action {
			n++
		}
	}
	return n
}

// runTurn drives one full Run with the given scripted model content and
// returns how many turn commits the store had logged before and after
// the turn.
func runTurn(t *testing.T, home testHome, state *State, content, input string) (before, after int) {
	t.Helper()
	state.Client = model.NewScriptedMock([]model.Response{{Content: content}})
	before = turnCommits(t, home)
	var out bytes.Buffer
	if _, err := Run(context.Background(), state, input, &out); err != nil {
		t.Fatalf("Run(%q): %v", input, err)
	}
	after = turnCommits(t, home)
	return before, after
}

// TestCheckpoint_ThreadCreateCommitsOnce: a turn that creates a thread
// (*new-topic*) yields exactly one new turn commit.
func TestCheckpoint_ThreadCreateCommitsOnce(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	state := NewState(home.ops, meta, nil)

	before, after := runTurn(t, home,
		state, "*topic: *new-topic* [foo, bar, baz, qux]*\nHello.", "new thread please")

	if n := after - before; n != 1 {
		t.Fatalf("thread-create turn produced %d commits, want exactly 1", n)
	}
}

// TestCheckpoint_CloseCommitsOnce: a turn that closes/retires a thread yields
// exactly one turn commit. Closure fires in the same Run via the
// decay-triggered closure scan; the cadence check at turn close commits once.
func TestCheckpoint_CloseCommitsOnce(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	seedClosureThread(t, home, meta.ID, "thr_1", memops.ThreadActive, 1, "")

	state := NewState(home.ops, meta, nil)
	// Arm decay: TurnNumber jumps past the idle threshold so the seeded
	// thread is closure-eligible on this turn. Run increments TurnNumber, so
	// seed one below the firing value.
	state.TurnNumber = DecayTurns
	state.ActiveThreads = []string{"thr_1"}
	state.Curator = stubCurator{summary: "gist"}

	// Content-only model output: the structural change is the closure, not
	// a create. The closure write and the turn's content ride the SAME
	// per-turn commit — still exactly one.
	before, after := runTurn(t, home, state, "plain reply", "anything")

	rec, found, err := state.Ops.FindThread(context.Background(), "thr_1")
	if err != nil || !found {
		t.Fatalf("FindThread thr_1: found=%v err=%v", found, err)
	}
	if rec.State != memops.ThreadResolved {
		t.Fatalf("thr_1 state = %q, want resolved (closure did not fire)", rec.State)
	}
	if n := after - before; n != 1 {
		t.Fatalf("closure turn produced %d commits, want exactly 1", n)
	}
}

// TestCheckpoint_CloseAndCreateCoalesceToOneCommit: a switch turn that BOTH
// closes a decayed thread AND creates a new one yields exactly ONE commit —
// the whole point of checking once at turn close rather than per mutation.
func TestCheckpoint_CloseAndCreateCoalesceToOneCommit(t *testing.T) {
	home, meta := newTestHome(t)
	pinClock(t, time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC))
	seedClosureThread(t, home, meta.ID, "thr_1", memops.ThreadActive, 1, "")

	state := NewState(home.ops, meta, nil)
	state.TurnNumber = DecayTurns
	state.ActiveThreads = []string{"thr_1"}
	state.Curator = stubCurator{summary: "gist"}

	// New-topic create on the same turn the decayed thr_1 retires.
	before, after := runTurn(t, home,
		state, "*topic: *new-topic* [foo, bar, baz, qux]*\nHello.", "new thread")

	// Both structural changes happened.
	rec, _, err := state.Ops.FindThread(context.Background(), "thr_1")
	if err != nil {
		t.Fatalf("FindThread thr_1: %v", err)
	}
	if rec.State != memops.ThreadResolved {
		t.Fatalf("thr_1 not retired (state=%q): close half of switch missing", rec.State)
	}
	if _, found, err := state.Ops.FindThread(context.Background(), "thr_2"); err != nil || !found {
		t.Fatalf("thr_2 not created (found=%v err=%v): create half of switch missing", found, err)
	}

	if n := after - before; n != 1 {
		t.Fatalf("close+create switch produced %d commits, want exactly 1 (coalescing)", n)
	}
}
