package sqliteadapter

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"maps"
	"slices"
	"strconv"
	"time"

	"mempro/internal/clock"
	"mempro/internal/crashpoint"
	"mempro/internal/dedup"
	"mempro/internal/directive"
	"mempro/internal/index"
	pnlog "mempro/internal/log"
	"mempro/internal/memops"
	"mempro/internal/verify"
)

var (
	cpSealPreCommit    = crashpoint.Register("sqliteadapter.MaybeDayBarrier.preCommit")
	cpArchivePreCommit = crashpoint.Register("sqliteadapter.archive.preCommit")
	cpRestorePreCommit = crashpoint.Register("sqliteadapter.RecoverThread.preCommit")
)

// ---------- Day seal ----------

// MaybeDayBarrier seals the completed day before today, once: it runs the
// seal when no day at or after it is sealed and, before the store's first
// seal, when its creation or latest committed turn was on or before that
// day. Standalone writes do not move that anchor. The seal is one transaction; a crash before its commit leaves nothing of
// it, and the next poll runs it again.
func (a *Adapter) MaybeDayBarrier(ctx context.Context) (memops.DayBarrierResult, error) {
	var res memops.DayBarrierResult
	if err := ctx.Err(); err != nil {
		return res, err
	}
	target := today() - 1
	var due bool
	err := a.read(ctx, func(q querier) error {
		return q.QueryRowContext(ctx, `SELECT NOT EXISTS (SELECT 1 FROM days WHERE day >= ?1)
			AND (EXISTS (SELECT 1 FROM days) OR commit_day <= ?1)
			FROM store_state`, target).Scan(&due)
	})
	if err != nil {
		return res, fmt.Errorf("sqliteadapter: day seal: %w", err)
	}
	if !due {
		return res, nil
	}
	if err := a.checkNoInFlightScope(); err != nil {
		return res, fmt.Errorf("sqliteadapter: day seal: %w", err)
	}

	start := clock.Profiling()
	var archived []archivedThread
	var pruned []prunedThread
	var underDrain [3]int
	err = a.write(ctx, "seal:"+strconv.Itoa(target), func(q querier) error {
		recs, err := listThreads(ctx, q)
		if err != nil {
			return err
		}
		if ids := memops.SelectArchivalCandidates(recs); len(ids) > 0 {
			if archived, _, err = archiveIn(ctx, q, ids, target); err != nil {
				return fmt.Errorf("archival: %w", err)
			}
			if wanted := len(recs) - memops.ArchiveLowWater; len(archived) < wanted {
				underDrain = [3]int{len(recs) - len(archived), wanted, len(archived)}
			}
		}
		if pruned, err = retainTracked(ctx, q); err != nil {
			return fmt.Errorf("tracked-file retention: %w", err)
		}
		sealStart := clock.Profiling()
		if err := a.sealHistory(ctx, q, target); err != nil {
			return err
		}
		res.DayCommitDuration = clock.Since(sealStart)
		crashpoint.At(cpSealPreCommit)
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("sqliteadapter: day seal %d: %w", target, err)
	}

	for _, t := range archived {
		res.ArchivedThreads = append(res.ArchivedThreads, t.id)
		if err := a.Log(ctx, memops.LogCategoryArchive, memops.ArchiveArchived,
			memops.ArchivedDetails(t.id, t.project, t.bodyBytes)); err != nil {
			return res, fmt.Errorf("sqliteadapter: day seal: %w", err)
		}
	}
	if underDrain[1] > 0 {
		if err := a.Log(ctx, memops.LogCategoryArchive, memops.ArchiveUnderDrain,
			memops.UnderDrainDetails(underDrain[0], underDrain[1], underDrain[2])); err != nil {
			return res, fmt.Errorf("sqliteadapter: day seal: %w", err)
		}
	}
	for _, p := range pruned {
		if err := a.Log(ctx, memops.LogCategoryDedup, memops.DedupPruned,
			memops.PrunedDetails(p.id, p.files, p.bytes)); err != nil {
			return res, fmt.Errorf("sqliteadapter: day seal: %w", err)
		}
	}
	res.DaysSealed = []int{target}
	res.BarrierDuration = clock.Since(start)
	if err := a.logStore(memops.StoreDaySealed,
		"day="+strconv.Itoa(target), "archived="+strconv.Itoa(len(archived))); err != nil {
		return res, fmt.Errorf("sqliteadapter: day seal: log: %w", err)
	}
	return res, nil
}

// lastSealSeq is the write sequence the latest seal reached, 0 before the
// first.
func lastSealSeq(ctx context.Context, q querier) (int64, error) {
	var seq int64
	err := q.QueryRowContext(ctx, "SELECT coalesce((SELECT seq FROM days ORDER BY day DESC LIMIT 1), 0)").Scan(&seq)
	return seq, err
}

// historyInserts copy every current-state row written since the last seal
// (?2) into its history table as of day ?1.
var historyInserts = []string{
	`INSERT INTO threads_history (day, prov, id, project, record) SELECT ?1, prov, id, project, record FROM threads WHERE seq > ?2 ORDER BY id`,
	`INSERT INTO thread_meta_history (day, prov, id, record) SELECT ?1, prov, id, record FROM thread_meta WHERE seq > ?2 ORDER BY id`,
	`INSERT INTO excerpts_history (day, prov, thread_id, turn, text) SELECT ?1, prov, thread_id, turn, text FROM excerpts WHERE seq > ?2 ORDER BY thread_id, turn`,
	`INSERT INTO projects_history (day, prov, id, root_path, record) SELECT ?1, prov, id, root_path, record FROM projects WHERE seq > ?2 ORDER BY id`,
	`INSERT INTO archive_entries_history (day, prov, thr_id, hash, record, threads_hid, thread_meta_hid, excerpts_hid)
		SELECT ?1, prov, thr_id, hash, record, threads_hid, thread_meta_hid, excerpts_hid FROM archive_entries WHERE seq > ?2 ORDER BY thr_id`,
	`INSERT INTO symbols_history (day, prov, symbol, record) SELECT ?1, prov, symbol, record FROM symbols WHERE seq > ?2 ORDER BY symbol`,
	`INSERT INTO digests_history (day, prov, project, record) SELECT ?1, prov, project, record FROM digests WHERE seq > ?2 ORDER BY project`,
}

// tombstoneInserts mark as of day ?1 every key removed since the last seal
// that has a history row and is not current again.
var tombstoneInserts = []string{
	`INSERT INTO threads_history (day, prov, tombstone, id) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'threads' AND EXISTS (SELECT 1 FROM threads_history h WHERE h.id = r.k1)
		AND NOT EXISTS (SELECT 1 FROM threads c WHERE c.id = r.k1)`,
	`INSERT INTO thread_meta_history (day, prov, tombstone, id) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'thread_meta' AND EXISTS (SELECT 1 FROM thread_meta_history h WHERE h.id = r.k1)
		AND NOT EXISTS (SELECT 1 FROM thread_meta c WHERE c.id = r.k1)`,
	`INSERT INTO excerpts_history (day, prov, tombstone, thread_id, turn) SELECT DISTINCT ?1, r.prov, 1, r.k1, CAST(r.k2 AS INTEGER) FROM removals r
		WHERE r.tbl = 'excerpts' AND EXISTS (SELECT 1 FROM excerpts_history h WHERE h.thread_id = r.k1 AND h.turn = CAST(r.k2 AS INTEGER))
		AND NOT EXISTS (SELECT 1 FROM excerpts c WHERE c.thread_id = r.k1 AND c.turn = CAST(r.k2 AS INTEGER))`,
	`INSERT INTO projects_history (day, prov, tombstone, id) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'projects' AND EXISTS (SELECT 1 FROM projects_history h WHERE h.id = r.k1)
		AND NOT EXISTS (SELECT 1 FROM projects c WHERE c.id = r.k1)`,
	`INSERT INTO archive_entries_history (day, prov, tombstone, thr_id) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'archive_entries' AND EXISTS (SELECT 1 FROM archive_entries_history h WHERE h.thr_id = r.k1)
		AND NOT EXISTS (SELECT 1 FROM archive_entries c WHERE c.thr_id = r.k1)`,
	`INSERT INTO symbols_history (day, prov, tombstone, symbol) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'symbols' AND EXISTS (SELECT 1 FROM symbols_history h WHERE h.symbol = r.k1)
		AND NOT EXISTS (SELECT 1 FROM symbols c WHERE c.symbol = r.k1)`,
	`INSERT INTO digests_history (day, prov, tombstone, project) SELECT DISTINCT ?1, r.prov, 1, r.k1 FROM removals r
		WHERE r.tbl = 'digests' AND EXISTS (SELECT 1 FROM digests_history h WHERE h.project = r.k1)
		AND NOT EXISTS (SELECT 1 FROM digests c WHERE c.project = r.k1)`,
}

// sealHistory runs the seal's steps after archival and retention: the
// derived rebuild, history rows and tombstones, directive bytes, the day's
// life events, the record checks and the day row.
func (a *Adapter) sealHistory(ctx context.Context, q querier, day int) error {
	since, err := lastSealSeq(ctx, q)
	if err != nil {
		return err
	}
	// The derived tables are rebuilt before the history rows are copied,
	// so the rows the rebuild rewrites enter this day's history rather than
	// falling below the sequence the day row records.
	if err := rebuildDerived(ctx, q, nil); err != nil {
		return err
	}
	for _, stmt := range historyInserts {
		if _, err := q.ExecContext(ctx, stmt, day, since); err != nil {
			return fmt.Errorf("history: %w", err)
		}
	}
	for _, stmt := range tombstoneInserts {
		if _, err := q.ExecContext(ctx, stmt, day); err != nil {
			return fmt.Errorf("tombstones: %w", err)
		}
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM removals"); err != nil {
		return fmt.Errorf("clear removals: %w", err)
	}
	if err := a.sealDirectives(ctx, q, day); err != nil {
		return err
	}
	if err := recordLifeEvents(ctx, q, day); err != nil {
		return fmt.Errorf("life events: %w", err)
	}
	if err := a.refuseUnsoundRecords(ctx, q, "day seal "+strconv.Itoa(day)); err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, "INSERT INTO days (day, seq) SELECT ?, seq FROM store_state", day)
	if err != nil {
		return fmt.Errorf("day row: %w", err)
	}
	return nil
}

