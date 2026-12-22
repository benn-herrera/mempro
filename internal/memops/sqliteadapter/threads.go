package sqliteadapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"mempro/internal/clock"
	"mempro/internal/dedup"
	"mempro/internal/directive"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/opstate"
	"mempro/internal/recall/scoring"
)

// excerptPage is how many excerpts the newest-first walk reads under the
// mutex at a time.
const excerptPage = 64

// ---------- Thread operations ----------

// CreateThread writes a new thread's registry record, metadata and first
// excerpt as one write.
func (a *Adapter) CreateThread(ctx context.Context, w memops.ThreadWrite) error {
	err := a.write(ctx, "create-thread", func(q querier) error {
		if _, found, err := findThread(ctx, q, w.Spine.ID); err != nil {
			return err
		} else if found {
			return fmt.Errorf("create thread %s: %w", w.Spine.ID, memops.ErrDuplicateThreadID)
		}
		return putThread(ctx, q, w)
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: create thread: %w", err)
	}
	return nil
}

// EngageThread rewrites an existing thread's registry record and metadata
// and records its excerpt as one write.
func (a *Adapter) EngageThread(ctx context.Context, w memops.ThreadWrite) error {
	err := a.write(ctx, "engage-thread", func(q querier) error {
		if _, found, err := findThread(ctx, q, w.Spine.ID); err != nil {
			return err
		} else if !found {
			return fmt.Errorf("engage thread %s: %w", w.Spine.ID, memops.ErrThreadNotFound)
		}
		return putThread(ctx, q, w)
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: engage thread: %w", err)
	}
	return nil
}

// putThread upserts w's metadata, its excerpt as turn w.Meta.TurnCount
// when there is one, and its registry record.
func putThread(ctx context.Context, q querier, w memops.ThreadWrite) error {
	if w.Meta.ID == "" || w.Meta.Project == "" {
		return fmt.Errorf("thread metadata %q: id and project are required", w.Meta.ID)
	}
	if err := putMeta(ctx, q, w.Meta); err != nil {
		return err
	}
	if w.TurnExcerpt != "" {
		if w.Meta.TurnCount <= 0 {
			return fmt.Errorf("thread %s: turn number %d must be positive", w.Meta.ID, w.Meta.TurnCount)
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO excerpts (thread_id, turn, text) VALUES (?, ?, ?)
			ON CONFLICT (thread_id, turn) DO UPDATE SET text = excluded.text WHERE text IS NOT excluded.text`,
			w.Meta.ID, w.Meta.TurnCount, w.TurnExcerpt); err != nil {
			return fmt.Errorf("write excerpt: %w", err)
		}
	}
	return putRecord(ctx, q, w.Spine)
}

// putMeta stores meta. A thread without symbols is stored with an empty
// list, never null, so it reads back empty.
func putMeta(ctx context.Context, q querier, meta memops.ThreadMeta) error {
	if meta.HistorySymbols == nil {
		meta.HistorySymbols = []memops.HistorySymbol{}
	}
	rec, err := encode(meta)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO thread_meta (id, record) VALUES (?, ?)
		ON CONFLICT (id) DO UPDATE SET record = excluded.record WHERE record IS NOT excluded.record`,
		meta.ID, rec); err != nil {
		return fmt.Errorf("write thread metadata: %w", err)
	}
	return nil
}

func putRecord(ctx context.Context, q querier, r memops.SpineRecord) error {
	rec, err := encode(r)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO threads (id, project, record) VALUES (?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET project = excluded.project, record = excluded.record
		WHERE project IS NOT excluded.project OR record IS NOT excluded.record`,
		r.ID, r.Project, rec); err != nil {
		return fmt.Errorf("write registry record: %w", err)
	}
	return nil
}

func findThread(ctx context.Context, q querier, id string) (memops.SpineRecord, bool, error) {
	return queryRecord[memops.SpineRecord](ctx, q, "SELECT record FROM threads WHERE id = ?", id)
}

func loadMeta(ctx context.Context, q querier, id string) (memops.ThreadMeta, error) {
	meta, found, err := queryRecord[memops.ThreadMeta](ctx, q, "SELECT record FROM thread_meta WHERE id = ?", id)
	if err != nil {
		return memops.ThreadMeta{}, fmt.Errorf("load thread %s: %w", id, err)
	}
	if !found {
		return memops.ThreadMeta{}, fmt.Errorf("load thread %s: %w", id, memops.ErrThreadNotStored)
	}
	return meta, nil
}

func listThreads(ctx context.Context, q querier) ([]memops.SpineRecord, error) {
	return queryRecords[memops.SpineRecord](ctx, q, "SELECT record FROM threads ORDER BY id")
}

func listMetas(ctx context.Context, q querier) ([]memops.ThreadMeta, error) {
	return queryRecords[memops.ThreadMeta](ctx, q, "SELECT record FROM thread_meta ORDER BY id")
}

// LoadThread returns the thread's metadata and its body assembled from the
// assembly window.
func (a *Adapter) LoadThread(ctx context.Context, threadID string) (memops.Thread, error) {
	meta, err := a.LoadThreadMeta(ctx, threadID)
	if err != nil {
		return memops.Thread{}, err
	}
	body, err := memops.ThreadBody(func(yield func(memops.ThreadExcerpt) bool) error {
		return a.WalkThreadExcerptsNewestFirst(ctx, threadID, yield)
	}, 0)
	if err != nil {
		return memops.Thread{}, fmt.Errorf("sqliteadapter: load thread: %w", err)
	}
	return memops.Thread{Meta: meta, Body: body}, nil
}

// LoadThreadMeta returns the thread's metadata.
func (a *Adapter) LoadThreadMeta(ctx context.Context, threadID string) (memops.ThreadMeta, error) {
	var meta memops.ThreadMeta
	err := a.read(ctx, func(q querier) error {
		var err error
		meta, err = loadMeta(ctx, q, threadID)
		return err
	})
	if err != nil {
		return memops.ThreadMeta{}, fmt.Errorf("sqliteadapter: load thread meta: %w", err)
	}
	return meta, nil
}

// queryExcerpts returns the excerpts query selects as (turn, text) rows.
func queryExcerpts(ctx context.Context, q querier, query string, args ...any) ([]memops.ThreadExcerpt, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []memops.ThreadExcerpt
	for rows.Next() {
		var e memops.ThreadExcerpt
		if err := rows.Scan(&e.TurnNumber, &e.Text); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// LoadThreadExcerpts returns every excerpt of the thread, oldest first.
func (a *Adapter) LoadThreadExcerpts(ctx context.Context, threadID string) ([]memops.ThreadExcerpt, error) {
	var out []memops.ThreadExcerpt
	err := a.read(ctx, func(q querier) error {
		var err error
		out, err = queryExcerpts(ctx, q, "SELECT turn, text FROM excerpts WHERE thread_id = ? ORDER BY turn", threadID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: load thread excerpts: %w", err)
	}
	return out, nil
}

// LoadDebtWindowExcerpts returns at most maxN excerpts immediately below
// the assembly window, oldest first.
func (a *Adapter) LoadDebtWindowExcerpts(ctx context.Context, threadID string, maxN int) ([]memops.ThreadExcerpt, error) {
	if maxN <= 0 {
		return nil, nil
	}
	var out []memops.ThreadExcerpt
	err := a.read(ctx, func(q querier) error {
		var n int
		if err := q.QueryRowContext(ctx, "SELECT count(*) FROM excerpts WHERE thread_id = ?", threadID).Scan(&n); err != nil {
			return err
		}
		floor := n - memops.ThreadTurnWindow
		if floor <= 0 {
			return nil
		}
		start := max(0, floor-maxN)
		var err error
		out, err = queryExcerpts(ctx, q,
			"SELECT turn, text FROM excerpts WHERE thread_id = ? ORDER BY turn LIMIT ? OFFSET ?", threadID, floor-start, start)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: load debt-window excerpts: %w", err)
	}
	return out, nil
}

// WalkThreadExcerptsNewestFirst yields the assembly window's excerpts
// newest first. Each page is read and drained under the mutex; yield runs
// outside it.
func (a *Adapter) WalkThreadExcerptsNewestFirst(ctx context.Context, threadID string, yield func(memops.ThreadExcerpt) bool) error {
	before := math.MaxInt
	for remaining := memops.ThreadTurnWindow; remaining > 0; {
		var page []memops.ThreadExcerpt
		err := a.read(ctx, func(q querier) error {
			var err error
			page, err = queryExcerpts(ctx, q,
				"SELECT turn, text FROM excerpts WHERE thread_id = ? AND turn < ? ORDER BY turn DESC LIMIT ?",
				threadID, before, min(remaining, excerptPage))
			return err
		})
		if err != nil {
			return fmt.Errorf("sqliteadapter: walk thread excerpts: %w", err)
		}
		for _, e := range page {
			if !yield(e) {
				return nil
			}
		}
		if len(page) < min(remaining, excerptPage) {
			return nil
		}
		remaining -= len(page)
		before = page[len(page)-1].TurnNumber
	}
	return nil
}

// FindThread returns the thread's registry record.
func (a *Adapter) FindThread(ctx context.Context, threadID string) (memops.SpineRecord, bool, error) {
	var rec memops.SpineRecord
	var found bool
	err := a.read(ctx, func(q querier) error {
		var err error
		rec, found, err = findThread(ctx, q, threadID)
		return err
	})
	if err != nil {
		return memops.SpineRecord{}, false, fmt.Errorf("sqliteadapter: find thread: %w", err)
	}
	return rec, found, nil
}

// ListThreads returns the registry records filter matches, by id.
func (a *Adapter) ListThreads(ctx context.Context, filter memops.ThreadFilter) ([]memops.SpineRecord, error) {
	var recs []memops.SpineRecord
	err := a.read(ctx, func(q querier) error {
		var err error
		recs, err = listThreads(ctx, q)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: list threads: %w", err)
	}
	out := recs[:0]
	for _, r := range recs {
		if filter.Match(r) {
			out = append(out, r)
		}
	}
	return out, nil
}

// NextThreadID returns the next thread id across every project, one past the
// highest id in the registry and the archive together.
func (a *Adapter) NextThreadID(ctx context.Context) (string, error) {
	recs, err := a.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		return "", err
	}
	archived, err := a.ListArchivedThreads(ctx)
	if err != nil {
		return "", err
	}
	return memops.NextThreadID(recs, archived), nil
}

// RecordRecallFire increments the thread's recall fires in its registry
// record and its metadata.
func (a *Adapter) RecordRecallFire(ctx context.Context, threadID string) error {
	err := a.write(ctx, "recall-fire", func(q querier) error {
		rec, found, err := findThread(ctx, q, threadID)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("record recall fire %s: %w", threadID, memops.ErrThreadNotFound)
		}
		rec.RecallFires++
		if err := putRecord(ctx, q, rec); err != nil {
			return err
		}
		meta, err := loadMeta(ctx, q, threadID)
		if errors.Is(err, memops.ErrThreadNotStored) {
			return nil
		}
		if err != nil {
			return err
		}
		meta.RecallFires = rec.RecallFires
		return putMeta(ctx, q, meta)
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: %w", err)
	}
	return nil
}

// ---------- Project operations ----------

func listProjects(ctx context.Context, q querier) ([]memops.ProjectMeta, error) {
	return queryRecords[memops.ProjectMeta](ctx, q, "SELECT record FROM projects ORDER BY id")
}

// ListProjects returns every stored project, by id.
func (a *Adapter) ListProjects(ctx context.Context) ([]memops.ProjectMeta, error) {
	var metas []memops.ProjectMeta
	err := a.read(ctx, func(q querier) error {
		var err error
		metas, err = listProjects(ctx, q)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: list projects: %w", err)
	}
	return metas, nil
}

// LoadProjectDigest returns the project's derived digest.
func (a *Adapter) LoadProjectDigest(ctx context.Context, projectID string) (memops.ProjectDigest, bool, error) {
	var d memops.ProjectDigest
	var found bool
	err := a.read(ctx, func(q querier) error {
		var err error
		d, found, err = queryRecord[memops.ProjectDigest](ctx, q, "SELECT record FROM digests WHERE project = ?", projectID)
		return err
	})
	if err != nil {
		return memops.ProjectDigest{}, false, fmt.Errorf("sqliteadapter: load project digest %s: %w", projectID, err)
	}
	return d, found, nil
}

// LoadDirectives reads the directive files through the shared reader.
func (a *Adapter) LoadDirectives(ctx context.Context, project memops.ProjectMeta) ([]memops.DirectiveSection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sections, err := directive.Sections(directive.Dir(a.dir), project)
	if err != nil {
		return sections, fmt.Errorf("sqliteadapter: load directives: %w", err)
	}
	return sections, nil
}

// ResolveActiveProject resolves the active project from the directory
// alone, storing and logging a project it creates.
func (a *Adapter) ResolveActiveProject(ctx context.Context, hints memops.BootstrapHints) (memops.BootstrapResult, error) {
	var res memops.BootstrapResult
	err := a.write(ctx, "resolve-project", func(q querier) error {
		metas, err := listProjects(ctx, q)
		if err != nil {
			return err
		}
		res, err = memops.ResolveProject(hints, metas, clock.Timeline().UTC().Format(time.RFC3339))
		if err != nil || res.Step != memops.StepCreated {
			return err
		}
		rec, err := encode(res.Project)
		if err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, "INSERT INTO projects (id, root_path, record) VALUES (?, ?, ?)",
			res.Project.ID, res.Project.CurrentRootPath, rec)
		return err
	})
	if err != nil {
		return memops.BootstrapResult{}, fmt.Errorf("sqliteadapter: resolve active project: %w", err)
	}
	if res.Step == memops.StepCreated {
		if err := a.Log(ctx, memops.LogCategoryProject, memops.ProjectCreated,
			memops.ProjectCreatedDetails(res.Project.ID, res.Project.Name)); err != nil {
			return memops.BootstrapResult{}, fmt.Errorf("sqliteadapter: resolve active project: %w", err)
		}
	}
	return res, nil
}

// ---------- Session working set ----------

// SaveWorkingSet writes the working-set record beside the database.
func (a *Adapter) SaveWorkingSet(ctx context.Context, activeThreads, dormantThreads []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := opstate.SaveWorkingSet(opstate.WorkingSetPath(a.dir), activeThreads, dormantThreads); err != nil {
		return fmt.Errorf("sqliteadapter: %w", err)
	}
	return nil
}

// LoadWorkingSet reads the working-set record.
func (a *Adapter) LoadWorkingSet(ctx context.Context) ([]string, []string, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	active, dormant, err := opstate.LoadWorkingSet(opstate.WorkingSetPath(a.dir))
	if err != nil {
		return nil, nil, fmt.Errorf("sqliteadapter: %w", err)
	}
	return active, dormant, nil
}

// RecallCacheDir returns the directory the recall stack keeps its derived
// vector cache in.
func (a *Adapter) RecallCacheDir() string {
	return opstate.RecallCacheDir(a.dir)
}

// ---------- Recall ----------

// ProposeRecall loads the registry and thread metadata and runs the
// symbolic pre-filter over them.
func (a *Adapter) ProposeRecall(ctx context.Context, query []string, opts memops.RecallOptions) ([]memops.RecallCandidate, error) {
	var recs []memops.SpineRecord
	var metas []memops.ThreadMeta
	err := a.read(ctx, func(q querier) error {
		var err error
		if recs, err = listThreads(ctx, q); err != nil {
			return err
		}
		metas, err = listMetas(ctx, q)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: propose recall: %w", err)
	}
	cands := scoring.ProposeFromIndex(recs, metas, query, scoring.Options{
		Threshold:        opts.Threshold,
		Project:          opts.Project,
		Exclude:          opts.Exclude,
		Limit:            opts.Limit,
		SupersededWeight: opts.SupersededWeight,
	})
	out := make([]memops.RecallCandidate, len(cands))
	for i, c := range cands {
		out[i] = memops.RecallCandidate{ThreadID: c.ThreadID, Score: c.Score, MatchedSymbols: c.MatchedSymbols}
	}
	return out, nil
}

// ---------- Event log ----------

// EmitDelta writes the delta's event-log line.
func (a *Adapter) EmitDelta(ctx context.Context, delta memops.Delta) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := eventlog.LogContextModified(a.logsDir(), delta.Source, len(delta.Content)); err != nil {
		return fmt.Errorf("sqliteadapter: emit delta: %w", err)
	}
	return nil
}

// Log writes a general-purpose event-log line.
func (a *Adapter) Log(ctx context.Context, category, action, details string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := eventlog.Log(a.logsDir(), category, action, details); err != nil {
		return fmt.Errorf("sqliteadapter: log: %w", err)
	}
	return nil
}

// ---------- Tracked-file content ----------

// RecordFileEvents validates its inputs, then applies the events to the
// thread's tracked files through the shared update rule, as one write.
func (a *Adapter) RecordFileEvents(ctx context.Context, threadID string, turn int, at string, events []memops.FileEvent) error {
	err := a.write(ctx, "record-file-events", func(q querier) error {
		if _, err := loadMeta(ctx, q, threadID); err != nil {
			if errors.Is(err, memops.ErrThreadNotStored) {
				return fmt.Errorf("record file events %s: unknown-thread", threadID)
			}
			return err
		}
		when, reason := memops.CheckFileEvents(turn, at, events)
		if reason != "" {
			return fmt.Errorf("record file events %s: %s", threadID, reason)
		}
		if len(events) == 0 {
			return nil
		}
		entries, err := trackedFiles(ctx, q, threadID)
		if err != nil {
			return err
		}
		update, err := dedup.UpdateTracked(entries, events, turn, when, func(id string) ([]byte, bool, error) {
			return trackedContent(ctx, q, threadID, id)
		})
		if err != nil {
			return fmt.Errorf("record file events %s: %w", threadID, err)
		}
		for _, w := range update.Writes {
			if w.Blob != "" {
				_, err = q.ExecContext(ctx, "INSERT OR IGNORE INTO tracked_content (thread_id, id, data) VALUES (?, ?, ?)",
					threadID, w.Blob, w.Data)
			} else {
				_, err = q.ExecContext(ctx, "INSERT OR IGNORE INTO tracked_diffs (thread_id, from_id, to_id, data) VALUES (?, ?, ?, ?)",
					threadID, w.Diff.From, w.Diff.To, w.Data)
			}
			if err != nil {
				return fmt.Errorf("record file events %s: %w", threadID, err)
			}
		}
		for _, e := range update.Entries {
			if err := putTrackedFile(ctx, q, threadID, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("sqliteadapter: %w", err)
	}
	return nil
}

func putTrackedFile(ctx context.Context, q querier, threadID string, e memops.TrackedFileEntry) error {
	rec, err := encode(e)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO tracked_files (thread_id, path, record) VALUES (?, ?, ?)
		ON CONFLICT (thread_id, path) DO UPDATE SET record = excluded.record`, threadID, e.Path, rec); err != nil {
		return fmt.Errorf("write tracked file %s: %w", e.Path, err)
	}
	return nil
}

func trackedFiles(ctx context.Context, q querier, threadID string) ([]memops.TrackedFileEntry, error) {
	return queryRecords[memops.TrackedFileEntry](ctx, q,
		"SELECT record FROM tracked_files WHERE thread_id = ? ORDER BY path", threadID)
}

// trackedContent returns the content id's bytes, checked against the id;
// found is false when the id is not stored.
func trackedContent(ctx context.Context, q querier, threadID, id string) (data []byte, found bool, err error) {
	err = q.QueryRowContext(ctx, "SELECT data FROM tracked_content WHERE thread_id = ? AND id = ?", threadID, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if got := dedup.ContentID(data); got != id {
		return nil, false, fmt.Errorf("tracked content %s of %s hashes to %s", id, threadID, got)
	}
	return data, true, nil
}

// LoadTrackedFiles returns the thread's tracked files by path.
func (a *Adapter) LoadTrackedFiles(ctx context.Context, threadID string) ([]memops.TrackedFileEntry, error) {
	var out []memops.TrackedFileEntry
	err := a.read(ctx, func(q querier) error {
		var err error
		out, err = trackedFiles(ctx, q, threadID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: load tracked files: %w", err)
	}
	return out, nil
}

// LoadTrackedContent returns the bytes of the thread's content id.
func (a *Adapter) LoadTrackedContent(ctx context.Context, threadID, id string) ([]byte, error) {
	var data []byte
	err := a.read(ctx, func(q querier) error {
		var found bool
		var err error
		data, found, err = trackedContent(ctx, q, threadID, id)
		if err == nil && !found {
			err = fmt.Errorf("tracked content %s of %s: not stored", id, threadID)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: load tracked content: %w", err)
	}
	return data, nil
}

// LoadTrackedDiff returns the thread's kept diff from one content id to
// another.
func (a *Adapter) LoadTrackedDiff(ctx context.Context, threadID, from, to string) ([]byte, error) {
	var data []byte
	err := a.read(ctx, func(q querier) error {
		err := q.QueryRowContext(ctx, "SELECT data FROM tracked_diffs WHERE thread_id = ? AND from_id = ? AND to_id = ?",
			threadID, from, to).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("tracked diff %s -> %s of %s: not stored", from, to, threadID)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: load tracked diff: %w", err)
	}
	return data, nil
}
