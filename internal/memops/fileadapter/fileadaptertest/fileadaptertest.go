// Package fileadaptertest is the git backend's test support: operations on
// a store directory that tests need and the port does not offer.
package fileadaptertest

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/objfile"
	"github.com/go-git/go-git/v5/plumbing/object"

	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter/internal/autogit"
	"mempro/internal/memops/fileadapter/internal/derived"
	"mempro/internal/memops/fileadapter/internal/recovery"
	"mempro/internal/memops/fileadapter/internal/store"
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

// ArchiveCommits returns, for each archived thread in the store directory
// dir, the deletion commit that archived it, keyed by thread id.
func ArchiveCommits(dir string) (map[string]string, error) {
	entries, err := store.LoadArchiveIndex(store.PathsForHome(dir))
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: archive index: %w", err)
	}
	commits := make(map[string]string, len(entries))
	for _, e := range entries {
		commits[e.ThrID] = e.CommitHash
	}
	return commits, nil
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

// CorruptTrackedContent overwrites the stored bytes of threadID's tracked
// content whose content id is id, so they no longer hash to it.
func CorruptTrackedContent(dir, threadID, id string) error {
	path := store.TrackedBlobPath(store.PathsForHome(dir), threadID, id)
	if err := os.WriteFile(path, []byte("corrupt"), 0o644); err != nil {
		return fmt.Errorf("fileadaptertest: corrupt tracked content: %w", err)
	}
	return nil
}

// CorruptTrackedIndex overwrites threadID's tracked-file index with bytes
// that do not parse.
func CorruptTrackedIndex(dir, threadID string) error {
	path := store.TrackedIndexPath(store.PathsForHome(dir), threadID)
	if err := os.WriteFile(path, []byte("{not json\n"), 0o644); err != nil {
		return fmt.Errorf("fileadaptertest: corrupt tracked index: %w", err)
	}
	return nil
}

// SettleRetired binds every excerpt of threadID into its folio, as a
// retired thread holds them, and returns how many it bound.
func SettleRetired(dir, threadID string) (int, error) {
	settled, err := store.SettleExcerptTiers(store.PathsForHome(dir), threadID, true)
	if err != nil {
		return 0, fmt.Errorf("fileadaptertest: settle %s: %w", threadID, err)
	}
	return settled.Bound, nil
}

// ExcerptFiles returns the bytes of every stored file holding threadID's
// excerpts, its loose excerpt files and its folio, keyed by path.
func ExcerptFiles(dir, threadID string) (map[string]string, error) {
	paths := store.PathsForHome(dir)
	files := map[string]string{}
	err := filepath.WalkDir(store.ThreadTurnsDir(paths, threadID), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: walk excerpt files: %w", err)
	}
	folio := store.ThreadFolioPath(paths, threadID)
	data, err := os.ReadFile(folio)
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: read folio: %w", err)
	}
	files[folio] = string(data)
	return files, nil
}

// CorruptSymbolIndex overwrites the store's derived symbol index with
// bytes that do not parse.
func CorruptSymbolIndex(dir string) error {
	if err := os.WriteFile(store.PathsForHome(dir).Symbols, []byte("garbage\n"), 0o644); err != nil {
		return fmt.Errorf("fileadaptertest: corrupt symbol index: %w", err)
	}
	return nil
}

// IndexedSymbols returns the symbols the store's derived symbol index
// holds, in index order.
func IndexedSymbols(dir string) ([]string, error) {
	records, err := derived.ReadSymbols(store.PathsForHome(dir).Symbols)
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: read symbol index: %w", err)
	}
	symbols := make([]string, len(records))
	for i, r := range records {
		symbols[i] = r.Symbol
	}
	return symbols, nil
}

// RemoveDaily deletes the store's daily repository, leaving the state a
// morning start finds before it rebuilds it.
func RemoveDaily(dir string) error {
	if err := os.RemoveAll(store.PathsForHome(dir).GitDaily); err != nil {
		return fmt.Errorf("fileadaptertest: remove daily repository: %w", err)
	}
	return nil
}

