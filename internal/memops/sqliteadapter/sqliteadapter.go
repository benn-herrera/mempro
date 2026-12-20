// Package sqliteadapter implements memops.MemoryOps over one SQLite
// database, mempro.db in the store directory, through modernc.org/sqlite.
// The directive files, the event log and the operational files
// internal/opstate keeps stay files beside it, as under the git backend.
//
// One adapter mutex serializes every database access. While a turn's
// transaction is open every read runs on it, so a read from any goroutine
// sees every write the adapter has accepted, committed or not.
package sqliteadapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"mempro/internal/clock"
	"mempro/internal/directive"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/memops/sqliteadapter/internal/schema"
	"mempro/internal/version"
)

// DBFile is the database's name in the store directory. Its presence marks
// a store of this adapter.
const DBFile = "mempro.db"

// Adapter is the SQLite implementation of memops.MemoryOps. Construct it
// with New.
type Adapter struct {
	dir     string
	backend string

	mu sync.Mutex
	db *sql.DB
	// tx is the open turn's transaction: the first write after a journal
	// is armed opens it, and CommitTurn or ReleaseTurn ends it.
	tx *sql.Tx
	// standalone is a write's own transaction while it runs. A panic out of
	// the write leaves it open; Close abandons it.
	standalone *sql.Tx
	// armed is the turn whose journal holds records, or "".
	armed string
}

var _ memops.MemoryOps = (*Adapter)(nil)

// New returns the adapter over the store directory dir. backend is the name
// its store.* event lines carry. Nothing is opened until first use.
func New(dir, backend string) *Adapter {
	return &Adapter{dir: dir, backend: backend}
}

// querier is what a read or write runs on: the open transaction or the
// database.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (a *Adapter) dbPath() string { return filepath.Join(a.dir, DBFile) }

func (a *Adapter) logsDir() string { return eventlog.Dir(a.dir) }

// openDB opens the database at path, creating the file only when create is
// set. synchronous and foreign_keys are per-connection settings, so each
// connection sets them and opening writes nothing.
func openDB(path string, create bool) (*sql.DB, error) {
	mode := "rw"
	if create {
		mode = "rwc"
	}
	q := url.Values{}
	q.Set("mode", mode)
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "synchronous(FULL)")
	q.Add("_pragma", "busy_timeout(5000)")
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// One connection: the adapter mutex already serializes every access.
	db.SetMaxOpenConns(1)
	return db, nil
}

// conn returns the open database, opening an existing one on first use.
// The caller holds a.mu.
func (a *Adapter) conn() (*sql.DB, error) {
	if a.db != nil {
		return a.db, nil
	}
	if _, err := os.Stat(a.dbPath()); err != nil {
		return nil, fmt.Errorf("sqliteadapter: no store database: %w", err)
	}
	db, err := openDB(a.dbPath(), false)
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: %w", err)
	}
	a.db = db
	return db, nil
}

// read runs fn on the open turn's transaction, or on the database between
// turns. fn drains its rows before it returns.
func (a *Adapter) read(ctx context.Context, fn func(q querier) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tx != nil {
		return fn(a.tx)
	}
	db, err := a.conn()
	if err != nil {
		return err
	}
	return fn(db)
}

// write runs fn as one write. While a turn's journal is armed it joins the
// turn's transaction, opening it on the turn's first write, and a failed fn
// leaves none of its own changes in it. Otherwise fn commits on its own,
// attributed to op.
func (a *Adapter) write(ctx context.Context, op string, fn func(q querier) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tx == nil && a.armed != "" {
		// The turn's transaction lives until CommitTurn, ReleaseTurn or
		// Reconcile ends the turn, not as long as this one write's call:
		// database/sql rolls a transaction back when its BeginTx context
		// is cancelled.
		tx, err := a.begin(context.WithoutCancel(ctx), "turn:"+a.armed)
		if err != nil {
			return err
		}
		a.tx = tx
	}
	if a.tx != nil {
		if _, err := a.tx.ExecContext(ctx, "SAVEPOINT write"); err != nil {
			return fmt.Errorf("sqliteadapter: savepoint: %w", err)
		}
		if err := fn(a.tx); err != nil {
			// The undo must run even when ctx's cancellation failed fn;
			// otherwise the turn's transaction keeps fn's partial changes.
			for _, undo := range []string{"ROLLBACK TO write", "RELEASE write"} {
				if _, rerr := a.tx.ExecContext(context.WithoutCancel(ctx), undo); rerr != nil {
					return errors.Join(err, fmt.Errorf("sqliteadapter: roll back write: %w", rerr))
				}
			}
			return err
		}
		if _, err := a.tx.ExecContext(ctx, "RELEASE write"); err != nil {
			return fmt.Errorf("sqliteadapter: release savepoint: %w", err)
		}
		return nil
	}
	tx, err := a.begin(ctx, op)
	if err != nil {
		return err
	}
	a.standalone = tx
	err = fn(tx)
	a.standalone = nil
	if err != nil {
		return errors.Join(err, rollback(tx))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqliteadapter: commit %s: %w", op, err)
	}
	return nil
}

