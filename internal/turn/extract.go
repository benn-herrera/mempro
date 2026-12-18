package turn

import (
	"context"
	"fmt"
	"strings"

	"mempro/internal/memops"
)

// The high-specificity identifier patterns (URL / file path / hex ID)
// used by this deterministic pass live in memops as
// memops.URLProseRE / memops.FilePathProseRE / memops.HexIDProseRE.
// They were lifted there so the same single definition backs both this
// extractor and the history-eviction specificity classifier
// (memops.IsHighSpecificity); memops.IsHexID is the hex-ID rule both apply.

// urlTrailingPunct is the set of trailing prose-punctuation runes
// stripped from a captured URL before emit.
const urlTrailingPunct = `.,;:!?'"`

// deterministicExtract finds all identifier-category symbols in
// delta.Content (URLs, file paths, git-SHA-shaped hex IDs) and routes
// them via addExtractedSymbol as SourceDeterministic (extraction pass 1).
// delta carries the retention class so the routing helper can send
// task-class symbols to the staging buffer and decision-class symbols
// to coalesce (transient-data lifecycle).
//
// Order is irrelevant — coalesce dedups by normalized form and the
// dominance rule ensures a higher-source emission for the
// same key still wins when this pass runs alongside source-specific
// extractors. Efficiency is not yet a concern: regex passes are
// bounded by content size which is bounded by the per-delta byte cap.
func deterministicExtract(ctx context.Context, state *State, delta Delta) {
	for _, raw := range identifierMatches(delta.Content) {
		emitIdentifier(ctx, state, delta, raw)
	}
}

// identifierMatches returns the identifier-category surface forms in
// content (URLs, then file paths, then hex IDs), in match order.
func identifierMatches(content string) []string {
	var out []string
	for _, m := range memops.URLProseRE.FindAllString(content, -1) {
		if raw := strings.TrimRight(m, urlTrailingPunct); raw != "" {
			out = append(out, raw)
		}
	}
	out = append(out, memops.FilePathProseRE.FindAllString(content, -1)...)
	for _, idx := range memops.HexIDProseRE.FindAllStringIndex(content, -1) {
		start, end := idx[0], idx[1]
		// Reject hex literals embedded in source: `0x<hex>` or color/
		// fragment-id `#<hex>` shapes. Go's regexp has no lookbehind, so
		// peek the preceding bytes here.
		if start >= 2 && content[start-2] == '0' && (content[start-1] == 'x' || content[start-1] == 'X') {
			continue
		}
		if start >= 1 && content[start-1] == '#' {
			continue
		}
		if !memops.IsHexID(content[start:end]) {
			continue
		}
		out = append(out, content[start:end])
	}
	return out
}

// emitIdentifier records one identifier-category symbol with
// SourceDeterministic provenance. Identifier normalization is identity,
// so raw == normalized; we still route through memops.Normalize
// for symmetry with the other extractors and to centralize any future
// identifier rules. The actual buffer choice (staging vs coalesce) is
// made by addExtractedSymbol based on delta.Retention.
func emitIdentifier(ctx context.Context, state *State, delta Delta, raw string) {
	normalized := memops.Normalize(raw, memops.SymbolIdentifier)
	addExtractedSymbol(ctx, state, delta, raw, normalized, memops.SourceDeterministic)
}

// addExtractedSymbol is the canonical write path for extracted symbols
// from any delta. Task-class deltas route to the cross-turn staging
// buffer (awaiting cross-reference promotion); decision-class deltas
// route directly to the turn-scoped coalesce buffer (immediate
// participation in turn-close engagement) AND trigger the
// cross-reference promotion check: if a staged symbol with the same
// normalized form is awaiting citation, it is promoted out of staging
// into coalesce.
//
// delta carries the class via delta.Retention (populated by
// onContextDelta's source-driven default plus any explicit caller
// override). raw is the original surface form; normalized is the
// canonical form; source is the emission provenance.
//
// Empty normalized is silently dropped — same convention as the
// underlying buffers.
func addExtractedSymbol(ctx context.Context, state *State, delta Delta, raw, normalized string, source memops.SymbolSource) {
	if normalized == "" {
		return
	}
	if delta.Retention == memops.RetentionTask {
		state.staging.add(stagedSymbol{
			Normalized: normalized,
			Raw:        raw,
			Source:     source,
			StagedAt:   state.TurnNumber,
		})
		return
	}
	// Decision-class: add the citing delta's symbol to coalesce first,
	// then promote any matching staged entry. Order matters for Raw —
	// coalesce.addSymbol only sets Raw on first insert, so the citing
	// delta's surface form wins as the "Raw that survived into the
	// decision". The source-dominance merge is commutative, so
	// the order does not affect the resulting Source.
	state.coalesce.addSymbol(raw, normalized, source)
	staged, found := state.staging.lookup(normalized)
	if !found {
		return
	}
	state.coalesce.addSymbol(staged.Raw, staged.Normalized, staged.Source)
	state.staging.remove(normalized)
	// Instrumentation for window-K calibration and recall-fidelity
	// measurement. A log-write failure must not fail the chain —
	// promotion is internal bookkeeping, not user-visible.
	_ = state.Ops.Log(ctx, memops.LogCategoryStaging, "promoted",
		fmt.Sprintf("normalized=%s staged_at=%d cited_at=%d turn_span=%d",
			normalized, staged.StagedAt, state.TurnNumber, state.TurnNumber-staged.StagedAt))
}