// sinceLastSeal selects the history rows written since the last seal: the
// seal's own copies and the captures of archivals since it, which are
// dated on the day they ran.
const sinceLastSeal = " WHERE day > (SELECT coalesce(max(day), -1) FROM days) AND tombstone = 0 ORDER BY hid"

// recordLifeEvents records, under day, the life events of the history
// rows written since the last seal: each thread's creation and, in a
// retired state, its closing; each project's creation; each archive
// entry's archival. An event already recorded keeps its first instant. An
// event whose instant does not parse is warned about and skipped, never a
// reason to refuse the seal.
func recordLifeEvents(ctx context.Context, q querier, day int) error {
	var events []memops.LifecycleEvent
	add := func(kind, id, event, at string) {
		events = append(events, memops.LifecycleEvent{Kind: kind, ID: id, Event: event, At: at})
	}
	threads, err := queryRecords[memops.SpineRecord](ctx, q, "SELECT record FROM threads_history"+sinceLastSeal)
	if err != nil {
		return err
	}
	for _, r := range threads {
		add(memops.LifecycleThread, r.ID, memops.LifecycleCreated, r.Created)
		if memops.IsRetiredState(r.State) {
			add(memops.LifecycleThread, r.ID, memops.LifecycleRetired, r.StateChanged)
		}
	}
	projects, err := queryRecords[memops.ProjectMeta](ctx, q, "SELECT record FROM projects_history"+sinceLastSeal)
	if err != nil {
		return err
	}
	for _, p := range projects {
		add(memops.LifecycleProject, p.ID, memops.LifecycleCreated, p.Created)
	}
	entries, err := queryRecords[memops.ArchiveEntry](ctx, q, "SELECT record FROM archive_entries_history"+sinceLastSeal)
	if err != nil {
		return err
	}
	for _, e := range entries {
		add(memops.LifecycleThread, e.ThrID, memops.LifecycleArchived, e.ArchivedAt)
	}
	for _, ev := range events {
		at, err := time.Parse(time.RFC3339, ev.At)
		if err != nil {
			pnlog.Warn("sqliteadapter: day seal %d: life event %s %s %s: %v", day, ev.Kind, ev.ID, ev.Event, err)
			continue
		}
		if _, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO lifecycle_events (kind, id, event, at, day) VALUES (?, ?, ?, ?, ?)",
			ev.Kind, ev.ID, ev.Event, at.UTC().Format(time.RFC3339), day); err != nil {
			return err
		}
	}
	return nil
}

