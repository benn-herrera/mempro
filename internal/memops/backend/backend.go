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
// setting means the setting is absent: it names no backend, so a store
// keeps its own, and a directory holding no store gets Default. Open
// refuses a setting that names no backend, a directory holding both
// backends' markers, and a store whose backend differs from a non-empty
// setting.
func Open(dir, setting string) (memops.MemoryOps, error) {
	if setting != "" && setting != Git && setting != SQLite {
		return nil, fmt.Errorf("[%s] %s = %q names no backend", Table, Key, setting)
	}
	found, err := detect(dir)
	if err != nil {
		return nil, err
	}
	want := found
	if want == "" {
		want = setting
	}
	if want == "" {
		want = Default
	}
	if setting != "" && found != "" && found != setting {
		return nil, fmt.Errorf("store %s holds a %s store; [%s] %s selects %s", dir, found, Table, Key, setting)
	}
	if want == SQLite {
		return sqliteadapter.New(dir, SQLite), nil
	}
	return fileadapter.New(dir, Git), nil
}

// detect returns the backend whose markers dir holds, or "" for none. A
// directory holding both backends' markers is refused.
func detect(dir string) (string, error) {
	sqlite, err := holds(dir, sqliteadapter.DBFile)
	if err != nil {
		return "", err
	}
	git, err := holds(dir, fileadapter.RepoDir, fileadapter.SpineFile)
	if err != nil {
		return "", err
	}
	switch {
	case sqlite && git:
		return "", fmt.Errorf("store %s holds both a %s store (%s) and a %s store (%s or %s)",
			dir, SQLite, sqliteadapter.DBFile, Git, fileadapter.RepoDir, fileadapter.SpineFile)
	case sqlite:
		return SQLite, nil
	case git:
		return Git, nil
	}
	return "", nil
}

// holds reports whether dir holds any of the named entries.
func holds(dir string, names ...string) (bool, error) {
	for _, name := range names {
		_, err := os.Stat(filepath.Join(dir, name))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, fmt.Errorf("detect backend in %s: %w", dir, err)
		}
	}
	return false, nil
}
