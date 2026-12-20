package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
)

// decodeJSON decodes one JSON value into any, so two encodings compare by
// value rather than by bytes.
func decodeJSON(t *testing.T, what string, data []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("decode %s %q: %v", what, data, err)
	}
	return v
}

// spineLine returns the line of the git store's spine.jsonl whose id is id.
func spineLine(t *testing.T, home, id string) []byte {
	t.Helper()
	f, err := os.Open(filepath.Join(home, "spine.jsonl"))
	if err != nil {
		t.Fatalf("open spine.jsonl: %v", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var rec struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			t.Fatalf("decode spine.jsonl line %q: %v", sc.Text(), err)
		}
		if rec.ID == id {
			return append([]byte(nil), sc.Bytes()...)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read spine.jsonl: %v", err)
	}
	t.Fatalf("spine.jsonl has no line for %s", id)
	return nil
}

// TestThreadShowPrintsRecord fails on a verb that reads another thread,
// or prints a different shape or several lines, and, under SQLite, on one
// that reads spine.jsonl directly.
func TestThreadShowPrintsRecord(t *testing.T) {
	for _, name := range []string{backend.Git, backend.SQLite} {
		t.Run(name, func(t *testing.T) {
			ops, home := memopstest.Open(t, name)
			id := memopstest.SeedThread(t, ops, "prj_1", "first").Spine.ID
			memopstest.SeedThread(t, ops, "prj_1", "second")

			stdout, stderr, err := runBuiltMempro(t, t.TempDir(), backendConfig(name), "--home", home, "thread", "show", id)
			if err != nil {
				t.Fatalf("thread show %s: %v\n%s", id, err, stderr)
			}
			lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
			if len(lines) != 1 {
				t.Fatalf("thread show printed %d lines, want 1:\n%s", len(lines), stdout)
			}
			got := decodeJSON(t, "thread show output", []byte(lines[0]))

			rec, found, err := ops.FindThread(context.Background(), id)
			if err != nil || !found {
				t.Fatalf("FindThread %s: found=%v err=%v", id, found, err)
			}
			marshalled, err := json.Marshal(rec)
			if err != nil {
				t.Fatalf("marshal FindThread record: %v", err)
			}
			if want := decodeJSON(t, "FindThread record", marshalled); !reflect.DeepEqual(got, want) {
				t.Errorf("thread show = %v, want FindThread's record %v", got, want)
			}
			if name != backend.Git {
				return
			}
			if want := decodeJSON(t, "spine.jsonl line", spineLine(t, home, id)); !reflect.DeepEqual(got, want) {
				t.Errorf("thread show = %v, want the spine.jsonl line %v", got, want)
			}
		})
	}
}

// TestThreadShowUnknownID fails on a verb that prints an empty record and
// exits 0, or that exits 1 like any other failure.
func TestThreadShowUnknownID(t *testing.T) {
	for _, name := range []string{backend.Git, backend.SQLite} {
		t.Run(name, func(t *testing.T) {
			ops, home := memopstest.Open(t, name)
			memopstest.SeedThread(t, ops, "prj_1", "only")
			const unknown = "thr_999"

			stdout, stderr, err := runBuiltMempro(t, t.TempDir(), backendConfig(name), "--home", home, "thread", "show", unknown)
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != threadNotFoundExit {
				t.Fatalf("thread show %s: err=%v, want exit status %d\n%s", unknown, err, threadNotFoundExit, stderr)
			}
			if !strings.Contains(stderr, unknown) {
				t.Errorf("stderr does not name %s:\n%s", unknown, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
		})
	}
}

// storeFileState is what a write to a store path changes.
type storeFileState struct {
	modTime int64 // Unix nanoseconds: comparable with ==, unlike time.Time
	size    int64
	mode    fs.FileMode
}

// storeListing returns every path under home with its modification time,
// size and mode.
func storeListing(t *testing.T, home string) map[string]storeFileState {
	t.Helper()
	listing := map[string]storeFileState{}
	err := filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		listing[path] = storeFileState{modTime: info.ModTime().UnixNano(), size: info.Size(), mode: info.Mode()}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", home, err)
	}
	return listing
}

// TestThreadShowLeavesStoreUnchanged fails on a verb that runs Reconcile,
// stamps the format or writes an event-log line.
func TestThreadShowLeavesStoreUnchanged(t *testing.T) {
	for _, tc := range []struct {
		name string
		torn bool
	}{
		{name: "clean"},
		{name: "torn turn journal", torn: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ops, home := memopstest.Open(t, backend.Git)
			id := memopstest.SeedThread(t, ops, "prj_1", "kept").Spine.ID
			if tc.torn {
				if err := ops.JournalTurn(context.Background(), "t7", memops.TurnContentPrompt, []byte("orphaned prompt")); err != nil {
					t.Fatalf("JournalTurn: %v", err)
				}
			}
			before := storeListing(t, home)

			if _, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "thread", "show", id); err != nil {
				t.Fatalf("thread show %s: %v\n%s", id, err, stderr)
			}

			if after := storeListing(t, home); !maps.Equal(before, after) {
				for path, st := range after {
					if prev, ok := before[path]; !ok || prev != st {
						t.Errorf("changed or added: %s", path)
					}
				}
				for path := range before {
					if _, ok := after[path]; !ok {
						t.Errorf("removed: %s", path)
					}
				}
			}
		})
	}
}
