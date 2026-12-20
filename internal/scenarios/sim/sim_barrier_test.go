package sim

import (
	"context"
	"testing"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/fileadapter/fileadaptertest"
	"mempro/internal/memops/memopstest"
	"mempro/internal/scenarios"
)

// TestSimBarrier2Day is the barrier-crossing rung: a 2-simulated-day
// mock run MUST cross one day barrier end-to-end — the sim's
// OnSimDayClose fires MaybeDayBarrier at the day-0→day-1 boundary — and
// leave the dual-repo evidence behind:
//
//   - exactly one DayCommitMessage-shape commit on PRIMARY for the
//     sealed day, with HEADDAY defined and no tag path;
//   - the DAILY DB reborn at the barrier: its history holds only day-1
//     turns + the baseline, far shallower than the run's total turns;
//   - watermark == daily HEAD and a clean terminal Reconcile;
//   - the day-barrier gauges recorded (barrier_count, barrier/day-commit/
//     morning-init durations, day_commit_bytes, daily loose objects).
//
// It reuses the full runSimRung acceptance gates (mock path: every hard
// gate active), so "the barrier does not perturb the workload" comes
// for free.
func TestSimBarrier2Day(t *testing.T) {
	corpus := loadCorpusSlots(t)
	h := runSimRung(t, withRunTimestampSuffix("sim-barrier-2d"), 2*simDayDuration, corpus, nil, false, nil, "")
	ctx := context.Background()

	m, err := readMetrics(h.MetricsPath)
	if err != nil {
		t.Fatalf("read metrics blob: %v", err)
	}
	barriers := m.Counters[scenarios.MetricBarrierCount]
	if barriers < 1 {
		t.Fatalf("barrier_count = %d, want >= 1 (a 2d run crosses one day boundary)", barriers)
	}
	for _, key := range []string{
		scenarios.MetricBarrierDurationMs,
		scenarios.MetricDayCommitDurationMs,
		scenarios.MetricMorningInitDurationMs,
		scenarios.MetricDayCommitBytes,
		scenarios.MetricDailyLooseObjects,
		scenarios.MetricDailyIndexEntries,
	} {
		if len(m.Histograms[key]) == 0 {
			t.Errorf("gauge %s recorded no samples", key)
		}
	}

	hist, err := fileadaptertest.ReadDayHistory(ctx, h.RunHome)
	if err != nil {
		t.Fatalf("read day history: %v", err)
	}

	// Primary evidence: HEADDAY defined; exactly one day-commit for the
	// sealed day (day 0 of the sim grid = the epoch-day of SimClockStart).
	if !hist.HeadDayFound {
		t.Fatalf("HEADDAY after barrier undefined, want defined (F3)")
	}
	if wantDay := fileadaptertest.DayIndex(scenarios.SimClockStart); hist.HeadDay != wantDay {
		t.Errorf("HEADDAY = %d, want sealed sim day 0 = %d", hist.HeadDay, wantDay)
	}
	if hist.DayCommits != int(barriers) {
		t.Errorf("primary day-commit count = %d, want %d (one per sealed day)", hist.DayCommits, barriers)
	}

	// Lifecycle tags: the sim creates threads on day 0, so the barrier
	// mints thread/*/created_* tags at the sealed day-0 day-commit, with
	// round-trippable stamps. A thread archived that day (if pressure
	// fired) carries the archival-commit target, never the day-commit.
	archTargets, err := fileadaptertest.ArchiveCommits(h.RunHome)
	if err != nil {
		t.Fatalf("archive commits: %v", err)
	}
	createdTags, archivedTags := 0, 0
	for _, tag := range hist.Tags {
		if tag.Kind != "thread" {
			continue
		}
		switch tag.Event {
		case "created":
			createdTags++
			if tag.Target != hist.PrimaryHead {
				t.Errorf("created tag %s → %s, want day-commit %s", tag.Name, tag.Target, hist.PrimaryHead)
			}
			if tag.StampErr != nil {
				t.Errorf("created tag %s stamp does not round-trip: %v", tag.Name, tag.StampErr)
			}
		case "archived":
			archivedTags++
			if want := archTargets[tag.ID]; tag.Target != want || want == hist.PrimaryHead {
				t.Errorf("archived tag %s → %s, want archival commit %s (!= day-commit)", tag.Name, tag.Target, want)
			}
		}
	}
	if createdTags == 0 {
		t.Error("no thread/*/created_* lifecycle tags after barrier — the day's created events went untagged")
	}
	t.Logf("lifecycle tags: created=%d archived=%d", createdTags, archivedTags)

	// Daily evidence: present, reborn (shallow — only day-1 turns + the
	// baseline, NOT the whole run).
	if !hist.DailyPresent {
		t.Fatalf("daily repository not present after barrier")
	}
	if !hist.DailyBaseline {
		t.Error("daily history has no 'daily baseline' commit — the daily was not reborn at the barrier")
	}
	turns := int(m.Counters[scenarios.MetricTurns])
	if hist.DailyCommits >= turns {
		t.Errorf("daily history depth %d >= total turns %d — the barrier did not evaporate day-0 per-turn history", hist.DailyCommits, turns)
	}
	// The watermark is DAILY-anchored. Mid-day it legitimately
	// lags daily HEAD (per-turn commits advance HEAD; only rebuilds
	// stamp), so the assertion is the OPEN contract: a fresh Reconcile
	// converges with no crash cells and leaves watermark == daily HEAD.
	if hist.Watermark == "" {
		t.Fatalf("watermark missing after run")
	}
	// The harness does not run chat's session-close backstop Checkpoint,
	// so harness-side residue can sit uncommitted (legitimate, absorbed at
	// the next full sweep). Run that sweep here, exactly as a real session
	// close would, then assert the open contract.
	closer := memopstest.Reopen(t, backend.Default, h.RunHome)
	if err := closer.Checkpoint(ctx, "barrier-rung close"); err != nil {
		t.Fatalf("session-close checkpoint: %v", err)
	}
	rep, err := closer.Reconcile(ctx)
	if err != nil {
		t.Fatalf("post-run Reconcile: %v", err)
	}
	if err := fileadaptertest.CheckOpenClean(rep); err != nil {
		t.Errorf("post-run Reconcile: %v", err)
	}
	after, err := fileadaptertest.ReadDayHistory(ctx, h.RunHome)
	if err != nil {
		t.Fatalf("read day history after reconcile: %v", err)
	}
	if after.Watermark == "" || after.Watermark != after.DailyHead {
		t.Errorf("watermark %q != daily HEAD %s after open", after.Watermark, after.DailyHead)
	}

	t.Logf("barrier rung: barriers=%d primary_commits=%d day_commits=%d daily_depth=%d turns=%d barrier_ms=%v morning_init_ms=%v day_commit_bytes=%v",
		barriers, hist.PrimaryCommits, hist.DayCommits, hist.DailyCommits, turns,
		m.Histograms[scenarios.MetricBarrierDurationMs],
		m.Histograms[scenarios.MetricMorningInitDurationMs],
		m.Histograms[scenarios.MetricDayCommitBytes])
}
