package backend_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
)

// Shape of the scripted sequence: enough threads to put the registry over
// the archival high-water mark, enough of them closed that the seal's
// drain archives some and leaves some retired.
const (
	scriptThreads = memops.ArchiveHighWater + 10
	scriptClosed  = 80
)

var (
	scriptDay0    = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	scriptMorning = time.Date(2026, 5, 2, 9, 0, 0, 0, time.UTC)
)

// TestBackendsAnswerAlike runs one scripted port sequence on a fresh git
// store and a fresh SQLite store under the same pinned clock: threads
// created and engaged in two projects, file events recorded, threads
// closed, the next morning's seal archiving under pressure, one thread
// restored and engaged again. At each phase boundary the SQLite store's
// ListThreads, LoadThread of every thread, ListArchivedThreads without
// timestamps and project digests must equal the git store's; at the end,
// so must the store.* event lines without backend=. The git backend is
// the oracle. Fails on a SQLite adapter that orders a list differently,
// seals or archives a different row set, rebuilds digests at a different
// point, or names a store.* event differently.
func TestBackendsAnswerAlike(t *testing.T) {
	roots := []string{filepath.Join(t.TempDir(), "alpha"), filepath.Join(t.TempDir(), "beta")}
	git := runScript(t, backend.Git, roots)
	sqlite := runScript(t, backend.SQLite, roots)

	if len(git.phases) != len(sqlite.phases) {
		t.Fatalf("phases: git %d, sqlite %d", len(git.phases), len(sqlite.phases))
	}
	for i, g := range git.phases {
		s := sqlite.phases[i]
		if !reflect.DeepEqual(s.threads, g.threads) {
			t.Errorf("%s: ListThreads differs\n   git %+v\nsqlite %+v", g.name, g.threads, s.threads)
		}
		for id, gl := range g.loaded {
			sl := s.loaded[id]
			if sl.notFound != gl.notFound {
				t.Errorf("%s: LoadThread %s not found: git %v, sqlite %v", g.name, id, gl.notFound, sl.notFound)
			}
			if !reflect.DeepEqual(sl.thread.Meta, gl.thread.Meta) {
				t.Errorf("%s: LoadThread %s metadata differs\n   git %#v\nsqlite %#v", g.name, id, gl.thread.Meta, sl.thread.Meta)
			}
			if sl.thread.Body != gl.thread.Body {
				t.Errorf("%s: LoadThread %s body differs\n   git %q\nsqlite %q", g.name, id, gl.thread.Body, sl.thread.Body)
			}
		}
		if !reflect.DeepEqual(s.archived, g.archived) {
			t.Errorf("%s: ListArchivedThreads differs\n   git %+v\nsqlite %+v", g.name, g.archived, s.archived)
		}
		if !reflect.DeepEqual(s.digests, g.digests) {
			t.Errorf("%s: project digests differ\n   git %+v\nsqlite %+v", g.name, g.digests, s.digests)
		}
	}
	if !reflect.DeepEqual(sqlite.storeLines, git.storeLines) {
		t.Errorf("store.* lines differ\n   git %q\nsqlite %q", git.storeLines, sqlite.storeLines)
	}
}

// scriptRun is what one backend answered to the script.
type scriptRun struct {
	phases     []phaseReads
	storeLines []string
}

// phaseReads are the port reads compared across backends at one phase
// boundary.
type phaseReads struct {
	name     string
	threads  []memops.SpineRecord
	loaded   map[string]loadedThread
	archived []memops.ArchiveEntry
	digests  map[string]loadedDigest
}

type loadedThread struct {
	thread   memops.Thread
	notFound bool
}

type loadedDigest struct {
	digest memops.ProjectDigest
	found  bool
}

