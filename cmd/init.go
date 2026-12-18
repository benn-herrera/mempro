package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter"
	"mempro/internal/store"
	opencodeplugin "mempro/opencode-plugin"
)

var initFlagQuiet bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "scaffold $MEMPRO_HOME and opencode's settings (idempotent)",
	Long: `Initialize the mempro home directory with the canonical layout
(spec §2.1): directory tree, empty spine.jsonl/symbols.jsonl, seed
directives, README, .gitignore, git init, and an
initial commit. Then install the opencode plugin in
~/.config/mempro/opencode-plugin/ and set compaction.auto false and the
plugin's directory in plugins in opencode's global config. Re-running over
an existing home is a near no-op.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		paths, err := resolvePaths()
		if err != nil {
			return err
		}
		ops := fileadapter.NewFileAdapter(paths)
		// The READ-ONLY home-format gate variant. `init` must refuse to scaffold
		// over a home written by a newer mempro, but must NOT stamp: the
		// home may not exist yet, and store.Init already owns the
		// write-if-missing of version.toml.
		if _, err := checkHomeFormat(context.Background(), ops); err != nil {
			return err
		}
		opts := memops.InitOptions{
			Quiet: initFlagQuiet,
			Logger: func(format string, args ...any) {
				log.Info(format, args...)
			},
		}
		if err := ops.Init(context.Background(), opts); err != nil {
			return err
		}
		pluginDir, err := installOpencodePlugin()
		if err != nil {
			return err
		}
		configPath, err := writeOpencodeSettings(pluginDir)
		if err != nil {
			return err
		}
		if !initFlagQuiet {
			log.Info("opencode plugin installed in %s; settings written to %s", pluginDir, configPath)
		}
		return nil
	},
}

// installOpencodePlugin writes the embedded plugin source as index.ts in
// ~/.config/mempro/opencode-plugin/ and returns that directory. It always
// rewrites the file, so the plugin matches the binary that serves it.
func installOpencodePlugin() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	dir := filepath.Join(home, ".config", "mempro", "opencode-plugin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	if err := store.WriteFileAtomic(filepath.Join(dir, "index.ts"), []byte(opencodeplugin.Source)); err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	return dir, nil
}

// opencodeConfigDir mirrors opencode's resolution of its global config
// directory: $OPENCODE_CONFIG_DIR, else opencode/ under $XDG_CONFIG_HOME,
// else under ~/.config.
func opencodeConfigDir() (string, error) {
	if dir := os.Getenv("OPENCODE_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "opencode"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "opencode"), nil
}

// writeOpencodeSettings sets compaction.auto false and adds pluginDir to
// plugins in opencode's global config file, creating opencode.json where
// neither opencode.json nor opencode.jsonc exists. Every other key is kept.
// A file that is not plain JSON is left untouched and reported as an error
// naming the settings to add by hand. It returns the file's path.
func writeOpencodeSettings(pluginDir string) (string, error) {
	dir, err := opencodeConfigDir()
	if err != nil {
		return "", fmt.Errorf("opencode config: %w", err)
	}
	path := filepath.Join(dir, "opencode.json")
	raw := []byte("{}")
	for _, name := range []string{"opencode.json", "opencode.jsonc"} {
		candidate := filepath.Join(dir, name)
		data, err := os.ReadFile(candidate)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("opencode config: %w", err)
		}
		path, raw = candidate, data
		break
	}

	config, err := mergeOpencodeSettings(raw, pluginDir)
	if err != nil {
		return "", fmt.Errorf("opencode config %s left unchanged: %w; add %q: {%q: false} and %q to %q by hand",
			path, err, "compaction", "auto", pluginDir, "plugins")
	}

	out, err := encodeOpencodeJSON(config, "  ")
	if err != nil {
		return "", fmt.Errorf("opencode config: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("opencode config: %w", err)
	}
	// A config symlinked from elsewhere (a dotfiles checkout) is written
	// through, not replaced by a regular file.
	target := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		target = resolved
	}
	if err := store.WriteFileAtomic(target, out); err != nil {
		return "", fmt.Errorf("opencode config: %w", err)
	}
	return path, nil
}

// mergeOpencodeSettings decodes an opencode config and applies the two
// settings, keeping every other key's value as written.
func mergeOpencodeSettings(raw []byte, pluginDir string) (map[string]json.RawMessage, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, fmt.Errorf("not plain JSON: %w", err)
	}
	if config == nil {
		return nil, errors.New("not a JSON object")
	}

	var compaction map[string]json.RawMessage
	if c, ok := config["compaction"]; ok {
		if err := json.Unmarshal(c, &compaction); err != nil || compaction == nil {
			return nil, fmt.Errorf("%q is not an object", "compaction")
		}
	} else {
		compaction = map[string]json.RawMessage{}
	}
	compaction["auto"] = json.RawMessage("false")
	c, err := encodeOpencodeJSON(compaction, "")
	if err != nil {
		return nil, err
	}
	config["compaction"] = c

	var plugins []json.RawMessage
	if p, ok := config["plugins"]; ok {
		if err := json.Unmarshal(p, &plugins); err != nil {
			return nil, fmt.Errorf("%q is not a list", "plugins")
		}
	}
	for _, entry := range plugins {
		var s string
		if json.Unmarshal(entry, &s) == nil && s == pluginDir {
			return config, nil
		}
	}
	entry, err := encodeOpencodeJSON(pluginDir, "")
	if err != nil {
		return nil, err
	}
	p, err := encodeOpencodeJSON(append(plugins, entry), "")
	if err != nil {
		return nil, err
	}
	config["plugins"] = p
	return config, nil
}

// encodeOpencodeJSON encodes v without json.Marshal's HTML escaping, so a
// kept value such as a URL holding "&" is written back as the user wrote it.
func encodeOpencodeJSON(v any, indent string) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func init() {
	initCmd.Flags().BoolVar(&initFlagQuiet, "quiet", false, "suppress per-step output")
	rootCmd.AddCommand(initCmd)
}
