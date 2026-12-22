package memopstest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/dedup"
	"mempro/internal/directive"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/opstate"
)

// Backend is what Run needs to know of the backend under test.
type Backend struct {
	// Name is the backend's name in internal/memops/backend.
	Name string
	// CorruptArchive alters the stored bytes of threadID's archived
	// content in the store directory dir, so restoring it must fail its
	// integrity check. It comes from the backend's own test support.
	CorruptArchive func(dir, threadID string) error
}

// Run is the port's contract suite: each case checks a guarantee the port
// carries whatever the backend, on a fresh store of b with the clock
// pinned. Its oracle is the values the case writes, never the adapter's
// output.
func Run(t *testing.T, b Backend) {
	t.Run("ThreadReadsBackAsWritten", func(t *testing.T) { threadReadsBackAsWritten(t, b) })
	t.Run("ExcerptOrder", func(t *testing.T) { excerptOrder(t, b) })
	t.Run("ThreadIDsAcrossProjects", func(t *testing.T) { threadIDsAcrossProjects(t, b) })
	t.Run("ThreadIDNotReusedAfterArchival", func(t *testing.T) { threadIDNotReusedAfterArchival(t, b) })
	t.Run("TrackedContentAndDiffs", func(t *testing.T) { trackedContentAndDiffs(t, b) })
	t.Run("DirectivesReadBack", func(t *testing.T) { directivesReadBack(t, b) })
	t.Run("ArchiveAndRestore", func(t *testing.T) { archiveAndRestore(t, b) })
	t.Run("RestoreSealVerify", func(t *testing.T) { restoreSealVerify(t, b) })
	t.Run("TornTurn", func(t *testing.T) { tornTurn(t, b) })
	t.Run("TornOnlyJournal", func(t *testing.T) { tornOnlyJournal(t, b) })
	t.Run("CommittedTurn", func(t *testing.T) { committedTurn(t, b) })
	t.Run("TurnOutlivesWriteContext", func(t *testing.T) { turnOutlivesWriteContext(t, b) })
	t.Run("InProcessRecovery", func(t *testing.T) { inProcessRecovery(t, b) })
	t.Run("DaySeal", func(t *testing.T) { daySeal(t, b) })
	t.Run("SealAnchoredOnCommittedTurns", func(t *testing.T) { sealAnchoredOnCommittedTurns(t, b) })
	t.Run("SealedDaysAndDump", func(t *testing.T) { sealedDaysAndDump(t, b) })
	t.Run("LifeEventsOnlyForCommittedState", func(t *testing.T) { lifeEventsOnlyForCommittedState(t, b) })
	t.Run("LifeEventsOnFoldedGapDays", func(t *testing.T) { lifeEventsOnFoldedGapDays(t, b) })
	t.Run("LifeEventsProjectCreated", func(t *testing.T) { lifeEventsProjectCreated(t, b) })
	t.Run("LifeEventsCreatedAndArchivedBetweenSeals", func(t *testing.T) { lifeEventsCreatedAndArchivedBetweenSeals(t, b) })
	t.Run("TornLogTail", func(t *testing.T) { tornLogTail(t, b) })
	t.Run("StoreLines", func(t *testing.T) { storeLines(t, b) })
}

// pinnedAt is the instant every case starts at; nextMorning is the
// morning after it. projects are the project ids threads are written to.
var (
	pinnedAt    = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	nextMorning = time.Date(2026, 5, 2, 9, 0, 0, 0, time.UTC)
	projects    = []string{"prj_1", "prj_2"}
)

// pinClock pins the timeline clock at pinnedAt for the test and returns
// the instant it reads, which the test may move.
func pinClock(t *testing.T) *time.Time {
	now := pinnedAt
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	return &now
}

// threadReadsBackAsWritten: a thread created and engaged reads back with
// metadata equal and each excerpt's text byte-identical, edge bytes
// included. Fails on an adapter that trims or normalizes text.
func threadReadsBackAsWritten(t *testing.T, b Backend) {
	pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	excerpts := []struct{ edge, text string }{
		{"trailing newline", "ends in a newline\n"},
		{"CRLF", "line one\r\nline two"},
		{"blank-line separator", "paragraph one\n\nparagraph two"},
		{"non-ASCII", "naïve façade, 日本語, ✓"},
	}
	var texts []string
	for _, e := range excerpts {
		texts = append(texts, e.text)
	}
	w := SeedThread(t, ops, projects[0], texts...)
	id := w.Spine.ID

	meta, err := ops.LoadThreadMeta(ctx, id)
	if err != nil {
		t.Fatalf("LoadThreadMeta: %v", err)
	}
	if !reflect.DeepEqual(meta, w.Meta) {
		t.Errorf("metadata read back\n got %+v\nwant %+v", meta, w.Meta)
	}
	rec, found, err := ops.FindThread(ctx, id)
	if err != nil || !found {
		t.Fatalf("FindThread %s: found=%v err=%v", id, found, err)
	}
	if !reflect.DeepEqual(rec, w.Spine) {
		t.Errorf("registry record read back\n got %+v\nwant %+v", rec, w.Spine)
	}
	got, err := ops.LoadThreadExcerpts(ctx, id)
	if err != nil {
		t.Fatalf("LoadThreadExcerpts: %v", err)
	}
	if len(got) != len(excerpts) {
		t.Fatalf("LoadThreadExcerpts returned %d excerpts, want %d", len(got), len(excerpts))
	}
	for i, e := range excerpts {
		if got[i].TurnNumber != i+1 || got[i].Text != e.text {
			t.Errorf("excerpt with %s: got turn %d %q, want turn %d %q", e.edge, got[i].TurnNumber, got[i].Text, i+1, e.text)
		}
	}
}

