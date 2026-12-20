// Package backend names the memory store's backend, resolves the store
// directory and opens the store.
package backend

import (
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/memops"
	"mempro/internal/memops/sqliteadapter"
)

// Table and Key name the config.toml setting that selects the backend:
// [store] backend.
const (
	Table = "store"
	Key   = "backend"
)

// SQLite names the SQLite store.
const SQLite = "sqlite"

// Default is the backend a store takes when the setting is absent.
const Default = SQLite

// EnvHome overrides the default store directory.
const EnvHome = "MEMPRO_HOME"

// DefaultHomeName is the store directory's name under the user's home
// when neither --home nor EnvHome names one.
const DefaultHomeName = ".mempro"

// ResolveHome returns the store directory: flagHome if non-empty, then
// $MEMPRO_HOME if non-empty, then ~/.mempro.
func ResolveHome(flagHome string) (string, error) {
	if flagHome != "" {
		return flagHome, nil
	}
	if home := os.Getenv(EnvHome); home != "" {
		return home, nil
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	return filepath.Join(userHome, DefaultHomeName), nil
}

// Open opens the store in dir with the backend setting names. An empty
// setting means the setting is absent and selects Default. Open refuses a
// setting that names no backend this mempro has.
func Open(dir, setting string) (memops.MemoryOps, error) {
	if setting != "" && setting != SQLite {
		return nil, fmt.Errorf("[%s] %s = %q names no backend; this mempro has %q", Table, Key, setting, SQLite)
	}
	return sqliteadapter.New(dir, SQLite), nil
}
