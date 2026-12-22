// Package verify holds the record-level structural checks of
// `mempro verify`: pure functions over SpineRecord and ProjectMeta
// values. Walking a store's files is the backend's job.
package verify

import (
	"fmt"
	"time"

	"mempro/internal/memops"
)

// CheckSpine validates each thread registry record against the record's
// hard limits and accumulates Findings on report. entryMax is the
// spine.entry-max-chars limit on a summary; knownProjects holds the ids of
// the projects that have a meta.
func CheckSpine(report *memops.VerifyReport, spine []memops.SpineRecord, entryMax int, knownProjects map[string]bool) {
	seenIDs := make(map[string]int, len(spine)) // id → first line where seen
	for i, rec := range spine {
		loc := fmt.Sprintf("registry[%d]", i+1)

		// id: regex + global uniqueness.
		switch {
		case rec.ID == "":
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id", Message: "id is empty"})
		case !memops.ThreadIDPattern.MatchString(rec.ID):
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id",
				Message: fmt.Sprintf("id %q does not match %s", rec.ID, memops.ThreadIDPattern.String())})
		default:
			if first, dup := seenIDs[rec.ID]; dup {
				report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id",
					Message: fmt.Sprintf("duplicate id %q (also at registry[%d])", rec.ID, first)})
			} else {
				seenIDs[rec.ID] = i + 1
			}
		}

		// project: regex + cross-ref. "prj_default" is reserved and
		// exempt from the strict /^prj_\d+$/ pattern.
		switch {
		case rec.Project == "":
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "project", Message: "project is empty"})
		case rec.Project == memops.DefaultProjectID:
			// reserved; always valid as a reference.
		case !memops.ProjectIDPattern.MatchString(rec.Project):
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "project",
				Message: fmt.Sprintf("project %q does not match %s", rec.Project, memops.ProjectIDPattern.String())})
		case !knownProjects[rec.Project]:
			// Mirror index.BuildDigests policy: missing project metadata is a warning, not an error.
			report.Warnings = append(report.Warnings, memops.VerifyFinding{Path: loc, Field: "project",
				Message: fmt.Sprintf("missing project metadata for %s; using default display_name", rec.Project)})
		}

		// anchors cardinality. The 4-floor is deleted (anchor-lifecycle):
		// anchors are a [derived] projection in range 0..AnchorProjectionMax.
		// 0 is legal (a vague-start thread); only an over-ceiling count is a
		// violation (the projection owns the bound — an over count signals a
		// substrate bug, not a model contract breach).
		if len(rec.Anchors) > memops.AnchorProjectionMax {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "anchors",
				Message: fmt.Sprintf("anchors length %d > %d", len(rec.Anchors), memops.AnchorProjectionMax)})
		}

		// anchor length + duplicates.
		seenAnchors := make(map[string]struct{}, len(rec.Anchors))
		for _, a := range rec.Anchors {
			if !memops.AnchorLengthInBounds(a) {
				report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "anchors",
					Message: fmt.Sprintf("anchor %q length %d outside [%d,%d]", a, len(a), memops.AnchorMinBytes, memops.AnchorMaxBytes)})
			}
			if _, dup := seenAnchors[a]; dup {
				report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "anchors",
					Message: fmt.Sprintf("duplicate anchor %q within record", a)})
			}
			seenAnchors[a] = struct{}{}
		}
		// TODO(phase-2-anchors): category-aware normalization validation
		// (identifier preserves case; entity is lowercase + hyphenated;
		// tag has leading '#' stripped) — requires per-project pattern
		// info + symbol-source tracking we don't yet have.

		// summary length.
		if len(rec.Summary) > entryMax {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "summary",
				Message: fmt.Sprintf("summary length %d > spine.entry-max-chars %d", len(rec.Summary), entryMax)})
		}

		// state enum.
		if !validThreadState(rec.State) {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "state",
				Message: fmt.Sprintf("state %q is not a valid ThreadState", rec.State)})
		}

		// timestamps: parseable + ordered. state_changed is parse-only;
		// no ordering constraint is specified relative to the others.
		created, ok1 := parseRFC3339(rec.Created, loc, "created", report)
		lastEng, ok2 := parseRFC3339(rec.LastEngaged, loc, "last_engaged", report)
		_, _ = parseRFC3339(rec.StateChanged, loc, "state_changed", report)
		if ok1 && ok2 && created.After(lastEng) {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "created",
				Message: fmt.Sprintf("created %s after last_engaged %s", rec.Created, rec.LastEngaged)})
		}

		// non-negative counters.
		if rec.TurnCount < 0 {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "turn_count",
				Message: fmt.Sprintf("turn_count %d < 0", rec.TurnCount)})
		}
		if rec.RecallFires < 0 {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "recall_fires",
				Message: fmt.Sprintf("recall_fires %d < 0", rec.RecallFires)})
		}
	}
}

