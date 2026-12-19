// Package fileadapter implements memops.MemoryOps against mempro's
// canonical file substrate (JSONL + markdown + YAML frontmatter + TOML
// providers + git on ~/.mempro/). Delegates to internal/store,
// internal/index, internal/recall/scoring, internal/workset,
// internal/verify, and internal/eventlog.
//
// This is the v0.1 adapter. Future substrate adapters (SQLite,
// network-backed, in-memory simulation) implement memops.MemoryOps from
// scratch against their own storage; nothing here is intended to be
// reusable by them.
//
// # Caller migration is out of scope here (Phase A.2)
//
// This package is added alongside the existing application packages
// (internal/turn, internal/recall/measure, internal/workset) that still
// call internal/store directly. Caller migration happens in A.3+.
package fileadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"mempro/internal/clock"
	"mempro/internal/directive"
	"mempro/internal/eventlog"
	"mempro/internal/index"
	"mempro/internal/memops"
	"mempro/internal/recall/scoring"
	"mempro/internal/recovery"
	"mempro/internal/store"
	"mempro/internal/verify"
)

// FileAdapter is the file-backed implementation of memops.MemoryOps.
//
// Construct via NewFileAdapter. The zero value is not useful — paths
// must be supplied.
type FileAdapter struct {
	paths store.MemproPaths

	// backend is the backend name the store.* event lines carry.
	backend string

	// Logger is a supplementary sink for non-fatal warnings (workset
	// layer-render failures, log-compaction misses, etc.). nil-safe.
	//
	// The adapter is responsible for emitting its substrate's canonical
	// events to the event log regardless of whether Logger is set; this
	// hook is for callers that want a live in-process tee (e.g. a CLI
	// that prints warnings to stderr while a session is running).
	Logger func(format string, args ...any)

	// fmCache is the write-through parsed-frontmatter cache that backs the
	// ProposeRecall hot path. Every thread.md frontmatter write site in
	// this adapter keeps it coherent (write-through on create/engage/
	// recall-fire, invalidate on archive). See fmcache.go for the
	// sole-mutator correctness invariant.
	fmCache *frontmatterCache

	// turnScope accumulates the repo-relative paths of every TRACKED
	// canonical file this adapter has written since the last successful
	// CommitTurn — the turn's known write set.
	// CommitTurn stages exactly this set (autogit.AddPaths, no whole-tree
	// walk); the write methods record into it at the call site of each
	// write, so the set is derived from what actually happened, never
	// guessed. Entries persist across an aborted turn's ReleaseTurn (no
	// commit ran, so the dirt is still pending) and are dropped only when
	// a commit stages them — CommitTurn per-set, Checkpoint/ArchiveThreads
	// wholesale (their Add(".") sweeps absorb everything). Guarded by
	// scopeMu: the adapter itself is effectively single-writer, but Log
	// can be reached from cleanup paths on other goroutines.
	scopeMu   sync.Mutex
	turnScope map[string]struct{}

	// commitsSinceGCCheck throttles the count-triggered gc's loose-object
	// readdir to every gcCheckEveryCommits per-turn commits (see MaybeGC
	// in fileadapter_recovery.go). Single-writer like the turn path; no
	// lock needed.
	commitsSinceGCCheck int

	// sealedDay caches the most recent day known to be SEALED (a
	// day-commit-shape primary HEAD was observed or minted for it), so
	// the per-turn new-day poll (MaybeDayBarrier) costs zero git reads on
	// the common same-day path. Valid only after the first observation;
	// advanced by the barrier itself (the only in-process primary
	// day-commit writer — recovery repairs run before the adapter is
	// polled). Single-writer like the turn path.
	sealedDay      int
	sealedDayValid bool

	// Quarantine-and-proceed forensics from the LAST completion run
	// (completePending), merged into the final RecoveryReport by
	// Reconcile's completion loop. Reset at the top of completePending.
	scopedRestored       []string
	barrierQuarantined   []string
	barrierQuarantineDir string
}

