package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/fileadapter"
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

// TestInitWithoutBackendSettingCreatesGitStore fails when an absent
// [store] backend setting does not select the git backend.
func TestInitWithoutBackendSettingCreatesGitStore(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	if _, stderr, err := runBuiltMempro(t, userHome, "", "--home", home, "init", "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, stderr)
	}
	if info, err := os.Stat(filepath.Join(home, fileadapter.RepoDir)); err != nil || !info.IsDir() {
		t.Errorf("init with no backend setting made no git store at %s (stat err %v)", home, err)
	}
}

// TestInitRefusesUnknownBackendSetting fails on a setting value that
// falls through to the default backend, and on an init that writes
// anything before refusing.
func TestInitRefusesUnknownBackendSetting(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	config := "[" + backend.Table + "]\n" + backend.Key + " = \"postgres\"\n"
	_, stderr, err := runBuiltMempro(t, userHome, config, "--home", home, "init", "--quiet")
	if err == nil {
		t.Fatal("init under backend = \"postgres\" exited 0")
	}
	if !strings.Contains(stderr, "postgres") {
		t.Errorf("stderr does not name the value %q:\n%s", "postgres", stderr)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Errorf("refused init created %s (stat err %v)", home, err)
	}
	var files []string
	if err := filepath.WalkDir(userHome, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, path)
		}
		return err
	}); err != nil {
		t.Fatalf("walk %s: %v", userHome, err)
	}
	if want := []string{filepath.Join(userHome, ".config", "mempro", "config.toml")}; !slices.Equal(files, want) {
		t.Errorf("refused init left files %v under HOME, want only %v", files, want)
	}
}
