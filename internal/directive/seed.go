package directive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Seed installs the directive files a new store starts with in dir: the
// install-shipped defaults file, rewritten on every call to match the
// binary, and the user file, written only when missing because it holds
// the user's own directives. It returns the paths it wrote.
func Seed(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("seed directives: %w", err)
	}
	defaults := filepath.Join(dir, DefaultsFile)
	if err := os.WriteFile(defaults, []byte(DefaultsTemplate), 0o644); err != nil {
		return nil, fmt.Errorf("seed directives: %w", err)
	}
	written := []string{defaults}
	user := filepath.Join(dir, UserFile)
	f, err := os.OpenFile(user, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, os.ErrExist) {
		return written, nil
	}
	if err != nil {
		return written, fmt.Errorf("seed directives: %w", err)
	}
	if _, err := f.WriteString(UserTemplate); err != nil {
		f.Close()
		return written, fmt.Errorf("seed directives: %w", err)
	}
	if err := f.Close(); err != nil {
		return written, fmt.Errorf("seed directives: %w", err)
	}
	return append(written, user), nil
}

// DefaultsTemplate is the defaults file's content. Its body is empty, with
// nothing after the closing delimiter's newline: any body, a blank line
// included, would add a section to the directives slot of every composed
// request.
const DefaultsTemplate = `---
scope: defaults
project: null
parameters: {}
last_modified: 2026-05-09T04:08:00-07:00
modification_source: install
---
`

// UserTemplate is the user file's content when a store is created; its
// body is empty for the same reason as DefaultsTemplate's.
const UserTemplate = `---
scope: user
project: null
parameters: {}
last_modified: 2026-05-09T04:08:00-07:00
modification_source: install
---
`