// ThreadStoreAtDailyHead returns the bytes of threadID's tracked-file
// index, its files under files/ and its loose excerpts, keyed by
// store-relative path, as the worktree holds them and as daily HEAD
// holds them. A path either side lacks is absent from that side's map.
func ThreadStoreAtDailyHead(dir, threadID string) (worktree, daily map[string]string, err error) {
	paths := store.PathsForHome(dir)
	tree, err := dailyHeadTree(paths)
	if err != nil {
		return nil, nil, err
	}
	prefix := "threads/" + threadID + "/"
	rels := map[string]bool{store.TrackedIndexRel(threadID): true}
	for _, sub := range []string{"files", "turns"} {
		des, err := os.ReadDir(filepath.Join(store.ThreadDir(paths, threadID), sub))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("fileadaptertest: list %s: %w", sub, err)
		}
		for _, d := range des {
			if !d.IsDir() {
				rels[prefix+sub+"/"+d.Name()] = true
			}
		}
	}
	err = tree.Files().ForEach(func(f *object.File) error {
		if strings.HasPrefix(f.Name, prefix+"files") || strings.HasPrefix(f.Name, prefix+"turns/") {
			rels[f.Name] = true
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("fileadaptertest: walk daily HEAD: %w", err)
	}
	worktree, daily = map[string]string{}, map[string]string{}
	for rel := range rels {
		if data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel))); err == nil {
			worktree[rel] = string(data)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("fileadaptertest: read %s: %w", rel, err)
		}
		f, err := tree.File(rel)
		if errors.Is(err, object.ErrFileNotFound) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("fileadaptertest: daily HEAD %s: %w", rel, err)
		}
		data, err := f.Contents()
		if err != nil {
			return nil, nil, fmt.Errorf("fileadaptertest: daily HEAD %s: %w", rel, err)
		}
		daily[rel] = data
	}
	return worktree, daily, nil
}

func dailyHeadTree(paths store.MemproPaths) (*object.Tree, error) {
	repo, err := autogit.Open(paths, autogit.Daily)
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: open daily: %w", err)
	}
	head, err := repo.Head()
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: daily HEAD: %w", err)
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: daily HEAD commit: %w", err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("fileadaptertest: daily HEAD tree: %w", err)
	}
	return tree, nil
}

// LooseObjectCount counts the loose objects in the store's repository:
// the files under its two-hex-digit object fan-out directories. An
// unreadable directory counts as empty; the count is a forensic gauge.
func LooseObjectCount(dir string) int64 {
	var n int64
	objects := filepath.Join(dir, store.RepoDirName, "objects")
	entries, err := os.ReadDir(objects)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if !e.IsDir() || len(e.Name()) != 2 {
			continue
		}
		files, err := os.ReadDir(filepath.Join(objects, e.Name()))
		if err != nil {
			continue
		}
		n += int64(len(files))
	}
	return n
}

// PackedBytes sums the sizes of the store repository's pack files. An
// unreadable entry counts as zero; the sum is a forensic gauge.
func PackedBytes(dir string) int64 {
	var n int64
	entries, err := os.ReadDir(filepath.Join(dir, store.RepoDirName, "objects", "pack"))
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() {
			n += info.Size()
		}
	}
	return n
}

