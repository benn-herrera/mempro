// Package compose builds one turn's working-set layers. It loads
// everything workset.Compose needs through the MemoryOps port (registry
// records, project metas and digests, directives, thread metadata, the
// excerpts and file content that fit each thread's share) and the active
// project's conventions files from disk, then hands the plain
// workset.Inputs to workset.Compose for rendering.
//
// A failed read is not fatal: the affected contribution is omitted and a
// workset.warning event-log line records the loss.
package compose

import (
	"context"
	"fmt"
	"math"
	"os"
	"slices"

	"mempro/internal/dedup"
	"mempro/internal/memops"
	"mempro/internal/workset"
)

// WorkingSet builds the layer-by-layer working-set content for one turn.
// A zero in.Budget composes at memops.DefaultBudget.
func WorkingSet(ctx context.Context, ops memops.MemoryOps, in memops.WorksetInput) (memops.WorksetLayers, error) {
	if err := ctx.Err(); err != nil {
		return memops.WorksetLayers{}, err
	}
	logf := func(format string, args ...any) {
		_ = ops.Log(ctx, memops.LogCategoryWorkset, "warning", memops.SanitizeDetail(fmt.Sprintf(format, args...)))
	}

	budget := in.Budget
	if budget.Total == 0 {
		budget = memops.DefaultBudget()
	}

	directives, err := ops.LoadDirectives(ctx, in.ActiveProject)
	if err != nil {
		logf("workset: layer E: %v", err)
	}
	inputs := workset.Inputs{
		ActiveProject:      in.ActiveProject,
		ActiveThreads:      in.ActiveThreads,
		DormantThreads:     in.DormantThreads,
		Budget:             budget,
		Directives:         directives,
		Conventions:        loadConventions(in.ActiveProject, logf),
		ActiveProjectSpine: loadActiveSpine(ctx, ops, in.ActiveProject.ID, logf),
		OtherProjects:      loadOtherProjectDigests(ctx, ops, in.ActiveProject.ID, logf),
		DormantSpine:       loadDormantSpine(ctx, ops, in.DormantThreads, logf),
	}
	var report memops.FileExpansionReport
	inputs.ActiveThreadData, report = loadActiveThreadData(ctx, ops, in.ActiveThreads, budget, logf)

	params, err := workset.Compose(inputs, workset.ComposeOptions{Logger: logf})
	if err != nil {
		return memops.WorksetLayers{}, fmt.Errorf("compose working set: %w", err)
	}
	return memops.WorksetLayers{
		LayerE:         params.LayerE,
		LayerA1:        params.LayerA1,
		LayerA2:        params.LayerA2,
		LayerB:         params.LayerB,
		LayerC:         params.LayerC,
		FileExpansions: report,
	}, nil
}

// ---------- Layer A1 fetch ----------

// loadActiveSpine returns the active project's registry records. An empty
// projectID, which ListThreads would read as no filter, and a read failure,
// which logs a warning, both yield a nil slice; workset renders Layer A1
// empty in that case.
func loadActiveSpine(ctx context.Context, ops memops.MemoryOps, projectID string, logf func(string, ...any)) []memops.SpineRecord {
	if projectID == "" {
		return nil
	}
	records, err := ops.ListThreads(ctx, memops.ThreadFilter{Project: projectID})
	if err != nil {
		logf("workset: layer A1: load spine for %s: %v", projectID, err)
		return nil
	}
	return records
}

// ---------- Layer E fetch ----------

// loadConventions reads each ConventionsPaths entry into a
// ConventionFile. An unreadable file is warned and skipped.
func loadConventions(active memops.ProjectMeta, logf func(string, ...any)) []workset.ConventionFile {
	if len(active.ConventionsPaths) == 0 {
		return nil
	}
	out := make([]workset.ConventionFile, 0, len(active.ConventionsPaths))
	for _, p := range active.ConventionsPaths {
		data, err := os.ReadFile(p)
		if err != nil {
			logf("workset: layer E: conventions %s: %v", p, err)
			continue
		}
		out = append(out, workset.ConventionFile{Path: p, Content: string(data)})
	}
	return out
}

// ---------- Layer A2 fetch ----------

