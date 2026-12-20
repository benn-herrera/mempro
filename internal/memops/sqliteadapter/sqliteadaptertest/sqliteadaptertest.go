// Package sqliteadaptertest is the SQLite backend's test support:
// operations on a store directory that tests need and the port does not
// offer.
package sqliteadaptertest

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	_ "modernc.org/sqlite"

	"mempro/internal/memops/sqliteadapter"
)

// CorruptArchivedBytes alters the archived bytes of threadID in the store
// directory dir, so that restoring the thread fails its integrity check.
// History is insert-only, so it inserts a newer copy of the thread's latest
// archived excerpt with its text changed; a restore reads that copy.
func CorruptArchivedBytes(dir, threadID string) error {
	db, err := sql.Open("sqlite", filepath.Join(dir, sqliteadapter.DBFile))
	if err != nil {
		return fmt.Errorf("sqliteadaptertest: %w", err)
	}
	res, err := db.Exec(`INSERT INTO excerpts_history (day, prov, thread_id, turn, text)
		SELECT day, 'sqliteadaptertest', thread_id, turn, text || ' (corrupted)' FROM excerpts_history
		WHERE thread_id = ? AND tombstone = 0 ORDER BY hid DESC LIMIT 1`, threadID)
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
