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

// DefaultsTemplate is the defaults file's content.
const DefaultsTemplate = `---
scope: defaults
project: null
parameters:
  engagement.decay-turns: 8
  engagement.decay-time: 7d
  recall.symbolic-threshold: 0.4
  recall.cross-project-threshold: 0.5
  layer.b-top-k: 3
  layer.budget.percentages:
    E: 8
    A1: 8
    B: 50
    C: 15
    current_turn: 15
  anchors.cap-per-thread: 6
  history.cap-per-thread: 40
  spine.entry-max-chars: 200
  cross-project.digest-per-project-bytes: 150
  dissect.pressure-threshold: 0.90
last_modified: 2026-05-09T04:08:00-07:00
modification_source: install
---

# System defaults

These are the baked-in default parameter values for the mempro runtime.
Per spec §2.6, user.md and project-scoped overrides take precedence in that
order; this file is the floor.

This file is install-shipped and rewritten on every ` + "`mempro init`" + `
to match the binary. Hand-editing is unsupported here — set overrides in
` + "`user.md`" + ` or project directives instead (see spec §2.6).
`

// UserTemplate is the user file's content when a store is created.
const UserTemplate = `---
scope: user
project: null
parameters: {}
last_modified: 2026-05-09T04:08:00-07:00
modification_source: install
---

# User directives

This file holds user-wide overrides. See spec §2.6 for precedence rules.
`
