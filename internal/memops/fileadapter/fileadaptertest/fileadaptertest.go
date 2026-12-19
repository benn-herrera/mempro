// Package fileadaptertest is the git backend's test support: operations on
// a store directory that tests need and the port does not offer.
package fileadaptertest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/objfile"

	"mempro/internal/autogit"
	"mempro/internal/store"
)

// CorruptArchivedBytes rewrites, in place, the bytes of one file the
// archive of threadID holds in the store directory dir, so that restoring
// the thread fails its integrity check. The file's object must still be
// loose, as it is until a gc packs it.
func CorruptArchivedBytes(dir, threadID string) error {
	paths := store.PathsForHome(dir)
	entry, found, err := store.FindArchiveEntry(paths, threadID)
	if err != nil {
		return fmt.Errorf("fileadaptertest: archive entry %s: %w", threadID, err)
	}
	if !found || entry.ParentCommitHash == "" {
		return fmt.Errorf("fileadaptertest: %s has no archived capture commit", threadID)
	}
	repo, err := autogit.Open(paths, autogit.Primary)
	if err != nil {
		return fmt.Errorf("fileadaptertest: open repository: %w", err)
	}
	commit, err := repo.CommitObject(plumbing.NewHash(entry.ParentCommitHash))
	if err != nil {
		return fmt.Errorf("fileadaptertest: capture commit: %w", err)
	}
	root, err := commit.Tree()
	if err != nil {
		return fmt.Errorf("fileadaptertest: capture tree: %w", err)
	}
	sub, err := root.Tree(entry.OriginalPath)
	if err != nil {
		return fmt.Errorf("fileadaptertest: archived tree %s: %w", entry.OriginalPath, err)
	}
	file, err := sub.Files().Next()
	if err != nil {
		return fmt.Errorf("fileadaptertest: first archived file: %w", err)
	}
	content, err := file.Contents()
	if err != nil {
		return fmt.Errorf("fileadaptertest: read %s: %w", file.Name, err)
	}
	hash := file.Hash.String()
	objPath := filepath.Join(dir, store.RepoDirName, "objects", hash[:2], hash[2:])
	if _, err := os.Stat(objPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("fileadaptertest: object %s of %s is not loose", hash, file.Name)
		}
		return fmt.Errorf("fileadaptertest: stat object %s: %w", hash, err)
	}
	return writeLooseBlob(objPath, []byte(content+"corrupted"))
}

// writeLooseBlob replaces the loose object at objPath with a blob holding
// data, keeping the object's name.
func writeLooseBlob(objPath string, data []byte) error {
	if err := os.Remove(objPath); err != nil {
		return fmt.Errorf("fileadaptertest: remove %s: %w", objPath, err)
	}
	f, err := os.Create(objPath)
	if err != nil {
		return fmt.Errorf("fileadaptertest: create %s: %w", objPath, err)
	}
	werr := writeBlob(objfile.NewWriter(f), data)
	if err := errors.Join(werr, f.Close()); err != nil {
		return fmt.Errorf("fileadaptertest: write %s: %w", objPath, err)
	}
	return nil
}

func writeBlob(w *objfile.Writer, data []byte) error {
	if err := w.WriteHeader(plumbing.BlobObject, int64(len(data))); err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	return w.Close()
}