// loadOtherProjectDigests returns the digest entries for every project
// except the active one and the default escape-hatch. A project with no
// digest is silent (it simply has no A2 line); an unreadable digest is
// warned and skipped.
func loadOtherProjectDigests(ctx context.Context, ops memops.MemoryOps, activeID string, logf func(string, ...any)) []workset.ProjectDigestEntry {
	metas, err := ops.ListProjects(ctx)
	if err != nil {
		logf("workset: layer A2: list projects: %v", err)
		return nil
	}
	out := make([]workset.ProjectDigestEntry, 0, len(metas))
	for _, m := range metas {
		if m.ID == activeID || m.ID == memops.DefaultProjectID {
			continue
		}
		digest, found, err := ops.LoadProjectDigest(ctx, m.ID)
		if err != nil {
			logf("workset: layer A2: %v", err)
			continue
		}
		if !found {
			continue
		}
		out = append(out, workset.ProjectDigestEntry{Meta: m, Digest: digest})
	}
	return out
}

// ---------- Layer B fetch ----------

// loadActiveThreadData loads the Layer B threads, up to BTopK, in two
// passes: every thread's metadata and tracked-file index, one dedup.Plan
// across them, then each thread's budgeted walk. The returned map is
// keyed by id; a thread whose metadata or excerpts fail to load is warned
// and absent (workset skips it). The report lists the expansions the
// walks rendered as content.
func loadActiveThreadData(ctx context.Context, ops memops.MemoryOps, ids []string, budget memops.Budget, logf func(string, ...any)) (map[string]workset.ThreadData, memops.FileExpansionReport) {
	if len(ids) == 0 || budget.LayerB <= 0 {
		return nil, memops.FileExpansionReport{}
	}
	limit := len(ids)
	if budget.BTopK > 0 && limit > budget.BTopK {
		limit = budget.BTopK
	}
	perThread := workset.PerThreadBudget(budget.LayerB, limit)
	report := memops.FileExpansionReport{LiteralMax: int(math.Ceil(dedup.LiteralShareThreshold * float64(perThread)))}

	metas := make([]memops.ThreadMeta, 0, limit)
	threads := make([]dedup.PlanThread, 0, limit)
	for _, id := range ids[:limit] {
		fm, err := ops.LoadThreadMeta(ctx, id)
		if err != nil {
			logf("workset: layer B: %s: load frontmatter: %v", id, err)
			continue
		}
		entries, err := ops.LoadTrackedFiles(ctx, id)
		if err != nil {
			logf("workset: layer B: %s: tracked files: %v", id, err)
			entries = nil
		}
		metas = append(metas, fm)
		threads = append(threads, dedup.PlanThread{ID: id, Project: fm.Project, Entries: entries})
	}
	plan := dedup.Plan(threads, report.LiteralMax)

	out := make(map[string]workset.ThreadData, len(threads))
	literals := map[string]bool{}
	for i, t := range threads {
		excerpts, rendered, err := walkThreadExcerpts(ctx, ops, t.ID, metas[i], perThread, plan, literals)
		if err != nil {
			logf("workset: layer B: %s: read excerpts: %v", t.ID, err)
			continue
		}
		out[t.ID] = workset.ThreadData{Meta: metas[i], Excerpts: excerpts}
		report.Expansions = append(report.Expansions, rendered...)
	}
	return out, report
}

