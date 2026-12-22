// Package backend resolves the store directory and opens the memory store.
package backend

import (
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/memops"
	"mempro/internal/memops/sqliteadapter"
)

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

// Open returns the store in dir. Nothing is opened until first use.
func Open(dir string) memops.MemoryOps {
	return sqliteadapter.New(dir)
}

// OpenReadOnly is Open for a store that refuses every write.
func OpenReadOnly(dir string) memops.MemoryOps {
	return sqliteadapter.NewReadOnly(dir)
}
