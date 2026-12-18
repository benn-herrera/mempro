package opencodeplugin

import (
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/store"
)

// Install writes Source as plugins/mempro/index.ts under opencode's global
// config directory, where opencode loads it with no config entry, and returns
// the file's path. It always rewrites the file, so the plugin matches the
// binary that serves it.
func Install() (string, error) {
	dir, err := globalConfigDir()
	if err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	pluginDir := filepath.Join(dir, "plugins", "mempro")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	path := filepath.Join(pluginDir, "index.ts")
	if err := store.WriteFileAtomic(path, []byte(Source)); err != nil {
		return "", fmt.Errorf("install opencode plugin: %w", err)
	}
	return path, nil
}

// globalConfigDir mirrors opencode's resolution of its global config
// directory: $OPENCODE_CONFIG_DIR, else opencode/ under $XDG_CONFIG_HOME,
// else ~/.config/opencode.
func globalConfigDir() (string, error) {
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
