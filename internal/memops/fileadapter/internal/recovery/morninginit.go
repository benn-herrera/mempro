package recovery

import (
	"context"
	"fmt"

	"mempro/internal/crashpoint"
	"mempro/internal/memops/fileadapter/internal/autogit"
	"mempro/internal/memops/fileadapter/internal/derived"
	"mempro/internal/memops/fileadapter/internal/store"
)

// Morning-init: the daily-DB birth primitive — exactly the barrier's
// B5+B6 in isolation, reused as a recovery/first-open step so no code
// path ever observes a daily-less substrate. It is shared by core
// recovery (the daily-missing rows, op=rebaseline) and the adapter's
// barrier (B5), which is why it lives here: recovery cannot import the
// adapter, but the adapter already imports recovery.

// Crashpoints for the R4 matrix — registered at import time for the
// coverage gate.
var (
	cpMorningInitPreBaseline  = crashpoint.Register("morninginit.preBaseline")
	cpMorningInitPostBaseline = crashpoint.Register("morninginit.postBaseline.preWatermark")
)

// MorningInit (re)creates .git-daily from the current worktree: nuke any
// half-created remnant (idempotent — rm of an absent path is a no-op,
// and the daily DB is disposable by construction), init the daily
// storage, baseline-commit the whole worktree (Mempro-Turn-less,
// AllowEmptyCommits so even a bare home mints a valid HEAD), and stamp
// the derived watermark = baseline hash.
//
// Watermark honesty: the watermark claims "derived was built against
// this daily commit", so MorningInit stamps directly only when derived
// is genuinely fresh (derived.Check clean); otherwise it runs
// RebuildDerived — which rebuilds and stamps the same baseline hash.
// This is the "full rebuild runs iff derived is stale vs the reborn
// baseline" rule, and the watermark migration path: a stale
// primary-hash watermark from the single-repo layout never matches and
// simply reads as stale here, forcing the one-shot rebuild — no
// migration code.
//
// Cost is O(active working-set bytes), independent of career-history
// length — it hashes the worktree, never primary history.
func MorningInit(ctx context.Context, paths store.MemproPaths) (baselineHash string, rebuilt bool, err error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if err := autogit.NukeDaily(paths); err != nil {
		return "", false, err
	}
	if err := autogit.InitDaily(ctx, paths); err != nil {
		return "", false, err
	}
	if err := autogit.Add(ctx, paths, autogit.Daily, "."); err != nil {
		return "", false, fmt.Errorf("stage baseline: %w", err)
	}
	crashpoint.At(cpMorningInitPreBaseline)
	baselineHash, err = autogit.CommitAllowEmpty(ctx, paths, autogit.Daily, autogit.DailyBaselineMessage, 0, 0)
	if err != nil {
		return "", false, fmt.Errorf("baseline commit: %w", err)
	}
	crashpoint.At(cpMorningInitPostBaseline)

	res, err := derived.Check(paths, derived.Options{Quiet: true})
	if err != nil {
		return baselineHash, false, fmt.Errorf("check derived: %w", err)
	}
	if res.OK() {
		if err := store.WriteDerivedWatermark(paths, baselineHash); err != nil {
			return baselineHash, false, err
		}
		return baselineHash, false, nil
	}
	// Stale (the benign-morning "iff stale" arm / R2→R3b transition):
	// rebuild, which re-stamps the watermark against daily HEAD — the
	// baseline just committed.
	if err := RebuildDerived(ctx, paths, derived.Options{Quiet: true}); err != nil {
		return baselineHash, true, fmt.Errorf("rebuild derived: %w", err)
	}
	return baselineHash, true, nil
}