// runScript runs the scripted sequence on a fresh store of the backend
// named name, with projects rooted at roots.
func runScript(t *testing.T, name string, roots []string) scriptRun {
	t.Helper()
	now := scriptDay0
	t.Cleanup(clock.SetTimeline(func() time.Time { return now }))
	ctx := context.Background()
	ops, dir := memopstest.Open(t, name)
	s := &script{t: t, ops: ops, now: &now}
	var run scriptRun

	var projects []string
	var ids []string
	s.turn("create", func() {
		for _, root := range roots {
			res, err := ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: root})
			if err != nil {
				t.Fatalf("ResolveActiveProject %s: %v", root, err)
			}
			projects = append(projects, res.Project.ID)
		}
		for i := range scriptThreads {
			id, err := ops.NextThreadID(ctx)
			if err != nil {
				t.Fatalf("NextThreadID: %v", err)
			}
			ids = append(ids, id)
			stamp := s.stamp()
			rec := memops.SpineRecord{
				ID:              id,
				Project:         projects[i%len(projects)],
				Anchors:         []string{fmt.Sprintf("topic%d", i%7), fmt.Sprintf("module%d", i%5), "shared"},
				Summary:         "summary of " + id,
				State:           memops.ThreadActive,
				Description:     "description of " + id,
				Created:         stamp,
				LastEngaged:     stamp,
				StateChanged:    stamp,
				TurnCount:       1,
				LastEngagedTurn: 1,
			}
			w := memopstest.SpineWrite(rec, "created "+id+": naïve\r\nline two\n")
			if i%2 == 0 {
				for _, a := range rec.Anchors {
					w.Meta.HistorySymbols = append(w.Meta.HistorySymbols, memops.HistorySymbol{
						Raw: strings.ToUpper(a), Normalized: a, FirstSeenTurn: 1, Count: 1,
						Source: memops.SourceModel, Lifecycle: memops.LifecycleActive, EverCentral: true,
						LastActiveTurn: 1, DerivedFrom: []string{"turn-1"},
					})
				}
			}
			if err := ops.CreateThread(ctx, w); err != nil {
				t.Fatalf("CreateThread %s: %v", id, err)
			}
		}
	})

	// The first scriptClosed threads are the ones closed; ids[0] closes
	// coldest, so the seal archives it.
	restored, live := ids[0], ids[scriptClosed]
	s.turn("engage", func() {
		for i, id := range ids {
			if i%3 == 0 {
				s.engage(id, memops.ThreadActive, "engaged "+id+"\n\nafter a blank line ✓")
			}
		}
		for _, id := range []string{restored, live} {
			events := []memops.FileEvent{
				{Kind: memops.FileEventRead, Path: "src/read.go", Content: "package src // " + id + "\n"},
				{Kind: memops.FileEventWrite, Path: "src/write.go", Content: "package src\n"},
				{Kind: memops.FileEventWrite, Path: "src/write.go", Content: "package src\n\nfunc F() {}\n"},
			}
			rec := s.find(id)
			if err := ops.RecordFileEvents(ctx, id, rec.TurnCount, s.stamp(), events); err != nil {
				t.Fatalf("RecordFileEvents %s: %v", id, err)
			}
		}
	})

	states := []memops.ThreadState{memops.ThreadResolved, memops.ThreadDecided, memops.ThreadAbandoned}
	s.turn("close", func() {
		for i, id := range ids[:scriptClosed] {
			*s.now = s.now.Add(time.Second)
			s.engage(id, states[i%len(states)], "")
		}
	})
	run.phases = append(run.phases, s.reads("before the seal", ids, projects))

	now = scriptMorning
	res, err := ops.MaybeDayBarrier(ctx)
	if err != nil {
		t.Fatalf("MaybeDayBarrier: %v", err)
	}
	if len(res.ArchivedThreads) == 0 {
		t.Fatalf("the seal archived nothing; the script must put the registry under pressure")
	}
	run.phases = append(run.phases, s.reads("after the seal", ids, projects))

	if _, err := ops.RecoverThread(ctx, restored); err != nil {
		t.Fatalf("RecoverThread %s: %v", restored, err)
	}
	run.phases = append(run.phases, s.reads("after the restore", ids, projects))

	s.turn("after restore", func() {
		s.engage(restored, memops.ThreadActive, "engaged after its restore")
		s.engage(live, memops.ThreadActive, "engaged the next day")
	})
	run.phases = append(run.phases, s.reads("after the next day's turn", ids, projects))

	run.storeLines = storeLines(t, dir, name)
	return run
}

// script drives one store through the scripted sequence.
type script struct {
	t     *testing.T
	ops   memops.MemoryOps
	now   *time.Time
	turns int
}

// stamp is the pinned clock's RFC3339 reading.
func (s *script) stamp() string { return s.now.UTC().Format(time.RFC3339) }

