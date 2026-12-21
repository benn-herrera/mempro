// Package sqliteadaptertest is the SQLite backend's test support:
// operations on a store directory that tests need and the port does not
// offer.
package sqliteadaptertest

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"mempro/internal/memops/sqliteadapter"
)

// DBPath is the path of the store's database file in dir.
func DBPath(dir string) string { return filepath.Join(dir, sqliteadapter.DBFile) }

// DBPresent reports whether dir holds the store's database file.
func DBPresent(dir string) (bool, error) {
	info, err := os.Stat(filepath.Join(dir, sqliteadapter.DBFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("sqliteadaptertest: stat database: %w", err)
	}
	return info.Mode().IsRegular(), nil
}

// CorruptDatabase writes bytes that are not a SQLite database over the
// store's database file in dir, so the store cannot be opened.
func CorruptDatabase(dir string) error {
	if err := os.WriteFile(filepath.Join(dir, sqliteadapter.DBFile), []byte("not a sqlite database\n"), 0o644); err != nil {
		return fmt.Errorf("sqliteadaptertest: corrupt database: %w", err)
	}
	return nil
}

// CorruptTrackedIndex overwrites every tracked-file record of threadID in
// the store directory dir with text that does not parse, and adds one such
// record, so the thread's index is corrupt even where it held none.
func CorruptTrackedIndex(dir, threadID string) error {
	return withDB(dir, "corrupt tracked index of "+threadID, func(db *sql.DB) error {
		if _, err := db.Exec("UPDATE tracked_files SET record = '{not json' WHERE thread_id = ?", threadID); err != nil {
			return err
		}
		_, err := db.Exec("INSERT OR REPLACE INTO tracked_files (thread_id, path, record) VALUES (?, 'corrupt', '{not json')", threadID)
		return err
	})
}

// CorruptTrackedContent overwrites the stored bytes of threadID's tracked
// content whose content id is id, so they no longer hash to it.
func CorruptTrackedContent(dir, threadID, id string) error {
	return execRows(dir, "corrupt tracked content "+id,
		"UPDATE tracked_content SET data = CAST('corrupt' AS BLOB) WHERE thread_id = ? AND id = ?", threadID, id)
}

// CorruptSymbolIndex overwrites every symbol index record in the store
// directory dir with text that does not parse, and adds one such record,
// so the index is corrupt even where it held none.
func CorruptSymbolIndex(dir string) error {
	return withDB(dir, "corrupt symbol index", func(db *sql.DB) error {
		if _, err := db.Exec("UPDATE symbols SET record = 'garbage'"); err != nil {
			return err
		}
		_, err := db.Exec("INSERT OR REPLACE INTO symbols (symbol, record) VALUES ('garbage', 'garbage')")
		return err
	})
}

// RemoveThreadMeta deletes threadID's metadata and excerpt rows and keeps
// its registry record: the drift state a store is in when the thread's
// content is lost.
func RemoveThreadMeta(dir, threadID string) error {
	if err := execRows(dir, "remove thread metadata of "+threadID,
		"DELETE FROM thread_meta WHERE id = ?", threadID); err != nil {
		return err
	}
	return withDB(dir, "remove excerpts of "+threadID, func(db *sql.DB) error {
		_, err := db.Exec("DELETE FROM excerpts WHERE thread_id = ?", threadID)
		return err
	})
}

// IndexedSymbols returns the symbols the store's symbol index holds, in
// symbol order.
func IndexedSymbols(dir string) ([]string, error) {
	var symbols []string
	err := withDB(dir, "read symbol index", func(db *sql.DB) error {
		rows, err := db.Query("SELECT symbol FROM symbols ORDER BY symbol")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return err
			}
			symbols = append(symbols, s)
		}
		return rows.Err()
	})
	return symbols, err
}

// SetHomeFormat writes n as the home-format revision of the store in dir.
func SetHomeFormat(dir string, n int) error {
	return execRows(dir, fmt.Sprintf("set home format %d", n), "UPDATE store_state SET home_format = ?", n)
}

// execRows runs query on the store's database in dir and fails, naming
// what, when it changes no row.
func execRows(dir, what, query string, args ...any) error {
	return withDB(dir, what, func(db *sql.DB) error {
		res, err := db.Exec(query, args...)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err == nil && n == 0 {
			err = errors.New("no row changed")
		}
		return err
	})
}

// withDB runs fn on its own connection to the store's database in dir.
func withDB(dir, what string, fn func(db *sql.DB) error) error {
	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		return fmt.Errorf("sqliteadaptertest: %w", err)
	}
	if err := errors.Join(fn(db), db.Close()); err != nil {
		return fmt.Errorf("sqliteadaptertest: %s: %w", what, err)
	}
	return nil
}

// CorruptArchivedBytes alters the archived bytes of threadID in the store
// directory dir, so that restoring the thread fails its integrity check.
// It changes in place the text of the latest archived excerpt row the
// thread's archive entry covers. History is insert-only, so it first drops
// the store's excerpts_history_insert_only_update trigger; the store keeps
// no such guard afterwards.
func CorruptArchivedBytes(dir, threadID string) error {
	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		return fmt.Errorf("sqliteadaptertest: %w", err)
	}
	_, err = db.Exec("DROP TRIGGER excerpts_history_insert_only_update")
	var res sql.Result
	if err == nil {
		res, err = db.Exec(`UPDATE excerpts_history SET text = text || ' (corrupted)'
			WHERE hid = (SELECT max(h.hid) FROM excerpts_history h JOIN archive_entries e ON e.thr_id = h.thread_id
				WHERE h.thread_id = ? AND h.tombstone = 0 AND h.hid <= e.excerpts_hid)`, threadID)
	}
	if err == nil {
		var n int64
		if n, err = res.RowsAffected(); err == nil && n == 0 {
			err = fmt.Errorf("%s has no archived excerpt", threadID)
		}
	}
	if err != nil {
		return errors.Join(fmt.Errorf("sqliteadaptertest: corrupt %s: %w", threadID, err), db.Close())
	}
	return db.Close()
}
