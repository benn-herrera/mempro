package dedup

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"mempro/internal/memops"
)

func updateAt(turn int) time.Time { return time.Date(2026, 5, 9, 4, turn, 0, 0, time.UTC) }

// numberedLines returns n lines "line <i>", with line changed replaced.
func numberedLines(n, changed int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		if i == changed {
			fmt.Fprintf(&b, "changed %d\n", i)
			continue
		}
		fmt.Fprintf(&b, "line %d\n", i)
	}
	return b.String()
}

func writeEvent(path, content string) memops.FileEvent {
	return memops.FileEvent{Kind: memops.FileEventWrite, Path: path, Content: content}
}

// prevOf reads back the given contents by content id; any other id is not
// found.
func prevOf(contents ...string) func(string) ([]byte, bool, error) {
	byID := make(map[string]string, len(contents))
	for _, c := range contents {
		byID[ContentID([]byte(c))] = c
	}
	return func(id string) ([]byte, bool, error) {
		c, ok := byID[id]
		if !ok {
			return nil, false, nil
		}
		return []byte(c), true, nil
	}
}

func mustUpdateTracked(t *testing.T, entries []memops.TrackedFileEntry, events []memops.FileEvent, turn int, prev func(string) ([]byte, bool, error)) TrackedUpdate {
	t.Helper()
	got, err := UpdateTracked(entries, events, turn, updateAt(turn), prev)
	if err != nil {
		t.Fatalf("UpdateTracked: %v", err)
	}
	return got
}

// entryAt is a.go's entry holding content at turn.
func entryAt(content string, turn int) memops.TrackedFileEntry {
	return memops.TrackedFileEntry{Path: "a.go", ID: ContentID([]byte(content)), Size: len(content), Turn: turn, At: updateAt(turn)}
}

func blobWrite(content string) TrackedWrite {
	return TrackedWrite{Blob: ContentID([]byte(content)), Data: []byte(content)}
}

func assertUpdate(t *testing.T, got, want TrackedUpdate) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("update =\n%+v\nwant\n%+v", got, want)
	}
}

func TestUpdateTrackedFirstEventCreatesEntry(t *testing.T) {
	got := mustUpdateTracked(t, nil, []memops.FileEvent{writeEvent("a.go", "hello\n")}, 1, prevOf())

	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{entryAt("hello\n", 1)},
		Writes:  []TrackedWrite{blobWrite("hello\n")},
	})
}

func TestUpdateTrackedChangeRecordsDiff(t *testing.T) {
	v1, v2 := numberedLines(40, 0), numberedLines(40, 20)
	id1, id2 := ContentID([]byte(v1)), ContentID([]byte(v2))
	diff, kept := Diff(v1, v2)
	if !kept {
		t.Fatal("fixture diff is not kept; the test needs a kept one")
	}

	got := mustUpdateTracked(t, []memops.TrackedFileEntry{entryAt(v1, 1)}, []memops.FileEvent{writeEvent("a.go", v2)}, 2, prevOf(v1))

	want := entryAt(v2, 2)
	want.Changes = []memops.TrackedFileChange{{Turn: 2, At: updateAt(2), From: id1, To: id2, Diff: true, Size: len(diff)}}
	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{want},
		Writes:  []TrackedWrite{{Diff: DiffRef{id1, id2}, Data: []byte(diff)}, blobWrite(v2)},
	})
}

func TestUpdateTrackedUnchangedReadMovesOnlyTurnAndAt(t *testing.T) {
	v1 := numberedLines(10, 0)
	read := memops.FileEvent{Kind: memops.FileEventRead, Path: "a.go", Content: v1}

	got := mustUpdateTracked(t, []memops.TrackedFileEntry{entryAt(v1, 1)}, []memops.FileEvent{read}, 3, prevOf(v1))

	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{entryAt(v1, 3)},
		Writes:  []TrackedWrite{blobWrite(v1)},
	})
}

