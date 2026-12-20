package memops

import "errors"

// This file holds the domain types and sentinel errors for recoverable
// archival. They are part of the MemoryOps port's contract but are kept
// in their own file because they form a self-contained concern.
//
// Substrate-agnostic naming policy: an ArchiveEntry describes the archived
// thread, never where or how a backend keeps its bytes — the tokens a
// backend needs to locate and verify them stay in that backend's own
// archive record. The one substrate-leaking value permitted here is
// ArchiveResult.CommitHash, an opaque token the port never interprets.

// ArchiveEntry is the lookup record for a thread that has been moved off
// the active spine into deep-cold, recoverable storage.
//
// Entries are append-only forensic breadcrumbs. A recovered thread
// RETAINS its entry (RecoveredAt stamped) — the entry becomes a
// historical marker, not a "currently archived" claim.
type ArchiveEntry struct {
	// ThrID is the stable thread id (thr_<n>). IDs are permanent: recovery
	// reuses the same id, never mints a new one.
	ThrID string

	// ArchivedAt is the RFC3339 timestamp the thread was archived
	// (clock.Timeline, stamped by the adapter — the port carries no clock).
	ArchivedAt string

	// SpineSummary is a snapshot of the thread's spine summary at archival
	// time — a forensic + future-archive-recall hint. NOT a live recall
	// surface in v0.1.
	SpineSummary string

	// Anchors is a snapshot of the thread's anchors at archival time —
	// same forensic/hint role as SpineSummary. A snapshot, not the
	// evolving history_symbols.
	Anchors []string

	// Project is the thread's owning project id at archival time.
	Project string

	// RecoveredAt is the RFC3339 timestamp the thread was recovered, or
	// empty until recovered. Its presence flips the entry from a
	// "currently archived" record into a historical breadcrumb.
	RecoveredAt string
}

// ArchiveOutcome is the per-thread result of a batch archival, so a
// partial failure is visible to the caller. Exactly one of
// the success/skip/error states is meaningful per entry.
type ArchiveOutcome struct {
	ThrID string `json:"thr_id"`
	// Archived is true when the thread was archived in this batch.
	Archived bool `json:"archived"`
	// Skipped is true when the thread was not archived for a non-fatal
	// reason (e.g. no spine record to archive); Reason carries the detail.
	Skipped bool `json:"skipped,omitempty"`
	// Reason is a human-readable note for a skip or a per-thread soft
	// failure. Empty on a clean archive.
	Reason string `json:"reason,omitempty"`
}

// ArchiveResult is the aggregate outcome of one batch archival drain.
// Order-independent: outcomes are keyed by ThrID, not positional.
type ArchiveResult struct {
	// Outcomes is one entry per requested thread id.
	Outcomes []ArchiveOutcome `json:"outcomes"`
	// CommitHash is the deletion commit produced by the batch, or empty if
	// nothing was archived (no commit made).
	CommitHash string `json:"commit_hash,omitempty"`
}

var (
	// ErrArchiveEntryNotFound is returned when a recovery or lookup
	// targets a thread id that has no entry in the archive index.
	ErrArchiveEntryNotFound = errors.New("store: archive entry not found")
	// ErrArchiveIntegrity is returned when a recovered thread directory's
	// tree hash does not match the integrity token stored at archival
	// time — the recovery is aborted and no partial thread reaches the
	// spine (invariant 2).
	ErrArchiveIntegrity = errors.New("store: archive integrity check failed")
)
