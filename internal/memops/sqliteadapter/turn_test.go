package sqliteadapter_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/crashpoint"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
)

const commitPostCommitPoint = "sqliteadapter.CommitTurn.postCommitPreTruncate"

// crashCommit runs CommitTurn for turnID with the crash point between its
// commit and its journal truncate armed, and recovers the crash.
func crashCommit(t *testing.T, ops memops.MemoryOps, turnID string) {
	t.Helper()
	disarm := crashpoint.Arm(commitPostCommitPoint)
	defer disarm()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("crash point %s did not fire", commitPostCommitPoint)
		}
		if _, ok := r.(*crashpoint.Crash); !ok {
			panic(r)
		}
	}()
	if err := ops.CommitTurn(context.Background(), turnID, "test"); err != nil {
		t.Fatalf("CommitTurn: %v", err)
	}
}

// createThread writes a new thread with one excerpt.
func createThread(t *testing.T, ops memops.MemoryOps, excerpt string) string {
	t.Helper()
	ctx := context.Background()
	id, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	rec := memops.SpineRecord{ID: id, Project: "prj_1", State: memops.ThreadActive, TurnCount: 1}
	if err := ops.CreateThread(ctx, memopstest.SpineWrite(rec, excerpt)); err != nil {
		t.Fatalf("CreateThread: %v", err)
	}
	return id
}

// TestWriteInCommitWindow: a write made after a turn's commit but before
// its journal truncate commits on its own, as a write outside a turn does,
// and survives a crash there with the turn's own write. Fails on an
// adapter that disarms the turn only at the truncate, so the write joins a
// new turn transaction that nothing commits.
func TestWriteInCommitWindow(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) }))
	ctx := context.Background()
	dir := t.TempDir()
	ops, closeOps := memopstest.OpenInClosable(t, backend.SQLite, dir)
	const turnID = "window-turn"
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	inTurn := createThread(t, ops, "written in the turn")
	crashCommit(t, ops, turnID)
	inWindow := createThread(t, ops, "written after the commit")
	if err := closeOps(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := memopstest.Reopen(t, backend.SQLite, dir)
	if _, err := reopened.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	for _, id := range []string{inTurn, inWindow} {
		if _, found, err := reopened.FindThread(ctx, id); err != nil || !found {
			t.Errorf("thread %s: found=%v err=%v, want present", id, found, err)
		}
	}
}

// TestNoWriteTurnCommits: a turn that wrote nothing and crashed after its
// commit is not torn: Reconcile preserves nothing and rolls nothing back.
// Fails on a CommitTurn that records no last committed turn when the turn
// opened no transaction.
func TestNoWriteTurnCommits(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	ctx := context.Background()
	dir := t.TempDir()
	ops, closeOps := memopstest.OpenInClosable(t, backend.SQLite, dir)
	const turnID = "quiet-turn"
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	crashCommit(t, ops, turnID)
	if err := closeOps(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := memopstest.Reopen(t, backend.SQLite, dir)
	rep, err := reopened.Reconcile(ctx)
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if rep.PreservedContentPath != "" {
		t.Errorf("Reconcile preserved %s for a committed turn", rep.PreservedContentPath)
	}
	lines, _, err := eventlog.ReadLinesTolerant(filepath.Join(eventlog.Dir(dir), now.Format("2006-01-02")+".log"))
	if err != nil {
		t.Fatalf("read event log: %v", err)
	}
	event := memops.LogCategoryStore + "." + memops.StoreReconciled
	var last string
	for _, line := range lines {
		if fields := strings.Fields(line); len(fields) > 1 && fields[1] == event {
			last = line
		}
	}
	if !strings.Contains(" "+last+" ", " rolled-back=- ") {
		t.Errorf("last %s line %q, want rolled-back=-", event, last)
	}
}