// begin opens a transaction whose writes are attributed to prov. The
// caller holds a.mu.
func (a *Adapter) begin(ctx context.Context, prov string) (*sql.Tx, error) {
	db, err := a.conn()
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: begin: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE store_state SET prov = ?", prov); err != nil {
		return nil, errors.Join(fmt.Errorf("sqliteadapter: set writer: %w", err), rollback(tx))
	}
	return tx, nil
}

func rollback(tx *sql.Tx) error {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("sqliteadapter: rollback: %w", err)
	}
	return nil
}

// ---------- Bootstrap ----------

// Init scaffolds the store directory: the directive files, the logs
// directory and, when there is none, the database with its schema, in WAL
// mode, stamped at the current home format. An existing database is left
// as it is.
func (a *Adapter) Init(ctx context.Context, opts memops.InitOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	logf := func(format string, args ...any) {
		if !opts.Quiet && opts.Logger != nil {
			opts.Logger(format, args...)
		}
	}
	for _, d := range []string{a.dir, a.logsDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("sqliteadapter: init: %w", err)
		}
	}
	seeded, err := directive.Seed(directive.Dir(a.dir))
	if err != nil {
		return fmt.Errorf("sqliteadapter: init: %w", err)
	}
	for _, p := range seeded {
		logf("init: wrote %s", p)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		db, err := openDB(a.dbPath(), true)
		if err != nil {
			return fmt.Errorf("sqliteadapter: init: %w", err)
		}
		a.db = db
	}
	var tables int
	if err := a.db.QueryRowContext(ctx, storeStateTables).Scan(&tables); err != nil {
		return fmt.Errorf("sqliteadapter: init: %w", err)
	}
	if tables > 0 {
		return nil
	}
	if _, err := a.db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
		return fmt.Errorf("sqliteadapter: init: journal mode: %w", err)
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqliteadapter: init: %w", err)
	}
	if _, err := tx.ExecContext(ctx, schema.SQL); err != nil {
		return errors.Join(fmt.Errorf("sqliteadapter: init: schema: %w", err), rollback(tx))
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO store_state (id, seq, prov, home_format, commit_day, derived_seq) VALUES (1, 0, 'init', ?, ?, 0)",
		version.CurrentHomeFormat, today()); err != nil {
		return errors.Join(fmt.Errorf("sqliteadapter: init: %w", err), rollback(tx))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqliteadapter: init: %w", err)
	}
	logf("init: created %s", a.dbPath())
	return nil
}

// Close abandons an open transaction, as a crash would, and closes the
// database.
func (a *Adapter) Close(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	var errs []error
	if a.tx != nil {
		errs = append(errs, rollback(a.tx))
		a.tx = nil
	}
	if a.standalone != nil {
		errs = append(errs, rollback(a.standalone))
		a.standalone = nil
	}
	if a.db != nil {
		errs = append(errs, a.db.Close())
		a.db = nil
	}
	return errors.Join(errs...)
}

// storeStateTables counts the store_state tables a database holds: one once
// Init has built the schema, none before.
const storeStateTables = "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'store_state'"

// HomeFormat reads the home-format revision the database holds. A store
// directory with no database, or a database with no store_state table (a
// first Init that failed before its schema committed), holds no store yet:
// found=false, no error.
func (a *Adapter) HomeFormat(ctx context.Context) (bool, int, error) {
	if _, err := os.Stat(a.dbPath()); errors.Is(err, fs.ErrNotExist) {
		return false, 0, nil
	}
	var format sql.NullInt64
	var tables int
	err := a.read(ctx, func(q querier) error {
		if err := q.QueryRowContext(ctx, storeStateTables).Scan(&tables); err != nil || tables == 0 {
			return err
		}
		return q.QueryRowContext(ctx, "SELECT home_format FROM store_state").Scan(&format)
	})
	if err == nil && tables == 0 {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("sqliteadapter: read home format: %w", err)
	}
	if !format.Valid {
		return false, 0, nil
	}
	if format.Int64 <= 0 {
		return false, 0, fmt.Errorf("sqliteadapter: read home format: %d is not a valid revision", format.Int64)
	}
	return true, int(format.Int64), nil
}

