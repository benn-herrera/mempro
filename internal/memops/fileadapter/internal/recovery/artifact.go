package recovery

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter/internal/store"
	"mempro/internal/opstate"
)

// Preserve+surface of journaled turn content (SOLUTION principle 7).
// The rolled-back turn's bytes are written to a human-readable artifact
// under recovery/ (opstate.WriteRecoveredJournal) and announced via the
// report and event log — NEVER replayed into canonical.

// preserveJournalContent writes the artifact for the scanned journal
// records and stamps the report.
//
// When there are NO well-formed records but the journal file still holds
// bytes, those bytes are torn/corrupt (every line failed to parse or the
// sole line was never newline-terminated). Rather than let phase 7
// truncate them away, the RAW journal is quarantined — "recovery never
// deletes" (package doc), and even a single fsync-unacked torn first
// append is cheap to keep. An absent or empty journal is a true no-op.
func preserveJournalContent(paths store.MemproPaths, rep *memops.RecoveryReport, turnID string, records []opstate.JournalRecord, q *quarantine) error {
	if len(records) == 0 {
		return quarantineTornJournal(paths, q)
	}
	if turnID == "" {
		turnID = records[0].Turn
	}
	dst, err := opstate.WriteRecoveredJournal(paths.RecoveryDir, turnID, records, store.WriteFileAtomic)
	if err != nil {
		return fmt.Errorf("recovery: %w", err)
	}
	rep.PreservedContentPath = dst
	rep.PreservedTurn = turnID
	logEvent(paths, memops.RecoveryJournalRecovered, memops.JournalRecoveredDetails(turnID, len(records), filepath.Base(dst)))
	return nil
}

// quarantineTornJournal moves the raw bytes of a torn/corrupt journal
// (no well-formed records, but content present) into quarantine before
// phase 7 truncates the live file, so no bytes are ever deleted. An
// absent or empty journal is a no-op. Uses q.snapshot: the live file
// stays in place for the truncate, and the quarantine copy is recorded
// in the report and the recovery.quarantined event like every other
// non-lossy action.
func quarantineTornJournal(paths store.MemproPaths, q *quarantine) error {
	info, err := os.Stat(paths.TurnJournal)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("recovery: stat torn journal: %w", err)
	}
	if info.Size() == 0 {
		return nil
	}
	rel, err := filepath.Rel(paths.Home, paths.TurnJournal)
	if err != nil {
		return fmt.Errorf("recovery: locate torn journal: %w", err)
	}
	if err := q.snapshot(filepath.ToSlash(rel)); err != nil {
		return fmt.Errorf("recovery: quarantine torn journal: %w", err)
	}
	return nil
}