// walkThreadExcerpts takes one thread's excerpts newest-first against its
// share, less its header and workset.ThreadSeparator, and returns them
// oldest first with the expansions rendered at them.
//
// An excerpt is admitted only if its text and a size note for each of its
// planned expansions fit; the first that is not ends the walk. The newest
// is always admitted, with only the notes that fit. Each admitted note, in
// render order, then becomes its content if the extra length fits, unless
// it is a literal whose id is in literals; literals gains the id of every
// literal rendered. A note whose content fails to read stays a note. Sizes
// come from the plan, so only content that renders is read, and the thread
// overruns its share only when the newest excerpt's text alone does.
func walkThreadExcerpts(ctx context.Context, ops memops.MemoryOps, id string, fm memops.ThreadMeta, share int, plan map[dedup.ExcerptPosition][]dedup.Expansion, literals map[string]bool) ([]workset.Excerpt, []memops.FileExpansion, error) {
	remaining := share - len(workset.RenderThreadHeader(id, fm)) - len(workset.ThreadSeparator)
	var excerpts []workset.Excerpt
	var rendered []memops.FileExpansion
	err := ops.WalkThreadExcerptsNewestFirst(ctx, id, func(e memops.ThreadExcerpt) bool {
		planned := plan[dedup.ExcerptPosition{ThreadID: id, Turn: e.TurnNumber}]
		text := e.TrimmedText()
		textLen := workset.ExcerptTextLen(text)
		need := textLen
		for _, p := range planned {
			need += workset.ExpansionLen(sizeNote(p))
		}
		if len(excerpts) > 0 && need > remaining {
			return false
		}
		remaining -= textLen

		ex := workset.Excerpt{Turn: e.TurnNumber, Text: text}
		var admitted []dedup.Expansion
		for _, p := range planned {
			note := sizeNote(p)
			if n := workset.ExpansionLen(note); n <= remaining {
				remaining -= n
				ex.Expansions = append(ex.Expansions, note)
				admitted = append(admitted, p)
			}
		}
		for i, p := range admitted {
			if p.Kind == dedup.ExpansionLiteral && literals[p.ID] {
				continue
			}
			full := ex.Expansions[i]
			full.Omitted = false
			extra := workset.ExpansionLen(full) - workset.ExpansionLen(ex.Expansions[i])
			if extra > remaining {
				continue
			}
			content, err := readExpansion(ctx, ops, p)
			if err != nil {
				_ = ops.Log(ctx, memops.LogCategoryDedup, "error", memops.SanitizeDetail(err.Error()))
				continue
			}
			full.Content = content
			ex.Expansions[i] = full
			remaining -= extra
			if p.Kind == dedup.ExpansionLiteral {
				literals[p.ID] = true
			}
			rendered = append(rendered, fileExpansionRecord(p))
		}
		excerpts = append(excerpts, ex)
		return true
	})
	if err != nil {
		return nil, nil, err
	}
	slices.Reverse(excerpts)
	return excerpts, rendered, nil
}

// readExpansion loads a planned expansion's bytes and checks they are the
// size the index recorded, which the walk charged.
func readExpansion(ctx context.Context, ops memops.MemoryOps, p dedup.Expansion) (string, error) {
	var data []byte
	var err error
	if p.Kind == dedup.ExpansionDiff {
		data, err = ops.LoadTrackedDiff(ctx, p.ThreadID, p.From, p.To)
	} else {
		data, err = ops.LoadTrackedContent(ctx, p.ThreadID, p.ID)
	}
	if err != nil {
		return "", fmt.Errorf("expansion %s %s: %w", p.Kind, p.Path, err)
	}
	if len(data) != p.Size {
		return "", fmt.Errorf("expansion %s %s in %s: %d bytes, index records %d", p.Kind, p.Path, p.ThreadID, len(data), p.Size)
	}
	return string(data), nil
}

// sizeNote is p as the workset size note that names it.
func sizeNote(p dedup.Expansion) workset.Expansion {
	kind := workset.ExpansionLiteral
	if p.Kind == dedup.ExpansionDiff {
		kind = workset.ExpansionDiff
	}
	return workset.Expansion{Kind: kind, Path: p.Path, ID: p.ID, From: p.From, To: p.To, Size: p.Size, Omitted: true}
}

func fileExpansionRecord(p dedup.Expansion) memops.FileExpansion {
	return memops.FileExpansion{
		ThreadID: p.ThreadID, Turn: p.Turn, Project: p.Project, Path: p.Path, Kind: string(p.Kind),
		ID: p.ID, From: p.From, To: p.To, Size: p.Size, PathSize: p.PathSize,
	}
}

// ---------- Layer C fetch ----------

// loadDormantSpine looks up each dormant thread's registry record. A
// missing record is warned and the id is absent from the returned map
// (workset skips it).
func loadDormantSpine(ctx context.Context, ops memops.MemoryOps, ids []string, logf func(string, ...any)) map[string]memops.SpineRecord {
	if len(ids) == 0 {
		return nil
	}
	out := make(map[string]memops.SpineRecord, len(ids))
	for _, id := range ids {
		rec, found, err := ops.FindThread(ctx, id)
		if err != nil {
			logf("workset: layer C: find %s: %v", id, err)
			continue
		}
		if !found {
			logf("workset: layer C: %s: not in spine", id)
			continue
		}
		out[id] = rec
	}
	return out
}