// touchTurnScope records repo-relative tracked paths written by the
// in-flight turn. Call AFTER a successful write — a recorded-but-never-
// materialized path would force AddPaths through its slow fallback.
func (a *FileAdapter) touchTurnScope(rels ...string) {
	a.scopeMu.Lock()
	defer a.scopeMu.Unlock()
	if a.turnScope == nil {
		a.turnScope = make(map[string]struct{}, 8)
	}
	for _, rel := range rels {
		a.turnScope[rel] = struct{}{}
	}
}

// snapshotTurnScope returns the current write set, sorted.
func (a *FileAdapter) snapshotTurnScope() []string {
	a.scopeMu.Lock()
	defer a.scopeMu.Unlock()
	rels := make([]string, 0, len(a.turnScope))
	for rel := range a.turnScope {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	return rels
}

// dropFromTurnScope removes staged entries after a commit covered them.
func (a *FileAdapter) dropFromTurnScope(rels []string) {
	a.scopeMu.Lock()
	defer a.scopeMu.Unlock()
	for _, rel := range rels {
		delete(a.turnScope, rel)
	}
}

// resetTurnScope empties the write set — for callers whose Add(".")
// full sweep just absorbed every pending path (Checkpoint, archival).
func (a *FileAdapter) resetTurnScope() {
	a.scopeMu.Lock()
	defer a.scopeMu.Unlock()
	a.turnScope = nil
}

// NewFileAdapter constructs an adapter rooted at paths.Home. Caller
// supplies the resolved paths.
func NewFileAdapter(paths store.MemproPaths) *FileAdapter {
	return &FileAdapter{paths: paths, fmCache: newFrontmatterCache()}
}

// Markers whose presence in a store directory means a store of this
// adapter.
const (
	RepoDir   = store.RepoDirName
	SpineFile = store.SpineFileName
)

// New constructs an adapter over the store directory dir, laid out as
// store.PathsForHome lays it out. backend is the name its store.* event
// lines carry.
func New(dir, backend string) *FileAdapter {
	a := NewFileAdapter(store.PathsForHome(dir))
	a.backend = backend
	return a
}

// logStore writes one store.* event line.
func (a *FileAdapter) logStore(action string, fields ...string) error {
	return eventlog.Log(a.paths.LogsDir, memops.LogCategoryStore, action, memops.StoreLogDetails(a.backend, fields...))
}

// Compile-time assertion that FileAdapter satisfies the port.
var _ memops.MemoryOps = (*FileAdapter)(nil)

// ---------- Thread operations ----------

// CreateThread atomically materializes a new thread: writes thread.md
// from the frontmatter, appends the first turn excerpt, then appends the
// spine record. Pre-checks for a duplicate ID so a duplicate does not
// produce a stray thread directory. AppendSpineRecord also enforces
// uniqueness as belt-and-braces; the pre-check is the visible guard.
func (a *FileAdapter) CreateThread(ctx context.Context, w memops.ThreadWrite) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, found, err := store.FindSpineRecord(a.paths, w.Spine.ID); err != nil {
		return fmt.Errorf("fileadapter: check duplicate: %w", err)
	} else if found {
		return fmt.Errorf("fileadapter: create thread %s: %w", w.Spine.ID, memops.ErrDuplicateThreadID)
	}
	if err := a.writeThread(w); err != nil {
		return fmt.Errorf("fileadapter: create thread: %w", err)
	}
	a.fmCache.Put(w.Meta) // write-through: thread.md just written
	if err := store.AppendSpineRecord(a.paths, w.Spine); err != nil {
		return fmt.Errorf("fileadapter: append spine: %w", err)
	}
	a.touchTurnScope(store.SpineRel())
	return nil
}

// EngageThread rewrites thread.md and appends one turn excerpt, then
// updates the spine record. Owns the missing-thread-dir recovery: if the
// spine record exists but the thread directory is absent (drift state),
// store.SaveThreadFrontmatter recreates the directory — no special case
// needed.
func (a *FileAdapter) EngageThread(ctx context.Context, w memops.ThreadWrite) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, found, err := store.FindSpineRecord(a.paths, w.Spine.ID); err != nil {
		return fmt.Errorf("fileadapter: find spine: %w", err)
	} else if !found {
		return fmt.Errorf("fileadapter: engage thread %s: %w", w.Spine.ID, memops.ErrThreadNotFound)
	}
	if err := a.writeThread(w); err != nil {
		return fmt.Errorf("fileadapter: engage thread: %w", err)
	}
	a.fmCache.Put(w.Meta) // write-through: thread.md just rewritten
	if err := store.UpdateSpineRecord(a.paths, w.Spine); err != nil {
		return fmt.Errorf("fileadapter: update spine: %w", err)
	}
	a.touchTurnScope(store.SpineRel())
	return nil
}