// refuseUnsoundRecords runs checkRecords over the current rows before a
// write to permanent history and refuses on any error, naming the first.
// The directive fallback finding is warned about under op.
func (a *Adapter) refuseUnsoundRecords(ctx context.Context, q querier, op string) error {
	entryMax, warn := directive.EntryMaxChars(directive.Dir(a.dir))
	if warn != nil {
		pnlog.Warn("sqliteadapter: %s: %s: %s", op, warn.Path, warn.Message)
	}
	var rep memops.VerifyReport
	if err := checkRecords(ctx, q, &rep, entryMax); err != nil {
		return err
	}
	if len(rep.Errors) > 0 {
		f := rep.Errors[0]
		return fmt.Errorf("record check: %d error(s), first: %s %s: %s", len(rep.Errors), f.Path, f.Field, f.Message)
	}
	return nil
}

// checkRecords runs the shared record checks over the current rows into
// rep: each stored project record, then the registry against the known
// projects.
func checkRecords(ctx context.Context, q querier, rep *memops.VerifyReport, entryMax int) error {
	recs, err := listThreads(ctx, q)
	if err != nil {
		return err
	}
	projects, err := listProjects(ctx, q)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, m := range projects {
		known[m.ID] = true
		verify.CheckProjectMeta(rep, "projects["+m.ID+"]", m.ID, m)
	}
	verify.CheckSpine(rep, recs, entryMax, known)
	return nil
}

