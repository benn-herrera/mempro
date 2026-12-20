package measure

import (
	"context"
	"maps"
	"slices"
	"testing"

	"mempro/internal/memops"
	"mempro/internal/memops/memopstest"
)

// RecallCacheLocator is the interface through which NewService finds a
// store's recall cache directory.
type RecallCacheLocator = recallCacheLocator

// SeedThread creates rec's thread through ops, with metadata matching rec,
// and writes each entry of excerpts as its turn, in turn order. With no
// excerpts the thread holds only its metadata and rec.TurnCount stays as
// given; otherwise the thread's turn count ends at its last excerpt's turn.
func SeedThread(t *testing.T, ops memops.MemoryOps, rec memops.SpineRecord, excerpts map[int]string) {
	t.Helper()
	turns := slices.Sorted(maps.Keys(excerpts))
	first := ""
	if len(turns) > 0 {
		rec.TurnCount, first = turns[0], excerpts[turns[0]]
		turns = turns[1:]
	}
	if err := ops.CreateThread(context.Background(), memopstest.SpineWrite(rec, first)); err != nil {
		t.Fatalf("seed %s: %v", rec.ID, err)
	}
	for _, turn := range turns {
		WriteExcerpt(t, ops, rec.ID, turn, excerpts[turn])
	}
}

// WriteExcerpt writes text as turn of thread id through ops: an
// engagement at that turn that leaves the thread's other metadata as it
// is. A turn that already holds an excerpt has it replaced.
func WriteExcerpt(t *testing.T, ops memops.MemoryOps, id string, turn int, text string) {
	t.Helper()
	ctx := context.Background()
	rec, found, err := ops.FindThread(ctx, id)
	if err != nil || !found {
		t.Fatalf("find %s: found=%v err=%v", id, found, err)
	}
	rec.TurnCount = turn
	if err := ops.EngageThread(ctx, memopstest.SpineWrite(rec, text)); err != nil {
		t.Fatalf("write %s turn %d: %v", id, turn, err)
	}
}
