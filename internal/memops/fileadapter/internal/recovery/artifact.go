package recovery

import (
	"fmt"
	"path/filepath"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter/internal/store"
	"mempro/internal/opstate"
)

// Preserve+surface of journaled turn content.
// The rolled-back turn's bytes are written to a human-readable artifact
// under recovery/ (opstate.WriteRecoveredJournal) and announced via the
// report and event log — NEVER replayed into canonical.

// preserveJournalContent writes the artifact for the scanned journal
// records and stamps the report.
//
// When there are NO well-formed records but the journal file still holds
// bytes, those bytes are torn/corrupt (every line failed to parse or the
// sole line was never newline-terminated). Rather than let phase 7
// truncate them away, the RAW journal is copied to the recovery directory
// (opstate.PreserveTornJournal) and reported as recovery.journal-recovered,
// as under the SQLite backend. An absent or empty journal is a true no-op.
func preserveJournalContent(paths store.MemproPaths, rep *memops.RecoveryReport, turnID string, records []opstate.JournalRecord) error {
	if len(records) == 0 {
		dst, err := opstate.PreserveTornJournal(paths.RecoveryDir, paths.TurnJournal, store.WriteFileAtomic)
		if err != nil {
			return fmt.Errorf("recovery: %w", err)
		}
		if dst == "" {
			return nil
		}
		rep.PreservedContentPath = dst
		logEvent(paths, memops.RecoveryJournalRecovered, memops.JournalRecoveredDetails("-", 0, filepath.Base(dst)))
		return nil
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
