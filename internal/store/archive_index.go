package store

import (
	"errors"
	"fmt"
	"os"

	"mempro/internal/memops"
)

// Archive index store ops. The archive index is canonical, one
// ArchiveIndexRecord per line, sorted by thr_id for line-grain diffs. It is never a derived file and is never
// rewritten on recovery except to stamp RecoveredAt.
//
// The deletion commit named by each entry is the canonical store; this
// index is the lookup. Losing the index never loses the data — the
// commit stays reachable by git history.

// ArchiveIndexRecord is one line of archive/index.jsonl: the port's
// memops.ArchiveEntry fields plus the git recovery tokens that locate and
// verify the archived thread's bytes. Field order and JSON keys are the
// file's on-disk form.
type ArchiveIndexRecord struct {
	ThrID string `json:"thr_id"`

	// CommitHash is the hash of the deletion commit — the commit that
	// staged the thread directory's removal from the worktree. The
	// thread's bytes live in this commit's PARENT tree (the deletion
	// commit's own tree no longer contains the directory); recovery reads
	// the parent. Empty until the batch's stamp step lands.
	CommitHash string `json:"commit_hash"`

	// ParentCommitHash is the hash of the deletion commit's parent — the
	// CAPTURE commit, whose tree still holds the thread directory's
	// bytes. Recovery restores the subtree from THIS commit directly,
	// rather than walking CommitHash's parent at recovery time: a merge
	// commit has multiple parents, and the first parent could pick the
	// wrong lineage. Empty on an entry written before this field existed;
	// recovery then falls back to walking CommitHash's first parent.
	ParentCommitHash string `json:"parent_commit_hash,omitempty"`

	// TreeHash is the hash of the thread directory's subtree in the
	// capture commit — the integrity token. Recovery re-hashes the
	// restored directory and aborts on mismatch, so a partially-recovered
	// thread never reaches the spine. Empty for a thread archived with no
	// directory (a drift record).
	TreeHash string `json:"tree_hash"`

	ArchivedAt string `json:"archived_at"`

	// OriginalPath is the repo-relative directory the thread occupied
	// (e.g. "threads/thr_7"). Recovery restores the subtree here.
	OriginalPath string `json:"original_path"`

	SpineSummary string   `json:"spine_summary"`
	Anchors      []string `json:"anchors"`
	Project      string   `json:"project"`
	RecoveredAt  string   `json:"recovered_at,omitempty"`
}

// Entry returns the record's port view.
func (r ArchiveIndexRecord) Entry() memops.ArchiveEntry {
	return memops.ArchiveEntry{
		ThrID:        r.ThrID,
		ArchivedAt:   r.ArchivedAt,
		RecoveredAt:  r.RecoveredAt,
		Project:      r.Project,
		SpineSummary: r.SpineSummary,
		Anchors:      r.Anchors,
	}
}

// LoadArchiveIndex reads the archive index. A missing file is treated as
// an empty index (the canonical "nothing archived yet" state, matching
// ReadSpine's missing-file semantics). Entries are returned in file order
// (which is sorted by thr_id, since every write goes through
// WriteJSONL's sort).
func LoadArchiveIndex(paths MemproPaths) ([]ArchiveIndexRecord, error) {
	records, err := ReadJSONL[ArchiveIndexRecord](paths.ArchiveIndex)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load archive index: %w", err)
	}
	return records, nil
}

// AppendArchiveEntries merges entries into the archive index and rewrites
// it sorted by thr_id, atomically (temp+rename via WriteJSONL). An entry
// whose ThrID already exists replaces the existing one — recovery stamps
// RecoveredAt by re-appending the same id, and an archival of an id that
// was previously recovered legitimately supersedes the old breadcrumb.
// A no-op (empty entries) makes no write.
func AppendArchiveEntries(paths MemproPaths, entries []ArchiveIndexRecord) error {
	if len(entries) == 0 {
		return nil
	}
	existing, err := LoadArchiveIndex(paths)
	if err != nil {
		return fmt.Errorf("append archive entries: %w", err)
	}
	byID := make(map[string]ArchiveIndexRecord, len(existing)+len(entries))
	for _, e := range existing {
		byID[e.ThrID] = e
	}
	for _, e := range entries {
		byID[e.ThrID] = e
	}
	merged := make([]ArchiveIndexRecord, 0, len(byID))
	for _, e := range byID {
		merged = append(merged, e)
	}
	if err := WriteJSONL(paths.ArchiveIndex, merged, func(e ArchiveIndexRecord) string { return e.ThrID }); err != nil {
		return fmt.Errorf("append archive entries: %w", err)
	}
	return nil
}

// FindArchiveEntry returns the archive entry for thrID. The second return
// is false when no such entry exists (the not-found signal — callers map
// it to memops.ErrArchiveEntryNotFound at the port boundary). Errors only
// on read failures.
func FindArchiveEntry(paths MemproPaths, thrID string) (ArchiveIndexRecord, bool, error) {
	records, err := LoadArchiveIndex(paths)
	if err != nil {
		return ArchiveIndexRecord{}, false, fmt.Errorf("find archive entry: %w", err)
	}
	for i := range records {
		if records[i].ThrID == thrID {
			return records[i], true, nil
		}
	}
	return ArchiveIndexRecord{}, false, nil
}