// sealDirectives copies into history the bytes of every directive file that
// differs from its latest history row, and a tombstone for every path whose
// latest row is not one and whose file is gone.
func (a *Adapter) sealDirectives(ctx context.Context, q querier, day int) error {
	files, err := a.directiveFiles()
	if err != nil {
		return err
	}
	live, err := liveDirectivePaths(ctx, q)
	if err != nil {
		return err
	}
	for _, path := range live {
		if slices.ContainsFunc(files, func(f directiveFile) bool { return f.path == path }) {
			continue
		}
		if _, err := q.ExecContext(ctx, "INSERT INTO directive_history (day, prov, tombstone, path) SELECT ?, prov, 1, ? FROM store_state",
			day, path); err != nil {
			return err
		}
	}
	for _, f := range files {
		var same bool
		err = q.QueryRowContext(ctx, `SELECT coalesce((SELECT content = ? FROM directive_history WHERE path = ?
			ORDER BY hid DESC LIMIT 1), 0)`, f.data, f.path).Scan(&same)
		if err != nil {
			return err
		}
		if same {
			continue
		}
		if _, err := q.ExecContext(ctx, "INSERT INTO directive_history (day, prov, path, content) SELECT ?, prov, ?, ? FROM store_state",
			day, f.path, f.data); err != nil {
			return err
		}
	}
	return nil
}

// liveDirectivePaths returns the directive paths whose latest history row
// is not a tombstone.
func liveDirectivePaths(ctx context.Context, q querier) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT path FROM directive_history WHERE tombstone = 0 AND hid IN
		(SELECT max(hid) FROM directive_history GROUP BY path)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	return out, rows.Err()
}

type prunedThread struct {
	id    string
	files int
	bytes int64
}

