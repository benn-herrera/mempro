package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
)

// TestServeRefusesOpenOnFailedRollover: `serve` on a store whose last commit
// is on an earlier day and whose project record fails the record check
// exits non-zero naming the check, and never listens (SPEC §4.5.8 (5)).
// Fails on a rollover left to the first turn.
func TestServeRefusesOpenOnFailedRollover(t *testing.T) {
	t.Cleanup(clock.SetTimeline(func() time.Time { return storeDay1 }))
	ctx := context.Background()
	home := t.TempDir()
	ops, closeOps := memopstest.OpenInClosable(t, backend.Default, home)
	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: filepath.Join(t.TempDir(), "proj")})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	memopstest.SeedThread(t, ops, res.Project.ID, "excerpt")
	if err := closeOps(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	db, err := sql.Open("sqlite", sqliteadaptertest.DBPath(home))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	_, err = db.Exec("UPDATE projects SET record = json_set(record, '$.current_root_path', '') WHERE id = ?", res.Project.ID)
	if cerr := db.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatalf("empty current_root_path: %v", err)
	}

	t.Setenv("MEMPRO_SERVICE_ADDR", freeLoopbackAddr(t))
	_, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "serve")
	if err == nil {
		t.Fatalf("serve over a store whose day rollover fails exited 0:\n%s", stderr)
	}
	if !strings.Contains(stderr, "current_root_path") {
		t.Errorf("serve refusal does not name the failed check:\n%s", stderr)
	}
	if strings.Contains(stderr, "listening on") {
		t.Errorf("serve listened before refusing:\n%s", stderr)
	}
}

// TestServeRefusesNonLoopbackAddr fails when the service would listen off
// the loopback interface.
func TestServeRefusesNonLoopbackAddr(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:47820", ":47820", "192.168.1.5:47820", "example.com:47820"} {
		t.Run(addr, func(t *testing.T) {
			t.Setenv("MEMPRO_SERVICE_ADDR", addr)
			err := execCLI(t.TempDir(), "serve")
			if err == nil || !strings.Contains(err.Error(), "not a loopback address") {
				t.Errorf("serve on %s: err = %v; want a loopback refusal", addr, err)
			}
		})
	}
}

// TestEmbeddingModelPassesThroughUnchanged: an [embedding] model reference
// reaches the plugin as written; its form is the host's to judge
// (SPEC §8.2.2). Fails on a provider/model check in the memory service.
func TestEmbeddingModelPassesThroughUnchanged(t *testing.T) {
	const ref = "nomic-embed-text"
	userHome := t.TempDir()
	configDir := filepath.Join(userHome, ".config", "mempro")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", configDir, err)
	}
	config := "[embedding]\nmodel = \"" + ref + "\"\n"
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte(config), 0o644); err != nil {
		t.Fatalf("write config.toml: %v", err)
	}
	t.Setenv("HOME", userHome)

	s, err := readSettings()
	if err != nil {
		t.Fatalf("readSettings: %v", err)
	}
	e, err := s.embedding()
	if err != nil {
		t.Fatalf("embedding: %v", err)
	}
	if e.Model != ref {
		t.Errorf("Embedding.Model = %q; want %q", e.Model, ref)
	}
}
