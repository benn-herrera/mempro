package eventlog

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
)

// Lifecycle kinds and events: the life events a day seal records from the
// event log.
const (
	LifecycleThread  = "thread"
	LifecycleProject = "project"

	LifecycleCreated  = "created"
	LifecycleRetired  = "retired"
	LifecycleArchived = "archived"
)

// Lifecycle is one life event an event-log line records.
type Lifecycle struct {
	Kind, ID, Event string
	At              time.Time
}

// LifecycleEvents returns, in log order, the life events the event logs in
// logsDir record for day (a memops.DayIndexOf day), read from the logs
// covering days day through through:
//
//	thread.created   → thread <id> created,   if it occurred on day
//	retire.complete  → thread <id> retired,   if it occurred on day
//	project.created  → project <id> created,  if it occurred on day
//	archive.archived → thread <id> archived,  at any time in the window
//
// Archival is logged by the seal of day, which runs on a later day, so it
// carries no day filter. A line naming no id is skipped. A log that cannot
// be read is skipped, its error returned with the others.
func LifecycleEvents(logsDir string, day, through int) ([]Lifecycle, []error) {
	lines, errs := readDayWindow(logsDir, day, max(day, through))
	var out []Lifecycle
	for _, ln := range lines {
		ts, event, details, ok := parseLine(ln)
		if !ok {
			continue
		}
		var ev Lifecycle
		switch event {
		case "thread.created":
			ev = Lifecycle{Kind: LifecycleThread, Event: LifecycleCreated, ID: firstField(details)}
		case "retire.complete":
			ev = Lifecycle{Kind: LifecycleThread, Event: LifecycleRetired, ID: fieldValue(details, "thr=")}
		case "project.created":
			ev = Lifecycle{Kind: LifecycleProject, Event: LifecycleCreated, ID: fieldValue(details, "id=")}
		case "archive.archived":
			ev = Lifecycle{Kind: LifecycleThread, Event: LifecycleArchived, ID: fieldValue(details, "thr=")}
		default:
			continue
		}
		if ev.Event != LifecycleArchived && memops.DayIndexOf(ts) != day {
			continue
		}
		if ev.ID == "" {
			continue
		}
		ev.At = ts
		out = append(out, ev)
	}
	return out, errs
}

// readDayWindow returns the tolerant-read lines of every event-log file
// covering days fromDay through toDay. A UTC day spans at most two local
// calendar dates (logs are named by the wall clock), so both candidates
// per day are read once each.
func readDayWindow(logsDir string, fromDay, toDay int) ([]string, []error) {
	loc := clock.Timeline().Location()
	seen := map[string]struct{}{}
	var out []string
	var errs []error
	for d := fromDay; d <= toDay; d++ {
		start := time.Unix(int64(d)*86400, 0)
		for _, inst := range []time.Time{start.In(loc), start.Add(24*time.Hour - time.Second).In(loc)} {
			name := dayFileName(inst)
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			lines, _, err := ReadLinesTolerant(filepath.Join(logsDir, name))
			if err != nil {
				errs = append(errs, fmt.Errorf("read %s: %w", DirName+"/"+name, err))
				continue
			}
			out = append(out, lines...)
		}
	}
	return out, errs
}

// parseLine splits an event-log line "<rfc3339> <cat>.<action> [details]".
func parseLine(line string) (ts time.Time, event, details string, ok bool) {
	parts := strings.SplitN(line, " ", 3)
	if len(parts) < 2 {
		return time.Time{}, "", "", false
	}
	t, err := time.Parse(time.RFC3339, parts[0])
	if err != nil {
		return time.Time{}, "", "", false
	}
	if len(parts) == 3 {
		details = parts[2]
	}
	return t, parts[1], details, true
}

// firstField returns the first whitespace-delimited token of details (the
// thread id leading a thread.created line).
func firstField(details string) string {
	if f := strings.Fields(details); len(f) > 0 {
		return f[0]
	}
	return ""
}

// fieldValue returns the value of the "prefix<value>" token in details
// (e.g. fieldValue("thr=thr_9 project=prj_1", "thr=") == "thr_9").
func fieldValue(details, prefix string) string {
	for _, f := range strings.Fields(details) {
		if v, ok := strings.CutPrefix(f, prefix); ok {
			return v
		}
	}
	return ""
}