// excerptOrder: excerpts come back newest first under the early-stop
// read, which stops when told to, and oldest first under
// LoadThreadExcerpts. Fails on unordered storage reads.
func excerptOrder(t *testing.T, b Backend) {
	pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	written := []string{"excerpt one", "excerpt two", "excerpt three", "excerpt four", "excerpt five"}
	id := SeedThread(t, ops, projects[0], written...).Spine.ID

	oldest, err := ops.LoadThreadExcerpts(ctx, id)
	if err != nil {
		t.Fatalf("LoadThreadExcerpts: %v", err)
	}
	if got := excerptTexts(oldest); !slices.Equal(got, written) {
		t.Errorf("LoadThreadExcerpts order: got %q, want %q", got, written)
	}

	newestFirst := slices.Clone(written)
	slices.Reverse(newestFirst)
	var all []memops.ThreadExcerpt
	if err := ops.WalkThreadExcerptsNewestFirst(ctx, id, func(e memops.ThreadExcerpt) bool {
		all = append(all, e)
		return true
	}); err != nil {
		t.Fatalf("WalkThreadExcerptsNewestFirst: %v", err)
	}
	if got := excerptTexts(all); !slices.Equal(got, newestFirst) {
		t.Errorf("newest-first walk: got %q, want %q", got, newestFirst)
	}

	var stopped []memops.ThreadExcerpt
	if err := ops.WalkThreadExcerptsNewestFirst(ctx, id, func(e memops.ThreadExcerpt) bool {
		stopped = append(stopped, e)
		return len(stopped) < 2
	}); err != nil {
		t.Fatalf("WalkThreadExcerptsNewestFirst with early stop: %v", err)
	}
	if got := excerptTexts(stopped); !slices.Equal(got, newestFirst[:2]) {
		t.Errorf("early-stop walk: got %q, want %q", got, newestFirst[:2])
	}
}

func excerptTexts(es []memops.ThreadExcerpt) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Text)
	}
	return out
}

