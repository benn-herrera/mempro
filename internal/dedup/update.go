package dedup

import (
	"fmt"
	"slices"
	"time"

	"mempro/internal/memops"
)

// TrackedWrite is one file a tracked-file update stores: the blob whose
// content id is Blob, or, when Blob is empty, the kept diff Diff.
type TrackedWrite struct {
	Blob string
	Diff DiffRef
	Data []byte
}

// TrackedUpdate is the outcome of one turn's file events on a thread's
// tracked files.
type TrackedUpdate struct {
	Entries []memops.TrackedFileEntry // input order, new paths appended
	Writes  []TrackedWrite            // in the order the events produce them
}

// UpdateTracked applies one turn's file events, in order, to a thread's
// tracked-file entries. turn is the owner excerpt number and at its header
// timestamp; prev reads the content of a content id the entries name,
// reporting found false for a content id not stored. entries is not
// modified.
//
// A path's first event creates its entry with no change. A later event
// whose content differs records a change from the previous content, with
// its diff written when Diff keeps it, and trims the changes to the
// LiveDiffWindow most recent. A previous content that no earlier event of
// this update wrote and prev does not find records the change with no
// diff; an error from prev fails the update. Every event writes its
// content's blob and sets the entry's current id, size, turn and at.
func UpdateTracked(entries []memops.TrackedFileEntry, events []memops.FileEvent, turn int, at time.Time, prev func(id string) (data []byte, found bool, err error)) (TrackedUpdate, error) {
	out := TrackedUpdate{Entries: slices.Clone(entries)}
	byPath := make(map[string]int, len(out.Entries))
	for i, e := range out.Entries {
		byPath[e.Path] = i
	}
	// Content an earlier event wrote is read from here, not through prev:
	// its blob is not stored until the caller applies Writes.
	written := make(map[string]string)
	for _, ev := range events {
		id := ContentID([]byte(ev.Content))
		i, ok := byPath[ev.Path]
		if !ok {
			i = len(out.Entries)
			byPath[ev.Path] = i
			out.Entries = append(out.Entries, memops.TrackedFileEntry{Path: ev.Path})
		}
		e := &out.Entries[i]
		if ok && e.ID != id {
			var diff string
			var kept bool
			if old, ok := written[e.ID]; ok {
				diff, kept = Diff(old, ev.Content)
			} else {
				old, found, err := prev(e.ID)
				if err != nil {
					return TrackedUpdate{}, fmt.Errorf("previous content of %s: %w", ev.Path, err)
				}
				if found {
					diff, kept = Diff(string(old), ev.Content)
				}
			}
			if kept {
				out.Writes = append(out.Writes, TrackedWrite{Diff: DiffRef{e.ID, id}, Data: []byte(diff)})
			}
			// Clip so the append never writes into the caller's backing array.
			e.Changes = append(slices.Clip(e.Changes), memops.TrackedFileChange{Turn: turn, At: at, From: e.ID, To: id, Diff: kept, Size: len(diff)})
			e.Changes = e.Changes[max(0, len(e.Changes)-LiveDiffWindow):]
		}
		out.Writes = append(out.Writes, TrackedWrite{Blob: id, Data: []byte(ev.Content)})
		written[id] = ev.Content
		e.ID, e.Size, e.Turn, e.At = id, len(ev.Content), turn, at
	}
	return out, nil
}
