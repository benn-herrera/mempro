package memops

import (
	"encoding/json"
	"errors"
)

// ErrDayNotSealed is returned by DumpRecords for a day permanent history
// has not sealed.
var ErrDayNotSealed = errors.New("store: day is not sealed")

// SealedDay is one sealed day of permanent history (a DayIndexOf day) with
// the life events recorded with it.
type SealedDay struct {
	Day    int
	Events []LifecycleEvent
}

// The kinds and events of a LifecycleEvent.
const (
	LifecycleThread  = "thread"
	LifecycleProject = "project"

	LifecycleCreated  = "created"
	LifecycleRetired  = "retired"
	LifecycleArchived = "archived"
)

// LifecycleEvent is one life event of a thread or a project: Kind is
// LifecycleThread or LifecycleProject, Event LifecycleCreated,
// LifecycleRetired or LifecycleArchived, At its RFC3339 instant.
type LifecycleEvent struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Event string `json:"event"`
	At    string `json:"at"`
}

// The kinds of authoritative record DumpRecords yields.
const (
	StoreRecordThread       = "thread"
	StoreRecordThreadMeta   = "thread-meta"
	StoreRecordExcerpt      = "excerpt"
	StoreRecordProject      = "project"
	StoreRecordArchiveEntry = "archive-entry"
	StoreRecordDirective    = "directive"
)

// StoreRecordKinds returns the record kinds in the order DumpRecords yields
// them.
func StoreRecordKinds() []string {
	return []string{
		StoreRecordThread,
		StoreRecordThreadMeta,
		StoreRecordExcerpt,
		StoreRecordProject,
		StoreRecordArchiveEntry,
		StoreRecordDirective,
	}
}

// StoreRecord is one authoritative record. Key is the thread, project or
// archived thread's id; for an excerpt, the thread id and the turn number
// zero-padded to seven digits, joined by "/"; for a directive, its path
// under the directives directory. Record holds the record's JSON; an
// excerpt or a directive carries its bytes in Text instead.
type StoreRecord struct {
	Kind, Key string
	Record    json.RawMessage
	Text      string
}