// threadIDsAcrossProjects: ListThreads is sorted by id across projects,
// and NextThreadID never repeats an id from another project. Fails on
// map-ordered lists or per-project ids.
func threadIDsAcrossProjects(t *testing.T, b Backend) {
	pinClock(t)
	ops, _ := Open(t, b.Name)
	var created []string
	for i := range 11 {
		id := SeedThread(t, ops, projects[i%len(projects)], "excerpt").Spine.ID
		if slices.Contains(created, id) {
			t.Fatalf("NextThreadID repeated %s across projects (allocated so far %v)", id, created)
		}
		created = append(created, id)
	}
	recs, err := ops.ListThreads(context.Background(), memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	var listed []string
	for _, r := range recs {
		listed = append(listed, r.ID)
	}
	if want := slices.Sorted(slices.Values(created)); !slices.Equal(listed, want) {
		t.Errorf("ListThreads order: got %v, want %v", listed, want)
	}
}

// threadIDNotReusedAfterArchival: archiving the highest-numbered thread
// does not free its id; NextThreadID returns neither seeded id. Fails on a
// maximum taken over the live registry alone.
func threadIDNotReusedAfterArchival(t *testing.T, b Backend) {
	pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	first := SeedThread(t, ops, projects[0], "kept").Spine.ID
	second := SeedThread(t, ops, projects[0], "archived").Spine.ID
	if _, err := ops.ArchiveThreads(ctx, []string{second}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	next, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	if next == first || next == second {
		t.Errorf("NextThreadID %s reuses an id of %s, %s", next, first, second)
	}
}

// trackedContentAndDiffs: tracked content and diffs read back
// byte-identical to what RecordFileEvents stored, the content id and diff
// computed by the shared dedup rules from the bytes written.
func trackedContentAndDiffs(t *testing.T, b Backend) {
	pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	id := SeedThread(t, ops, projects[0], "files excerpt").Spine.ID

	var lines []string
	for i := range 40 {
		lines = append(lines, "line "+strings.Repeat("·", i%5)+" naïve\r\n")
	}
	before := strings.Join(lines, "")
	lines[20] = "line changed ✓\r\n"
	after := strings.Join(lines, "") + "no trailing newline"
	wantDiff, kept := dedup.Diff(before, after)
	if !kept {
		t.Fatalf("test contents leave no kept diff; choose a smaller change")
	}
	const path = "src/edge.txt"
	events := []memops.FileEvent{
		{Kind: memops.FileEventWrite, Path: path, Content: before},
		{Kind: memops.FileEventWrite, Path: path, Content: after},
	}
	at := clock.Timeline().Format(time.RFC3339)
	if err := ops.RecordFileEvents(ctx, id, 1, at, events); err != nil {
		t.Fatalf("RecordFileEvents: %v", err)
	}

	entries, err := ops.LoadTrackedFiles(ctx, id)
	if err != nil {
		t.Fatalf("LoadTrackedFiles: %v", err)
	}
	beforeID, afterID := dedup.ContentID([]byte(before)), dedup.ContentID([]byte(after))
	if len(entries) != 1 || entries[0].Path != path || entries[0].ID != afterID {
		t.Fatalf("tracked files: got %+v, want one entry for %s at %s", entries, path, afterID)
	}
	for _, c := range []struct{ id, want string }{{beforeID, before}, {afterID, after}} {
		got, err := ops.LoadTrackedContent(ctx, id, c.id)
		if err != nil {
			t.Fatalf("LoadTrackedContent %s: %v", c.id, err)
		}
		if string(got) != c.want {
			t.Errorf("tracked content %s: got %q, want %q", c.id, got, c.want)
		}
	}
	gotDiff, err := ops.LoadTrackedDiff(ctx, id, beforeID, afterID)
	if err != nil {
		t.Fatalf("LoadTrackedDiff: %v", err)
	}
	if string(gotDiff) != wantDiff {
		t.Errorf("tracked diff: got %q, want %q", gotDiff, wantDiff)
	}
}

// directivesReadBack: directive files read back byte-identical, in render
// order, through the directive read.
func directivesReadBack(t *testing.T, b Backend) {
	pinClock(t)
	ops, dir := Open(t, b.Name)
	ctx := context.Background()
	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	files := []struct{ path, body string }{
		{filepath.Join(directive.Dir(dir), directive.DefaultsFile), "defaults directive\r\nsecond line\n"},
		{filepath.Join(directive.Dir(dir), directive.UserFile), "user directive: naïve ✓\n\nafter a blank line"},
		{filepath.Join(directive.Dir(dir), res.Project.ID, directive.ProjectFile), "project directive\n"},
	}
	var want []string
	for _, f := range files {
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(f.path, []byte(f.body), 0o644); err != nil {
			t.Fatalf("write %s: %v", f.path, err)
		}
		want = append(want, f.body)
	}
	sections, err := ops.LoadDirectives(ctx, res.Project)
	if err != nil {
		t.Fatalf("LoadDirectives: %v", err)
	}
	var got []string
	for _, s := range sections {
		got = append(got, s.Body)
	}
	if !slices.Equal(got, want) {
		t.Errorf("directive bodies: got %q, want %q", got, want)
	}
}

// archiveAndRestore: an archived thread is listed, restores in state wip
// with byte-identical excerpts and its entry stamped RecoveredAt; once the
// backend's test support corrupts a thread's archived bytes, its restore
// fails with ErrArchiveIntegrity and the registry does not change. Fails
// on an adapter that restores without the hash check.
func archiveAndRestore(t *testing.T, b Backend) {
	pinClock(t)
	ops, dir := Open(t, b.Name)
	ctx := context.Background()
	written := []string{"archived one", "archived two: naïve ✓"}
	id := SeedThread(t, ops, projects[0], written...).Spine.ID
	if _, err := ops.ArchiveThreads(ctx, []string{id}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	if _, found := archiveEntry(t, ops, id); !found {
		t.Fatalf("%s not listed after ArchiveThreads", id)
	}
	rec, err := ops.RecoverThread(ctx, id)
	if err != nil {
		t.Fatalf("RecoverThread: %v", err)
	}
	if rec.State != memops.ThreadWIP {
		t.Errorf("restored state %q, want %q", rec.State, memops.ThreadWIP)
	}
	excerpts, err := ops.LoadThreadExcerpts(ctx, id)
	if err != nil {
		t.Fatalf("LoadThreadExcerpts after restore: %v", err)
	}
	if got := excerptTexts(excerpts); !slices.Equal(got, written) {
		t.Errorf("restored excerpts: got %q, want %q", got, written)
	}
	entry, _ := archiveEntry(t, ops, id)
	if at, err := time.Parse(time.RFC3339, entry.RecoveredAt); err != nil || !at.Equal(pinnedAt) {
		t.Errorf("entry RecoveredAt %q, want %s", entry.RecoveredAt, pinnedAt.Format(time.RFC3339))
	}

	corrupt := SeedThread(t, ops, projects[0], "to be corrupted").Spine.ID
	if _, err := ops.ArchiveThreads(ctx, []string{corrupt}); err != nil {
		t.Fatalf("ArchiveThreads %s: %v", corrupt, err)
	}
	if err := b.CorruptArchive(dir, corrupt); err != nil {
		t.Fatalf("CorruptArchive: %v", err)
	}
	registry, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	if _, err := ops.RecoverThread(ctx, corrupt); !errors.Is(err, memops.ErrArchiveIntegrity) {
		t.Fatalf("RecoverThread of corrupted archive: got %v, want ErrArchiveIntegrity", err)
	}
	after, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	if !reflect.DeepEqual(after, registry) {
		t.Errorf("registry changed by a failed restore\n got %+v\nwant %+v", after, registry)
	}
}

// restoreSealVerify: a thread archived, restored and sealed the next
// morning verifies clean, and so does the same thread archived, restored
// and sealed a second time; the second restore's excerpts read back as
// written. The hash an archival records covers the rows it archived, so a
// healthy store verifies clean (SPEC §3.8.1). Fails on an adapter that
// hashes the thread's latest history rows, which the seal after a restore
// replaces with the restored ones.
func restoreSealVerify(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	written := []string{"archived twice", "restored twice: naïve ✓"}
	id := SeedThread(t, ops, projects[0], written...).Spine.ID
	for round := 1; round <= 2; round++ {
		if _, err := ops.ArchiveThreads(ctx, []string{id}); err != nil {
			t.Fatalf("round %d: ArchiveThreads: %v", round, err)
		}
		if _, err := ops.RecoverThread(ctx, id); err != nil {
			t.Fatalf("round %d: RecoverThread: %v", round, err)
		}
		*now = now.AddDate(0, 0, 1)
		res, err := ops.MaybeDayBarrier(ctx)
		if err != nil {
			t.Fatalf("round %d: MaybeDayBarrier: %v", round, err)
		}
		if len(res.DaysSealed) == 0 {
			t.Fatalf("round %d: the morning after the restore sealed no day", round)
		}
		rep, err := ops.Verify(ctx)
		if err != nil {
			t.Fatalf("round %d: Verify: %v", round, err)
		}
		if len(rep.Errors) > 0 {
			t.Errorf("round %d: Verify after restore and seal reported errors: %+v", round, rep.Errors)
		}
	}
	excerpts, err := ops.LoadThreadExcerpts(ctx, id)
	if err != nil {
		t.Fatalf("LoadThreadExcerpts after the second restore: %v", err)
	}
	if got := excerptTexts(excerpts); !slices.Equal(got, written) {
		t.Errorf("excerpts after the second restore: got %q, want %q", got, written)
	}
}

// archiveEntry returns id's entry in ListArchivedThreads.
func archiveEntry(t *testing.T, ops memops.MemoryOps, id string) (memops.ArchiveEntry, bool) {
	t.Helper()
	entries, err := ops.ListArchivedThreads(context.Background())
	if err != nil {
		t.Fatalf("ListArchivedThreads: %v", err)
	}
	for _, e := range entries {
		if e.ThrID == id {
			return e, true
		}
	}
	return memops.ArchiveEntry{}, false
}

// turnWrite journals a prompt and response for turnID and creates a thread
// in it, leaving the turn uncommitted. It returns the journaled bytes and
// the thread's id.
func turnWrite(t *testing.T, ops memops.MemoryOps, turnID string) (prompt, response []byte, id string) {
	t.Helper()
	ctx := context.Background()
	prompt = []byte("prompt: naïve\r\nsecond line\n")
	response = []byte("response\n\nafter a blank line ✓")
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, prompt); err != nil {
		t.Fatalf("JournalTurn prompt: %v", err)
	}
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentResponse, response); err != nil {
		t.Fatalf("JournalTurn response: %v", err)
	}
	id, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	if err := ops.CreateThread(ctx, threadWrite(id, projects[0], 1, "written in "+turnID)); err != nil {
		t.Fatalf("CreateThread: %v", err)
	}
	return prompt, response, id
}

// tornTurn: a turn whose writes are never committed is absent after a
// reopen and Reconcile, which names the turn and preserves its journaled
// bytes. Fails on turn writes that commit on their own.
func tornTurn(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	dir := t.TempDir()
	ops := openReady(t, b.Name, dir)
	const turnID = "torn-turn"
	prompt, response, id := turnWrite(t, ops, turnID)
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	rep, err := reopened.Reconcile(ctx)
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if _, found, err := reopened.FindThread(ctx, id); err != nil || found {
		t.Errorf("torn turn's thread %s: found=%v err=%v, want absent", id, found, err)
	}
	if rep.PreservedTurn != turnID {
		t.Errorf("report names turn %q, want %q", rep.PreservedTurn, turnID)
	}
	artifact, err := os.ReadFile(rep.PreservedContentPath)
	if err != nil {
		t.Fatalf("read preserved content %q: %v", rep.PreservedContentPath, err)
	}
	for _, journaled := range [][]byte{prompt, response} {
		if !bytes.Contains(artifact, journaled) {
			t.Errorf("preserved content lacks journaled bytes %q:\n%s", journaled, artifact)
		}
	}
}

// tornOnlyJournal: a journal with no well-formed record, left by a crash
// mid-append, is preserved byte-exact by Reconcile, reported as
// recovery.journal-recovered naming the preserved file, and released.
// Fails on a backend that preserves the bytes without reporting them, or
// reports them under another event.
func tornOnlyJournal(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	ops, dir := Open(t, b.Name)
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	const raw = `{"turn":"torn-only","kind":"prompt","bytes":"cut off mid-app`
	journal := opstate.JournalPath(dir)
	if err := os.WriteFile(journal, []byte(raw), 0o644); err != nil {
		t.Fatalf("tear journal: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	rep, err := reopened.Reconcile(ctx)
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	preserved, err := os.ReadFile(rep.PreservedContentPath)
	if err != nil {
		t.Fatalf("read preserved content %q: %v", rep.PreservedContentPath, err)
	}
	if string(preserved) != raw {
		t.Errorf("preserved content = %q, want the journal's bytes %q", preserved, raw)
	}
	event := memops.LogCategoryRecovery + "." + memops.RecoveryJournalRecovered
	named := "path=" + filepath.Base(rep.PreservedContentPath)
	if !slices.ContainsFunc(eventLines(t, dir), func(line string) bool {
		fields := strings.Fields(line)
		return len(fields) >= 2 && fields[1] == event && slices.Contains(fields, named)
	}) {
		t.Errorf("no %s line naming %s", event, named)
	}
	left, err := os.ReadFile(journal)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read journal: %v", err)
	}
	if len(left) != 0 {
		t.Errorf("journal after Reconcile = %q, want empty", left)
	}
}

// committedTurn: the same turn, committed, keeps its write and reconciles
// clean. Fails on a journal truncate before the commit.
func committedTurn(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	dir := t.TempDir()
	ops := openReady(t, b.Name, dir)
	const turnID = "committed-turn"
	_, _, id := turnWrite(t, ops, turnID)
	if err := ops.CommitTurn(ctx, turnID, "contract"); err != nil {
		t.Fatalf("CommitTurn: %v", err)
	}
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	rep, err := reopened.Reconcile(ctx)
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if _, found, err := reopened.FindThread(ctx, id); err != nil || !found {
		t.Errorf("committed turn's thread %s: found=%v err=%v, want present", id, found, err)
	}
	if !rep.Quiet() || rep.PreservedTurn != "" {
		t.Errorf("Reconcile after a committed turn reported a repair: %+v", rep)
	}
}

// turnOutlivesWriteContext: a turn whose first write's context is
// cancelled once the write returns, then committed on another context,
// keeps the write across a reopen. Fails on a turn transaction bound to
// its first write's context, which the cancel rolls back.
func turnOutlivesWriteContext(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	dir := t.TempDir()
	ops := openReady(t, b.Name, dir)
	const turnID = "outliving-turn"
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt "+turnID)); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	id, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	writeCtx, cancel := context.WithCancel(ctx)
	err = ops.CreateThread(writeCtx, threadWrite(id, projects[0], 1, "written in "+turnID))
	cancel()
	if err != nil {
		t.Fatalf("CreateThread: %v", err)
	}
	if err := ops.CommitTurn(context.Background(), turnID, "contract"); err != nil {
		t.Fatalf("CommitTurn: %v", err)
	}
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	if _, err := reopened.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if _, found, err := reopened.FindThread(ctx, id); err != nil || !found {
		t.Errorf("committed turn's thread %s: found=%v err=%v, want present", id, found, err)
	}
}

// inProcessRecovery: a turn that writes a new project and a thread and is
// never committed is rolled back by Reconcile on the same open store, and
// the next turn commits cleanly with only its own write. Fails on an
// adapter whose Reconcile leaves the rolled-back turn's write scope open,
// so the next commit stages paths the reset removed.
func inProcessRecovery(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	ops, _ := Open(t, b.Name)

	const tornID, nextID = "torn-turn", "next-turn"
	if err := ops.JournalTurn(ctx, tornID, memops.TurnContentPrompt, []byte("prompt "+tornID)); err != nil {
		t.Fatalf("JournalTurn %s: %v", tornID, err)
	}
	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: filepath.Join(t.TempDir(), "torn")})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	if res.Step != memops.StepCreated {
		t.Fatalf("ResolveActiveProject step %v, want a created project", res.Step)
	}
	tornThread, err := ops.NextThreadID(ctx)
	if err != nil {
		t.Fatalf("NextThreadID: %v", err)
	}
	if err := ops.CreateThread(ctx, threadWrite(tornThread, res.Project.ID, 1, "written in "+tornID)); err != nil {
		t.Fatalf("CreateThread: %v", err)
	}

	if _, err := ops.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	_, _, id := turnWrite(t, ops, nextID)
	if err := ops.CommitTurn(ctx, nextID, "contract"); err != nil {
		t.Fatalf("CommitTurn after in-process Reconcile: %v", err)
	}
	// The rolled-back turn's ids are free again after the reset, so its
	// writes are told apart by what they hold, not by id.
	metas, err := ops.ListProjects(ctx)
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	for _, m := range metas {
		if m.CurrentRootPath == res.Project.CurrentRootPath {
			t.Errorf("rolled-back turn's project %s (%s) is present", m.ID, m.CurrentRootPath)
		}
	}
	recs, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	var excerpts []string
	for _, r := range recs {
		es, err := ops.LoadThreadExcerpts(ctx, r.ID)
		if err != nil {
			t.Fatalf("LoadThreadExcerpts %s: %v", r.ID, err)
		}
		excerpts = append(excerpts, excerptTexts(es)...)
	}
	if !slices.Contains(excerpts, "written in "+nextID) {
		t.Errorf("committed turn's thread %s excerpt missing; store holds %q", id, excerpts)
	}
	if slices.Contains(excerpts, "written in "+tornID) {
		t.Errorf("rolled-back turn's excerpt is present; store holds %q", excerpts)
	}
}

