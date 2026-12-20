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
	"mempro/internal/memops/fileadapter/fileadaptertest"
	"mempro/internal/memops/memopstest"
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

// backendConfig is a config.toml whose [store] backend setting is name.
func backendConfig(name string) string {
	return "[" + backend.Table + "]\n" + backend.Key + " = \"" + name + "\"\n"
}

// TestInitUnderSQLiteSettingCreatesSQLiteStore fails on a [store] backend
// setting that init ignores.
func TestInitUnderSQLiteSettingCreatesSQLiteStore(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	config := backendConfig(backend.SQLite)
	if _, stderr, err := runBuiltMempro(t, userHome, config, "--home", home, "init", "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, stderr)
	}
	if present, err := sqliteadaptertest.DBPresent(home); err != nil || !present {
		t.Errorf("init under %q made no SQLite database at %s (err %v)", backend.SQLite, home, err)
	}
	if present, err := fileadaptertest.RepoPresent(home); err != nil || present {
		t.Errorf("init under %q made a git repository at %s (err %v)", backend.SQLite, home, err)
	}
	if stdout, stderr, err := runBuiltMempro(t, userHome, config, "--home", home, "verify"); err != nil {
		t.Errorf("verify: %v\n%s%s", err, stdout, stderr)
	}
}

// TestVerifyRefusesGitStoreUnderSQLiteSetting fails on scaffolding a fresh
// database beside an existing store.
func TestVerifyRefusesGitStoreUnderSQLiteSetting(t *testing.T) {
	_, home := memopstest.Open(t, backend.Git)
	_, stderr, err := runBuiltMempro(t, t.TempDir(), backendConfig(backend.SQLite), "--home", home, "verify")
	if err == nil {
		t.Fatalf("verify of a %s store under %q exited 0", backend.Git, backend.SQLite)
	}
	for _, name := range []string{backend.Git, backend.SQLite} {
		if !strings.Contains(stderr, name) {
			t.Errorf("stderr does not name %q:\n%s", name, stderr)
		}
	}
	if present, err := sqliteadaptertest.DBPresent(home); err != nil || present {
		t.Errorf("refused verify left a SQLite database in the git store (err %v)", err)
	}
}

// TestVersionOnEmptyDirUnderSQLiteSetting fails on a version that exits
// non-zero, or reads a store directory with no database as anything but
// "no store yet", as it reads a git home with no store.
func TestVersionOnEmptyDirUnderSQLiteSetting(t *testing.T) {
	home := t.TempDir()
	stdout, stderr, err := runBuiltMempro(t, t.TempDir(), backendConfig(backend.SQLite), "--home", home, "version")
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

// TestVerifyWithoutBackendSettingKeepsSQLiteStore fails on an absent
// [store] backend setting that is read as git and refuses a SQLite store.
func TestVerifyWithoutBackendSettingKeepsSQLiteStore(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	if _, stderr, err := runBuiltMempro(t, userHome, backendConfig(backend.SQLite), "--home", home, "init", "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, stderr)
	}
	if stdout, stderr, err := runBuiltMempro(t, userHome, "", "--home", home, "verify"); err != nil {
		t.Fatalf("verify with no backend setting: %v\n%s%s", err, stdout, stderr)
	}
	if present, err := sqliteadaptertest.DBPresent(home); err != nil || !present {
		t.Errorf("no SQLite database at %s (err %v)", home, err)
	}
	if present, err := fileadaptertest.RepoPresent(home); err != nil || present {
		t.Errorf("verify made a git repository at %s (err %v)", home, err)
	}
}

// TestInitWithoutBackendSettingCreatesGitStore fails when an absent
// [store] backend setting does not select the git backend.
func TestInitWithoutBackendSettingCreatesGitStore(t *testing.T) {
	userHome := t.TempDir()
	home := filepath.Join(t.TempDir(), "store")
	if _, stderr, err := runBuiltMempro(t, userHome, "", "--home", home, "init", "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, stderr)
	}
	if present, err := fileadaptertest.RepoPresent(home); err != nil || !present {
		t.Errorf("init with no backend setting made no git store at %s (err %v)", home, err)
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
