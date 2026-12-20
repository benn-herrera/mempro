package store

import (
	"fmt"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
)

// ResolveActiveProject resolves the active project from hints.Dir alone,
// as memops.ResolveProject decides it over the stored projects, and
// persists a project it creates.
func ResolveActiveProject(paths MemproPaths, hints memops.BootstrapHints) (memops.BootstrapResult, error) {
	metas, err := ListProjects(paths)
	if err != nil {
		return memops.BootstrapResult{}, fmt.Errorf("bootstrap: %w", err)
	}
	res, err := memops.ResolveProject(hints, metas, clock.Timeline().UTC().Format(time.RFC3339))
	if err != nil {
		return memops.BootstrapResult{}, err
	}
	if res.Step == memops.StepCreated {
		if err := SaveProjectMeta(paths, res.Project); err != nil {
			return memops.BootstrapResult{}, fmt.Errorf("bootstrap: create project: %w", err)
		}
	}
	return res, nil
}