// daySeal: two polls after midnight seal the completed day once. Fails on
// a seal that is not idempotent.
func daySeal(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	SeedThread(t, ops, projects[0], "the day's work")
	*now = nextMorning
	first, err := ops.MaybeDayBarrier(ctx)
	if err != nil {
		t.Fatalf("first poll: %v", err)
	}
	if len(first.DaysSealed) != 1 {
		t.Errorf("first poll after midnight sealed %v, want one day", first.DaysSealed)
	}
	second, err := ops.MaybeDayBarrier(ctx)
	if err != nil {
		t.Fatalf("second poll: %v", err)
	}
	if len(second.DaysSealed) != 0 {
		t.Errorf("second poll sealed %v again, want none", second.DaysSealed)
	}
}

// sealAnchoredOnCommittedTurns: the first seal is anchored on the store's
// creation or its latest committed turn, never on a standalone write.
//   - A store created under a later clock, with a turn committed on an
//     earlier day, seals that day at the next morning's poll. Fails on a
//     seal anchored on the creation day, which never seals a day before it.
//   - A store created under a later clock, with a standalone write three
//     days before its first turn, seals nothing the morning after that write
//     and exactly the turn's day the morning after the turn. Fails on an
//     anchor that a standalone write moves.
func sealAnchoredOnCommittedTurns(t *testing.T, b Backend) {
	ctx := context.Background()
	day := memops.DayIndexOf(pinnedAt)
	t.Run("CreatedLater", func(t *testing.T) {
		now := pinClock(t)
		*now = pinnedAt.AddDate(0, 6, 0)
		ops, _ := Open(t, b.Name)
		*now = pinnedAt
		SeedThread(t, ops, projects[0], "the day's work")
		*now = nextMorning
		res, err := ops.MaybeDayBarrier(ctx)
		if err != nil {
			t.Fatalf("poll: %v", err)
		}
		if !slices.Contains(res.DaysSealed, day) {
			t.Errorf("poll after a turn on day %d sealed %v, want it to hold %d", day, res.DaysSealed, day)
		}
	})
	t.Run("StandaloneWriteEarlier", func(t *testing.T) {
		now := pinClock(t)
		*now = pinnedAt.AddDate(0, 6, 0)
		ops, dir := Open(t, b.Name)
		*now = pinnedAt.AddDate(0, 0, -3)
		if _, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: filepath.Join(dir, "project")}); err != nil {
			t.Fatalf("ResolveActiveProject: %v", err)
		}
		*now = pinnedAt.AddDate(0, 0, -2)
		early, err := ops.MaybeDayBarrier(ctx)
		if err != nil {
			t.Fatalf("poll after the standalone write: %v", err)
		}
		if len(early.DaysSealed) != 0 {
			t.Errorf("poll the morning after a standalone write sealed %v, want none", early.DaysSealed)
		}
		*now = pinnedAt
		SeedThread(t, ops, projects[0], "the day's work")
		*now = nextMorning
		res, err := ops.MaybeDayBarrier(ctx)
		if err != nil {
			t.Fatalf("poll: %v", err)
		}
		if !slices.Equal(res.DaysSealed, []int{day}) {
			t.Errorf("poll after the first turn on day %d sealed %v, want exactly [%d]", day, res.DaysSealed, day)
		}
	})
}

