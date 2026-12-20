package sqliteadapter_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
)

// invalidProjectStore opens a SQLite store holding one thread in a project
// whose record has an empty current_root_path, written through SQL. It
// returns the store, the thread's id and a function that restores the
// project record.
func invalidProjectStore(t *testing.T) (memops.MemoryOps, string, func()) {
	t.Helper()
	ctx := context.Background()
	ops, dir := memopstest.Open(t, backend.SQLite)
	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: filepath.Join(t.TempDir(), "proj")})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	thread := memopstest.SeedThread(t, ops, res.Project.ID, "excerpt").Spine.ID

	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	var record string
	if err := db.QueryRow("SELECT record FROM projects WHERE id = ?", res.Project.ID).Scan(&record); err != nil {
		t.Fatalf("read project record: %v", err)
	}
	if _, err := db.Exec("UPDATE projects SET record = json_set(record, '$.current_root_path', '') WHERE id = ?",
		res.Project.ID); err != nil {
		t.Fatalf("empty current_root_path: %v", err)
	}
	restore := func() {
		t.Helper()
		if _, err := db.Exec("UPDATE projects SET record = ? WHERE id = ?", record, res.Project.ID); err != nil {
			t.Fatalf("restore project record: %v", err)
		}
	}
	return ops, thread, restore
}

// TestSealRefusesInvalidProjectRecord: a day seal over a store holding an
// invalid project record is refused, naming the project check, and seals
// nothing; once the record is repaired the day seals (SPEC §8.3). Fails on
// a seal that checks the registry records only.
func TestSealRefusesInvalidProjectRecord(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	ctx := context.Background()
	ops, _, restore := invalidProjectStore(t)

	now = now.Add(24 * time.Hour)
	_, err := ops.MaybeDayBarrier(ctx)
	if err == nil || !strings.Contains(err.Error(), "current_root_path") {
		t.Fatalf("MaybeDayBarrier over an invalid project record: err %v; want the project check named", err)
	}
	restore()
	r, err := ops.MaybeDayBarrier(ctx)
	if err != nil || len(r.DaysSealed) != 1 {
		t.Fatalf("MaybeDayBarrier after repair: sealed %v, err %v; want the day the refused call left unsealed", r.DaysSealed, err)
	}
}

// TestArchiveRefusesInvalidProjectRecord: a standalone archival over a
// store holding an invalid project record is refused and leaves the thread
// in the registry (SPEC §8.3). Fails on an archival that runs no record
// check.
func TestArchiveRefusesInvalidProjectRecord(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) }))
	ctx := context.Background()
	ops, thread, _ := invalidProjectStore(t)

	if _, err := ops.ArchiveThreads(ctx, []string{thread}); err == nil || !strings.Contains(err.Error(), "current_root_path") {
		t.Fatalf("ArchiveThreads over an invalid project record: err %v; want the project check named", err)
	}
	recs, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	if !slices.ContainsFunc(recs, func(r memops.SpineRecord) bool { return r.ID == thread }) {
		t.Fatalf("thread %s left the registry after the refused archival", thread)
	}
}
