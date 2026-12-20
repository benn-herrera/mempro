package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
	"mempro/internal/opstate"
)

// CLI reconcile wiring: substrate-reading verbs open through
// reconciledOps, so an unclean-shutdown home is repaired before the verb
// reads it, and a home recovery cannot repair refuses the verb.

// TestVerifyReconcilesUncleanHome: a home left with an in-flight turn
// scope — a non-empty journal, the op=turn signal (the mid-model-call
// crash shape, cell 6) — is reconciled by `mempro verify` before the
// report runs: journal preserved to a recovery artifact and truncated.
func TestVerifyReconcilesUncleanHome(t *testing.T) {
	restore := clock.SetTimeline(func() time.Time {
		return time.Date(2026, 5, 29, 12, 0, 0, 0, time.UTC)
	})
	t.Cleanup(restore)

	ops, home := memopstest.Open(t, backend.Default)
	if err := ops.JournalTurn(context.Background(), "t7", memops.TurnContentPrompt, []byte("orphaned prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	journal := opstate.JournalPath(home)
	// Precondition: the unclean shape is on disk (in-flight journal).
	if owner, inFlight, err := opstate.JournalOwner(journal); err != nil || !inFlight || owner != "t7" {
		t.Fatalf("precondition scope: owner=%q inFlight=%v err=%v", owner, inFlight, err)
	}

	runCLI(t, home, "verify", "--quiet")

	if _, inFlight, err := opstate.JournalOwner(journal); err != nil || inFlight {
		t.Fatalf("scope after verify: inFlight=%v err=%v (verify did not reconcile)", inFlight, err)
	}
	if recs, torn, err := opstate.ScanJournal(journal); err != nil || torn != 0 || len(recs) != 0 {
		t.Fatalf("journal after verify: records=%d torn=%d err=%v (want truncated)", len(recs), torn, err)
	}
	// The journaled bytes were preserved, not dropped.
	entries, err := os.ReadDir(opstate.RecoveryDir(home))
	if err != nil || len(entries) == 0 {
		t.Fatalf("recovery artifacts after verify: entries=%d err=%v (want preserved content)", len(entries), err)
	}
}

// TestVerbRefusesUnreconcilableHome: a store whose database cannot be
// opened is refused by every verb that reads the store, which leaves the
// database's bytes as they were. Fails on a verb that recreates or
// overwrites the database.
func TestVerbRefusesUnreconcilableHome(t *testing.T) {
	home := t.TempDir()
	_, closeOps := memopstest.OpenInClosable(t, backend.Default, home)
	if err := closeOps(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := sqliteadaptertest.CorruptDatabase(home); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(home, sqliteadapter.DBFile)
	want, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"verify"},
		{"index", "check"},
		{"index", "rebuild"},
		{"archive", "list"},
	} {
		if err := execCLI(home, args...); err == nil {
			t.Errorf("%v on a store that cannot be opened exited 0", args)
		}
		if got, err := os.ReadFile(dbPath); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%v changed the database (read err %v)", args, err)
		}
	}
}