// sealedDaysAndDump: two threads and the user directive file created on day
// 1, sealed; one thread engaged, the other archived and the directive file
// deleted on day 2, sealed; the engaged one engaged again on day 3,
// unsealed. The sealed days list ascending with the life events of each;
// a day's dump holds each record as written before its
// seal, the archived thread only before the seal after its archival, the
// directive only on day 1, and the day-3 write only in the current dump;
// day 3 is refused as unsealed. Fails on a dump that reads current rows for
// a past day or keeps a tombstoned key, on a seal that records no directive
// deletion, or on a day list out of order or missing its events.
func sealedDaysAndDump(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, dir := Open(t, b.Name)
	ctx := context.Background()
	project := projects[0]

	userDirective := filepath.Join(directive.Dir(dir), directive.UserFile)
	const userText = "the user's directive"
	if err := os.MkdirAll(filepath.Dir(userDirective), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userDirective, []byte(userText), 0o644); err != nil {
		t.Fatal(err)
	}

	a := SeedThread(t, ops, project, "a, turn one")
	gone := SeedThread(t, ops, project, "archived, turn one")
	aID, goneID := a.Spine.ID, gone.Spine.ID
	day1 := memops.DayIndexOf(pinnedAt)
	*now = nextMorning
	sealOnce(t, ops, day1)

	engaged := threadWrite(aID, project, 2, "a, turn two")
	if err := ops.EngageThread(ctx, engaged); err != nil {
		t.Fatalf("EngageThread day 2: %v", err)
	}
	if _, err := ops.ArchiveThreads(ctx, []string{goneID}); err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	if err := os.Remove(userDirective); err != nil {
		t.Fatal(err)
	}
	day2 := day1 + 1
	archivedAt := *now
	*now = nextMorning.AddDate(0, 0, 1)
	sealOnce(t, ops, day2)

	later := threadWrite(aID, project, 3, "a, turn three")
	if err := ops.EngageThread(ctx, later); err != nil {
		t.Fatalf("EngageThread day 3: %v", err)
	}

	days, err := ops.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays: %v", err)
	}
	created := pinnedAt.Format(time.RFC3339)
	wantDays := []memops.SealedDay{
		{Day: day1, Events: []memops.LifecycleEvent{
			{Kind: "thread", ID: aID, Event: "created", At: created},
			{Kind: "thread", ID: goneID, Event: "created", At: created},
		}},
		{Day: day2, Events: []memops.LifecycleEvent{
			{Kind: "thread", ID: goneID, Event: "archived", At: archivedAt.Format(time.RFC3339)},
		}},
	}
	if !reflect.DeepEqual(days, wantDays) {
		t.Errorf("ListSealedDays\n got %+v\nwant %+v", days, wantDays)
	}

	excerptKey := func(id string, turn int) string {
		return memops.StoreRecordExcerpt + " " + fmt.Sprintf("%s/%07d", id, turn)
	}
	threadKeys := func(w memops.ThreadWrite) map[string]any {
		return map[string]any{
			memops.StoreRecordThread + " " + w.Spine.ID:     w.Spine,
			memops.StoreRecordThreadMeta + " " + w.Spine.ID: w.Meta,
		}
	}
	want1 := threadKeys(a)
	maps.Copy(want1, threadKeys(gone))
	want1[excerptKey(aID, 1)] = "a, turn one"
	want1[excerptKey(goneID, 1)] = "archived, turn one"

	want2 := threadKeys(engaged)
	want2[excerptKey(aID, 1)] = "a, turn one"
	want2[excerptKey(aID, 2)] = "a, turn two"
	want2[memops.StoreRecordArchiveEntry+" "+goneID] = goneID

	wantNow := maps.Clone(want2)
	maps.Copy(wantNow, threadKeys(later))
	wantNow[excerptKey(aID, 3)] = "a, turn three"

	checkDump(t, "day 1", dumpOf(t, ops, &day1), want1)
	checkDump(t, "day 2", dumpOf(t, ops, &day2), want2)
	checkDump(t, "current", dumpOf(t, ops, nil), wantNow)

	userDirectiveIn := func(day *int) (string, bool) {
		var text string
		var found bool
		err := ops.DumpRecords(ctx, day, func(r memops.StoreRecord) error {
			if r.Kind == memops.StoreRecordDirective && r.Key == directive.UserFile {
				text, found = r.Text, true
			}
			return nil
		})
		if err != nil {
			t.Fatalf("DumpRecords: %v", err)
		}
		return text, found
	}
	if text, ok := userDirectiveIn(&day1); !ok || text != userText {
		t.Errorf("day 1 dump directive %s: got %q (present %v), want %q", directive.UserFile, text, ok, userText)
	}
	for name, d := range map[string]*int{"day 2": &day2, "current": nil} {
		if text, ok := userDirectiveIn(d); ok {
			t.Errorf("%s dump holds directive %s (%q), deleted on day 2", name, directive.UserFile, text)
		}
	}

	day3 := day2 + 1
	yielded := 0
	err = ops.DumpRecords(ctx, &day3, func(memops.StoreRecord) error { yielded++; return nil })
	if !errors.Is(err, memops.ErrDayNotSealed) {
		t.Errorf("DumpRecords of unsealed day %d: got %v, want ErrDayNotSealed", day3, err)
	}
	if yielded != 0 {
		t.Errorf("DumpRecords of unsealed day %d yielded %d records, want none", day3, yielded)
	}
}

