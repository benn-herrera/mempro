package memops

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Pure record rules every backend applies the same way: id allocation,
// project resolution, body assembly, the restored thread and the day
// index. They take records and return records; storing them is the
// backend's job.

// DayIndexOf is the day a timestamp falls in: whole UTC calendar days
// since the Unix epoch. Only ordering and per-day equality are
// load-bearing.
func DayIndexOf(t time.Time) int {
	return int(t.UTC().Unix() / (24 * 60 * 60))
}

// DayStart is the inverse of DayIndexOf: the UTC start of that day.
func DayStart(day int) time.Time {
	return time.Unix(int64(day)*24*60*60, 0).UTC()
}

// NextThreadID returns the next available thr_<n> id for a registry in the
// given state — max(existing n) + 1 over the registry and the archive entries
// together, or "thr_1" if both are empty. Ids that do not match
// ThreadIDPattern are ignored when computing the maximum, so an older or
// hand-edited state never yields a colliding ID.
func NextThreadID(records []SpineRecord, archived []ArchiveEntry) string {
	max := 0
	for _, r := range records {
		if n, ok := parseSerialID(r.ID, "thr_"); ok && n > max {
			max = n
		}
	}
	for _, e := range archived {
		if n, ok := parseSerialID(e.ThrID, "thr_"); ok && n > max {
			max = n
		}
	}
	return "thr_" + strconv.Itoa(max+1)
}

// NextProjectID returns the next available prj_<n> id given the current set
// of project records — max(existing n) + 1, or "prj_1" if metas is empty.
// The reserved prj_default id is ignored when computing the maximum.
func NextProjectID(metas []ProjectMeta) string {
	max := 0
	for _, m := range metas {
		if n, ok := parseSerialID(m.ID, "prj_"); ok && n > max {
			max = n
		}
	}
	return "prj_" + strconv.Itoa(max+1)
}

// parseSerialID extracts the integer suffix of an id like "thr_<n>" or
// "prj_<n>". Returns (n, true) for valid forms with n >= 1; (0, false)
// otherwise.
func parseSerialID(id, prefix string) (int, bool) {
	rest, ok := strings.CutPrefix(id, prefix)
	if !ok || rest == "" {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

// DefaultProjectMeta is the default project's record when none is stored:
// the default project always exists.
func DefaultProjectMeta() ProjectMeta {
	return ProjectMeta{ID: DefaultProjectID, Name: "default"}
}

// ResolveProject resolves the active project from hints.Dir against the
// stored projects metas, sorted by ID: the project whose current_root_path
// is the directory (StepPathMatch); else a new project rooted there, named
// for the directory's base name and created at now (StepCreated, which the
// caller stores); else, with no directory, the default project
// (StepDefault). Nothing inside the directory is read, so a moved or copied
// directory is a new project.
func ResolveProject(hints BootstrapHints, metas []ProjectMeta, now string) (BootstrapResult, error) {
	if hints.Dir == "" {
		for _, m := range metas {
			if m.ID == DefaultProjectID {
				return BootstrapResult{Step: StepDefault, Project: m}, nil
			}
		}
		return BootstrapResult{Step: StepDefault, Project: DefaultProjectMeta()}, nil
	}
	if !filepath.IsAbs(hints.Dir) {
		return BootstrapResult{}, fmt.Errorf("bootstrap: project directory %q is not absolute", hints.Dir)
	}
	dir := filepath.Clean(hints.Dir)
	for _, m := range metas {
		if m.CurrentRootPath != "" && filepath.Clean(m.CurrentRootPath) == dir {
			return BootstrapResult{Step: StepPathMatch, Project: m}, nil
		}
	}
	name := filepath.Base(dir)
	if !ValidProjectName(name) {
		return BootstrapResult{}, fmt.Errorf("bootstrap: directory base name %q is not a valid project name", name)
	}
	return BootstrapResult{Step: StepCreated, Project: ProjectMeta{
		ID:               NextProjectID(metas),
		Name:             name,
		CurrentRootPath:  dir,
		Created:          now,
		LastActive:       now,
		ConventionsPaths: []string{},
		SymbolPatterns:   []ProjectPattern{},
		IgnoreSymbols:    []string{},
	}}, nil
}

// ThreadBody assembles a thread's body from walk, which yields the
// thread's assembly-window excerpts newest first. When byteBudget > 0 the
// walk stops once the accumulated size reaches the budget; byteBudget <= 0
// takes the whole window. The selected excerpts are joined oldest first
// with a blank line between and a final newline. A thread with no
// excerpts yields "".
func ThreadBody(walk func(yield func(ThreadExcerpt) bool) error, byteBudget int) (string, error) {
	var selected []string // newest first
	total := 0
	err := walk(func(e ThreadExcerpt) bool {
		text := e.TrimmedText()
		selected = append(selected, text)
		total += len(text)
		return byteBudget <= 0 || total < byteBudget
	})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.Grow(total + 2*len(selected))
	for i := len(selected) - 1; i >= 0; i-- {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(selected[i])
	}
	if b.Len() > 0 {
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// RestoredThread returns the registry record and metadata a thread
// restored from cold storage takes, from the metadata it was archived
// with: state wip, engaged and state-changed at now, the two agreeing.
//
// Both recency fields the decay scan reads are set so a restored thread
// does not decay again at once: LastEngaged is now, and LastEngagedTurn
// keeps the archived value, which a fresh session's lower turn number
// reads as "prior session". AnchorsProjectedAtTurn is TurnCount: the
// anchors are the projection as of the thread's last owned turn.
func RestoredThread(meta ThreadMeta, now string) (SpineRecord, ThreadMeta) {
	rec := SpineRecord{
		ID:                     meta.ID,
		Project:                meta.Project,
		Anchors:                meta.Anchors,
		Summary:                meta.Summary,
		Description:            meta.Description,
		State:                  ThreadWIP,
		Created:                meta.Created,
		LastEngaged:            now,
		StateChanged:           now,
		TurnCount:              meta.TurnCount,
		RecallFires:            meta.RecallFires,
		LastEngagedTurn:        meta.LastEngagedTurn,
		AnchorsProjectedAtTurn: meta.TurnCount,
	}
	meta.State = ThreadWIP
	meta.LastEngaged = now
	meta.StateChanged = now
	return rec, meta
}