// CheckProjectMeta validates the meta stored in project directory dirName
// and accumulates Findings on report at location loc.
func CheckProjectMeta(report *memops.VerifyReport, loc, dirName string, meta memops.ProjectMeta) {
	// id: regex (or reserved handle) + matches directory name.
	switch {
	case meta.ID == "":
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id", Message: "id is empty"})
	case !IsProjectDirName(meta.ID):
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id",
			Message: fmt.Sprintf("id %q does not match %s and is not prj_default", meta.ID, memops.ProjectIDPattern.String())})
	case meta.ID != dirName:
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "id",
			Message: fmt.Sprintf("id %q does not match directory name %q", meta.ID, dirName)})
	}

	if !memops.ValidProjectName(meta.Name) {
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "name",
			Message: fmt.Sprintf("name %q is not a valid project name", meta.Name)})
	}

	// current_root_path: must be present. We do not check disk existence:
	// a moved directory is a new project, not a broken one. prj_default
	// carries an empty path by reservation; allow that special case.
	if meta.CurrentRootPath == "" && meta.ID != memops.DefaultProjectID {
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "current_root_path",
			Message: "current_root_path is empty"})
	}

	// Timestamps.
	created, ok1 := parseRFC3339(meta.Created, loc, "created", report)
	lastActive, ok2 := parseRFC3339(meta.LastActive, loc, "last_active", report)
	if ok1 && ok2 && created.After(lastActive) {
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "created",
			Message: fmt.Sprintf("created %s after last_active %s", meta.Created, meta.LastActive)})
	}

	// thread_count non-negative.
	if meta.ThreadCount < 0 {
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: "thread_count",
			Message: fmt.Sprintf("thread_count %d < 0", meta.ThreadCount)})
	}
}

// parseRFC3339 wraps time.Parse and emits a Finding on failure. Returns
// the parsed time and a bool indicating whether parsing succeeded.
// parseRFC3339 reports nothing if the value parses cleanly.
func parseRFC3339(v, loc, field string, report *memops.VerifyReport) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		report.Errors = append(report.Errors, memops.VerifyFinding{Path: loc, Field: field,
			Message: fmt.Sprintf("%s %q is not RFC3339: %v", field, v, err)})
		return time.Time{}, false
	}
	return t, true
}

// validThreadState reports whether s is one of the thread-state enum values.
func validThreadState(s memops.ThreadState) bool {
	switch s {
	case memops.ThreadActive, memops.ThreadPaused, memops.ThreadBlocked,
		memops.ThreadWIP, memops.ThreadResolved, memops.ThreadDecided,
		memops.ThreadAbandoned:
		return true
	}
	return false
}

// IsProjectDirName reports whether name is a recognized project id:
// /^prj_\d+$/ or the reserved "prj_default" handle.
func IsProjectDirName(name string) bool {
	return name == memops.DefaultProjectID || memops.ProjectIDPattern.MatchString(name)
}