// lifeEventsOnlyForCommittedState: a thread created inside a turn that
// never commits, with the thread.created line the turn writes, is rolled
// back at the next open; the seal records no created event for it. Fails
// on any life event sourced from the event log.
func lifeEventsOnlyForCommittedState(t *testing.T, b Backend) {
	now := pinClock(t)
	ctx := context.Background()
	dir := t.TempDir()
	ops := openReady(t, b.Name, dir)
	_, _, id := turnWrite(t, ops, "uncommitted-turn")
	if err := ops.Log(ctx, memops.LogCategoryThread, "created", id+" project="+projects[0]); err != nil {
		t.Fatalf("Log thread.created %s: %v", id, err)
	}
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	if _, err := reopened.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	*now = nextMorning
	sealOnce(t, reopened, memops.DayIndexOf(pinnedAt))
	days, err := reopened.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays: %v", err)
	}
	for _, d := range days {
		for _, ev := range d.Events {
			if ev.ID == id {
				t.Errorf("day %d records %+v for the uncommitted turn's thread", d.Day, ev)
			}
		}
	}
}

// lifeEventsOnFoldedGapDays: a thread created on day 1 and closed on day
// 2, with the first seal on the morning of day 4, has its created and
// retired events recorded under that seal, the one that folds days 1 and
// 2. Fails on a seal that records only events dated on the day it seals.
func lifeEventsOnFoldedGapDays(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	w := SeedThread(t, ops, projects[0], "the day's work")

	*now = pinnedAt.AddDate(0, 0, 1)
	closed := w.Spine
	closed.State = memops.ThreadResolved
	closed.StateChanged = now.Format(time.RFC3339)
	const turnID = "closing-turn"
	if err := ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt "+turnID)); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	if err := ops.EngageThread(ctx, SpineWrite(closed, "")); err != nil {
		t.Fatalf("EngageThread: %v", err)
	}
	if err := ops.CommitTurn(ctx, turnID, "contract"); err != nil {
		t.Fatalf("CommitTurn: %v", err)
	}

	*now = nextMorning.AddDate(0, 0, 2)
	day3 := memops.DayIndexOf(pinnedAt) + 2
	sealOnce(t, ops, day3)
	days, err := ops.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays: %v", err)
	}
	want := []memops.SealedDay{{Day: day3, Events: []memops.LifecycleEvent{
		{Kind: memops.LifecycleThread, ID: closed.ID, Event: memops.LifecycleCreated, At: closed.Created},
		{Kind: memops.LifecycleThread, ID: closed.ID, Event: memops.LifecycleRetired, At: closed.StateChanged},
	}}}
	if !reflect.DeepEqual(days, want) {
		t.Errorf("ListSealedDays\n got %+v\nwant %+v", days, want)
	}
}

