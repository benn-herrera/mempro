package index

import (
	"reflect"
	"testing"

	"mempro/internal/memops"
)

func mkSpine(id, project string, recallFires int, anchors ...string) memops.SpineRecord {
	return memops.SpineRecord{
		ID: id, Project: project, Anchors: anchors,
		Summary: "s", State: memops.ThreadActive,
		Created: "2026-05-01T00:00:00Z", LastEngaged: "2026-05-01T00:00:00Z", StateChanged: "2026-05-01T00:00:00Z",
		TurnCount: 1, RecallFires: recallFires,
	}
}

// mkThread builds a minimal ThreadMeta with the given ID and
// history_symbols. Other required fields are stubbed; tests that
// exercise spine ordering provide the matching SpineRecord separately.
func mkThread(id, project string, history ...memops.HistorySymbol) memops.ThreadMeta {
	return memops.ThreadMeta{
		ID: id, Project: project,
		Summary: "s", State: memops.ThreadActive,
		Created: "2026-05-01T00:00:00Z", LastEngaged: "2026-05-01T00:00:00Z", StateChanged: "2026-05-01T00:00:00Z",
		TurnCount: 1, RecallFires: 0,
		HistorySymbols: history,
	}
}

func mkHistorySym(normalized string, source memops.SymbolSource) memops.HistorySymbol {
	return memops.HistorySymbol{
		Raw:           normalized,
		Normalized:    normalized,
		FirstSeenTurn: 1,
		Count:         1,
		Source:        source,
	}
}

func mkSupersededHistorySym(normalized string, source memops.SymbolSource) memops.HistorySymbol {
	h := mkHistorySym(normalized, source)
	h.Lifecycle = memops.LifecycleSuperseded
	return h
}

// TestBuildSymbolsSupersededIn pins the Increment-3 inverse-index surface:
// a history_symbol whose Lifecycle is superseded records its thread ID in
// superseded_in (sorted by recall_fires like threads/anchor_in), while an
// active symbol leaves superseded_in empty.
func TestBuildSymbolsSupersededIn(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 9, "active1"),
		mkSpine("thr_2", "prj_1", 3),
	}
	threads := []memops.ThreadMeta{
		mkThread("thr_1", "prj_1",
			mkHistorySym("active1", memops.SourceCurator),
			mkSupersededHistorySym("abandoned", memops.SourceModel)),
		mkThread("thr_2", "prj_1",
			mkSupersededHistorySym("abandoned", memops.SourceUser)),
	}
	got := BuildSymbols(spine, threads)
	bySym := make(map[string]SymbolRecord, len(got))
	for _, r := range got {
		bySym[r.Symbol] = r
	}

	// abandoned is superseded in both threads → superseded_in is the
	// recall_fires-sorted union (thr_1 recall 9 before thr_2 recall 3).
	abandoned, ok := bySym["abandoned"]
	if !ok {
		t.Fatal("missing symbol abandoned")
	}
	wantSup := []string{"thr_1", "thr_2"}
	if !reflect.DeepEqual(abandoned.SupersededIn, wantSup) {
		t.Errorf("abandoned.superseded_in = %v, want %v", abandoned.SupersededIn, wantSup)
	}
	// Superseded history symbols still record thread membership.
	if !reflect.DeepEqual(abandoned.Threads, wantSup) {
		t.Errorf("abandoned.threads = %v, want %v", abandoned.Threads, wantSup)
	}

	// active1 is active → superseded_in empty (non-nil for JSON shape).
	active1, ok := bySym["active1"]
	if !ok {
		t.Fatal("missing symbol active1")
	}
	if len(active1.SupersededIn) != 0 {
		t.Errorf("active1.superseded_in = %v, want empty", active1.SupersededIn)
	}
}

func TestBuildSymbolsEmpty(t *testing.T) {
	got := BuildSymbols(nil, nil)
	if len(got) != 0 {
		t.Fatalf("empty inputs: got %d records, want 0", len(got))
	}
}