// retainTracked applies the shared tracked-file retention rule to every
// thread: entries outside the window and content or diffs no kept entry
// names are deleted.
func retainTracked(ctx context.Context, q querier) ([]prunedThread, error) {
	recs, err := listThreads(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []prunedThread
	for _, rec := range recs {
		entries, err := trackedFiles(ctx, q, rec.ID)
		if err != nil {
			return nil, err
		}
		keep := dedup.Retain(entries, rec.TurnCount, memops.ThreadTurnWindow)
		kept := map[string]bool{}
		for _, k := range keep.Entries {
			kept[k.Path] = true
		}
		for _, e := range entries {
			if kept[e.Path] {
				continue
			}
			if _, err := q.ExecContext(ctx, "DELETE FROM tracked_files WHERE thread_id = ? AND path = ?", rec.ID, e.Path); err != nil {
				return nil, err
			}
		}
		p := prunedThread{id: rec.ID}
		if err := pruneRows(ctx, q, &p, "SELECT id, length(data) FROM tracked_content WHERE thread_id = ?",
			"DELETE FROM tracked_content WHERE thread_id = ? AND id = ?", func(key ...string) bool { return keep.Blobs[key[0]] }); err != nil {
			return nil, err
		}
		if err := pruneRows(ctx, q, &p, "SELECT from_id, to_id, length(data) FROM tracked_diffs WHERE thread_id = ?",
			"DELETE FROM tracked_diffs WHERE thread_id = ? AND from_id = ? AND to_id = ?", func(key ...string) bool {
				return keep.Diffs[dedup.DiffRef{From: key[0], To: key[1]}]
			}); err != nil {
			return nil, err
		}
		if p.files > 0 {
			out = append(out, p)
		}
	}
	return out, nil
}

// pruneRows deletes, with del, each row of the thread that list returns
// (its key columns, then its size) and kept does not keep, counting them
// into p.
func pruneRows(ctx context.Context, q querier, p *prunedThread, list, del string, kept func(key ...string) bool) error {
	rows, err := q.QueryContext(ctx, list, p.id)
	if err != nil {
		return err
	}
	cols, err := rows.Columns()
	if err != nil {
		return errors.Join(err, rows.Close())
	}
	type doomed struct {
		key  []string
		size int64
	}
	var drop []doomed
	for rows.Next() {
		key := make([]string, len(cols)-1)
		dest := make([]any, len(cols))
		for i := range key {
			dest[i] = &key[i]
		}
		var size int64
		dest[len(key)] = &size
		if err := rows.Scan(dest...); err != nil {
			return errors.Join(err, rows.Close())
		}
		if !kept(key...) {
			drop = append(drop, doomed{key, size})
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, d := range drop {
		args := append([]any{p.id}, anys(d.key)...)
		if _, err := q.ExecContext(ctx, del, args...); err != nil {
			return err
		}
		p.files++
		p.bytes += d.size
	}
	return nil
}

func anys(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// ---------- Cold storage ----------

type archivedThread struct {
	id, project string
	bodyBytes   int
}

// ArchiveThreads archives the threads as one transaction, refused when the
// records it would leave fail the record checks.
func (a *Adapter) ArchiveThreads(ctx context.Context, threadIDs []string) (memops.ArchiveResult, error) {
	var result memops.ArchiveResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := a.checkNoInFlightScope(); err != nil {
		return result, fmt.Errorf("sqliteadapter: archive: %w", err)
	}
	var archived []archivedThread
	err := a.write(ctx, "archive", func(q querier) error {
		var err error
		if archived, result.Outcomes, err = archiveIn(ctx, q, threadIDs, today()); err != nil {
			return err
		}
		return a.refuseUnsoundRecords(ctx, q, "archive")
	})
	if err != nil {
		return memops.ArchiveResult{}, fmt.Errorf("sqliteadapter: archive: %w", err)
	}
	for _, t := range archived {
		if err := a.Log(ctx, memops.LogCategoryArchive, memops.ArchiveArchived,
			memops.ArchivedDetails(t.id, t.project, t.bodyBytes)); err != nil {
			return result, fmt.Errorf("sqliteadapter: archive: %w", err)
		}
	}
	return result, nil
}

// archiveIn archives each thread that has a registry record: its current
// rows written since the last seal enter history as of day (capture before
// removal), an archive entry records the integrity hash of its records and
// how far the capture reached in each history table, and its current rows
// are deleted. Derived tables are rebuilt after.
func archiveIn(ctx context.Context, q querier, threadIDs []string, day int) ([]archivedThread, []memops.ArchiveOutcome, error) {
	ids := slices.Compact(slices.Sorted(slices.Values(threadIDs)))
	since, err := lastSealSeq(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	at := now()
	var archived []archivedThread
	var outcomes []memops.ArchiveOutcome
	for _, id := range ids {
		if id == "" {
			continue
		}
		rec, found, err := findThread(ctx, q, id)
		if err != nil {
			return nil, nil, err
		}
		if !found {
			outcomes = append(outcomes, memops.ArchiveOutcome{ThrID: id, Skipped: true, Reason: "no spine record"})
			continue
		}
		rows, err := currentRows(ctx, q, id)
		if err != nil {
			return nil, nil, err
		}
		for _, stmt := range []string{
			`INSERT INTO threads_history (day, prov, id, project, record) SELECT ?1, prov, id, project, record FROM threads WHERE id = ?3 AND seq > ?2`,
			`INSERT INTO thread_meta_history (day, prov, id, record) SELECT ?1, prov, id, record FROM thread_meta WHERE id = ?3 AND seq > ?2`,
			`INSERT INTO excerpts_history (day, prov, thread_id, turn, text) SELECT ?1, prov, thread_id, turn, text FROM excerpts WHERE thread_id = ?3 AND seq > ?2 ORDER BY turn`,
		} {
			if _, err := q.ExecContext(ctx, stmt, day, since, id); err != nil {
				return nil, nil, fmt.Errorf("capture %s: %w", id, err)
			}
		}
		entry, err := encode(memops.ArchiveEntry{
			ThrID: id, ArchivedAt: at, SpineSummary: rec.Summary, Anchors: rec.Anchors, Project: rec.Project,
		})
		if err != nil {
			return nil, nil, err
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO archive_entries (thr_id, hash, record, threads_hid, thread_meta_hid, excerpts_hid)
			VALUES (?1, ?2, ?3,
				(SELECT coalesce(max(hid), 0) FROM threads_history WHERE id = ?1),
				(SELECT coalesce(max(hid), 0) FROM thread_meta_history WHERE id = ?1),
				(SELECT coalesce(max(hid), 0) FROM excerpts_history WHERE thread_id = ?1))
			ON CONFLICT (thr_id) DO UPDATE SET hash = excluded.hash, record = excluded.record,
				threads_hid = excluded.threads_hid, thread_meta_hid = excluded.thread_meta_hid, excerpts_hid = excluded.excerpts_hid`,
			id, rows.hash(), entry); err != nil {
			return nil, nil, fmt.Errorf("archive entry %s: %w", id, err)
		}
		for _, stmt := range []string{
			"DELETE FROM excerpts WHERE thread_id = ?",
			"DELETE FROM thread_meta WHERE id = ?",
			"DELETE FROM threads WHERE id = ?",
			"DELETE FROM tracked_files WHERE thread_id = ?",
			"DELETE FROM tracked_content WHERE thread_id = ?",
			"DELETE FROM tracked_diffs WHERE thread_id = ?",
		} {
			if _, err := q.ExecContext(ctx, stmt, id); err != nil {
				return nil, nil, fmt.Errorf("remove %s: %w", id, err)
			}
		}
		archived = append(archived, archivedThread{id: id, project: rec.Project, bodyBytes: rows.bodyBytes()})
		outcomes = append(outcomes, memops.ArchiveOutcome{ThrID: id, Archived: true})
	}
	if len(archived) > 0 {
		if err := rebuildDerived(ctx, q, nil); err != nil {
			return nil, nil, err
		}
	}
	crashpoint.At(cpArchivePreCommit)
	return archived, outcomes, nil
}

// threadRows are a thread's stored records: its registry record, metadata
// and excerpts, oldest first, as their columns hold them.
type threadRows struct {
	record, meta string
	excerpts     []memops.ThreadExcerpt
}

// hash is SHA-256 over the rows, each length-prefixed so no two row sets
// serialize alike.
func (r threadRows) hash() string {
	h := sha256.New()
	field := func(h hash.Hash, s string) {
		fmt.Fprintf(h, "%d:", len(s))
		h.Write([]byte(s))
	}
	field(h, r.record)
	field(h, r.meta)
	for _, e := range r.excerpts {
		field(h, strconv.Itoa(e.TurnNumber))
		field(h, e.Text)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// bodyBytes is the size of the body the rows assemble.
func (r threadRows) bodyBytes() int {
	body, _ := memops.ThreadBody(func(yield func(memops.ThreadExcerpt) bool) error {
		for i := len(r.excerpts) - 1; i >= max(0, len(r.excerpts)-memops.ThreadTurnWindow); i-- {
			if !yield(r.excerpts[i]) {
				return nil
			}
		}
		return nil
	}, 0)
	return len(body)
}

func currentRows(ctx context.Context, q querier, id string) (threadRows, error) {
	var r threadRows
	if err := q.QueryRowContext(ctx, "SELECT record FROM threads WHERE id = ?", id).Scan(&r.record); err != nil {
		return r, fmt.Errorf("registry record %s: %w", id, err)
	}
	if err := q.QueryRowContext(ctx, "SELECT coalesce((SELECT record FROM thread_meta WHERE id = ?), '')", id).Scan(&r.meta); err != nil {
		return r, fmt.Errorf("metadata %s: %w", id, err)
	}
	var err error
	r.excerpts, err = queryExcerpts(ctx, q, "SELECT turn, text FROM excerpts WHERE thread_id = ? ORDER BY turn", id)
	return r, err
}

// archivePositions are an archive entry's record of how far its capture
// reached: the highest hid in threads_history, thread_meta_history and
// excerpts_history.
type archivePositions struct{ threads, meta, excerpts int64 }

// archiveEntryRow is an archive_entries row as an archived-content check
// reads it.
type archiveEntryRow struct {
	id, hash, record string
	at               archivePositions
}

// archiveEntryRows returns the archive_entries rows the WHERE clause where
// selects (all rows when it is empty), by thread id.
func archiveEntryRows(ctx context.Context, q querier, where string, args ...any) ([]archiveEntryRow, error) {
	rows, err := q.QueryContext(ctx, `SELECT thr_id, hash, record, threads_hid, thread_meta_hid, excerpts_hid
		FROM archive_entries `+where+` ORDER BY thr_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []archiveEntryRow
	for rows.Next() {
		var e archiveEntryRow
		if err := rows.Scan(&e.id, &e.hash, &e.record, &e.at.threads, &e.at.meta, &e.at.excerpts); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// archivedRows reads a thread's latest non-tombstone history rows at or
// below the entry's positions: the records it was archived with, whatever
// later seals added.
func archivedRows(ctx context.Context, q querier, id string, at archivePositions) (threadRows, error) {
	var r threadRows
	if err := q.QueryRowContext(ctx, `SELECT coalesce((SELECT record FROM threads_history
		WHERE id = ? AND tombstone = 0 AND hid <= ? ORDER BY hid DESC LIMIT 1), '')`, id, at.threads).Scan(&r.record); err != nil {
		return r, err
	}
	if err := q.QueryRowContext(ctx, `SELECT coalesce((SELECT record FROM thread_meta_history
		WHERE id = ? AND tombstone = 0 AND hid <= ? ORDER BY hid DESC LIMIT 1), '')`, id, at.meta).Scan(&r.meta); err != nil {
		return r, err
	}
	var err error
	r.excerpts, err = queryExcerpts(ctx, q, `SELECT turn, text FROM excerpts_history h
		WHERE thread_id = ?1 AND tombstone = 0 AND hid = (SELECT max(hid) FROM excerpts_history
			WHERE thread_id = ?1 AND turn = h.turn AND tombstone = 0 AND hid <= ?2)
		ORDER BY turn`, id, at.excerpts)
	return r, err
}

// RecoverThread restores an archived thread from the history rows its
// archival captured after checking them against the archive entry's
// integrity hash, re-inserting it in state wip and stamping the entry
// recovered.
func (a *Adapter) RecoverThread(ctx context.Context, thrID string) (memops.SpineRecord, error) {
	var rec memops.SpineRecord
	var project string
	err := a.write(ctx, "restore", func(q querier) error {
		entries, err := archiveEntryRows(ctx, q, "WHERE thr_id = ?", thrID)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return memops.ErrArchiveEntryNotFound
		}
		stored := entries[0]
		if _, found, err := findThread(ctx, q, thrID); err != nil {
			return err
		} else if found {
			return fmt.Errorf("thread is in the registry: %w", memops.ErrDuplicateThreadID)
		}
		rows, err := archivedRows(ctx, q, thrID, stored.at)
		if err != nil {
			return err
		}
		if rows.hash() != stored.hash {
			return memops.ErrArchiveIntegrity
		}
		meta, err := decode[memops.ThreadMeta](rows.meta)
		if err != nil {
			return fmt.Errorf("archived metadata: %w", err)
		}
		at := now()
		var restoredMeta memops.ThreadMeta
		rec, restoredMeta = memops.RestoredThread(meta, at)
		if err := putThread(ctx, q, memops.ThreadWrite{Spine: rec, Meta: restoredMeta}); err != nil {
			return err
		}
		for _, e := range rows.excerpts {
			if _, err := q.ExecContext(ctx, "INSERT INTO excerpts (thread_id, turn, text) VALUES (?, ?, ?)", thrID, e.TurnNumber, e.Text); err != nil {
				return err
			}
		}
		entry, err := decode[memops.ArchiveEntry](stored.record)
		if err != nil {
			return err
		}
		entry.RecoveredAt = at
		entryRec, err := encode(entry)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, "UPDATE archive_entries SET record = ? WHERE thr_id = ?", entryRec, thrID); err != nil {
			return err
		}
		project = rec.Project
		if err := rebuildDerived(ctx, q, nil); err != nil {
			return err
		}
		crashpoint.At(cpRestorePreCommit)
		return nil
	})
	if err != nil {
		return memops.SpineRecord{}, fmt.Errorf("sqliteadapter: recover thread %s: %w", thrID, err)
	}
	if err := a.Log(ctx, memops.LogCategoryArchive, memops.ArchiveRecovered, memops.RecoveredDetails(thrID, project)); err != nil {
		return memops.SpineRecord{}, fmt.Errorf("sqliteadapter: recover thread %s: %w", thrID, err)
	}
	return rec, nil
}

// ListArchivedThreads returns every archive entry, by thread id.
func (a *Adapter) ListArchivedThreads(ctx context.Context) ([]memops.ArchiveEntry, error) {
	var out []memops.ArchiveEntry
	err := a.read(ctx, func(q querier) error {
		var err error
		out, err = queryRecords[memops.ArchiveEntry](ctx, q, "SELECT record FROM archive_entries ORDER BY thr_id")
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("sqliteadapter: list archived threads: %w", err)
	}
	return out, nil
}

// ---------- Derived state ----------

// derivedPlan computes the derived tables from the registry, the thread
// metadata and the registry's projects, the default project's record
// standing in when none is stored.
func derivedPlan(ctx context.Context, q querier, warnf func(format string, args ...any)) ([]index.SymbolRecord, map[string]memops.ProjectDigest, error) {
	recs, err := listThreads(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	metas, err := listMetas(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	stored, err := listProjects(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]memops.ProjectMeta{memops.DefaultProjectID: memops.DefaultProjectMeta()}
	for _, m := range stored {
		byID[m.ID] = m
	}
	var projects []memops.ProjectMeta
	for _, r := range recs {
		if m, ok := byID[r.Project]; ok && !slices.ContainsFunc(projects, func(p memops.ProjectMeta) bool { return p.ID == m.ID }) {
			projects = append(projects, m)
		}
	}
	slices.SortFunc(projects, func(x, y memops.ProjectMeta) int { return cmp.Compare(x.ID, y.ID) })
	if warnf == nil {
		warnf = func(string, ...any) {}
	}
	digests, err := index.BuildDigests(recs, projects, warnf)
	if err != nil {
		return nil, nil, fmt.Errorf("build digests: %w", err)
	}
	return index.BuildSymbols(recs, metas), digests, nil
}

// rebuildDerived rewrites the derived tables from the plan — a row changes
// only when its record does — and records the write sequence reached.
// A digest of a project the plan no longer covers stays.
func rebuildDerived(ctx context.Context, q querier, warnf func(format string, args ...any)) error {
	symbols, digests, err := derivedPlan(ctx, q, warnf)
	if err != nil {
		return fmt.Errorf("derived: %w", err)
	}
	keep := make([]string, 0, len(symbols))
	for _, s := range symbols {
		rec, err := encode(s)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO symbols (symbol, record) VALUES (?, ?)
			ON CONFLICT (symbol) DO UPDATE SET record = excluded.record WHERE record IS NOT excluded.record`, s.Symbol, rec); err != nil {
			return fmt.Errorf("derived symbols: %w", err)
		}
		keep = append(keep, s.Symbol)
	}
	kept, err := encode(keep)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM symbols WHERE symbol NOT IN (SELECT value FROM json_each(?))", kept); err != nil {
		return fmt.Errorf("derived symbols: %w", err)
	}
	for _, id := range slices.Sorted(maps.Keys(digests)) {
		d := digests[id]
		rec, err := encode(d)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO digests (project, record) VALUES (?, ?)
			ON CONFLICT (project) DO UPDATE SET record = excluded.record WHERE record IS NOT excluded.record`, id, rec); err != nil {
			return fmt.Errorf("derived digests: %w", err)
		}
	}
	if _, err := q.ExecContext(ctx, "UPDATE store_state SET derived_seq = seq"); err != nil {
		return fmt.Errorf("derived: %w", err)
	}
	return nil
}

// rebuildIfStale rebuilds the derived tables when a write has landed since
// the last rebuild, and reports whether it did.
func (a *Adapter) rebuildIfStale(ctx context.Context) (bool, error) {
	var stale bool
	if err := a.read(ctx, func(q querier) error {
		return q.QueryRowContext(ctx, "SELECT seq > derived_seq FROM store_state").Scan(&stale)
	}); err != nil || !stale {
		return false, err
	}
	return true, a.write(ctx, "rebuild-derived", func(q querier) error { return rebuildDerived(ctx, q, nil) })
}

// RegenerateDerivedState rebuilds the derived tables.
func (a *Adapter) RegenerateDerivedState(ctx context.Context, opts memops.IndexBuildOptions) error {
	warnf := opts.Warner
	if warnf == nil {
		warnf = opts.Logger
	}
	if opts.Quiet {
		warnf = nil
	}
	if err := a.write(ctx, "rebuild-derived", func(q querier) error { return rebuildDerived(ctx, q, warnf) }); err != nil {
		return fmt.Errorf("sqliteadapter: regenerate derived state: %w", err)
	}
	return nil
}

// CheckDerivedState compares the derived tables with what a rebuild would
// write.
func (a *Adapter) CheckDerivedState(ctx context.Context, opts memops.IndexBuildOptions) (memops.CheckResult, error) {
	var res memops.CheckResult
	err := a.read(ctx, func(q querier) error {
		symbols, digests, err := derivedPlan(ctx, q, nil)
		if err != nil {
			return err
		}
		want := map[string]string{}
		for _, s := range symbols {
			if want[s.Symbol], err = encode(s); err != nil {
				return err
			}
		}
		got, err := keyedRecords(ctx, q, "SELECT symbol, record FROM symbols")
		if err != nil {
			return err
		}
		if !maps.Equal(want, got) {
			res.Drifts = append(res.Drifts, memops.Drift{Path: a.dbPath() + "#symbols", Status: "stale",
				Detail: fmt.Sprintf("got %d symbols, want %d", len(got), len(want))})
		}
		stored, err := keyedRecords(ctx, q, "SELECT project, record FROM digests")
		if err != nil {
			return err
		}
		for _, id := range slices.Sorted(maps.Keys(digests)) {
			w, err := encode(digests[id])
			if err != nil {
				return err
			}
			path := a.dbPath() + "#digests/" + id
			switch g, ok := stored[id]; {
			case !ok:
				res.Drifts = append(res.Drifts, memops.Drift{Path: path, Status: "missing"})
			case g != w:
				res.Drifts = append(res.Drifts, memops.Drift{Path: path, Status: "stale"})
			}
		}
		return nil
	})
	if err != nil {
		return memops.CheckResult{}, fmt.Errorf("sqliteadapter: check derived state: %w", err)
	}
	return res, nil
}

func keyedRecords(ctx context.Context, q querier, query string) (map[string]string, error) {
	rows, err := q.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// ---------- Verification ----------

// Verify runs SQLite's integrity check, the shared record checks, an
// integrity-hash check of every archive entry and the derived check.
func (a *Adapter) Verify(ctx context.Context) (memops.VerifyReport, error) {
	var report memops.VerifyReport
	entryMax, warn := directive.EntryMaxChars(directive.Dir(a.dir))
	if warn != nil {
		report.Warnings = append(report.Warnings, *warn)
	}
	err := a.read(ctx, func(q querier) error {
		rows, err := q.QueryContext(ctx, "PRAGMA integrity_check")
		if err != nil {
			return err
		}
		var problems []string
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return errors.Join(err, rows.Close())
			}
			if line != "ok" {
				problems = append(problems, line)
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		for _, p := range problems {
			report.Errors = append(report.Errors, memops.VerifyFinding{Path: DBFile, Message: "integrity_check: " + p})
		}

		if err := checkRecords(ctx, q, &report, entryMax); err != nil {
			return err
		}

		entries, err := archiveEntryRows(ctx, q, "")
		if err != nil {
			return err
		}
		for _, e := range entries {
			rows, err := archivedRows(ctx, q, e.id, e.at)
			if err != nil {
				return err
			}
			if got := rows.hash(); got != e.hash {
				report.Errors = append(report.Errors, memops.VerifyFinding{Path: "archive_entries[" + e.id + "]",
					Message: fmt.Sprintf("archived thread %s: archived content hashes to %s, entry records %s", e.id, got, e.hash)})
			}
		}
		return nil
	})
	if err != nil {
		return memops.VerifyReport{}, fmt.Errorf("sqliteadapter: verify: %w", err)
	}
	chk, err := a.CheckDerivedState(ctx, memops.IndexBuildOptions{Quiet: true})
	if err != nil {
		return memops.VerifyReport{}, fmt.Errorf("sqliteadapter: verify: %w", err)
	}
	for _, d := range chk.Drifts {
		line := d.Path + ": " + d.Status
		if d.Detail != "" {
			line += " (" + d.Detail + ")"
		}
		report.Drift = append(report.Drift, line)
	}
	return report, nil
}
