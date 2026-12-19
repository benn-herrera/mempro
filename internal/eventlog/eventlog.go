// Package eventlog appends events to the daily-rotated plain-text event
// log under <Home>/logs/YYYY-MM-DD.log.
//
// Each line has the shape:
//
//	<RFC3339-timestamp> <category>.<action> <free-form-details>
//
// The package is intentionally small: open-append-close per line,
// guarded by a process-wide mutex. The day's file is created on demand.
// Concurrency is a single-process v0.1 concern; performance is a
// non-goal — write volume is dominated by user-paced turn events.
package eventlog

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"mempro/internal/clock"
)

// DirName is the event log's directory under the store directory.
const DirName = "logs"

// Dir returns the event log's directory under the store directory home.
func Dir(home string) string {
	return filepath.Join(home, DirName)
}

// writeMu serializes the open-append-close cycle so concurrent writers
// from the same process do not interleave their bytes mid-line.
var writeMu sync.Mutex

// Log appends one event line to <logsDir>/<YYYY-MM-DD>.log.
//
// Creates the day's file (and the logs directory) if missing. category
// and action are joined with "." into the event name; details is
// free-form. category and action must be non-empty and contain no
// whitespace; details may be empty (the line still gets a trailing
// space-then-newline).
func Log(logsDir, category, action, details string) error {
	if category == "" || action == "" {
		return fmt.Errorf("eventlog: category and action are required")
	}
	if containsSpace(category) || containsSpace(action) {
		return fmt.Errorf("eventlog: category/action must not contain whitespace")
	}
	if logsDir == "" {
		return fmt.Errorf("eventlog: logs directory is empty")
	}

	now := clock.Timeline()
	line := fmt.Sprintf("%s %s.%s %s\n",
		now.Format(time.RFC3339),
		category, action,
		details,
	)

	dayPath := filepath.Join(logsDir, dayFileName(now))

	writeMu.Lock()
	defer writeMu.Unlock()

	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		return fmt.Errorf("eventlog: mkdir %s: %w", logsDir, err)
	}
	f, err := os.OpenFile(dayPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("eventlog: open %s: %w", dayPath, err)
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		return fmt.Errorf("eventlog: write %s: %w", dayPath, err)
	}
	return nil
}

// dayFileName is the daily-rotation file name for an instant — the one
// place the YYYY-MM-DD.log convention lives.
func dayFileName(at time.Time) string {
	return at.Format("2006-01-02") + ".log"
}

// DayLogRel returns the repo-relative (slash) path of the event-log file
// an append at instant `at` lands in — the seam the file adapter's
// scoped per-turn staging uses to record which log
// file a turn's event lines touched. Same naming source as Log itself,
// so the recorded path cannot drift from the written one.
func DayLogRel(at time.Time) string {
	return DirName + "/" + dayFileName(at)
}

// LogContextModified emits the per-delta pipeline's logging step. source
// is one of the delta source names ("user.prompt", "model.response",
// "tool.result", "thread.fetched", ...); byteSize is the delta size in
// bytes.
func LogContextModified(logsDir, source string, byteSize int) error {
	return Log(logsDir, "context", "modified", fmt.Sprintf("source=%s bytes=%d", source, byteSize))
}

func containsSpace(s string) bool {
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return true
		}
	}
	return false
}
