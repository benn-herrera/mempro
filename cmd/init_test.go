package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"mempro/internal/memservice"
	opencodeplugin "mempro/opencode-plugin"
)

// TestMain points HOME and XDG_CONFIG_HOME at a scratch directory for the
// whole package: every test that runs `init` installs the opencode plugin
// under them, and must never reach the real ~/.config.
func TestMain(m *testing.M) {
	os.Exit(runIsolatedFromUserConfig(m))
}

func runIsolatedFromUserConfig(m *testing.M) int {
	dir, err := os.MkdirTemp("", "mempro-cmd-test-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	for k, v := range map[string]string{"HOME": dir, "XDG_CONFIG_HOME": filepath.Join(dir, ".config")} {
		if err := os.Setenv(k, v); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	if err := os.Unsetenv("OPENCODE_CONFIG_DIR"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}

// isolateUserConfig gives one test its own HOME and XDG_CONFIG_HOME and
// returns HOME.
func isolateUserConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	return home
}

// assertOnlyPluginInstalled fails unless root holds exactly one file,
// configDir/plugins/mempro/index.ts, and that file is the embedded source.
func assertOnlyPluginInstalled(t *testing.T, root, configDir string) {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	want := filepath.Join(configDir, "plugins", "mempro", "index.ts")
	if !slices.Equal(files, []string{want}) {
		t.Fatalf("files under %s = %v, want only %s", root, files, want)
	}
	src, err := os.ReadFile(want)
	if err != nil || string(src) != opencodeplugin.Source {
		t.Errorf("%s does not hold the embedded plugin source (err %v)", want, err)
	}
}

// TestInitInstallsPluginInOpencodePluginsDirectory fails when init writes
// anything into opencode's configuration besides the plugin, when the
// plugin is not the embedded source, or when it lands outside the global
// config directory opencode resolves from $XDG_CONFIG_HOME or
// $OPENCODE_CONFIG_DIR.
func TestInitInstallsPluginInOpencodePluginsDirectory(t *testing.T) {
	home := isolateUserConfig(t)
	for range 2 {
		if err := execCLI(t.TempDir(), "init", "--quiet"); err != nil {
			t.Fatalf("init: %v", err)
		}
	}
	assertOnlyPluginInstalled(t, home, filepath.Join(home, "xdg", "opencode"))

	configDir := t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", configDir)
	home = isolateUserConfig(t)
	if err := execCLI(t.TempDir(), "init", "--quiet"); err != nil {
		t.Fatalf("init: %v", err)
	}
	assertOnlyPluginInstalled(t, configDir, configDir)
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Errorf("init with OPENCODE_CONFIG_DIR set wrote under HOME: %v (err %v)", entries, err)
	}
}

// TestEmbeddedPluginDefaultAddrMatchesService fails when the plugin and the
// service disagree on the default MEMPRO_SERVICE_ADDR.
func TestEmbeddedPluginDefaultAddrMatchesService(t *testing.T) {
	m := regexp.MustCompile(`const DEFAULT_SERVICE_ADDR = "([^"]*)"`).FindStringSubmatch(opencodeplugin.Source)
	if m == nil {
		t.Fatal("embedded plugin source declares no DEFAULT_SERVICE_ADDR")
	}
	if m[1] != memservice.DefaultAddr {
		t.Errorf("plugin default address %q, service default %q", m[1], memservice.DefaultAddr)
	}
}
