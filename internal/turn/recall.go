package turn

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"mempro/internal/memops"
	"mempro/internal/prompt"
	"mempro/internal/recall/measure"
)

// joinInts renders a turn-number slice as a comma-separated token for the
// spine.intra-match-fire log line (e.g. "12,40,103"). Empty → "" .
func joinInts(ns []int) string {
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

// recallFetchK bounds how many top-ranked recall candidates turn close
// considers for an automatic fetch. The corpus calibration measured top-1
// recall ~73%, top-3 ~92%.
const recallFetchK = 3

// The at= values of a recall.accept line: a fetch at a request's
// composition, or at turn close. The sim harness reads them to replay
// the fetch order around engagement.
const (
	recallAtCompose = "compose"
	recallAtClose   = "close"
)

// Recall auto-fetch bars. A candidate the matcher is confident about is
// fetched automatically; anything under its bar leaves only the
// match-fire record.
//
// The two bars are per TIER because the scales differ: layer 1 is a
// Jaccard set overlap, layers 2/3 (embedding + intra-thread) are cosine
// similarities. Both are grounded in the corpus calibration
// (internal/scenarios/testdata/recall_madlibs, re-measured 2026-08-05
// over 301 templates × synonym-depth M ∈ 1..4):
//
//   - SYMBOLIC. Precision by threshold: 0.990 at T=0.4, 1.000 at T=0.5
//     and T=0.6, at EVERY drift depth (0.3/0.4 and 0.5/0.6 are pairwise
//     identical operating points — discrete Jaccard score gaps). An
//     auto-accept needs the precision plateau, so the bar sits inside it,
//     one step above the highest measured point rather than on it: the
//     sweep's top row is 0.6, and an unasked promotion should not be
//     calibrated at the edge of the measured range.
//   - COSINE. Precision by cosine cutoff: 0.58 at 0.55 (the surface
//     floor, scoring.DefaultCosineThreshold), 0.76-0.82 at 0.60, 0.89-0.95
//     at 0.65 — monotone and still climbing at the top of the swept range.
//     0.75 is one further step, and it is corroborated independently: it
//     is the cosine at which the live dense-cluster diagnosis found
//     leaves "clearly related, not kidding" (scoring.ClearlyRelated).
//     Deliberately NOT aliased to that constant — a within-thread
//     relevance-net knob and the auto-fetch bar must be free to move
//     apart — but the agreement of two independent measurements at the
//     same value is why this is the chosen bar.
//
// Embedding and intra-thread share ONE bar: they are the same cosine
// against the same embedding space (a thread-body vector vs. a
// turn-excerpt vector), and nothing in the calibration data separates
// them. Split them if evidence ever does.
//
// Both are calibration windows, not frozen values.
const (
	// recallAutoSymbolic is the layer-1 Jaccard score at or above which a
	// candidate is fetched automatically.
	recallAutoSymbolic = 0.65
	// recallAutoCosine is the layer-2/3 cosine at or above which a
	// candidate is fetched automatically.
	recallAutoCosine = 0.75
)

// autoAccepts reports whether a candidate clears its tier's auto-fetch
// bar. The tier is read off which layer produced the unified ranking
// score (the same rule measure.Result ranking uses): a cosine hit —
// embedding, or intra-thread with a real positive chunk score — is scored
// on the cosine scale; everything else is a symbolic Jaccard score. A
// completeness-floor-only hit (intra turns at Score 0, no other layer) can never auto-accept, which is correct — it is a findability
// guarantee, not a relevance claim.
func autoAccepts(r measure.Result) bool {
	if r.Embedding != nil || (r.IntraThread != nil && r.IntraThread.Score > 0) {
		return r.Score >= recallAutoCosine
	}
	return r.Score >= recallAutoSymbolic
}

// surfaceRecallCandidates is turn-close recall: it queries with the turn's
// coalesced symbols and userInput, fetches what recallAndFetch accepts, and
// records each accepted thread's recall fire at once, since turn close is
// already past the turn's first authoritative write.
//
// engagedSet (threads engaged this turn) is excluded — an engaged
// thread doesn't shadow the turn's own engagement signal. A Recaller
// error is non-fatal: the caller logs and swallows it (recall is
// opportunistic and must never abort the turn).
//
// engagedOwner is the thread the user is currently in (the turn's owner).
// It is passed as Request.Engaged so the intra-thread pass scans its
// scrolled-out early-content chunks even though it is in engagedSet at the
// thread level. Empty when nothing was engaged.
func surfaceRecallCandidates(ctx context.Context, state *State, userInput string, engagedSet map[string]struct{}, engagedOwner string) error {
	if state.Recaller == nil {
		return nil
	}
	accepted, err := recallAndFetch(ctx, state, measure.Request{
		QuerySymbols: state.coalesce.symbolList(),
		QueryText:    userInput,
		Project:      state.ActiveProject.ID,
		Exclude:      engagedSet,
		Engaged:      engagedOwner,
		// Bound for the recall-completeness lexical pass: the
		// embedding-debt CAP, the max scrolled-out tail that may be awaiting
		// its async fine-tier flush. Passed only when an embedder-capable
		// recaller is installed (debtWindowBound), so the fine tier — and thus
		// the lag dead zone — actually exists; a symbolic-only setup has no
		// fine tier and keeps its byte-identical prior behaviour (0 → no debt
		// pass). The cap, not the live debt, so the floor stays continuous
		// across a debt-cap flush's in-flight window (see Request docs).
		EngagedDebtWindow: debtWindowBound(state, engagedOwner),
	}, recallAtClose)
	for _, id := range accepted {
		recordRecallFire(ctx, state, id)
	}
	return err
}

// recallAtComposition is the recall step of a request's composition. The
// query is the turn's content so far: its coalesced symbols, the symbols
// it staged, the symbols of the model's newest text (extracted for the
// query only: that text enters the pipeline at turn close), and the prompt
// with the tool results and model text since the last composition. The
// turn's engaged threads are not known yet, so the active set is excluded
// and no intra-thread pass runs. Accepted threads are fetched into the
// active set; it returns their ids, whose recall fires the caller holds
// until turn close. A recall failure is logged, never returned: recall
// must not fail the request.
func recallAtComposition(ctx context.Context, state *State, userInput string, newest []Delta, modelText string) []string {
	if state.Recaller == nil {
		return nil
	}
	seen := map[string]struct{}{}
	var symbols []string
	add := func(s string) {
		if _, dup := seen[s]; !dup && s != "" {
			seen[s] = struct{}{}
			symbols = append(symbols, s)
		}
	}
	for k := range state.coalesce.symbols {
		add(k)
	}
	for k, s := range state.staging.entries {
		if s.StagedAt == state.TurnNumber {
			add(k)
		}
	}
	for _, raw := range identifierMatches(modelText) {
		add(memops.Normalize(raw, memops.SymbolIdentifier))
	}
	if pr, err := prompt.Parse(modelText); err == nil {
		for _, a := range pr.Tag.Anchors {
			add(a)
		}
	}
	text := []string{userInput}
	for _, d := range newest {
		text = append(text, d.Content)
	}
	if modelText != "" {
		text = append(text, modelText)
	}
	exclude := make(map[string]struct{}, len(state.ActiveThreads))
	for _, id := range state.ActiveThreads {
		exclude[id] = struct{}{}
	}
	accepted, err := recallAndFetch(ctx, state, measure.Request{
		QuerySymbols: symbols,
		QueryText:    strings.Join(text, "\n\n"),
		Project:      state.ActiveProject.ID,
		Exclude:      exclude,
	}, recallAtCompose)
	if err != nil {
		_ = state.Ops.Log(ctx, memops.LogCategoryRecall, "error", memops.SanitizeDetail(err.Error()))
	}
	return accepted
}

// recallAndFetch runs the recall stack on req, logs the per-layer matches,
// and fetches each of the top recallFetchK candidates that clears its
// tier's auto-fetch bar (autoAccepts) through acceptRecallCandidate,
// returning the ids it fetched. A candidate under the bar leaves only its
// match-fire record. A candidate already resident in Layer B is skipped:
// it is already in context, and fetching it again would re-fire every turn
// the topic continued. An intra-thread hit is never fetched; it still
// takes its top-recallFetchK slot.
//
// Recall runs entirely behind the measure.Recaller interface — this
// function knows nothing of symbolic Jaccard, embedding cosine, or the
// embedding index. It logs whatever merged candidates come back, per layer.
// at (recallAtCompose or recallAtClose) is written on each accept line.
func recallAndFetch(ctx context.Context, state *State, req measure.Request, at string) ([]string, error) {
	results, err := state.Recaller.Recall(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("recall: %w", err)
	}

	querySize := len(req.QuerySymbols)
	queryChars := len(strings.TrimSpace(req.QueryText))
	for _, r := range results {
		// Per-layer logging — the spine.match-fire / spine.embed-match-fire
		// vocabulary is preserved so the recall-fidelity test harness and
		// the corpus measurements keep parsing it unchanged.
		if r.Symbolic != nil {
			details := fmt.Sprintf("%s score=%.2f matched=%s query_size=%d",
				r.ThreadID, r.Symbolic.Score,
				strings.Join(r.Symbolic.MatchedSymbols, ","), querySize)
			if err := state.Ops.Log(ctx, memops.LogCategorySpine, "match-fire", details); err != nil {
				return nil, fmt.Errorf("log spine.match-fire: %w", err)
			}
		}
		if r.Embedding != nil {
			details := fmt.Sprintf("%s score=%.3f query_chars=%d",
				r.ThreadID, r.Embedding.Score, queryChars)
			if err := state.Ops.Log(ctx, memops.LogCategorySpine, "embed-match-fire", details); err != nil {
				return nil, fmt.Errorf("log spine.embed-match-fire: %w", err)
			}
		}
		// Intra-thread fine-tier hit on the engaged thread: an early,
		// scrolled-out turn-excerpt matched the query. Mirrors the
		// embed-match-fire emission — the additive spine.intra-match-fire
		// event the recall-fidelity oracle scores. Only non-user
		// values reach the format string: the thread id, the matched
		// turn-excerpt number(s), and the best chunk score.
		if r.IntraThread != nil {
			details := fmt.Sprintf("%s score=%.3f turns=%s query_chars=%d",
				r.ThreadID, r.IntraThread.Score, joinInts(r.IntraThread.Turns), queryChars)
			if err := state.Ops.Log(ctx, memops.LogCategorySpine, "intra-match-fire", details); err != nil {
				return nil, fmt.Errorf("log spine.intra-match-fire: %w", err)
			}
		}
	}

	var accepted []string
	for _, r := range results[:min(len(results), recallFetchK)] {
		if !autoAccepts(r) {
			continue
		}
		// An intra-thread hit names the engaged thread, already active:
		// fetching it re-sends its recent body, never the matched early
		// excerpts, so the hit stays a match-fire only.
		if r.IntraThread != nil || slices.Contains(state.ActiveThreads, r.ThreadID) {
			continue
		}
		if acceptRecallCandidate(ctx, state, r, at) {
			accepted = append(accepted, r.ThreadID)
		}
	}
	return accepted, nil
}

// acceptRecallCandidate pulls one candidate into Layer B and logs the
// accept, reporting whether the thread reached Layer B. It is the ONE
// recall accept path, so nothing can skip the fetch chokepoint; every
// thread it reports must reach recordRecallFire, which the caller times.
//
// A recall-accept promotion is a working-window mutation, so it goes
// through the SAME fetch chokepoint every other Layer-B fetch does:
// fetchThroughChain loads the thread, declines a cross-project candidate
// (an embedding/intra hit can name a foreign thread the symbolic project
// filter never saw, so the accept path needs the same guard the mid-turn
// reprompt has), fires the thread.fetched delta through onContextDelta,
// and promotes into Layer B (recording the recallSurfaced origin). On any
// outcome that prevents promotion (fetch-miss or cross-project decline,
// both already logged) it writes no accept log and reports false —
// exactly as the reprompt path skips an unpromotable thread.
//
// A log-write failure is logged-and-swallowed rather than returned: the
// promotion has already happened, and aborting here would strand the
// remaining candidates of the same recall.
func acceptRecallCandidate(ctx context.Context, state *State, c measure.Result, at string) bool {
	if !fetchThroughChain(ctx, state, c.ThreadID) {
		return false
	}
	if err := state.Ops.Log(ctx, memops.LogCategoryRecall, "accept",
		fmt.Sprintf("thr=%s layers=%s at=%s", c.ThreadID, strings.Join(c.Layers(), "+"), at)); err != nil {
		_ = state.Ops.Log(ctx, memops.LogCategoryRecall, "error",
			"accept-log thr="+c.ThreadID+" err="+memops.SanitizeDetail(err.Error()))
	}
	return true
}

// recordRecallFire bumps an accepted thread's RecallFires counter. A
// counter-write failure must not abort turn close or skip the remaining
// accepted threads: it is logged and swallowed.
func recordRecallFire(ctx context.Context, state *State, threadID string) {
	if err := state.Ops.RecordRecallFire(ctx, threadID); err != nil {
		_ = state.Ops.Log(ctx, memops.LogCategoryRecall, "fire-error",
			"thr="+threadID+" err="+memops.SanitizeDetail(err.Error()))
	}
}