// writeThread persists a ThreadWrite to the substrate: it rewrites the
// bounded thread.md frontmatter file, then appends w.TurnExcerpt as turn
// w.Meta.TurnCount (a no-op when the excerpt is empty — the closure
// path's meta-only update). Excerpts are appended loose; the day barrier
// moves cold ones into the thread's folio. Shared by CreateThread and EngageThread;
// the only difference between the two is the spine op. Each successful
// write is recorded into the turn's scoped write set.
func (a *FileAdapter) writeThread(w memops.ThreadWrite) error {
	if err := store.SaveThreadFrontmatter(a.paths, w.Meta.ID, w.Meta); err != nil {
		return fmt.Errorf("save thread.md: %w", err)
	}
	a.touchTurnScope(store.ThreadMetaRel(w.Meta.ID))
	if err := store.AppendThreadTurn(a.paths, w.Meta.ID, w.Meta.TurnCount, w.TurnExcerpt); err != nil {
		return fmt.Errorf("append turn excerpt: %w", err)
	}
	if w.TurnExcerpt != "" {
		a.touchTurnScope(store.ThreadTurnRel(w.Meta.ID, w.Meta.TurnCount))
	}
	return nil
}

// LoadThread reads a thread's frontmatter and assembles its body from
// the recency-windowed turn-excerpt files.
func (a *FileAdapter) LoadThread(ctx context.Context, threadID string) (memops.Thread, error) {
	if err := ctx.Err(); err != nil {
		return memops.Thread{}, err
	}
	thr, err := store.LoadThread(a.paths, threadID)
	if err != nil {
		return memops.Thread{}, fmt.Errorf("fileadapter: load thread: %w", err)
	}
	return thr, nil
}

// LoadThreadMeta reads only the thread's metadata block, skipping the
// turn-excerpt directory.
func (a *FileAdapter) LoadThreadMeta(ctx context.Context, threadID string) (memops.ThreadMeta, error) {
	if err := ctx.Err(); err != nil {
		return memops.ThreadMeta{}, err
	}
	fm, err := store.LoadThreadFrontmatter(a.paths, threadID)
	if err != nil {
		return memops.ThreadMeta{}, fmt.Errorf("fileadapter: load thread meta: %w", err)
	}
	return fm, nil
}

// LoadThreadExcerpts returns the thread's retained turn-excerpts as
// discrete per-turn units (one per turns/<n>.md file), turn-number
// ordered — the fine-tier chunk unit for intra-thread recall.
func (a *FileAdapter) LoadThreadExcerpts(ctx context.Context, threadID string) ([]memops.ThreadExcerpt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ex, err := store.ReadThreadExcerpts(a.paths, threadID)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: load thread excerpts: %w", err)
	}
	return ex, nil
}

// LoadDebtWindowExcerpts returns the bounded embedding-debt window (the
// scrolled-out-but-recent tail, at most maxN excerpts) — the recall-
// completeness floor. Delegates to store.ReadDebtWindowExcerpts, which
// reads only the maxN files below the assembly window.
func (a *FileAdapter) LoadDebtWindowExcerpts(ctx context.Context, threadID string, maxN int) ([]memops.ThreadExcerpt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ex, err := store.ReadDebtWindowExcerpts(a.paths, threadID, maxN)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: load debt-window excerpts: %w", err)
	}
	return ex, nil
}

// WalkThreadExcerptsNewestFirst yields the assembly window's excerpts
// newest first, reading each turn file only when it is reached.
func (a *FileAdapter) WalkThreadExcerptsNewestFirst(ctx context.Context, threadID string, yield func(memops.ThreadExcerpt) bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := store.ExcerptsNewestFirst(a.paths, threadID, yield); err != nil {
		return fmt.Errorf("fileadapter: walk thread excerpts: %w", err)
	}
	return nil
}

