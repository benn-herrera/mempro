package memops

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
	LogCategorySystem      = "system"
	LogCategoryThread      = "thread"
	LogCategoryTopic       = "topic"
	LogCategoryWorkset     = "workset"
)
