package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"mempro/internal/opencodehook"
	opencodeplugin "mempro/opencode-plugin"
)

// TestMain points HOME and XDG_CONFIG_HOME at a scratch directory for the
// whole package: every test that runs `init` writes opencode's and mempro's
// config under them, and must never reach the real ~/.config.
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

func readOpencodeConfig(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read opencode config: %v", err)
	}
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("opencode config is not JSON: %v\n%s", err, data)
	}
	return config
}

// TestInitWritesOpencodeSettingsAndPluginDirectory fails when init leaves
// automatic compaction on, when plugins names the plugin file (opencode
// drops a configured plugin path that is a file), when the plugin directory
// does not hold the embedded source as index.ts, or when a re-run adds a
// second entry.
func TestInitWritesOpencodeSettingsAndPluginDirectory(t *testing.T) {
	home := isolateUserConfig(t)
	memproHome := t.TempDir()
	for range 2 {
		if err := execCLI(memproHome, "init", "--quiet"); err != nil {
			t.Fatalf("init: %v", err)
		}
	}

	config := readOpencodeConfig(t, filepath.Join(home, "xdg", "opencode", "opencode.json"))
	if got := config["compaction"]; !reflect.DeepEqual(got, map[string]any{"auto": false}) {
		t.Errorf("compaction = %v, want auto false", got)
	}
	plugins, ok := config["plugins"].([]any)
	if !ok || len(plugins) != 1 {
		t.Fatalf("plugins = %v, want one entry", config["plugins"])
	}
	dir, _ := plugins[0].(string)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("plugins entry %q is not a directory (err %v)", dir, err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "index.ts"))
	if err != nil || string(src) != opencodeplugin.Source {
		t.Errorf("%s/index.ts does not hold the embedded plugin source (err %v)", dir, err)
	}
}

// TestInitKeepsOpencodeConfigKeys fails when init loses or alters a key of
// an existing plain-JSON opencode config.
func TestInitKeepsOpencodeConfigKeys(t *testing.T) {
	isolateUserConfig(t)
	configDir := t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", configDir)
	path := filepath.Join(configDir, "opencode.jsonc")
	const existing = `{
  "model": "anthropic/claude",
  "compaction": {"background": true, "auto": true},
  "plugins": ["some-package", {"package": "other", "options": {"url": "http://x/?a=1&b=2"}}],
  "provider": {"local": {"options": {"baseURL": "http://reaper.local:8000"}}},
  "big": 12345678901234567890
}
`
	if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := execCLI(t.TempDir(), "init", "--quiet"); err != nil {
		t.Fatalf("init: %v", err)
	}

	var before, after map[string]json.RawMessage
	if err := json.Unmarshal([]byte(existing), &before); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &after); err != nil {
		t.Fatalf("rewritten config is not JSON: %v", err)
	}
	for _, key := range []string{"model", "provider", "big"} {
		if !jsonEqual(t, before[key], after[key]) {
			t.Errorf("%s = %s, want %s", key, after[key], before[key])
		}
	}
	config := readOpencodeConfig(t, path)
	if got := config["compaction"]; !reflect.DeepEqual(got, map[string]any{"background": true, "auto": false}) {
		t.Errorf("compaction = %v, want background kept and auto false", got)
	}
	plugins, _ := config["plugins"].([]any)
	var beforePlugins []any
	if err := json.Unmarshal(before["plugins"], &beforePlugins); err != nil {
		t.Fatal(err)
	}
	if len(plugins) != 3 || !reflect.DeepEqual(plugins[:2], beforePlugins) {
		t.Errorf("plugins = %v, want %v plus the mempro plugin directory", plugins, beforePlugins)
	}
}

// jsonEqual compares two JSON values by their compacted bytes, so a number
// too large for float64 is compared exactly.
func jsonEqual(t *testing.T, a, b json.RawMessage) bool {
	t.Helper()
	var ca, cb bytes.Buffer
	if err := json.Compact(&ca, a); err != nil {
		t.Fatal(err)
	}
	if err := json.Compact(&cb, b); err != nil {
		return false
	}
	return bytes.Equal(ca.Bytes(), cb.Bytes())
}

// TestInitLeavesCommentedOpencodeConfigUnchanged fails when init rewrites
// an opencode config it cannot round-trip, or reports success over one.
func TestInitLeavesCommentedOpencodeConfigUnchanged(t *testing.T) {
	isolateUserConfig(t)
	configDir := t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", configDir)
	path := filepath.Join(configDir, "opencode.jsonc")
	const existing = "{\n  // my model\n  \"model\": \"anthropic/claude\",\n}\n"
	if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := execCLI(t.TempDir(), "init", "--quiet"); err == nil {
		t.Error("init over a commented opencode config succeeded; want a failure naming the settings")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != existing {
		t.Errorf("commented config changed:\n%s", data)
	}
}

// TestEmbeddedPluginDefaultAddrMatchesService fails when the plugin and the
// service disagree on the default MEMPRO_SERVICE_ADDR.
func TestEmbeddedPluginDefaultAddrMatchesService(t *testing.T) {
	m := regexp.MustCompile(`const DEFAULT_SERVICE_ADDR = "([^"]*)"`).FindStringSubmatch(opencodeplugin.Source)
	if m == nil {
		t.Fatal("embedded plugin source declares no DEFAULT_SERVICE_ADDR")
	}
	if m[1] != opencodehook.DefaultAddr {
		t.Errorf("plugin default address %q, service default %q", m[1], opencodehook.DefaultAddr)
	}
}
