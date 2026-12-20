package opstate

import "path/filepath"

// The operational files and directories every backend keeps in the store
// directory home, beside its own storage.

// JournalPath is the turn journal.
func JournalPath(home string) string { return filepath.Join(home, "turn-journal.jsonl") }

// WorkingSetPath is the working-set record.
func WorkingSetPath(home string) string { return filepath.Join(home, "working-set.json") }

// RecoveryDir holds recovered-journal artifacts.
func RecoveryDir(home string) string { return filepath.Join(home, "recovery") }

// RecallCacheDir holds the recall stack's derived vector cache.
func RecallCacheDir(home string) string { return filepath.Join(home, ".recall-cache") }
