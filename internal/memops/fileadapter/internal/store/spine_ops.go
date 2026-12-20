package store

import (
	"fmt"
	"sort"

	"mempro/internal/memops"
)

// AppendSpineRecord adds a new memops.SpineRecord to the spine.jsonl file. Atomic:
// the file is read, the new record is added in memory, and the full set is
// rewritten via WriteSpine (temp+rename). Returns memops.ErrDuplicateThreadID if a
// record with the same id is already present.
func AppendSpineRecord(paths MemproPaths, rec memops.SpineRecord) error {
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return fmt.Errorf("append spine record: %w", err)
	}
	for i := range records {
		if records[i].ID == rec.ID {
			return fmt.Errorf("append spine record %s: %w", rec.ID, memops.ErrDuplicateThreadID)
		}
	}
	records = append(records, rec)
	if err := WriteSpine(paths.Spine, records); err != nil {
		return fmt.Errorf("append spine record: %w", err)
	}
	return nil
}

// UpdateSpineRecord replaces the existing record whose id matches rec.ID.
// Returns memops.ErrThreadNotFound if no such record exists. Atomic.
func UpdateSpineRecord(paths MemproPaths, rec memops.SpineRecord) error {
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return fmt.Errorf("update spine record: %w", err)
	}
	idx := -1
	for i := range records {
		if records[i].ID == rec.ID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("update spine record %s: %w", rec.ID, memops.ErrThreadNotFound)
	}
	records[idx] = rec
	if err := WriteSpine(paths.Spine, records); err != nil {
		return fmt.Errorf("update spine record: %w", err)
	}
	return nil
}

// RemoveSpineRecord deletes the record whose id matches the given id,
// rewriting spine.jsonl with the remaining records (order preserved).
// Returns memops.ErrThreadNotFound if no such record exists. Atomic.
func RemoveSpineRecord(paths MemproPaths, id string) error {
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return fmt.Errorf("remove spine record: %w", err)
	}
	out := make([]memops.SpineRecord, 0, len(records))
	for i := range records {
		if records[i].ID == id {
			continue
		}
		out = append(out, records[i])
	}
	if len(out) == len(records) {
		return fmt.Errorf("remove spine record %s: %w", id, memops.ErrThreadNotFound)
	}
	if err := WriteSpine(paths.Spine, out); err != nil {
		return fmt.Errorf("remove spine record: %w", err)
	}
	return nil
}

// RemoveSpineRecords deletes every record whose id is in ids, rewriting
// spine.jsonl ONCE with the remaining records (order preserved). This is
// the batch counterpart to RemoveSpineRecord: a drain that archives K
// threads pays one read + one filtered WriteSpine instead of K full
// rewrites. An empty ids set is a no-op (no
// write). Ids not present in the spine are silently ignored — the batch
// archival path reports per-thread "no spine record" outcomes itself, so
// this op never fails on a missing id (unlike single-id RemoveSpineRecord,
// which is kept for the CLI/wrapper path and still returns
// memops.ErrThreadNotFound). Atomic.
func RemoveSpineRecords(paths MemproPaths, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return fmt.Errorf("remove spine records: %w", err)
	}
	out := make([]memops.SpineRecord, 0, len(records))
	for i := range records {
		if _, ok := drop[records[i].ID]; ok {
			continue
		}
		out = append(out, records[i])
	}
	if len(out) == len(records) {
		return nil // nothing matched; no rewrite needed
	}
	if err := WriteSpine(paths.Spine, out); err != nil {
		return fmt.Errorf("remove spine records: %w", err)
	}
	return nil
}

// FindSpineRecord returns the spine record with the given id. The second
// return is false if no such record exists. Errors only on read failures.
func FindSpineRecord(paths MemproPaths, id string) (memops.SpineRecord, bool, error) {
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return memops.SpineRecord{}, false, fmt.Errorf("find spine record: %w", err)
	}
	for i := range records {
		if records[i].ID == id {
			return records[i], true, nil
		}
	}
	return memops.SpineRecord{}, false, nil
}

// SpineRecordsByProject returns all records whose Project field matches the
// given project id, sorted by ID ascending.
func SpineRecordsByProject(paths MemproPaths, projectID string) ([]memops.SpineRecord, error) {
	records, err := ReadSpine(paths.Spine)
	if err != nil {
		return nil, fmt.Errorf("spine records by project: %w", err)
	}
	out := make([]memops.SpineRecord, 0)
	for i := range records {
		if records[i].Project == projectID {
			out = append(out, records[i])
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// NextThreadID is memops.NextThreadID.
func NextThreadID(records []memops.SpineRecord) string {
	return memops.NextThreadID(records)
}
