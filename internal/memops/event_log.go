package memops

import (
	"fmt"
	"strings"
)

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

// Actions every backend logs outside LogCategoryStore, under the category
// each name's prefix gives, with details from the renderer below it.
const (
	ArchiveArchived          = "archived"
	ArchiveRecovered         = "recovered"
	ArchiveUnderDrain        = "under-drain"
	DedupPruned              = "pruned"
	ProjectCreated           = "created"
	RecoveryJournalRecovered = "journal-recovered"
)

// ArchivedDetails renders an archive.archived line: the thread, its
// project and its assembled body's size.
func ArchivedDetails(thr, project string, bodyBytes int) string {
	return fmt.Sprintf("thr=%s project=%s bytes=%d", thr, project, bodyBytes)
}

// RecoveredDetails renders an archive.recovered line.
func RecoveredDetails(thr, project string) string {
	return fmt.Sprintf("thr=%s project=%s", thr, project)
}

// UnderDrainDetails renders an archive.under-drain line: a drain under
// pressure that ran out of retired threads before the low-water mark.
func UnderDrainDetails(registry, wanted, archived int) string {
	return fmt.Sprintf("spine=%d low-water=%d wanted=%d archived=%d retired-exhausted",
		registry, ArchiveLowWater, wanted, archived)
}

// PrunedDetails renders a dedup.pruned line: the tracked files a day's
// retention removed from a thread, and their total size.
func PrunedDetails(thr string, files int, bytes int64) string {
	return fmt.Sprintf("thr=%s files=%d bytes=%d", thr, files, bytes)
}

// ProjectCreatedDetails renders a project.created line.
func ProjectCreatedDetails(id, name string) string {
	return "id=" + id + " name=" + name
}

// JournalRecoveredDetails renders a recovery.journal-recovered line: the
// torn turn, its journal record count and the artifact's file name.
func JournalRecoveredDetails(turn string, records int, artifact string) string {
	return fmt.Sprintf("turn=%s records=%d path=%s", turn, records, artifact)
}

// StoreLogDetails renders a store.* line's details: fields in order, then
// backend=<name> last, sanitized to one line.
func StoreLogDetails(backend string, fields ...string) string {
	last := "backend=" + backend
	if len(fields) == 0 {
		return SanitizeDetail(last)
	}
	return SanitizeDetail(strings.Join(fields, " ") + " " + last)
}
