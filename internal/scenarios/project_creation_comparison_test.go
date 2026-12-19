package scenarios

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter"
	"mempro/internal/store"
)

// TestProjectCreationComparison_SetupVsResolveActiveProject creates the
// harness project in two fresh git-backend stores, one by the harness's
// own setup (store.SaveProjectMeta of the newHarness literal) and one by
// ResolveActiveProject, reopens each, and requires the ProjectMeta that
// ListProjects returns for it to be identical in every field.
func TestProjectCreationComparison_SetupVsResolveActiveProject(t *testing.T) {
	pinned := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.SetTimeline(func() time.Time { return pinned }))

	root := filepath.Join(t.TempDir(), "harness-default")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	dir1, dir2 := t.TempDir(), t.TempDir()
	paths1, paths2 := store.PathsForHome(dir1), store.PathsForHome(dir2)
	ctx := context.Background()

	if err := store.Init(paths1, store.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("store.Init 1: %v", err)
	}
	now := pinned.Format(time.RFC3339)
	if err := store.SaveProjectMeta(paths1, memops.ProjectMeta{
		ID:               "prj_1",
		Name:             "harness-default",
		CurrentRootPath:  root,
		Created:          now,
		LastActive:       now,
		ConventionsPaths: []string{},
		SymbolPatterns:   []memops.ProjectPattern{},
		IgnoreSymbols:    []string{},
	}); err != nil {
		t.Fatalf("SaveProjectMeta: %v", err)
	}

	if err := store.Init(paths2, store.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("store.Init 2: %v", err)
	}
	if _, err := fileadapter.NewFileAdapter(paths2).ResolveActiveProject(ctx, memops.BootstrapHints{Dir: root}); err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}

	reopened := func(paths store.MemproPaths) memops.ProjectMeta {
		t.Helper()
		all, err := fileadapter.NewFileAdapter(paths).ListProjects(ctx)
		if err != nil {
			t.Fatalf("ListProjects: %v", err)
		}
		var found []memops.ProjectMeta
		for _, p := range all {
			if p.Name == "harness-default" {
				found = append(found, p)
			}
		}
		if len(found) != 1 {
			t.Fatalf("want one project named harness-default, got %d in %+v", len(found), all)
		}
		return found[0]
	}
	got1, got2 := reopened(paths1), reopened(paths2)
	if !reflect.DeepEqual(got1, got2) {
		t.Errorf("project records differ\nsetup literal:       %+v\nResolveActiveProject: %+v", got1, got2)
	}
}