// lifeEventsProjectCreated: a project created and then sealed has a
// project created event, at its record's Created, under that seal. Fails
// on a seal that records thread events only.
func lifeEventsProjectCreated(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: t.TempDir()})
	if err != nil {
		t.Fatalf("ResolveActiveProject: %v", err)
	}
	id := res.Project.ID
	before, err := ops.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays before the seal: %v", err)
	}
	for _, d := range before {
		for _, ev := range d.Events {
			if ev.ID == id {
				t.Fatalf("precondition: day %d holds %+v before any seal", d.Day, ev)
			}
		}
	}

	*now = nextMorning
	day := memops.DayIndexOf(pinnedAt)
	sealOnce(t, ops, day)
	days, err := ops.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays: %v", err)
	}
	want := []memops.SealedDay{{Day: day, Events: []memops.LifecycleEvent{
		{Kind: memops.LifecycleProject, ID: id, Event: memops.LifecycleCreated, At: res.Project.Created},
	}}}
	if !reflect.DeepEqual(days, want) {
		t.Errorf("ListSealedDays\n got %+v\nwant %+v", days, want)
	}
}

// lifeEventsCreatedAndArchivedBetweenSeals: a thread created on day 1 and
// archived on day 2, with no seal between and the first seal on day 3,
// has its created and archived events under that seal. Fails on a seal
// that reads the thread's current rows, which archival deleted.
func lifeEventsCreatedAndArchivedBetweenSeals(t *testing.T, b Backend) {
	now := pinClock(t)
	ops, _ := Open(t, b.Name)
	ctx := context.Background()
	w := SeedThread(t, ops, projects[0], "the day's work")
	id := w.Spine.ID

	*now = pinnedAt.AddDate(0, 0, 1)
	res, err := ops.ArchiveThreads(ctx, []string{id})
	if err != nil {
		t.Fatalf("ArchiveThreads: %v", err)
	}
	if len(res.Outcomes) != 1 || res.Outcomes[0].ThrID != id || !res.Outcomes[0].Archived {
		t.Fatalf("precondition: ArchiveThreads outcomes %+v, want %s archived", res.Outcomes, id)
	}
	live, err := ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	for _, rec := range live {
		if rec.ID == id {
			t.Fatalf("precondition: %s still listed after archival", id)
		}
	}
	entry, found := archiveEntry(t, ops, id)
	if !found {
		t.Fatalf("precondition: %s has no archive entry", id)
	}

	*now = nextMorning.AddDate(0, 0, 2)
	day3 := memops.DayIndexOf(pinnedAt) + 2
	sealOnce(t, ops, day3)
	days, err := ops.ListSealedDays(ctx)
	if err != nil {
		t.Fatalf("ListSealedDays: %v", err)
	}
	want := []memops.SealedDay{{Day: day3, Events: []memops.LifecycleEvent{
		{Kind: memops.LifecycleThread, ID: id, Event: memops.LifecycleCreated, At: w.Spine.Created},
		{Kind: memops.LifecycleThread, ID: id, Event: memops.LifecycleArchived, At: entry.ArchivedAt},
	}}}
	if !reflect.DeepEqual(days, want) {
		t.Errorf("ListSealedDays\n got %+v\nwant %+v", days, want)
	}
}

// sealOnce polls the day seal and fails unless it sealed exactly day.
func sealOnce(t *testing.T, ops memops.MemoryOps, day int) {
	t.Helper()
	res, err := ops.MaybeDayBarrier(context.Background())
	if err != nil {
		t.Fatalf("MaybeDayBarrier: %v", err)
	}
	if !slices.Equal(res.DaysSealed, []int{day}) {
		t.Fatalf("MaybeDayBarrier sealed %v, want [%d]", res.DaysSealed, day)
	}
}

