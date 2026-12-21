package main

import (
	"context"
	"strings"
	"testing"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
)

// TestVerifyChecksArchivedThreads fails on a `mempro verify` that skips
// archived threads: on a store whose one archived thread's archived bytes
// the test support corrupted, verify must exit non-zero and name the
// thread; on the intact store it must exit 0.
func TestVerifyChecksArchivedThreads(t *testing.T) {
	ops, home := memopstest.Open(t, backend.Default)
	id := memopstest.SeedThread(t, ops, "prj_1", "archived bytes").Spine.ID
	if _, err := ops.ArchiveThreads(context.Background(), []string{id}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	userHome := t.TempDir()
	config := backendConfig(backend.SQLite)

	if stdout, stderr, err := runBuiltMempro(t, userHome, config, "--home", home, "verify"); err != nil {
		t.Fatalf("verify on the intact store: %v\n%s%s", err, stdout, stderr)
	}

	if err := sqliteadaptertest.CorruptArchivedBytes(home, id); err != nil {
		t.Fatalf("corrupt archived bytes: %v", err)
	}
	stdout, stderr, err := runBuiltMempro(t, userHome, config, "--home", home, "verify")
	if err == nil {
		t.Fatalf("verify on the corrupted store exited 0\n%s%s", stdout, stderr)
	}
	if !strings.Contains(stdout+stderr, id) {
		t.Errorf("verify on the corrupted store does not name %s:\n%s%s", id, stdout, stderr)
	}
}