func TestUpdateTrackedChangesTrimToWindow(t *testing.T) {
	versions := LiveDiffWindow + 3
	var entries []memops.TrackedFileEntry
	var ids, contents []string
	for i := 0; i < versions; i++ {
		v := numberedLines(40, i)
		ids = append(ids, ContentID([]byte(v)))
		entries = mustUpdateTracked(t, entries, []memops.FileEvent{writeEvent("a.go", v)}, i+1, prevOf(contents...)).Entries
		contents = append(contents, v)
	}

	changes := entries[0].Changes
	if len(changes) != LiveDiffWindow {
		t.Fatalf("changes = %d, want %d", len(changes), LiveDiffWindow)
	}
	for k, c := range changes {
		j := versions - LiveDiffWindow + k
		if c.From != ids[j-1] || c.To != ids[j] || c.Turn != j+1 {
			t.Errorf("change %d = %+v, want %s -> %s at turn %d", k, c, ids[j-1], ids[j], j+1)
		}
	}
}

func TestUpdateTrackedSkippedDiffRecordsNoDiff(t *testing.T) {
	v1, v2 := "alpha\nbeta\n", "gamma\ndelta\n"
	if _, kept := Diff(v1, v2); kept {
		t.Fatal("fixture diff is kept; the test needs a skipped one")
	}

	got := mustUpdateTracked(t, []memops.TrackedFileEntry{entryAt(v1, 1)}, []memops.FileEvent{writeEvent("a.go", v2)}, 2, prevOf(v1))

	want := entryAt(v2, 2)
	want.Changes = []memops.TrackedFileChange{{Turn: 2, At: updateAt(2), From: ContentID([]byte(v1)), To: ContentID([]byte(v2))}}
	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{want},
		Writes:  []TrackedWrite{blobWrite(v2)},
	})
}

func TestUpdateTrackedUnreadablePreviousRecordsNoDiff(t *testing.T) {
	a1, a2 := numberedLines(40, 0), numberedLines(40, 20)

	got := mustUpdateTracked(t, []memops.TrackedFileEntry{entryAt(a1, 1)},
		[]memops.FileEvent{writeEvent("a.go", a2), writeEvent("b.go", "b\n")}, 2, prevOf())

	a := entryAt(a2, 2)
	a.Changes = []memops.TrackedFileChange{{Turn: 2, At: updateAt(2), From: ContentID([]byte(a1)), To: ContentID([]byte(a2))}}
	b := entryAt("b\n", 2)
	b.Path = "b.go"
	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{a, b},
		Writes:  []TrackedWrite{blobWrite(a2), blobWrite("b\n")},
	})
}

func TestUpdateTrackedFailsOnCorruptPrevious(t *testing.T) {
	v1, v2 := numberedLines(40, 0), numberedLines(40, 20)
	entries := []memops.TrackedFileEntry{entryAt(v1, 1)}
	events := []memops.FileEvent{writeEvent("a.go", v2)}
	corrupt := func(id string) ([]byte, bool, error) {
		return nil, false, fmt.Errorf("tracked content %s hashes to %s", id, ContentID([]byte("other")))
	}

	if _, err := UpdateTracked(entries, events, 2, updateAt(2), corrupt); err == nil {
		t.Fatal("UpdateTracked with a corrupt previous content: err = nil, want an error")
	}

	got := mustUpdateTracked(t, entries, events, 2, prevOf())
	if c := got.Entries[0].Changes; len(c) != 1 || c[0].Diff {
		t.Errorf("not-found previous: changes = %+v, want one change with no diff", c)
	}
}

// A path's earlier content in the same call diffs from what that event
// wrote, though prev cannot read it.
func TestUpdateTrackedDiffsFromContentWrittenEarlierInCall(t *testing.T) {
	v1, v2 := numberedLines(40, 0), numberedLines(40, 20)
	id1, id2 := ContentID([]byte(v1)), ContentID([]byte(v2))
	diff, _ := Diff(v1, v2)

	got := mustUpdateTracked(t, nil, []memops.FileEvent{writeEvent("c.go", v1), writeEvent("c.go", v2)}, 3, prevOf())

	want := entryAt(v2, 3)
	want.Path = "c.go"
	want.Changes = []memops.TrackedFileChange{{Turn: 3, At: updateAt(3), From: id1, To: id2, Diff: true, Size: len(diff)}}
	assertUpdate(t, got, TrackedUpdate{
		Entries: []memops.TrackedFileEntry{want},
		Writes:  []TrackedWrite{blobWrite(v1), {Diff: DiffRef{id1, id2}, Data: []byte(diff)}, blobWrite(v2)},
	})
}
