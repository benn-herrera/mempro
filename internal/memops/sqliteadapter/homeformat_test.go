package sqliteadapter_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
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