// FindThread looks up the spine record for threadID.
func (a *FileAdapter) FindThread(ctx context.Context, threadID string) (memops.SpineRecord, bool, error) {
	if err := ctx.Err(); err != nil {
		return memops.SpineRecord{}, false, err
	}
	rec, found, err := store.FindSpineRecord(a.paths, threadID)
	if err != nil {
		return memops.SpineRecord{}, false, fmt.Errorf("fileadapter: find thread: %w", err)
	}
	return rec, found, nil
}

// ListThreads returns spine records matching the filter, sorted by ID.
// ReadSpine returns records in file order, and every spine.jsonl write
// sorts by ID as a string (thr_10 before thr_2), so the filtered result
// is already ID-ascending. We do not re-sort because resorting would mask
// drift on a corrupted spine — let verify catch it.
func (a *FileAdapter) ListThreads(ctx context.Context, filter memops.ThreadFilter) ([]memops.SpineRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	records, err := store.ReadSpine(a.paths.Spine)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: read spine: %w", err)
	}
	if filter.Project == "" && len(filter.States) == 0 && filter.SinceTurn <= 0 {
		return records, nil
	}
	stateSet := make(map[memops.ThreadState]struct{}, len(filter.States))
	for _, s := range filter.States {
		stateSet[s] = struct{}{}
	}
	out := make([]memops.SpineRecord, 0, len(records))
	for i := range records {
		r := records[i]
		if filter.Project != "" && r.Project != filter.Project {
			continue
		}
		if len(stateSet) > 0 {
			if _, ok := stateSet[r.State]; !ok {
				continue
			}
		}
		if filter.SinceTurn > 0 && r.TurnCount < filter.SinceTurn {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

// NextThreadID returns the next available thr_<n> id, scanning the full
// spine so the new id never collides with a thread in a sibling project.
func (a *FileAdapter) NextThreadID(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	records, err := store.ReadSpine(a.paths.Spine)
	if err != nil {
		return "", fmt.Errorf("fileadapter: read spine: %w", err)
	}
	return store.NextThreadID(records), nil
}

// RecordRecallFire increments the RecallFires counter for threadID. The
// spine record is canonical; the thread file's frontmatter is updated to
// the same value so the two stay in sync (a scenario invariant). If the
// spine record exists but the thread file is missing (drift), the spine
// write still stands and the frontmatter re-syncs on the next
// engagement — that case is not an error.
func (a *FileAdapter) RecordRecallFire(ctx context.Context, threadID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rec, found, err := store.FindSpineRecord(a.paths, threadID)
	if err != nil {
		return fmt.Errorf("fileadapter: record recall fire %s: %w", threadID, err)
	}
	if !found {
		return fmt.Errorf("fileadapter: record recall fire %s: %w", threadID, memops.ErrThreadNotFound)
	}
	newCount := rec.RecallFires + 1
	rec.RecallFires = newCount
	if err := store.UpdateSpineRecord(a.paths, rec); err != nil {
		return fmt.Errorf("fileadapter: update spine: %w", err)
	}
	a.touchTurnScope(store.SpineRel())
	fm, err := store.LoadThreadFrontmatter(a.paths, threadID)
	if err != nil {
		if errors.Is(err, memops.ErrThreadFileNotFound) {
			// Drift: spine is canonical; frontmatter re-syncs on next
			// engagement. Not a failure.
			return nil
		}
		return fmt.Errorf("fileadapter: load thread frontmatter: %w", err)
	}
	fm.RecallFires = newCount
	if err := store.SaveThreadFrontmatter(a.paths, threadID, fm); err != nil {
		return fmt.Errorf("fileadapter: save thread.md: %w", err)
	}
	a.fmCache.Put(fm) // write-through: thread.md just rewritten
	a.touchTurnScope(store.ThreadMetaRel(threadID))
	return nil
}

// ---------- Project operations ----------

// ListProjects returns every known project, sorted by ID.
func (a *FileAdapter) ListProjects(ctx context.Context) ([]memops.ProjectMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	metas, err := store.ListProjects(a.paths)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: list projects: %w", err)
	}
	return metas, nil
}

// LoadProjectDigest reads <Home>/projects/<id>/digest.json.
func (a *FileAdapter) LoadProjectDigest(ctx context.Context, projectID string) (memops.ProjectDigest, bool, error) {
	if err := ctx.Err(); err != nil {
		return memops.ProjectDigest{}, false, err
	}
	path := filepath.Join(a.paths.ProjectsDir, projectID, "digest.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return memops.ProjectDigest{}, false, nil
	}
	if err != nil {
		return memops.ProjectDigest{}, false, fmt.Errorf("fileadapter: read %s: %w", path, err)
	}
	var d memops.ProjectDigest
	if err := json.Unmarshal(data, &d); err != nil {
		return memops.ProjectDigest{}, false, fmt.Errorf("fileadapter: parse %s: %w", path, err)
	}
	return d, true, nil
}

// LoadDirectives reads <Home>/directives/ through the shared reader.
func (a *FileAdapter) LoadDirectives(ctx context.Context, project memops.ProjectMeta) ([]memops.DirectiveSection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sections, err := directive.Sections(a.paths.DirectivesDir, project)
	if err != nil {
		return sections, fmt.Errorf("fileadapter: load directives: %w", err)
	}
	return sections, nil
}

// ---------- Session working set ----------

// SaveWorkingSet persists Layer B/C membership to <Home>/working-set.json.
// Format and atomic-write live in store.SaveWorkingSet; this is the
// substrate-routing pass-through.
func (a *FileAdapter) SaveWorkingSet(ctx context.Context, activeThreads, dormantThreads []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := store.SaveWorkingSet(a.paths, activeThreads, dormantThreads); err != nil {
		return fmt.Errorf("fileadapter: %w", err)
	}
	return nil
}

// LoadWorkingSet reads <Home>/working-set.json. A nonexistent file yields
// (nil, nil, nil) — the fresh-launch state. Format and parsing live in
// store.LoadWorkingSet.
func (a *FileAdapter) LoadWorkingSet(ctx context.Context) ([]string, []string, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	active, dormant, err := store.LoadWorkingSet(a.paths)
	if err != nil {
		return nil, nil, fmt.Errorf("fileadapter: %w", err)
	}
	return active, dormant, nil
}

// RecallCacheDir returns <Home>/.recall-cache — the gitignored operational
// directory the recall stack's persisted derived-vector cache lives in.
// The cache is operational state, never canonical (I5), so — like
// working-set.json — it is not a port concept and gets no MemoryOps method;
// the recall Service discovers this directory by type-asserting the adapter
// against a narrow optional interface (measure.recallCacheLocator). Paths
// stay the adapter's secret: callers never see MemproPaths, only this one
// resolved directory string when they need it.
func (a *FileAdapter) RecallCacheDir() string {
	return a.paths.RecallCache
}

// ---------- Symbol index / recall ----------

// ProposeRecall runs the layer-1 symbolic Jaccard recall pre-filter. The
// adapter loads spine + per-thread frontmatter from its substrate, then
// hands off to scoring.ProposeFromIndex (a pure function over the memops
// domain model). The scoring package itself never touches the substrate
// — that is this adapter's responsibility.
func (a *FileAdapter) ProposeRecall(ctx context.Context, query []string, opts memops.RecallOptions) ([]memops.RecallCandidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	spine, err := store.ReadSpine(a.paths.Spine)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: propose recall: read spine: %w", err)
	}
	threads, err := a.fmCache.LoadAll(a.paths, a.Logger)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: propose recall: load thread frontmatter: %w", err)
	}
	cands := scoring.ProposeFromIndex(spine, threads, query, scoring.Options{
		Threshold:        opts.Threshold,
		Project:          opts.Project,
		Exclude:          opts.Exclude,
		Limit:            opts.Limit,
		SupersededWeight: opts.SupersededWeight,
	})
	out := make([]memops.RecallCandidate, len(cands))
	for i, c := range cands {
		out[i] = memops.RecallCandidate{
			ThreadID:       c.ThreadID,
			Score:          c.Score,
			MatchedSymbols: c.MatchedSymbols,
		}
	}
	return out, nil
}

