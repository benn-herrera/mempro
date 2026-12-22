package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
)

// builtBinary is the mempro binary `just build` writes; the just test
// recipes build it before running the tests.
var builtBinary = filepath.Join("..", "bin", "mempro")

// runBuiltMempro runs the built binary with HOME set to userHome, which
// holds config.toml under .config/mempro/ with the given contents, and
// returns its stdout, its stderr and the exit error.
func runBuiltMempro(t *testing.T, userHome, config string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	bin, err := filepath.Abs(builtBinary)
	if err != nil {
		t.Fatalf("resolve %s: %v", builtBinary, err)
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("built binary %s: %v (run through `just test`)", bin, err)
	}
	configDir := filepath.Join(userHome, ".config", "mempro")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", configDir, err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte(config), 0o644); err != nil {
		t.Fatalf("write config.toml: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(),
		"HOME="+userHome,
		"XDG_CONFIG_HOME="+filepath.Join(userHome, ".config"),
		"OPENCODE_CONFIG_DIR=",
		backend.EnvHome+"=",
	)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// TestInitCreatesSQLiteStore fails on an init that makes no SQLite
// database, or one verify does not pass.
func TestInitCreatesSQLiteStore(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	if _, stderr, err := runBuiltMempro(t, userHome, "", "--home", home, "init", "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, stderr)
	}
	if present, err := sqliteadaptertest.DBPresent(home); err != nil || !present {
		t.Errorf("init made no SQLite database at %s (err %v)", home, err)
	}
	if stdout, stderr, err := runBuiltMempro(t, userHome, "", "--home", home, "verify"); err != nil {
		t.Errorf("verify: %v\n%s%s", err, stdout, stderr)
	}
}

// TestVersionOnEmptyDir fails on a version that exits non-zero, or reads a
// store directory with no database as anything but "no store yet".
func TestVersionOnEmptyDir(t *testing.T) {
	home := t.TempDir()
	stdout, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "version")
	if err != nil {
		t.Fatalf("version: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "absent") {
		t.Errorf("version does not report an absent stamp:\n%s", stdout)
	}
	if present, err := sqliteadaptertest.DBPresent(home); err != nil || present {
		t.Errorf("version created a SQLite database (err %v); it must never write", err)
	}
}
