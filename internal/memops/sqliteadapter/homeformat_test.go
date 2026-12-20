package sqliteadapter_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
	"mempro/internal/version"
)

// format4Store turns the store in dir back into format 4: the archive
// entries' position columns are dropped from both tables,
// archive_entries_rewritten fires on hash and record only, and home_format
// reads 4.
const format4Store = `
DROP TRIGGER archive_entries_rewritten;
ALTER TABLE archive_entries DROP COLUMN threads_hid;
ALTER TABLE archive_entries DROP COLUMN thread_meta_hid;
ALTER TABLE archive_entries DROP COLUMN excerpts_hid;
ALTER TABLE archive_entries_history DROP COLUMN threads_hid;
ALTER TABLE archive_entries_history DROP COLUMN thread_meta_hid;
ALTER TABLE archive_entries_history DROP COLUMN excerpts_hid;
CREATE TRIGGER archive_entries_rewritten AFTER UPDATE OF hash, record ON archive_entries BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE archive_entries SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
UPDATE store_state SET home_format = 4;
`

// TestStampHomeFormatAddsArchivePositions: a format-4 store with an
// archived thread, stamped to format 5, verifies clean and restores the
// thread. An archive entry made before format 5 verifies and restores as it
// did before. Fails on a migration that leaves the positions empty or zero,
// so that the archived rows read as none.
func TestStampHomeFormatAddsArchivePositions(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) }))
	ctx := context.Background()
	dir := t.TempDir()
	ops, closeOps := memopstest.OpenInClosable(t, backend.SQLite, dir)
	id := memopstest.SeedThread(t, ops, "prj_1", "archived before format 5").Spine.ID
	if _, err := ops.ArchiveThreads(ctx, []string{id}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	if err := closeOps(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if _, err := db.Exec(format4Store); err != nil {
		t.Fatalf("make a format-4 store: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	reopened := memopstest.Reopen(t, backend.SQLite, dir)
	if found, format, err := reopened.HomeFormat(ctx); err != nil || !found || format != 4 {
		t.Fatalf("HomeFormat of the format-4 store = (%v, %d, %v), want (true, 4, nil)", found, format, err)
	}
	if err := reopened.StampHomeFormat(ctx, 5); err != nil {
		t.Fatalf("StampHomeFormat(5): %v", err)
	}
	rep, err := reopened.Verify(ctx)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if len(rep.Errors) > 0 {
		t.Errorf("Verify after the migration reported errors: %+v", rep.Errors)
	}
	if _, err := reopened.RecoverThread(ctx, id); err != nil {
		t.Errorf("RecoverThread after the migration: %v", err)
	}
}

// TestHomeFormatOfUnfinishedInit: a database file with no store_state table,
// as a first Init that failed after creating the file leaves, reads as no
// store, and the next Init completes it. Fails on a HomeFormat that errors on
// the missing table, which refuses `mempro init` before it can build the
// schema.
func TestHomeFormatOfUnfinishedInit(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, sqliteadapter.DBFile), nil, 0o644); err != nil {
		t.Fatalf("write empty database: %v", err)
	}
	a := sqliteadapter.New(dir, backend.SQLite)
	t.Cleanup(func() { _ = a.Close(ctx) })
	if found, format, err := a.HomeFormat(ctx); err != nil || found || format != 0 {
		t.Fatalf("HomeFormat of an unfinished database = (%v, %d, %v), want (false, 0, nil)", found, format, err)
	}
	if err := a.Init(ctx, memops.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if found, format, err := a.HomeFormat(ctx); err != nil || !found || format != version.CurrentHomeFormat {
		t.Fatalf("HomeFormat after Init = (%v, %d, %v), want (true, %d, nil)", found, format, err, version.CurrentHomeFormat)
	}
}