// InvalidateThread drops the cached parsed frontmatter for threadID,
// forcing the next ProposeRecall to re-read it from disk.
//
// This is the documented escape hatch for the cache-coherence invariant:
// FileAdapter is the sole thread.md frontmatter mutator in production and
// sim, so all in-adapter write sites keep the cache coherent automatically.
// Any out-of-band writer that bypasses the adapter (store.SeedThread in
// tests, a future git-merge writer) MUST call this — or
// InvalidateAll — after writing, or ProposeRecall may return a stale parse.
// No production caller invokes this today; it exists for those bypass paths.
func (a *FileAdapter) InvalidateThread(id string) {
	a.fmCache.Invalidate(id)
}

// InvalidateAll clears the entire parsed-frontmatter cache, forcing a full
// re-parse on the next ProposeRecall. See InvalidateThread for the
// coherence invariant; use this when an out-of-band writer touched an
// unknown set of threads (e.g. a bulk git-merge).
func (a *FileAdapter) InvalidateAll() {
	a.fmCache.Reset()
}

// RegenerateDerivedState rebuilds every derived artifact from canonical
// sources. For the file adapter this is symbols.jsonl + per-project
// digest.json, plus the derived-watermark stamp — regeneration is THE
// watermark write site (recovery.RebuildDerived), so the two can never
// drift apart. See RebuildDerived for why a mid-transaction (dirty-
// tree) stamp is safe: the watermark is only ever trusted against a
// clean worktree.
func (a *FileAdapter) RegenerateDerivedState(ctx context.Context, opts memops.IndexBuildOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := recovery.RebuildDerived(ctx, a.paths, indexOptionsFromMemops(opts)); err != nil {
		return fmt.Errorf("fileadapter: regenerate derived state: %w", err)
	}
	return nil
}

