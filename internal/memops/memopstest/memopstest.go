// Package memopstest holds the MemoryOps port's test fixtures and its
// contract suite (Run), which every adapter's tests run so each backend
// answers to one set of expectations.
package memopstest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
)

// Open opens a fresh store of the backend named name in a new temporary
// directory, ready as a process open leaves it (Init, then Reconcile), and
// returns it with the directory. The store is closed when the test ends.
func Open(t testing.TB, name string) (memops.MemoryOps, string) {
	t.Helper()
	dir := t.TempDir()
	return OpenIn(t, name, dir), dir
}

// OpenIn is Open in the directory dir.
func OpenIn(t testing.TB, name, dir string) memops.MemoryOps {
	t.Helper()
	ops, _ := OpenInClosable(t, name, dir)
	return ops
}

// OpenInClosable is OpenIn that also returns the store's close function.
// The end of the test closes the store only if that function has not been
// called; each call of it reaches the store.
func OpenInClosable(t testing.TB, name, dir string) (memops.MemoryOps, func(context.Context) error) {
	t.Helper()
	ops := openReady(t, name, dir)
	return ops, closeAtEnd(t, ops)
}

// Reopen opens the existing store in dir again, as a new process would
// before its Reconcile, and closes it when the test ends.
func Reopen(t testing.TB, name, dir string) memops.MemoryOps {
	t.Helper()
	ops, _ := ReopenClosable(t, name, dir)
	return ops
}

// ReopenClosable is Reopen that also returns the store's close function,
// as OpenInClosable does.
func ReopenClosable(t testing.TB, name, dir string) (memops.MemoryOps, func(context.Context) error) {
	t.Helper()
	ops, err := backend.Open(dir, name)
	if err != nil {
		t.Fatalf("reopen %s store in %s: %v", name, dir, err)
	}
	return ops, closeAtEnd(t, ops)
}

// openReady is OpenIn without the close at the end of the test.
func openReady(t testing.TB, name, dir string) memops.MemoryOps {
	t.Helper()
	ctx := context.Background()
	ops, err := backend.Open(dir, name)
	if err != nil {
		t.Fatalf("open %s store in %s: %v", name, dir, err)
	}
	if err := ops.Init(ctx, memops.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if _, err := ops.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	return ops
}

// closeAtEnd returns the function that closes ops, and closes ops when the
// test ends unless that function has been called: the port allows no call
// after Close.
func closeAtEnd(t testing.TB, ops memops.MemoryOps) func(context.Context) error {
	closed := false
	closeOps := func(ctx context.Context) error {
		closed = true
		return ops.Close(ctx)
	}
	t.Cleanup(func() {
		if closed {
			return
		}
		if err := closeOps(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return closeOps
}

// SeedThread creates a thread in project through the port, one committed
// owner turn per excerpt, and returns the last write. The thread's id
// comes from NextThreadID; its timestamps from the clock.
func SeedThread(t testing.TB, ops memops.MemoryOps, project string, excerpts ...string) memops.ThreadWrite {
	t.Helper()
	ctx := context.Background()
	id, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	var w memops.ThreadWrite
	for i, excerpt := range excerpts {
		w = threadWrite(id, project, i+1, excerpt)
		turnID := fmt.Sprintf("seed-%s-%d", id, i+1)
		if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt "+turnID)); err != nil {
			t.Fatalf("JournalTurn %s: %v", turnID, err)
		}
		write := ops.EngageThread
		if i == 0 {
			write = ops.CreateThread
		}
		if err := write(ctx, w); err != nil {
			t.Fatalf("write %s turn %d: %v", id, i+1, err)
		}
		if err := ops.CommitTurn(ctx, turnID, "seed"); err != nil {
			t.Fatalf("CommitTurn %s: %v", turnID, err)
		}
	}
	return w
}

// SpineWrite is the write of rec's thread with metadata mirroring rec and
// excerpt as turn rec.TurnCount; an empty excerpt writes the metadata
// alone.
func SpineWrite(rec memops.SpineRecord, excerpt string) memops.ThreadWrite {
	meta := memops.ThreadMeta{
		ID:              rec.ID,
		Project:         rec.Project,
		Anchors:         rec.Anchors,
		Summary:         rec.Summary,
		State:           rec.State,
		Description:     rec.Description,
		Created:         rec.Created,
		LastEngaged:     rec.LastEngaged,
		StateChanged:    rec.StateChanged,
		TurnCount:       rec.TurnCount,
		RecallFires:     rec.RecallFires,
		LastEngagedTurn: rec.LastEngagedTurn,
	}
	return memops.ThreadWrite{Spine: rec, Meta: meta, TurnExcerpt: excerpt}
}

// threadWrite is the write that records excerpt as turn of thread id,
// with every metadata field set.
func threadWrite(id, project string, turn int, excerpt string) memops.ThreadWrite {
	now := clock.Timeline().UTC().Format(time.RFC3339)
	anchors := []string{"alpha", "beta", "gamma", "delta"}
	spine := memops.SpineRecord{
		ID:                     id,
		Project:                project,
		Anchors:                anchors,
		Summary:                "summary of " + id + ": naïve façade",
		State:                  memops.ThreadActive,
		AnchorsProjectedAtTurn: turn,
		Description:            "description of " + id,
		Created:                now,
		LastEngaged:            now,
		StateChanged:           now,
		TurnCount:              turn,
		RecallFires:            1,
		LastEngagedTurn:        turn,
	}
	meta := memops.ThreadMeta{
		ID:              id,
		Project:         project,
		Anchors:         anchors,
		Summary:         spine.Summary,
		State:           spine.State,
		Description:     spine.Description,
		Created:         now,
		LastEngaged:     now,
		StateChanged:    now,
		TurnCount:       turn,
		RecallFires:     1,
		LastEngagedTurn: turn,
		HistorySymbols: []memops.HistorySymbol{{
			Raw:            "Alpha",
			Normalized:     "alpha",
			FirstSeenTurn:  1,
			Count:          turn,
			Source:         memops.SourceModel,
			Lifecycle:      memops.LifecycleActive,
			EverCentral:    true,
			LastActiveTurn: turn,
			DerivedFrom:    []string{"thr_0"},
		}},
	}
	return memops.ThreadWrite{Spine: spine, Meta: meta, TurnExcerpt: excerpt}
}
