// Package backend names the memory store's backends, resolves the store
// directory, detects which backend a directory holds and opens it.
package backend

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter"
	"mempro/internal/memops/sqliteadapter"
)

// Table and Key name the config.toml setting that selects the backend:
// [store] backend.
const (
	Table = "store"
	Key   = "backend"
)

// Git names the git-backed file store.
const Git = "git"

// SQLite names the SQLite store.
const SQLite = "sqlite"

// Default is the backend a store takes when the setting is absent.
const Default = Git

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

// Open opens the store in dir with the backend dir already holds, or,
// where dir holds no store, with the backend setting names. An empty
// setting means the setting is absent and selects Default. Open refuses
// a setting that names no backend, and a store whose backend differs
// from the setting.
func Open(dir, setting string) (memops.MemoryOps, error) {
	want := setting
	if want == "" {
		want = Default
	}
	if want != Git && want != SQLite {
		return nil, fmt.Errorf("[%s] %s = %q names no backend", Table, Key, setting)
	}
	found, err := detect(dir)
	if err != nil {
		return nil, err
	}
	if found != "" && found != want {
		return nil, fmt.Errorf("store %s holds a %s store; [%s] %s selects %s", dir, found, Table, Key, want)
	}
	if want == SQLite {
		return sqliteadapter.New(dir, SQLite), nil
	}
	return fileadapter.New(dir, Git), nil
}

// detect returns the backend whose marker dir holds, or "" for none.
func detect(dir string) (string, error) {
	for _, marker := range []string{fileadapter.RepoDir, fileadapter.SpineFile} {
		_, err := os.Stat(filepath.Join(dir, marker))
		if err == nil {
			return Git, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("detect backend in %s: %w", dir, err)
		}
	}
	return "", nil
}
