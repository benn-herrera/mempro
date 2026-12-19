package memops

import "strings"

// Log-event categories for MemoryOps.Log.
//
// Categories are a finite, controlled vocabulary; actions trail off into
// a much longer tail and stay as free-form strings at the call site.
// On-the-wire spellings are a documented contract with log readers: a
// value never changes spelling.
const (
	LogCategoryArchive     = "archive"
	LogCategoryBarrier     = "barrier"
	LogCategoryConsolidate = "consolidate"
	LogCategoryDedup       = "dedup"
	LogCategoryFS          = "fs"
	LogCategoryModel       = "model"
	LogCategoryProject     = "project"
	LogCategoryRecall      = "recall"
	LogCategoryRecovery    = "recovery"
	LogCategoryRetire      = "retire"
	LogCategorySession     = "session"
	LogCategorySpine       = "spine"
	LogCategoryStaging     = "staging"
	LogCategoryStore       = "store"
	LogCategorySystem      = "system"
	LogCategoryThread      = "thread"
	LogCategoryTopic       = "topic"
	LogCategoryWorkset     = "workset"
)

// Actions of LogCategoryStore: the memory store's commit points. Every
// backend emits them with the same fields, so runs on two backends
// compare line for line.
const (
	StoreReconciled    = "reconciled"
	StoreTurnCommitted = "turn-committed"
	StoreTurnReleased  = "turn-released"
	StoreDaySealed     = "day-sealed"
	StoreConsolidated  = "consolidated"
	StoreCheckpoint    = "checkpoint"
)

// StoreLogDetails renders a store.* line's details: fields in order, then
// backend=<name> last, sanitized to one line.
func StoreLogDetails(backend string, fields ...string) string {
	last := "backend=" + backend
	if len(fields) == 0 {
		return SanitizeDetail(last)
	}
	return SanitizeDetail(strings.Join(fields, " ") + " " + last)
}