// archivePositionsFormat is the home-format revision that adds the archive
// entries' capture positions.
const archivePositionsFormat = 5

// addArchivePositions brings a store from before archivePositionsFormat to
// it: archive_entries and archive_entries_history gain the position columns,
// archive_entries_rewritten fires on them, and each existing entry's
// positions are filled with its thread's latest non-tombstone rows, which
// were what its archived content read as before. The fill rewrites every
// entry, so the next seal records its positions in history.
const addArchivePositions = `
ALTER TABLE archive_entries ADD COLUMN threads_hid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE archive_entries ADD COLUMN thread_meta_hid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE archive_entries ADD COLUMN excerpts_hid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE archive_entries_history ADD COLUMN threads_hid INTEGER;
ALTER TABLE archive_entries_history ADD COLUMN thread_meta_hid INTEGER;
ALTER TABLE archive_entries_history ADD COLUMN excerpts_hid INTEGER;
DROP TRIGGER archive_entries_rewritten;
CREATE TRIGGER archive_entries_rewritten AFTER UPDATE OF hash, record, threads_hid, thread_meta_hid, excerpts_hid ON archive_entries BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE archive_entries SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
UPDATE archive_entries SET
    threads_hid = (SELECT coalesce(max(hid), 0) FROM threads_history WHERE id = thr_id AND tombstone = 0),
    thread_meta_hid = (SELECT coalesce(max(hid), 0) FROM thread_meta_history WHERE id = thr_id AND tombstone = 0),
    excerpts_hid = (SELECT coalesce(max(hid), 0) FROM excerpts_history WHERE thread_id = thr_id AND tombstone = 0);
`

// StampHomeFormat records format as the home-format revision. Raising a
// store from below archivePositionsFormat adds the archive entries' capture
// positions in the same transaction.
func (a *Adapter) StampHomeFormat(ctx context.Context, format int) error {
	if format <= 0 {
		return fmt.Errorf("sqliteadapter: stamp home format: %d is not a valid revision", format)
	}
	err := a.write(ctx, "stamp-home-format", func(q querier) error {
		var onDisk int
		if err := q.QueryRowContext(ctx, "SELECT coalesce(home_format, 0) FROM store_state").Scan(&onDisk); err != nil {
			return err
		}
		if onDisk < archivePositionsFormat && format >= archivePositionsFormat {
			if _, err := q.ExecContext(ctx, addArchivePositions); err != nil {
				return fmt.Errorf("add archive positions: %w", err)
			}
		}
		_, err := q.ExecContext(ctx, "UPDATE store_state SET home_format = ?", format)
		return err
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: stamp home format: %w", err)
	}
	return nil
}

// ---------- shared helpers ----------

// today is the current day.
func today() int { return memops.DayIndexOf(clock.Timeline()) }

// now is the current instant as stored in records.
func now() string { return clock.Timeline().Format(time.RFC3339) }

func encode(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode: %w", err)
	}
	return string(b), nil
}

func decode[T any](s string) (T, error) {
	var v T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return v, fmt.Errorf("decode: %w", err)
	}
	return v, nil
}

// queryRecords returns the decoded record column of every row query
// returns.
func queryRecords[T any](ctx context.Context, q querier, query string, args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		v, err := decode[T](s)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// queryRecord returns the decoded record column of the one row query
// returns; found is false when there is none.
func queryRecord[T any](ctx context.Context, q querier, query string, args ...any) (v T, found bool, err error) {
	var s string
	err = q.QueryRowContext(ctx, query, args...).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return v, false, nil
	}
	if err != nil {
		return v, false, err
	}
	v, err = decode[T](s)
	return v, err == nil, err
}

// logStore writes one store.* event line.
func (a *Adapter) logStore(action string, fields ...string) error {
	return eventlog.Log(a.logsDir(), memops.LogCategoryStore, action, memops.StoreLogDetails(a.backend, fields...))
}
