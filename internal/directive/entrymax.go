package directive

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mempro/internal/memops"
)

// DefaultEntryMaxChars is the default for spine.entry-max-chars, used when
// the defaults file is missing or unparseable.
const DefaultEntryMaxChars = 200

// EntryMaxChars reads spine.entry-max-chars from the defaults file in dir.
// It falls back to DefaultEntryMaxChars on any failure — missing file,
// unreadable, missing key, malformed integer — and returns a finding the
// caller records as a warning.
//
// TODO(phase-2-yaml): replace line-grep with a proper directives
// loader once we have a YAML parser (or move directive params to TOML
// per the project's data-format preference).
func EntryMaxChars(dir string) (int, *memops.VerifyFinding) {
	loc := filepath.Join(DirName, DefaultsFile)
	f, err := os.Open(filepath.Join(dir, DefaultsFile))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return DefaultEntryMaxChars, &memops.VerifyFinding{
				Path: loc,
				Message: fmt.Sprintf("not found; falling back to default spine.entry-max-chars=%d",
					DefaultEntryMaxChars),
			}
		}
		return DefaultEntryMaxChars, &memops.VerifyFinding{
			Path:    loc,
			Message: fmt.Sprintf("open: %v; falling back to default spine.entry-max-chars=%d", err, DefaultEntryMaxChars),
		}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		const key = "spine.entry-max-chars:"
		if !strings.HasPrefix(line, key) {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(line, key))
		// Strip an optional trailing comment: "200  # default".
		if hash := strings.Index(raw, "#"); hash >= 0 {
			raw = strings.TrimSpace(raw[:hash])
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return DefaultEntryMaxChars, &memops.VerifyFinding{
				Path:    loc,
				Field:   "spine.entry-max-chars",
				Message: fmt.Sprintf("malformed value %q; falling back to default %d", raw, DefaultEntryMaxChars),
			}
		}
		return n, nil
	}
	if err := scanner.Err(); err != nil {
		return DefaultEntryMaxChars, &memops.VerifyFinding{
			Path:    loc,
			Message: fmt.Sprintf("scan: %v; falling back to default spine.entry-max-chars=%d", err, DefaultEntryMaxChars),
		}
	}
	return DefaultEntryMaxChars, &memops.VerifyFinding{
		Path:    loc,
		Field:   "spine.entry-max-chars",
		Message: fmt.Sprintf("key not present; falling back to default %d", DefaultEntryMaxChars),
	}
}
