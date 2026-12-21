package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
)

// storeDay1 is the instant the store tests start at; its date is the first
// sealed day, and the next day's the second.
var storeDay1 = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

const (
	storeDate1 = "2026-05-01"
	storeDate2 = "2026-05-02"
)

// seedTwoSealedDays writes two threads and a tracked file on day 1, seals
// it, engages the first thread on day 2 and seals that. It returns the
// store directory and the engaged thread's id.
func seedTwoSealedDays(t *testing.T) (home, engagedID string) {
	t.Helper()
	now := storeDay1
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	ctx := context.Background()
	ops, home := memopstest.Open(t, backend.Default)

	a := memopstest.SeedThread(t, ops, "prj_1", "a, turn one")
	memopstest.SeedThread(t, ops, "prj_1", "other, turn one")
	if err := ops.RecordFileEvents(ctx, a.Spine.ID, 1, now.Format(time.RFC3339),
		[]memops.FileEvent{{Kind: memops.FileEventWrite, Path: "main.go", Content: "package main\n"}}); err != nil {
		t.Fatalf("RecordFileEvents: %v", err)
	}
	seal := func() {
		t.Helper()
		now = now.AddDate(0, 0, 1)
		if res, err := ops.MaybeDayBarrier(ctx); err != nil || len(res.DaysSealed) != 1 {
			t.Fatalf("MaybeDayBarrier: sealed %v, err %v; want one day", res.DaysSealed, err)
		}
	}
	seal()

	rec := a.Spine
	rec.TurnCount, rec.LastEngagedTurn = 2, 2
	if err := ops.EngageThread(ctx, memopstest.SpineWrite(rec, "a, turn two")); err != nil {
		t.Fatalf("EngageThread: %v", err)
	}
	seal()
	return home, rec.ID
}

// dumpLine is one line of `store dump`.
type dumpLine struct {
	Kind, Key string
}

// storeDump runs `store dump` with args and returns its lines, decoded and
// raw.
func storeDump(t *testing.T, home string, args ...string) ([]dumpLine, []string) {
	t.Helper()
	stdout, stderr, err := runBuiltMempro(t, t.TempDir(), "", append([]string{"--home", home, "store", "dump"}, args...)...)
	if err != nil {
		t.Fatalf("store dump %v: %v\n%s", args, err, stderr)
	}
	raw := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	lines := make([]dumpLine, len(raw))
	for i, l := range raw {
		if err := json.Unmarshal([]byte(l), &lines[i]); err != nil {
			t.Fatalf("store dump %v line %q: %v", args, l, err)
		}
	}
	return lines, raw
}

// TestStoreDumpDiffsTwoDays fails on unordered output, or on a dump that
// prints derived or tracked-file rows.
func TestStoreDumpDiffsTwoDays(t *testing.T) {
	home, engagedID := seedTwoSealedDays(t)
	kinds := memops.StoreRecordKinds()

	dump := func(date string) ([]dumpLine, []string) {
		lines, raw := storeDump(t, home, "--day", date)
		for _, l := range lines {
			if !slices.Contains(kinds, l.Kind) {
				t.Errorf("day %s: line of kind %q, not an authoritative record kind %v", date, l.Kind, kinds)
			}
		}
		if !slices.IsSortedFunc(lines, func(x, y dumpLine) int {
			return cmp.Or(cmp.Compare(slices.Index(kinds, x.Kind), slices.Index(kinds, y.Kind)), cmp.Compare(x.Key, y.Key))
		}) {
			t.Errorf("day %s: lines not ordered by kind, then key:\n%s", date, strings.Join(raw, "\n"))
		}
		return lines, raw
	}
	lines1, raw1 := dump(storeDate1)
	lines2, raw2 := dump(storeDate2)

	// only returns, sorted, "<kind> <key>" of each line not in other.
	only := func(lines []dumpLine, raw, other []string) []string {
		var out []string
		for i, l := range lines {
			if !slices.Contains(other, raw[i]) {
				out = append(out, l.Kind+" "+l.Key)
			}
		}
		slices.Sort(out)
		return out
	}
	registry := []string{memops.StoreRecordThread + " " + engagedID, memops.StoreRecordThreadMeta + " " + engagedID}
	want1 := slices.Sorted(slices.Values(registry))
	want2 := slices.Sorted(slices.Values(append(registry, memops.StoreRecordExcerpt+" "+engagedID+"/0000002")))
	if got := only(lines1, raw1, raw2); !slices.Equal(got, want1) {
		t.Errorf("lines only in %s's dump: %q, want %q", storeDate1, got, want1)
	}
	if got := only(lines2, raw2, raw1); !slices.Equal(got, want2) {
		t.Errorf("lines only in %s's dump: %q, want %q", storeDate2, got, want2)
	}
}

// TestStoreDaysListsSealedDays fails on a day index or date off by one, on
// days out of order, and on `null` events. The day indices are whole UTC
// days since the epoch for storeDate1 and storeDate2.
func TestStoreDaysListsSealedDays(t *testing.T) {
	home, _ := seedTwoSealedDays(t)
	stdout, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "store", "days")
	if err != nil {
		t.Fatalf("store days: %v\n%s", err, stderr)
	}
	raw := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	want := []struct {
		day  int
		date string
	}{{20574, storeDate1}, {20575, storeDate2}}
	if len(raw) != len(want) {
		t.Fatalf("store days printed %d lines, want %d:\n%s", len(raw), len(want), stdout)
	}
	for i, line := range raw {
		var got struct {
			Day    int             `json:"day"`
			Date   string          `json:"date"`
			Events json.RawMessage `json:"events"`
		}
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("line %d %q: %v", i, line, err)
		}
		if got.Day != want[i].day || got.Date != want[i].date {
			t.Errorf("line %d: day %d date %q, want day %d date %q", i, got.Day, got.Date, want[i].day, want[i].date)
		}
		if !strings.HasPrefix(string(got.Events), "[") {
			t.Errorf("line %d: events = %s, want a JSON array", i, got.Events)
		}
	}
}

// TestStoreDumpUnsealedDay fails on a verb that prints the current state
// for an unsealed day.
func TestStoreDumpUnsealedDay(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return storeDay1 }))
	ops, home := memopstest.Open(t, backend.Default)
	memopstest.SeedThread(t, ops, "prj_1", "today's work")

	stdout, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "store", "dump", "--day", storeDate1)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != dayNotSealedExit {
		t.Fatalf("store dump --day %s: err=%v, want exit status %d\n%s", storeDate1, err, dayNotSealedExit, stderr)
	}
	if !strings.Contains(stderr, storeDate1) {
		t.Errorf("stderr does not name %s:\n%s", storeDate1, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}

// TestStoreVerbsLeaveStoreUnchanged fails on a verb that reconciles,
// writes the format revision or logs.
func TestStoreVerbsLeaveStoreUnchanged(t *testing.T) {
	home, _ := seedTwoSealedDays(t)
	before := storeListing(t, home)
	for _, args := range [][]string{
		{"store", "days"},
		{"store", "dump"},
		{"store", "dump", "--day", storeDate1},
	} {
		if _, stderr, err := runBuiltMempro(t, t.TempDir(), "", append([]string{"--home", home}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, stderr)
		}
	}
	assertListingUnchanged(t, before, storeListing(t, home))
}
