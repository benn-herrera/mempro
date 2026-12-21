package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"mempro/internal/memops/backend"
)

// settings is ~/.config/mempro/config.toml, decoded once. Each table is
// decoded on demand by the verb that reads it, so a malformed table blocks
// only the verbs that read that table.
type settings struct {
	path   string
	meta   toml.MetaData
	tables map[string]toml.Primitive
}

// readSettings decodes config.toml. A missing file is empty settings.
func readSettings() (settings, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return settings{}, fmt.Errorf("mempro settings: %w", err)
	}
	s := settings{path: filepath.Join(home, ".config", "mempro", "config.toml")}
	meta, err := toml.DecodeFile(s.path, &s.tables)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return settings{}, fmt.Errorf("mempro settings: %s: %w", s.path, err)
	}
	s.meta = meta
	return s, nil
}

// decodeTable decodes the named table into v; an absent table leaves v
// unchanged.
func (s settings) decodeTable(table string, v any) error {
	p, ok := s.tables[table]
	if !ok {
		return nil
	}
	if err := s.meta.PrimitiveDecode(p, v); err != nil {
		return fmt.Errorf("%s: [%s]: %w", s.path, table, err)
	}
	return nil
}

// storeBackend returns the [store] backend setting as written, or
// backend.Default where the key is absent.
func (s settings) storeBackend() (string, error) {
	var table map[string]toml.Primitive
	if err := s.decodeTable(backend.Table, &table); err != nil {
		return "", err
	}
	p, ok := table[backend.Key]
	if !ok {
		return backend.Default, nil
	}
	var name string
	if err := s.meta.PrimitiveDecode(p, &name); err != nil {
		return "", fmt.Errorf("%s: [%s] %s: %w", s.path, backend.Table, backend.Key, err)
	}
	return name, nil
}