func TestBuildSymbolsSingleThreadFourAnchors(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 0, "alpha", "beta", "gamma", "delta"),
	}
	got := BuildSymbols(spine, nil)
	if len(got) != 4 {
		t.Fatalf("got %d records, want 4: %#v", len(got), got)
	}
	wantSyms := []string{"alpha", "beta", "delta", "gamma"} // lexical
	for i, r := range got {
		if r.Symbol != wantSyms[i] {
			t.Errorf("position %d: symbol %q, want %q", i, r.Symbol, wantSyms[i])
		}
		if !reflect.DeepEqual(r.Threads, []string{"thr_1"}) {
			t.Errorf("symbol %q: threads %v, want [thr_1]", r.Symbol, r.Threads)
		}
		if !reflect.DeepEqual(r.AnchorIn, []string{"thr_1"}) {
			t.Errorf("symbol %q: anchor_in %v, want [thr_1]", r.Symbol, r.AnchorIn)
		}
		if r.SourceDominant != memops.SourceCurator {
			t.Errorf("symbol %q: source_dominant %q, want curator", r.Symbol, r.SourceDominant)
		}
	}
}

func TestBuildSymbolsSharedAnchorAcrossThreads(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 0, "alpha", "beta"),
		mkSpine("thr_2", "prj_1", 0, "alpha", "gamma"),
	}
	got := BuildSymbols(spine, nil)
	bySym := make(map[string]SymbolRecord, len(got))
	for _, r := range got {
		bySym[r.Symbol] = r
	}
	alpha, ok := bySym["alpha"]
	if !ok {
		t.Fatal("missing symbol alpha")
	}
	wantThreads := []string{"thr_1", "thr_2"} // recall=0 ties, lexical
	if !reflect.DeepEqual(alpha.Threads, wantThreads) {
		t.Errorf("alpha.threads = %v, want %v", alpha.Threads, wantThreads)
	}
	if !reflect.DeepEqual(alpha.AnchorIn, wantThreads) {
		t.Errorf("alpha.anchor_in = %v, want %v", alpha.AnchorIn, wantThreads)
	}
}

func TestBuildSymbolsThreadsSortedByRecallFires(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 1, "alpha"),
		mkSpine("thr_2", "prj_1", 5, "alpha"),
		mkSpine("thr_3", "prj_1", 5, "alpha"), // tie with thr_2
		mkSpine("thr_4", "prj_1", 0, "alpha"),
	}
	got := BuildSymbols(spine, nil)
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	want := []string{"thr_2", "thr_3", "thr_1", "thr_4"}
	if !reflect.DeepEqual(got[0].Threads, want) {
		t.Errorf("threads = %v, want %v", got[0].Threads, want)
	}
}

// TestBuildSymbolsAnchorInIsAnIndependentSlice is a regression guard:
// mutating Threads through one alias must not be visible through
// AnchorIn (or vice versa).
func TestBuildSymbolsAnchorInIsAnIndependentSlice(t *testing.T) {
	spine := []memops.SpineRecord{mkSpine("thr_1", "prj_1", 0, "alpha")}
	got := BuildSymbols(spine, nil)
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	got[0].Threads[0] = "MUTATED"
	if got[0].AnchorIn[0] == "MUTATED" {
		t.Fatal("anchor_in shares backing array with threads")
	}
}

// TestBuildSymbolsCombinesAnchorsAndHistory exercises the core merge
// behavior: anchors contribute curator-source thread membership and
// anchor_in membership; history_symbols contribute thread membership
// only (never anchor_in) with their stored source.
func TestBuildSymbolsCombinesAnchorsAndHistory(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 0, "alpha", "beta"),
	}
	threads := []memops.ThreadMeta{
		mkThread("thr_1", "prj_1", mkHistorySym("gamma", memops.SourceModel)),
	}
	got := BuildSymbols(spine, threads)
	if len(got) != 3 {
		t.Fatalf("got %d records, want 3: %#v", len(got), got)
	}
	bySym := make(map[string]SymbolRecord, len(got))
	for _, r := range got {
		bySym[r.Symbol] = r
	}

	for _, sym := range []string{"alpha", "beta"} {
		r, ok := bySym[sym]
		if !ok {
			t.Fatalf("missing anchor symbol %q", sym)
		}
		if !reflect.DeepEqual(r.Threads, []string{"thr_1"}) {
			t.Errorf("%s.threads = %v, want [thr_1]", sym, r.Threads)
		}
		if !reflect.DeepEqual(r.AnchorIn, []string{"thr_1"}) {
			t.Errorf("%s.anchor_in = %v, want [thr_1]", sym, r.AnchorIn)
		}
		if r.SourceDominant != memops.SourceCurator {
			t.Errorf("%s.source_dominant = %q, want curator", sym, r.SourceDominant)
		}
	}

	gamma, ok := bySym["gamma"]
	if !ok {
		t.Fatal("missing history-only symbol gamma")
	}
	if !reflect.DeepEqual(gamma.Threads, []string{"thr_1"}) {
		t.Errorf("gamma.threads = %v, want [thr_1]", gamma.Threads)
	}
	if len(gamma.AnchorIn) != 0 {
		t.Errorf("gamma.anchor_in = %v, want empty (history-only)", gamma.AnchorIn)
	}
	if gamma.SourceDominant != memops.SourceModel {
		t.Errorf("gamma.source_dominant = %q, want model", gamma.SourceDominant)
	}
}

