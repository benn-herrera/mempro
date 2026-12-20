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
