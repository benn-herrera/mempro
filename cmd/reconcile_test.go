package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
	"mempro/internal/opstate"
)

// TestVerifyLeavesLiveJournal: `mempro verify` on a store whose turn
// journal is in flight — a turn the memory service is running — leaves the
// journal as it found it and preserves nothing under recovery/. Fails on a
// verify that runs startup recovery.
func TestVerifyLeavesLiveJournal(t *testing.T) {
	ops, home := memopstest.Open(t, backend.Default)
	if err := ops.JournalTurn(context.Background(), "t7", memops.TurnContentPrompt, []byte("live prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	journal := opstate.JournalPath(home)
	owner, inFlight, err := opstate.JournalOwner(journal)
	if err != nil || !inFlight || owner != "t7" {
		t.Fatalf("precondition: owner=%q inFlight=%v err=%v", owner, inFlight, err)
	}
	recsBefore, _, err := opstate.ScanJournal(journal)
	if err != nil {
		t.Fatal(err)
	}

	if stdout, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "verify"); err != nil {
		t.Fatalf("verify: %v\n%s%s", err, stdout, stderr)
	}

	if ownerAfter, inFlightAfter, err := opstate.JournalOwner(journal); err != nil || ownerAfter != owner || !inFlightAfter {
		t.Errorf("journal owner after verify: %q inFlight=%v err=%v; want %q in flight", ownerAfter, inFlightAfter, err, owner)
	}
	if recsAfter, _, err := opstate.ScanJournal(journal); err != nil || !reflect.DeepEqual(recsAfter, recsBefore) {
		t.Errorf("journal records after verify: %d records (err %v); want the %d before, unchanged", len(recsAfter), err, len(recsBefore))
	}
	if entries, err := os.ReadDir(opstate.RecoveryDir(home)); err == nil && len(entries) > 0 {
		t.Errorf("verify preserved %d recovery artifacts; want none", len(entries))
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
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
	dbPath := sqliteadaptertest.DBPath(home)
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