// TestBuildSymbolsDominantSourceAggregation pins the source-rank precedence
// when the same normalized symbol appears as a curator anchor in one
// thread and a user-source history_symbol in another:
// curator > user → SourceCurator wins, threads is the union, anchor_in
// is just the anchor side.
func TestBuildSymbolsDominantSourceAggregation(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 5, "alpha"),
		mkSpine("thr_2", "prj_1", 1), // no anchors, just engagement bookkeeping
	}
	threads := []memops.ThreadMeta{
		mkThread("thr_2", "prj_1", mkHistorySym("alpha", memops.SourceUser)),
	}
	got := BuildSymbols(spine, threads)
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1: %#v", len(got), got)
	}
	r := got[0]
	if r.Symbol != "alpha" {
		t.Fatalf("symbol = %q, want alpha", r.Symbol)
	}
	if r.SourceDominant != memops.SourceCurator {
		t.Errorf("source_dominant = %q, want curator (curator > user)", r.SourceDominant)
	}
	// thr_1 has recall_fires=5, thr_2 has 1 → thr_1 first.
	wantThreads := []string{"thr_1", "thr_2"}
	if !reflect.DeepEqual(r.Threads, wantThreads) {
		t.Errorf("threads = %v, want %v", r.Threads, wantThreads)
	}
	if !reflect.DeepEqual(r.AnchorIn, []string{"thr_1"}) {
		t.Errorf("anchor_in = %v, want [thr_1]", r.AnchorIn)
	}
}

// TestBuildSymbolsHistoryOnlyMultiThread exercises a symbol that only
// appears via history_symbols across two threads with different
// sources; the dominant source wins, anchor_in stays empty, threads
// follows recall_fires ordering.
func TestBuildSymbolsHistoryOnlyMultiThread(t *testing.T) {
	spine := []memops.SpineRecord{
		mkSpine("thr_1", "prj_1", 2),
		mkSpine("thr_2", "prj_1", 9),
	}
	threads := []memops.ThreadMeta{
		mkThread("thr_1", "prj_1", mkHistorySym("zeta", memops.SourceDeterministic)),
		mkThread("thr_2", "prj_1", mkHistorySym("zeta", memops.SourceModel)),
	}
	got := BuildSymbols(spine, threads)
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	r := got[0]
	if r.SourceDominant != memops.SourceModel {
		t.Errorf("source_dominant = %q, want model (model > deterministic)", r.SourceDominant)
	}
	wantThreads := []string{"thr_2", "thr_1"} // recall 9 > 2
	if !reflect.DeepEqual(r.Threads, wantThreads) {
		t.Errorf("threads = %v, want %v", r.Threads, wantThreads)
	}
	if len(r.AnchorIn) != 0 {
		t.Errorf("anchor_in = %v, want empty", r.AnchorIn)
	}
}

// TestBuildSymbolsHistorySymbolWithEmptyNormalizedIsIgnored guards
// against a malformed thread frontmatter where a HistorySymbol has no
// Normalized key. Such an entry would otherwise create a "" symbol
// bucket; index building tolerates it by skipping.
func TestBuildSymbolsHistorySymbolWithEmptyNormalizedIsIgnored(t *testing.T) {
	spine := []memops.SpineRecord{mkSpine("thr_1", "prj_1", 0)}
	threads := []memops.ThreadMeta{
		mkThread("thr_1", "prj_1",
			memops.HistorySymbol{Raw: "junk", Normalized: "", Source: memops.SourceModel}),
	}
	got := BuildSymbols(spine, threads)
	if len(got) != 0 {
		t.Fatalf("got %d records, want 0 (empty-normalized history symbol must be skipped): %#v", len(got), got)
	}
}
