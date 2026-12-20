package sqliteadapter_test

import (
	"context"
	"database/sql"
	"fmt"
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
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
)

func TestPortContract(t *testing.T) {
	memopstest.Run(t, memopstest.Backend{
		Name:           backend.SQLite,
		CorruptArchive: sqliteadaptertest.CorruptArchivedBytes,
	})
}

// TestHistoryIsInsertOnly: after a day seal, an UPDATE and a DELETE on each
// history table fail and leave its rows as they were, and no tracked-file
// content is in history. Fails on a history table without its insert-only
// triggers, or a seal that copies tracked content.
func TestHistoryIsInsertOnly(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	ops, dir := memopstest.Open(t, backend.SQLite)
	ctx := context.Background()

	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: filepath.Join(t.TempDir(), "proj")})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	kept := memopstest.SeedThread(t, ops, res.Project.ID, "kept excerpt").Spine.ID
	archived := memopstest.SeedThread(t, ops, res.Project.ID, "archived excerpt").Spine.ID
	const tracked = "tracked content that must not enter history"
	if err := ops.RecordFileEvents(ctx, kept, 1, now.Format(time.RFC3339),
		[]memops.FileEvent{{Kind: memops.FileEventWrite, Path: "a.txt", Content: tracked}}); err != nil {
		t.Fatalf("RecordFileEvents: %v", err)
	}
	if _, err := ops.ArchiveThreads(ctx, []string{archived}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	now = now.Add(24 * time.Hour)
	if r, err := ops.MaybeDayBarrier(ctx); err != nil || len(r.DaysSealed) != 1 {
		t.Fatalf("MaybeDayBarrier: sealed %v, err %v; want one day", r.DaysSealed, err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	tables := historyTables(t, db)
	if len(tables) == 0 {
		t.Fatal("the store has no history tables")
	}
	for _, table := range tables {
		before := tableRows(t, db, table)
		if len(before) == 0 {
			t.Errorf("%s: no rows after a seal; the case cannot test it", table)
			continue
		}
		if _, err := db.Exec("UPDATE " + table + " SET day = day + 1"); err == nil {
			t.Errorf("UPDATE on %s succeeded", table)
		}
		if _, err := db.Exec("DELETE FROM " + table); err == nil {
			t.Errorf("DELETE on %s succeeded", table)
		}
		if after := tableRows(t, db, table); !slices.Equal(after, before) {
			t.Errorf("%s rows changed\n got %q\nwant %q", table, after, before)
		}
		for _, row := range before {
			if strings.Contains(row, tracked) {
				t.Errorf("%s holds tracked-file content: %s", table, row)
			}
		}
	}
}

// historyTables returns the store's history tables by name.
func historyTables(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE '%\\_history' ESCAPE '\\' ORDER BY name")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list tables: %v", err)
	}
	return out
}

// tableRows returns every row of table, each rendered as one string.
func tableRows(t *testing.T, db *sql.DB, table string) []string {
	t.Helper()
	rows, err := db.Query("SELECT * FROM " + table + " ORDER BY rowid")
	if err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("columns of %s: %v", table, err)
	}
	var out []string
	for rows.Next() {
		vals := make([]any, len(cols))
		dest := make([]any, len(cols))
		for i := range vals {
			dest[i] = &vals[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatalf("scan %s: %v", table, err)
		}
		fields := make([]string, len(vals))
		for i, v := range vals {
			if s, ok := v.([]byte); ok {
				v = string(s)
			}
			fields[i] = fmt.Sprint(v)
		}
		out = append(out, strings.Join(fields, "|"))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return out
}

// TestReadYourWrites: while a turn's transaction holds an excerpt write, a
// read of that thread from another goroutine returns the excerpt. Fails on
// reads that run on a connection outside the turn's transaction.
func TestReadYourWrites(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC) }))
	ops, _ := memopstest.Open(t, backend.SQLite)
	ctx := context.Background()
	if err := ops.JournalTurn(ctx, "open-turn", memops.TurnContentPrompt, []byte("prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	id, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	rec := memops.SpineRecord{ID: id, Project: "prj_1", State: memops.ThreadActive, TurnCount: 1}
	const excerpt = "written, not yet committed"
	if err := ops.CreateThread(ctx, memopstest.SpineWrite(rec, excerpt)); err != nil {
		t.Fatalf("CreateThread: %v", err)
	}

	type result struct {
		excerpts []memops.ThreadExcerpt
		err      error
	}
	done := make(chan result)
	go func() {
		es, err := ops.LoadThreadExcerpts(ctx, id)
		done <- result{es, err}
	}()
	got := <-done
	if got.err != nil {
		t.Fatalf("LoadThreadExcerpts from another goroutine: %v", got.err)
	}
	if len(got.excerpts) != 1 || got.excerpts[0].Text != excerpt {
		t.Errorf("read during the open turn: got %+v, want the excerpt %q", got.excerpts, excerpt)
	}
}
