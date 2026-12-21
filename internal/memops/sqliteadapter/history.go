package sqliteadapter

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"mempro/internal/directive"
	"mempro/internal/memops"
)

// ---------- Reading history ----------

// ListSealedDays returns the days rows in ascending order, each with its
// lifecycle_events rows ordered by instant, then kind, id and event.
func (a *Adapter) ListSealedDays(ctx context.Context) ([]memops.SealedDay, error) {
	var out []memops.SealedDay
	err := a.read(ctx, func(q querier) error {
		rows, err := q.QueryContext(ctx, `SELECT d.day, e.kind, e.id, e.event, e.at
			FROM days d LEFT JOIN lifecycle_events e ON e.day = d.day
			ORDER BY d.day, e.at, e.kind, e.id, e.event`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var day int
			var kind, id, event, at sql.NullString
			if err := rows.Scan(&day, &kind, &id, &event, &at); err != nil {
				return err
			}
			if len(out) == 0 || out[len(out)-1].Day != day {
				out = append(out, memops.SealedDay{Day: day})
			}
			if kind.Valid {
				last := &out[len(out)-1]
				last.Events = append(last.Events, memops.LifecycleEvent{Kind: kind.String, ID: id.String, Event: event.String, At: at.String})
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: list sealed days: %w", err)
	}
	return out, nil
}

// dumpQuery selects one record kind's (key, body) rows by key: current
// from the current-state table, past (?1 the day) per key the latest
// history row at or before the day, tombstoned keys omitted. text marks a
// body of bytes rather than a JSON record.
type dumpQuery struct {
	current, past string
	text          bool
}

var dumpQueries = map[string]dumpQuery{
	memops.StoreRecordThread: {
		current: `SELECT id, record FROM threads ORDER BY id`,
		past: `SELECT id, record FROM threads_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM threads_history WHERE day <= ?1 GROUP BY id) ORDER BY id`,
	},
	memops.StoreRecordThreadMeta: {
		current: `SELECT id, record FROM thread_meta ORDER BY id`,
		past: `SELECT id, record FROM thread_meta_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM thread_meta_history WHERE day <= ?1 GROUP BY id) ORDER BY id`,
	},
	memops.StoreRecordExcerpt: {
		current: `SELECT thread_id || '/' || printf('%07d', turn) AS k, text FROM excerpts ORDER BY k`,
		past: `SELECT thread_id || '/' || printf('%07d', turn) AS k, text FROM excerpts_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM excerpts_history WHERE day <= ?1 GROUP BY thread_id, turn) ORDER BY k`,
		text: true,
	},
	memops.StoreRecordProject: {
		current: `SELECT id, record FROM projects ORDER BY id`,
		past: `SELECT id, record FROM projects_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM projects_history WHERE day <= ?1 GROUP BY id) ORDER BY id`,
	},
	memops.StoreRecordArchiveEntry: {
		current: `SELECT thr_id, record FROM archive_entries ORDER BY thr_id`,
		past: `SELECT thr_id, record FROM archive_entries_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM archive_entries_history WHERE day <= ?1 GROUP BY thr_id) ORDER BY thr_id`,
	},
	// The current directives are the files, read by dumpDirectiveFiles.
	memops.StoreRecordDirective: {
		past: `SELECT path, content FROM directive_history WHERE tombstone = 0 AND hid IN
			(SELECT max(hid) FROM directive_history WHERE day <= ?1 GROUP BY path) ORDER BY path`,
		text: true,
	},
}

// DumpRecords yields the authoritative records from the current-state
// tables and the directive files, or, for a sealed day, from the history
// tables. Between turns the tables are read in one read transaction, so the
// records are one commit point's; the directive files are outside it.
func (a *Adapter) DumpRecords(ctx context.Context, day *int, yield func(memops.StoreRecord) error) error {
	err := a.read(ctx, func(q querier) (err error) {
		if db, ok := q.(*sql.DB); ok {
			tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, rollback(tx)) }()
			q = tx
		}
		var args []any
		if day != nil {
			var sealed bool
			if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM days WHERE day = ?)", *day).Scan(&sealed); err != nil {
				return err
			}
			if !sealed {
				return fmt.Errorf("day %d: %w", *day, memops.ErrDayNotSealed)
			}
			args = []any{*day}
		}
		for _, kind := range memops.StoreRecordKinds() {
			dq := dumpQueries[kind]
			if day == nil && kind == memops.StoreRecordDirective {
				if err := a.dumpDirectiveFiles(yield); err != nil {
					return err
				}
				continue
			}
			stmt := dq.current
			if day != nil {
				stmt = dq.past
			}
			if err := dumpRows(ctx, q, kind, dq.text, yield, stmt, args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: dump records: %w", err)
	}
	return nil
}

// dumpRows yields the (key, body) rows query selects as kind's records.
func dumpRows(ctx context.Context, q querier, kind string, text bool, yield func(memops.StoreRecord) error, query string, args ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", kind, err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var body []byte
		if err := rows.Scan(&key, &body); err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		rec := memops.StoreRecord{Kind: kind, Key: key}
		if text {
			rec.Text = string(body)
		} else {
			rec.Record = json.RawMessage(body)
		}
		if err := yield(rec); err != nil {
			return err
		}
	}
	return rows.Err()
}

// dumpDirectiveFiles yields every directive file.
func (a *Adapter) dumpDirectiveFiles(yield func(memops.StoreRecord) error) error {
	files, err := a.directiveFiles()
	if err != nil {
		return fmt.Errorf("%s: %w", memops.StoreRecordDirective, err)
	}
	for _, f := range files {
		if err := yield(memops.StoreRecord{Kind: memops.StoreRecordDirective, Key: f.path, Text: string(f.data)}); err != nil {
			return err
		}
	}
	return nil
}

type directiveFile struct {
	path string // slash-separated, relative to the directives directory
	data []byte
}

// directiveFiles reads every file under the directives directory, sorted by
// path. A missing directory holds none.
func (a *Adapter) directiveFiles() ([]directiveFile, error) {
	dir := directive.Dir(a.dir)
	var out []directiveFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out = append(out, directiveFile{path: filepath.ToSlash(rel), data: data})
		return nil
	})
	// WalkDir's per-directory name order is not the paths' byte order.
	slices.SortFunc(out, func(x, y directiveFile) int { return cmp.Compare(x.path, y.path) })
	return out, err
}