// dumpOf returns DumpRecords' records for day, directives left out, by
// "<kind> <key>".
func dumpOf(t *testing.T, ops memops.MemoryOps, day *int) map[string]memops.StoreRecord {
	t.Helper()
	out := map[string]memops.StoreRecord{}
	err := ops.DumpRecords(context.Background(), day, func(r memops.StoreRecord) error {
		if r.Kind != memops.StoreRecordDirective {
			out[r.Kind+" "+r.Key] = r
		}
		return nil
	})
	if err != nil {
		t.Fatalf("DumpRecords: %v", err)
	}
	return out
}

// checkDump compares a dump with want, by "<kind> <key>": a registry
// record or thread metadata compares by value, an excerpt by its text, an
// archive entry by the thread id its printed thr_id member names.
func checkDump(t *testing.T, name string, got map[string]memops.StoreRecord, want map[string]any) {
	t.Helper()
	if g, w := slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)); !slices.Equal(g, w) {
		t.Errorf("%s dump keys\n got %q\nwant %q", name, g, w)
		return
	}
	for k, w := range want {
		r := got[k]
		switch r.Kind {
		case memops.StoreRecordThread:
			var v memops.SpineRecord
			decodeRecord(t, k, r.Record, &v)
			if !reflect.DeepEqual(v, w) {
				t.Errorf("%s dump %s\n got %+v\nwant %+v", name, k, v, w)
			}
		case memops.StoreRecordThreadMeta:
			var v memops.ThreadMeta
			decodeRecord(t, k, r.Record, &v)
			if !reflect.DeepEqual(v, w) {
				t.Errorf("%s dump %s\n got %+v\nwant %+v", name, k, v, w)
			}
		case memops.StoreRecordExcerpt:
			if r.Text != w {
				t.Errorf("%s dump %s text %q, want %q", name, k, r.Text, w)
			}
		case memops.StoreRecordArchiveEntry:
			var v map[string]any
			decodeRecord(t, k, r.Record, &v)
			if v["thr_id"] != w {
				t.Errorf("%s dump %s thr_id %v, want %q", name, k, v["thr_id"], w)
			}
		}
	}
}

func decodeRecord(t *testing.T, key string, data []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("decode %s %q: %v", key, data, err)
	}
}

// tornLogTail: a torn final event-log line left by a crash is completed by
// the next Reconcile, its bytes kept, so the lines written after it stand
// on their own. Fails on a Reconcile that truncates the fragment or leaves
// it for the next line to merge into.
func tornLogTail(t *testing.T, b Backend) {
	pinClock(t)
	ctx := context.Background()
	dir := t.TempDir()
	ops := openReady(t, b.Name, dir)
	SeedThread(t, ops, projects[0], "before the crash")
	if err := ops.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	const fragment = "2026-05-01T12:00:00Z thread.torn-mid-append thr=thr_"
	path := filepath.Join(eventlog.Dir(dir), pinnedAt.Format("2006-01-02")+".log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open day log: %v", err)
	}
	if _, err := f.WriteString(fragment); err != nil {
		t.Fatalf("tear day log: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close day log: %v", err)
	}

	reopened := Reopen(t, b.Name, dir)
	if _, err := reopened.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if err := reopened.Log(ctx, memops.LogCategorySystem, "after-reconcile", "line"); err != nil {
		t.Fatalf("Log: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read day log: %v", err)
	}
	if !slices.Contains(strings.Split(string(data), "\n"), fragment) {
		t.Errorf("the torn fragment %q is not a line of its own after Reconcile:\n%s", fragment, data)
	}
}

// storeLines: across a scripted sequence every store.* line carries the
// backend's name last, and each commit point logs once: one
// turn-committed per committed turn. Fails on a missing or misnamed line.
func storeLines(t *testing.T, b Backend) {
	now := pinClock(t)
	ctx := context.Background()
	ops, dir := Open(t, b.Name) // one Reconcile
	SeedThread(t, ops, projects[0], "turn one", "turn two")
	const released = "released-turn"
	if err := ops.JournalTurn(ctx, released, memops.TurnContentPrompt, []byte("prompt")); err != nil {
		t.Fatalf("JournalTurn: %v", err)
	}
	if err := ops.ReleaseTurn(ctx, released); err != nil {
		t.Fatalf("ReleaseTurn: %v", err)
	}
	if err := ops.Checkpoint(ctx, "contract"); err != nil {
		t.Fatalf("Checkpoint: %v", err)
	}
	if err := ops.Consolidate(ctx, "contract"); err != nil {
		t.Fatalf("Consolidate: %v", err)
	}
	*now = nextMorning
	if _, err := ops.MaybeDayBarrier(ctx); err != nil {
		t.Fatalf("MaybeDayBarrier: %v", err)
	}

	want := map[string]int{
		memops.StoreReconciled:    1,
		memops.StoreTurnCommitted: 2,
		memops.StoreTurnReleased:  1,
		memops.StoreCheckpoint:    1,
		memops.StoreConsolidated:  1,
		memops.StoreDaySealed:     1,
	}
	got := map[string]int{}
	prefix := memops.LogCategoryStore + "."
	lastField := memops.StoreLogDetails(b.Name)
	for _, line := range eventLines(t, dir) {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[1], prefix) {
			continue
		}
		got[strings.TrimPrefix(fields[1], prefix)]++
		if fields[len(fields)-1] != lastField {
			t.Errorf("store line does not end in %q: %s", lastField, line)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("store.* line counts: got %v, want %v", got, want)
	}
}

// eventLines returns every line of the event log under the store
// directory dir.
func eventLines(t *testing.T, dir string) []string {
	t.Helper()
	logs := eventlog.Dir(dir)
	entries, err := os.ReadDir(logs)
	if err != nil {
		t.Fatalf("read event log directory: %v", err)
	}
	var lines []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(logs, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		lines = append(lines, strings.Split(strings.TrimRight(string(data), "\n"), "\n")...)
	}
	return lines
}