// CheckDerivedState compares what RegenerateDerivedState would write
// against what is currently materialized.
func (a *FileAdapter) CheckDerivedState(ctx context.Context, opts memops.IndexBuildOptions) (memops.CheckResult, error) {
	if err := ctx.Err(); err != nil {
		return memops.CheckResult{}, err
	}
	result, err := index.Check(a.paths, indexOptionsFromMemops(opts))
	if err != nil {
		return memops.CheckResult{}, fmt.Errorf("fileadapter: check derived state: %w", err)
	}
	return result, nil
}

func indexOptionsFromMemops(o memops.IndexBuildOptions) index.Options {
	return index.Options{
		Quiet:  o.Quiet,
		Logger: o.Logger,
		Warner: o.Warner,
	}
}

// ---------- Working set ----------
//
// ComposeWorkingSet and its substrate-fetch helpers live in
// workset_compose.go so the fetch surface is visible as a unit.

// ---------- Event log ----------

// EmitDelta records one context-modification event on the substrate
// side. The Retention field on Delta is forward-compatibility for the
// transient-data lifecycle work; the current file adapter ignores it.
func (a *FileAdapter) EmitDelta(ctx context.Context, delta memops.Delta) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := eventlog.LogContextModified(a.paths.LogsDir, delta.Source, len(delta.Content)); err != nil {
		return fmt.Errorf("fileadapter: emit delta: %w", err)
	}
	a.touchTurnScope(eventlog.DayLogRel(clock.Timeline()))
	return nil
}

// Log writes a general-purpose event-log line.
func (a *FileAdapter) Log(ctx context.Context, category, action, details string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := eventlog.Log(a.paths.LogsDir, category, action, details); err != nil {
		return fmt.Errorf("fileadapter: log: %w", err)
	}
	// The event log is tracked and continuously appended; recording the
	// day file here is what lets the scoped CommitTurn absorb log dirt
	// without a tree walk. Lines written by OTHER writers (recovery's
	// own events at open) land in the same day file and ride along.
	a.touchTurnScope(eventlog.DayLogRel(clock.Timeline()))
	return nil
}

// ---------- Tracked-file content ----------

// RecordFileEvents validates its inputs, applies events to threadID's
// tracked-file store and records every file written in the turn scope,
// including those written before a failure.
func (a *FileAdapter) RecordFileEvents(ctx context.Context, threadID string, turn int, at string, events []memops.FileEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	when, reason := a.checkFileEvents(threadID, turn, at, events)
	if reason != "" {
		return fmt.Errorf("fileadapter: record file events %s: %s", threadID, reason)
	}
	written, err := store.ApplyFileEvents(a.paths, threadID, turn, when, events)
	a.touchTurnScope(written...)
	if err != nil {
		return fmt.Errorf("fileadapter: record file events: %w", err)
	}
	return nil
}