// RepoBytes returns the on-disk size of the store's repository directory.
// An unreadable entry counts as zero; the size is a forensic gauge.
func RepoBytes(dir string) int64 {
	var total int64
	_ = filepath.Walk(filepath.Join(dir, store.RepoDirName), func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

// CheckOpenClean returns an error naming the cells when rep, a Reconcile
// of a store whose session closed cleanly, classified the store as
// anything but clean or derived-stale.
func CheckOpenClean(rep memops.RecoveryReport) error {
	for _, c := range rep.CellsHit {
		if c != recovery.Cell1Clean && c != recovery.Cell2DerivedStale {
			return fmt.Errorf("fileadaptertest: Reconcile hit crash cell %s (cells=%v)", c, rep.CellsHit)
		}
	}
	return nil
}

// The crash cells Reconcile reports for a turn left in flight: the
// turn's commit had landed (CellTurnCommitted), or nothing of it had
// (CellTurnNoWrites).
const (
	CellTurnCommitted = recovery.Cell5TurnCommitted
	CellTurnNoWrites  = recovery.Cell6TurnNoWrites
)

// TurnJournal returns the path of the store's turn journal.
func TurnJournal(dir string) string {
	return store.PathsForHome(dir).TurnJournal
}

// RecoveryDir returns the directory holding the store's recovered-journal
// artifacts.
func RecoveryDir(dir string) string {
	return store.PathsForHome(dir).RecoveryDir
}

// OpMarkerPresent reports whether the store's in-flight operation marker
// is present.
func OpMarkerPresent(dir string) (bool, error) {
	_, present, err := store.ReadMarker(store.PathsForHome(dir))
	if err != nil {
		return present, fmt.Errorf("fileadaptertest: read op marker: %w", err)
	}
	return present, nil
}

// CorruptOpMarker writes an in-flight operation marker that does not
// parse.
func CorruptOpMarker(dir string) error {
	if err := os.WriteFile(store.PathsForHome(dir).OpMarker, []byte("{corrupt"), 0o644); err != nil {
		return fmt.Errorf("fileadaptertest: corrupt op marker: %w", err)
	}
	return nil
}

// CorruptHomeFormat overwrites the store's format stamp with bytes that do
// not parse.
func CorruptHomeFormat(dir string) error {
	if err := os.WriteFile(store.PathsForHome(dir).HomeVersion, []byte("not toml"), 0o644); err != nil {
		return fmt.Errorf("fileadaptertest: corrupt format stamp: %w", err)
	}
	return nil
}

// RemoveHomeFormat deletes the store's format stamp, leaving a store as
// mempro wrote it before stamps existed.
func RemoveHomeFormat(dir string) error {
	if err := os.Remove(store.PathsForHome(dir).HomeVersion); err != nil {
		return fmt.Errorf("fileadaptertest: remove format stamp: %w", err)
	}
	return nil
}

// RemoveThreadDir deletes threadID's thread directory and keeps its
// registry record: the drift state a store is in when the directory is
// lost.
func RemoveThreadDir(dir, threadID string) error {
	if err := os.RemoveAll(store.ThreadDir(store.PathsForHome(dir), threadID)); err != nil {
		return fmt.Errorf("fileadaptertest: remove thread directory %s: %w", threadID, err)
	}
	return nil
}

// RepoPresent reports whether dir holds the store's repository directory.
func RepoPresent(dir string) (bool, error) {
	info, err := os.Stat(filepath.Join(dir, store.RepoDirName))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("fileadaptertest: stat repository: %w", err)
	}
	return info.IsDir(), nil
}

// DailyHead returns the daily repository's HEAD commit.
func DailyHead(ctx context.Context, dir string) (string, error) {
	h, err := autogit.HeadHash(ctx, store.PathsForHome(dir), autogit.Daily)
	if err != nil {
		return "", fmt.Errorf("fileadaptertest: daily HEAD: %w", err)
	}
	return h, nil
}

// DailyHeadTurn returns the turn id the daily repository's HEAD commit
// carries, "" when it carries none.
func DailyHeadTurn(ctx context.Context, dir string) (string, error) {
	turn, err := autogit.HeadTurn(ctx, store.PathsForHome(dir), autogit.Daily)
	if err != nil {
		return "", fmt.Errorf("fileadaptertest: daily HEAD turn: %w", err)
	}
	return turn, nil
}

// DailyParent returns the first parent of commit in the daily repository,
// "" for a root commit.
func DailyParent(ctx context.Context, dir, commit string) (string, error) {
	parent, err := autogit.ParentCommitHash(ctx, store.PathsForHome(dir), autogit.Daily, commit)
	if err != nil {
		return "", fmt.Errorf("fileadaptertest: parent of %s: %w", commit, err)
	}
	return parent, nil
}

// DayIndex is the day index the store's day commits carry for instant t.
func DayIndex(t time.Time) int {
	return autogit.DayIndexOf(t)
}

// DayHistory is what the store's two repositories record of sealed days.
type DayHistory struct {
	// HeadDay is primary HEAD's day; HeadDayFound is false when HEAD
	// carries none.
	HeadDay      int
	HeadDayFound bool
	// PrimaryHead is primary HEAD's commit; PrimaryCommits counts its
	// history and DayCommits the day commits in it.
	PrimaryHead    string
	PrimaryCommits int
	DayCommits     int
	// Tags are primary's lifecycle tags.
	Tags []LifecycleTag
	// DailyPresent reports a daily repository with a loadable HEAD;
	// DailyHead, DailyCommits and DailyBaseline describe it when present.
	DailyPresent  bool
	DailyHead     string
	DailyCommits  int
	DailyBaseline bool
	// Watermark is the derived-state watermark, "" when absent.
	Watermark string
}

// LifecycleTag is one <kind>/<id>/<event>_<stamp> tag on primary.
type LifecycleTag struct {
	Name, Kind, ID, Event, Target string
	// StampErr is the error parsing the tag's stamp, nil when it parses.
	StampErr error
}

// ReadDayHistory reads the store's DayHistory.
func ReadDayHistory(ctx context.Context, dir string) (DayHistory, error) {
	paths := store.PathsForHome(dir)
	var h DayHistory
	var err error
	h.HeadDay, h.HeadDayFound, err = autogit.HeadDay(ctx, paths, autogit.Primary)
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: primary day: %w", err)
	}
	pri, err := autogit.Open(paths, autogit.Primary)
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: open primary: %w", err)
	}
	head, err := pri.Head()
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: primary HEAD: %w", err)
	}
	h.PrimaryHead = head.Hash().String()
	err = walkHistory(pri, head.Hash(), func(c *object.Commit) {
		h.PrimaryCommits++
		if day, ok := autogit.ParseDayTrailer(c.Message); ok && subject(c.Message) == subject(autogit.DayCommitMessage(day)) {
			h.DayCommits++
		}
	})
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: primary history: %w", err)
	}
	tags, err := pri.Tags()
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: primary tags: %w", err)
	}
	err = tags.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().Short()
		parts := strings.SplitN(name, "/", 3)
		if len(parts) != 3 {
			return nil
		}
		event, stamp, _ := strings.Cut(parts[2], "_")
		_, stampErr := autogit.ParseTagStamp(stamp)
		h.Tags = append(h.Tags, LifecycleTag{
			Name: name, Kind: parts[0], ID: parts[1], Event: event,
			Target: ref.Hash().String(), StampErr: stampErr,
		})
		return nil
	})
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: primary tags: %w", err)
	}
	if autogit.ProbeDaily(paths) == autogit.DailyPresent {
		h.DailyPresent = true
		dly, err := autogit.Open(paths, autogit.Daily)
		if err != nil {
			return h, fmt.Errorf("fileadaptertest: open daily: %w", err)
		}
		dhead, err := dly.Head()
		if err != nil {
			return h, fmt.Errorf("fileadaptertest: daily HEAD: %w", err)
		}
		h.DailyHead = dhead.Hash().String()
		err = walkHistory(dly, dhead.Hash(), func(c *object.Commit) {
			h.DailyCommits++
			if strings.HasPrefix(c.Message, autogit.DailyBaselineMessage) {
				h.DailyBaseline = true
			}
		})
		if err != nil {
			return h, fmt.Errorf("fileadaptertest: daily history: %w", err)
		}
	}
	wm, present, err := store.ReadDerivedWatermark(paths)
	if err != nil {
		return h, fmt.Errorf("fileadaptertest: watermark: %w", err)
	}
	if present {
		h.Watermark = wm
	}
	return h, nil
}

// walkHistory calls visit for every commit reachable from from.
func walkHistory(repo *git.Repository, from plumbing.Hash, visit func(*object.Commit)) error {
	iter, err := repo.Log(&git.LogOptions{From: from})
	if err != nil {
		return err
	}
	return iter.ForEach(func(c *object.Commit) error {
		visit(c)
		return nil
	})
}

// subject is a commit message's first line, trimmed.
func subject(message string) string {
	first, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(first)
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
