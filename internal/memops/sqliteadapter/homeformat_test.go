package sqliteadapter_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter"
	"mempro/internal/version"
)

// TestHomeFormatOfUnrecordedRevision: a store whose home_format is NULL
// reads as a store at revision 0, which the gate refuses as invalid. Fails
// on an adapter that reports such a store as holding no store, so that the
// gate opens a layout of unknown revision.
func TestHomeFormatOfUnrecordedRevision(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	a := sqliteadapter.New(dir, backend.SQLite)
	if err := a.Init(ctx, memops.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := a.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if _, err := db.Exec("UPDATE store_state SET home_format = NULL"); err != nil {
		t.Fatalf("clear home_format: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	reopened := memopstest.Reopen(t, backend.SQLite, dir)
	found, format, err := reopened.HomeFormat(ctx)
	if err != nil || !found || format != 0 {
		t.Fatalf("HomeFormat of an unrecorded revision = (%v, %d, %v), want (true, 0, nil)", found, format, err)
	}
	if _, err := memops.GateHomeFormat(found, format, version.CurrentHomeFormat, false); !errors.Is(err, memops.ErrHomeFormatInvalid) {
		t.Errorf("GateHomeFormat of an unrecorded revision = %v, want %v", err, memops.ErrHomeFormatInvalid)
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