// LoadTrackedFiles reads threadID's files.jsonl.
func (a *FileAdapter) LoadTrackedFiles(ctx context.Context, threadID string) ([]memops.TrackedFileEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := store.ReadTrackedIndex(a.paths, threadID)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: load tracked files: %w", err)
	}
	return entries, nil
}

// LoadTrackedContent reads the content blob id of threadID.
func (a *FileAdapter) LoadTrackedContent(ctx context.Context, threadID, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := store.ReadTrackedBlob(a.paths, threadID, id)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: load tracked content: %w", err)
	}
	return data, nil
}

// LoadTrackedDiff reads the kept diff from -> to of threadID.
func (a *FileAdapter) LoadTrackedDiff(ctx context.Context, threadID, from, to string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := store.ReadTrackedDiff(a.paths, threadID, from, to)
	if err != nil {
		return nil, fmt.Errorf("fileadapter: load tracked diff: %w", err)
	}
	return data, nil
}

// checkFileEvents returns the parsed at, or a short reason naming the
// first input RecordFileEvents must reject.
func (a *FileAdapter) checkFileEvents(threadID string, turn int, at string, events []memops.FileEvent) (time.Time, string) {
	if _, err := os.Stat(store.ThreadMetaPath(a.paths, threadID)); err != nil {
		return time.Time{}, "unknown-thread"
	}
	if turn <= 0 {
		return time.Time{}, "turn=" + strconv.Itoa(turn)
	}
	when, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return time.Time{}, "bad-at"
	}
	for _, ev := range events {
		switch {
		case ev.Kind != memops.FileEventRead && ev.Kind != memops.FileEventWrite:
			return time.Time{}, "bad-kind"
		case ev.Path == "":
			return time.Time{}, "empty-path"
		case strings.Contains(ev.Path, "\n"):
			return time.Time{}, "newline-in-path"
		case !utf8.ValidString(ev.Path):
			return time.Time{}, "invalid-utf8-path"
		}
	}
	return when, ""
}

// ---------- Bootstrap and verification ----------

// Init scaffolds the substrate for first-run use.
func (a *FileAdapter) Init(ctx context.Context, opts memops.InitOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := store.Init(a.paths, store.InitOptions{Quiet: opts.Quiet, Logger: opts.Logger}); err != nil {
		return fmt.Errorf("fileadapter: init: %w", err)
	}
	return nil
}

// Close does nothing: the adapter holds no handle open between calls.
func (a *FileAdapter) Close(ctx context.Context) error {
	return nil
}

// Verify performs a read-only structural validation pass.
func (a *FileAdapter) Verify(ctx context.Context) (memops.VerifyReport, error) {
	if err := ctx.Err(); err != nil {
		return memops.VerifyReport{}, err
	}
	report, err := verify.Verify(a.paths, verify.VerifyOptions{})
	if err != nil {
		return memops.VerifyReport{}, fmt.Errorf("fileadapter: verify: %w", err)
	}
	return report, nil
}

// ResolveActiveProject resolves the active project from the directory
// alone and logs project.created when it creates one.
func (a *FileAdapter) ResolveActiveProject(ctx context.Context, hints memops.BootstrapHints) (memops.BootstrapResult, error) {
	if err := ctx.Err(); err != nil {
		return memops.BootstrapResult{}, err
	}
	res, err := store.ResolveActiveProject(a.paths, hints)
	if err != nil {
		return memops.BootstrapResult{}, fmt.Errorf("fileadapter: resolve active project: %w", err)
	}
	if res.Step == memops.StepCreated {
		a.touchTurnScope(store.ProjectMetaRel(res.Project.ID))
		details := "id=" + res.Project.ID + " name=" + res.Project.Name
		if err := a.Log(ctx, memops.LogCategoryProject, "created", details); err != nil {
			return memops.BootstrapResult{}, fmt.Errorf("fileadapter: resolve active project: %w", err)
		}
	}
	return res, nil
}