// turn runs body as one journaled, committed turn, a minute after the
// last.
func (s *script) turn(label string, body func()) {
	s.t.Helper()
	ctx := context.Background()
	s.turns++
	*s.now = s.now.Add(time.Minute)
	turnID := fmt.Sprintf("turn-%d-%s", s.turns, strings.ReplaceAll(label, " ", "-"))
	if err := s.ops.JournalTurn(ctx, turnID, memops.TurnContentPrompt, []byte("prompt "+turnID)); err != nil {
		s.t.Fatalf("JournalTurn %s: %v", turnID, err)
	}
	body()
	if err := s.ops.CommitTurn(ctx, turnID, label); err != nil {
		s.t.Fatalf("CommitTurn %s: %v", turnID, err)
	}
}

// find returns id's registry record.
func (s *script) find(id string) memops.SpineRecord {
	s.t.Helper()
	rec, found, err := s.ops.FindThread(context.Background(), id)
	if err != nil || !found {
		s.t.Fatalf("FindThread %s: found=%v err=%v", id, found, err)
	}
	return rec
}

// engage writes id's next turn in state, with excerpt as its text; an
// empty excerpt writes the metadata alone, as closing does.
func (s *script) engage(id string, state memops.ThreadState, excerpt string) {
	s.t.Helper()
	rec := s.find(id)
	meta, err := s.ops.LoadThreadMeta(context.Background(), id)
	if err != nil {
		s.t.Fatalf("LoadThreadMeta %s: %v", id, err)
	}
	stamp := s.stamp()
	if state != rec.State {
		rec.State = state
		rec.StateChanged = stamp
	}
	if excerpt != "" {
		rec.TurnCount++
		rec.LastEngagedTurn = rec.TurnCount
	} else {
		rec.Summary = "closed: " + id
	}
	rec.LastEngaged = stamp
	w := memopstest.SpineWrite(rec, excerpt)
	w.Meta.HistorySymbols = meta.HistorySymbols
	if err := s.ops.EngageThread(context.Background(), w); err != nil {
		s.t.Fatalf("EngageThread %s: %v", id, err)
	}
}

// reads takes the compared reads, every thread the script created
// included, archived or not.
func (s *script) reads(name string, ids, projects []string) phaseReads {
	s.t.Helper()
	ctx := context.Background()
	p := phaseReads{name: name, loaded: map[string]loadedThread{}, digests: map[string]loadedDigest{}}
	var err error
	if p.threads, err = s.ops.ListThreads(ctx, memops.ThreadFilter{}); err != nil {
		s.t.Fatalf("%s: ListThreads: %v", name, err)
	}
	for _, id := range ids {
		th, err := s.ops.LoadThread(ctx, id)
		switch {
		case errors.Is(err, memops.ErrThreadFileNotFound):
			p.loaded[id] = loadedThread{notFound: true}
		case err != nil:
			s.t.Fatalf("%s: LoadThread %s: %v", name, id, err)
		default:
			p.loaded[id] = loadedThread{thread: th}
		}
	}
	entries, err := s.ops.ListArchivedThreads(ctx)
	if err != nil {
		s.t.Fatalf("%s: ListArchivedThreads: %v", name, err)
	}
	for _, e := range entries {
		e.ArchivedAt = ""
		if e.RecoveredAt != "" {
			e.RecoveredAt = "recovered"
		}
		p.archived = append(p.archived, e)
	}
	for _, project := range projects {
		d, found, err := s.ops.LoadProjectDigest(ctx, project)
		if err != nil {
			s.t.Fatalf("%s: LoadProjectDigest %s: %v", name, project, err)
		}
		p.digests[project] = loadedDigest{digest: d, found: found}
	}
	return p
}

// storeLines returns the store.* lines of the event log under dir, in
// order, without the backend= field the backend named name ends them with.
func storeLines(t *testing.T, dir, name string) []string {
	t.Helper()
	logs := eventlog.Dir(dir)
	entries, err := os.ReadDir(logs)
	if err != nil {
		t.Fatalf("read event log directory: %v", err)
	}
	prefix := memops.LogCategoryStore + "."
	suffix := " " + memops.StoreLogDetails(name)
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lines, _, err := eventlog.ReadLinesTolerant(filepath.Join(logs, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) < 2 || !strings.HasPrefix(fields[1], prefix) {
				continue
			}
			out = append(out, strings.TrimSuffix(line, suffix))
		}
	}
	return out
}
