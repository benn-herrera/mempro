// Package turn implements the turn loop and the
// onContextDelta hook chain that every content-emitting code path must
// pass through. One Run = one user turn end-to-end.
package turn

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"mempro/internal/clock"
	"mempro/internal/crashpoint"
	"mempro/internal/curator"
	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/prompt"
	"mempro/internal/recall/measure"
)

// Crashpoints for the crash-recovery test matrix: the turn pipeline's own
// kill points. postJournalPreCanonical is the window between the fsynced
// response journal append and the first canonical write of turn close;
// betweenCanonicalRenames fires between successive canonical thread
// writes inside closeTurnAndUpdateEngagement (a multi-hit point — the
// matrix targets the kth crossing via crashpoint.ArmOnHit). Registered at
// import time for the coverage gate.
var (
	cpPostJournalPreCanonical = crashpoint.Register("turn.postJournalPreCanonical")
	cpBetweenCanonicalRenames = crashpoint.Register("turn.betweenCanonicalRenames")
)

// State is the per-session mutable runtime state passed to Run. Most
// fields are stable across a session; the coalesce buffer is reset at
// the start of every Run.
type State struct {
	Ops           memops.MemoryOps
	ActiveProject memops.ProjectMeta
	Client        model.Client

	// Recaller is the recall stack (measure.Recaller). NewState
	// installs a default symbolic-only Service; callers that have an
	// embedding provider replace it with an embedding-enabled Service
	// post-construction, then call Recaller.Prepare. The turn loop and
	// the recall UI surface depend only on the interface — recall
	// internals are insulated behind it.
	Recaller measure.Recaller

	// Curator drafts the closure summary + anchors for a thread
	// that has decayed into idleness. NewState leaves it nil, and with no
	// curator nothing closes; the scenario harness installs a
	// deterministic stub.
	Curator curator.Curator

	// Model names the chat model every request carries (see Step 3 in
	// RunWithInfo).
	Model string

	// Temperature / MaxTokens — when 0, the provider's default is used.
	Temperature float64
	MaxTokens   int

	// History accumulates user/assistant messages across the session so
	// the model sees prior turns. The system prompt is recomputed every
	// turn from working-set state (the spine may have changed); only the
	// user/assistant exchange is replayed from History.
	//
	// Bounded by sessionHistoryCapTurns turn pairs (FIFO): when a turn
	// close appends a pair that pushes the slice past the cap, the oldest
	// turn pair is evicted from the front. Eviction is always pair-
	// aligned (user+assistant together) so History always alternates
	// user/assistant cleanly. Without the cap, History grows unbounded →
	// linear input growth per turn → context-window exhaustion in long
	// sessions. The turn-pair count caps PERSISTENCE; the request budget
	// additionally bounds the REPLAYED tail per request — boundHistoryTail
	// recency-bounds the slice sent to the model to its live-turn share
	// (pair-aligned), so a long session's replayed history stays within the
	// whole-request budget independent of the count cap.
	History []model.Message

	// ActiveThreads is Layer B membership: thread IDs the working set
	// renders as full thread bodies (per workset.Compose). Index 0 is
	// the most-recently-engaged thread. The list is bounded by
	// Budget.BTopK; overflow demotes to the head of DormantThreads.
	ActiveThreads []string

	// DormantThreads is Layer C membership: thread IDs the working set
	// renders as spine display lines. Index 0 is the most-recently
	// demoted (or independently engaged) thread. The slice is bounded
	// solely by Layer C's byte budget at render time (workset.Compose);
	// there is no count cap, which would silently drop threads the byte
	// budget could still render.
	DormantThreads []string

	// Budget is the token-denominated whole-request budget.
	// memops.DefaultBudget() at NewState unless WithTokenCeiling overrides
	// the ceiling; future directive plumbing (Phase 3+) will read
	// context.token-budget from the directive layer into the ceiling.
	Budget memops.Budget

	// turn-scoped state
	coalesce *coalesceBuffer

	// turnOwner is the in-flight single-owner stamp for this turn: the
	// one thread that received this turn's excerpt. Empty
	// before ownership is assigned. claimTurnOwner sets it exactly once;
	// a second claim returns ErrTurnAlreadyOwned — a structural guard
	// against a future bug double-writing one turn's content to two
	// threads. Reset at the top of every Run alongside coalesce.
	turnOwner string

	// ownerExcerptTurn is the turn number in the owner's excerpt header,
	// set when that excerpt is rendered; the tracked-file store records
	// file events at it. Reset alongside turnOwner.
	ownerExcerptTurn int

	// tagReprompted records that this turn's missing-tag re-prompt was
	// spent: the first stream lacked a leading topic tag while file edits
	// were buffered, so the request was re-issued with
	// prompt.TopicTagReminder appended. Read by the close-time
	// owner-default (closeTurnAndUpdateEngagement) for the
	// thread.tag-defaulted line's reprompted= field, and by the re-issue
	// loop as the per-cause cap. Reset at the top of every Run alongside
	// turnOwner.
	tagReprompted bool

	// emptyReprompted records that this turn's empty-response re-prompt
	// was spent: a stream ended with zero visible content (the
	// reasoning-burn signature), so the request was re-issued with
	// prompt.EmptyResponseReminder appended. Read by the close-time
	// owner-default for the thread.tag-defaulted line's reprompted= field
	// (cause=empty-response arm), and by the re-issue loop as the
	// per-cause cap. Reset at the top of every Run alongside tagReprompted.
	emptyReprompted bool

	// fileEdits buffers file-edit events (fs.read / fs.write /
	// fs.commit) observed across the deltas of one turn. File-edit deltas
	// arrive before the turn's engaged thread is known (engagement is
	// deferred to turn close), so they are buffered here and
	// applied to the primary engaged thread's tracked-file store at close.
	// Reset at the top of every Run alongside coalesce.
	fileEdits []fileEdit

	// TurnNumber is the monotonically incrementing turn count for this
	// State. Incremented at the top of every Run before any chain steps
	// fire, so a staged delta's StagedAt always matches the turn during
	// which it was emitted. Used by the transient-data lifecycle
	// (window-close GC) to evict staging entries older than the
	// retention window.
	TurnNumber int

	// staging is the cross-turn buffer for task-class symbols awaiting
	// cross-reference promotion (transient-data lifecycle): task-class
	// symbols route here instead of coalesce, a citing decision-class
	// delta promotes them, and window-close GC evicts the uncited.
	staging *stagingBuffer

	// recallSurfaced marks thread IDs that arrived in context via recall
	// (the origin-provenance attribution source) — as opposed to direct
	// engagement or switch. Both recall paths mark here through their shared
	// chokepoint promoteToLayerB: the recall-accept (acceptRecallCandidate,
	// at each composition and at turn close) and the mid-turn fetch
	// (fetchThreadForReprompt). It is
	// the "got here via recall" marker the
	// turn-close derived_from population scores newly-emitted symbols against:
	// a symbol coinciding with a recall-surfaced thread's symbol set acquires
	// that thread's id as an origin. Eligibility is NOT membership alone — it
	// is recallSurfaced ∩ Layer-B residency (state.ActiveThreads); see
	// surfacedSymbolSets / residentRecallOrigins. A recall-promoted thread that
	// has since been evicted from Layer B (displaced past BTopK) is no longer
	// in context and is no longer an eligible origin — provenance stays honest,
	// not "ever-recalled". residentRecallOrigins opportunistically prunes ids
	// that have left ActiveThreads, bounding the map over a long session.
	//
	// Why a State field rather than threaded call/return: turn-close
	// recall (surfaceRecallCandidates → acceptRecallCandidate →
	// promoteToLayerB) runs structurally AFTER the merge sites (engageOwner
	// update + new-thread creation) within the same turn. Its accepted set
	// therefore cannot be threaded forward to those callers in the same
	// turn — it is produced too late. It is the recall accepted at turn N's
	// close (promoting parents into Layer B, which the model then sees in
	// turn N+1) that the turn N+1 merge attributes against. (Composition
	// recall and the mid-turn fetch promote BEFORE the merge, so they
	// attribute same-turn — but they too mark through promoteToLayerB into
	// this same field, so the field serves every path uniformly.) So the set
	// must survive the turn boundary; a per-Run return value cannot. It is
	// deliberately NOT cleared at turn start: residency, not turn boundary,
	// ends eligibility. Per-symbol union remains monotonic
	// (an attributed DerivedFrom origin is never removed); only
	// eligibility — which origins can be NEWLY added — is residency-gated.
	// nil is the well-formed empty case (no recall ever accepted).
	recallSurfaced map[string]struct{}

	// embeddingDebt accrues per thread the count of turn-excerpts that have
	// scrolled out of the *assembly* window (ThreadTurnWindow) but are not
	// yet in the recall fine-tier embedding index. It is the trigger for the
	// debt-cap flush: when a thread's debt reaches EmbeddingDebtCap,
	// recordExcerptScrollOut enqueues a flush of the engaged-thread index
	// and resets the counter to 0. Session-scoped, like the other LRU /
	// coalesce runtime state — a fresh session starts at zero debt and the
	// next dormancy flush (or the cache reconcile on Prepare) covers any
	// gap. nil is the well-formed empty case (no excerpt has scrolled out,
	// or no indexer-capable recaller is installed so debt is never tracked).
	embeddingDebt map[string]int

	// flushCalls / flushChunks are the OBSERVED fine-tier flush cost of
	// THIS session: the number of times the debt-cap or dormancy trigger fired
	// a flush, and the total turn-excerpt count those flushes carried into the
	// fine tier. They count the flush DECISION (the flush policy), not the embed
	// dispatch — so they accrue even on the symbolic-only path where
	// EnqueueFlush no-ops (no embedder), which is exactly the cost an
	// embedding-enabled run WOULD pay for this workload. The harness reads them
	// via the FlushCalls/FlushChunks accessors and folds each session's count
	// into a run-total before the session is discarded (a restart rebuilds a
	// fresh State, so a single field cannot hold the run total — see the
	// flush-cost gauge in the sim harness). Session-scoped, reset per LoadSession
	// like embeddingDebt.
	flushCalls  int
	flushChunks int

	// structuralCreates / structuralRetires count the structural changes
	// that occurred during the in-flight turn: thread creations
	// (createNewThread) and closure writes (closeThreadResolved).
	// They are the turn-close commit-cadence trigger — a turn with
	// (creates+retires) > 0 yields EXACTLY ONE Checkpoint at Run close,
	// never one per mutation, so a close+create switch or a vacation
	// closure-storm (many closes in one turn) coalesces to a single
	// commit. Both reset to 0 at the top of every Run; the counts
	// also build the commit reason string (e.g. "+1 thread, -2 retired").
	// Archival commits via its own archive batch and is deliberately NOT
	// counted here.
	structuralCreates int
	structuralRetires int
}

// sessionHistoryCapTurns bounds State.History to N user/assistant turn
// pairs (i.e. up to 2*N messages): a coarse count cap that keeps a long
// session from growing linearly without committing to a token-aware
// budget. At realistic ~1-3 KB/message this caps replayed context at
// ~40-120 KB, well under common 128k-200k context-window limits. See the
// State.History godoc for the rationale.
const sessionHistoryCapTurns = 20

// StateOption customizes a State at construction. It is the
// constructor-override seam: the budget's token ceiling (and, later,
// other directive parameters) flow in here rather than being hardcoded.
// NewState and LoadSession both apply options after building the default
// State, so an option overrides the default.
type StateOption func(*State)

// WithTokenCeiling overrides the whole-request token ceiling,
// recomputing Budget from it via memops.BudgetForCeiling — the single
// source of truth for the partition. A non-positive ceiling is
// ignored (keeps the default).
func WithTokenCeiling(tokenCeiling int) StateOption {
	return func(s *State) {
		if tokenCeiling > 0 {
			s.Budget = memops.BudgetForCeiling(tokenCeiling)
		}
	}
}

// NewState constructs a State for a session. The coalesce buffer is
// initialized empty; Client must be non-nil before a turn runs (RunWithInfo
// refuses a nil client). Options (e.g.
// WithTokenCeiling) override defaults after construction.
func NewState(ops memops.MemoryOps, project memops.ProjectMeta, client model.Client, opts ...StateOption) *State {
	s := &State{
		Ops:           ops,
		ActiveProject: project,
		Client:        client,
		Budget:        memops.DefaultBudget(),
		coalesce:      newCoalesceBuffer(),
		staging:       newStagingBuffer(),
		// Default to symbolic-only recall; callers with an embedding
		// provider replace this with an embedding-enabled Service.
		Recaller: measure.NewService(ops, nil),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// LoadSession constructs a State for a chat session and reloads the
// persisted Layer B/C working-set membership from the substrate, so a
// clean shutdown→relaunch cycle resumes the working set instead of
// cold-starting it empty.
//
// It is the launch-path counterpart to NewState: NewState is kept a pure
// constructor (no I/O), and LoadSession layers the one launch-time read
// on top. A missing working-set artifact (fresh install, or a home that
// never completed a turn) leaves ActiveThreads/DormantThreads nil — the
// same state NewState produces — and is not an error.
//
// Only the working-set membership is reloaded, scoped to project
// (ScopeWorkingSet). TurnNumber and the coalesce/staging buffers are
// session-volatile and correctly start fresh.
func LoadSession(ctx context.Context, ops memops.MemoryOps, project memops.ProjectMeta, client model.Client, opts ...StateOption) (*State, error) {
	state := NewState(ops, project, client, opts...)
	active, dormant, err := ops.LoadWorkingSet(ctx)
	if err != nil {
		return nil, fmt.Errorf("turn: load session working set: %w", err)
	}
	state.ActiveThreads = active
	state.DormantThreads = dormant
	if err := ScopeWorkingSet(ctx, state); err != nil {
		return nil, fmt.Errorf("turn: load session: %w", err)
	}
	return state, nil
}

// ScopeWorkingSet drops from the active and dormant sets every thread whose
// registry record belongs to a project other than state's active one: the
// saved working set is global, so a session opening (or switching) into a
// project must not compose another project's threads. A dropped active
// thread leaves through evictThread. It writes nothing; the next
// working-set save persists the result.
func ScopeWorkingSet(ctx context.Context, state *State) error {
	recs, err := state.Ops.ListThreads(ctx, memops.ThreadFilter{})
	if err != nil {
		return fmt.Errorf("scope working set: %w", err)
	}
	project := make(map[string]string, len(recs))
	for _, rec := range recs {
		project[rec.ID] = rec.Project
	}
	foreign := func(id string) bool {
		p := project[id]
		return p != "" && p != state.ActiveProject.ID
	}
	for _, id := range slices.Concat(state.ActiveThreads, state.DormantThreads) {
		if foreign(id) {
			evictThread(state, id)
		}
	}
	return nil
}

// Mid-turn re-prompt bound. A turn allows AT MOST ONE
// system-injected re-prompt PER CAUSE, and there are exactly three causes:
//
//   - missing-thread: the tag references a thr_<n> not in Layer B —
//     the intervention is context augmentation (fetch + recompose).
//   - missing-tag: the response lacks a leading tag on a turn whose
//     buffered file edits require owner binding — the intervention is
//     a protocol reminder (prompt.TopicTagReminder appended).
//   - empty-response: the response ended
//     with zero visible content, on ANY turn — the intervention is a
//     protocol reminder (prompt.EmptyResponseReminder appended). A
//     persistent-empty response SUBSUMES the missing-tag cause: it is
//     tag-less only vacuously, and a tag reminder to a model that twice
//     produced nothing is the same failed intervention class, so the
//     missing-tag re-prompt is suppressed for it (see the loop).
//
// Combined bound: ≤ 3 re-prompts, ≤ 4 model streams per turn. One per
// cause because the causes are independent failure modes with independent
// interventions; several firing in one turn requires as many distinct
// model failures, so the worst case is bounded AND rare. Never two for the
// same cause: a repeat would re-run an intervention that just demonstrably
// failed — no new information, only latency — so the second miss falls
// through to the cause's deterministic close-time fallback (LRU pickup for
// missing-thread; owner-default for missing-tag; accept-the-empty for
// empty-response — owner-default with an empty excerpt on a binding turn,
// empty body to the caller otherwise). The per-cause caps are the
// fetchReprompted / state.tagReprompted / state.emptyReprompted flags in
// RunWithInfo; a bool per cause IS the cap, so there is no tunable
// constant.

// newTurnID mints the per-turn transaction id carried
// by the journal records (whose first record is the in-flight-turn
// signal) and the commit trailer. Recovery
// compares ids only for equality (journal turn vs HEADTURN), so the format
// is free — but ids must not repeat across sessions: a fresh session's
// turn colliding with a prior session's committed trailer would make a
// cell-6 crash (nothing landed) read as cell 5 (committed), truncating a
// journal that still held unrecovered content. The session-scoped turn
// number alone repeats after every relaunch, so a real-clock instant is
// folded in — clock.Profiling, NOT clock.Timeline. This is a legitimate
// real-time read under the clock-discipline rule: the suffix is a
// uniqueness token, not a simulated-world timestamp, and Timeline is
// exactly the clock a sim pins — a pinned Timeline plus RestartSession's
// TurnNumber reset minted IDENTICAL ids across sessions, defeating the
// HEADTURN==T equality predicate (cell-5 misclassification truncating an
// unpreserved journal). The t<N>- prefix stays for human readability.
func newTurnID(turnNumber int) string {
	return "t" + strconv.Itoa(turnNumber) + "-" + strconv.FormatInt(clock.Profiling().UnixNano(), 10)
}

// abortPreCanonical unwinds a turn that failed BEFORE its first canonical
// write — a retraction and a provider error alike — in this order:
//
//  1. Roll the SESSION back to its pre-turn snapshot (rollback.go). The
//     retraction rule: a turn the user abandoned — or one a
//     provider outage killed — must not shape the next turn's symbols,
//     working set or recall. Pure in-memory work, so it cannot perturb
//     the journal ordering that follows.
//  2. Log system.turn-aborted with the turn id and the prompt's byte
//     count, the abort's only trace in the event log.
//  3. Release the turn's crash-recovery scope (releaseAbortedTurn).
//
// Post-canonical failures never come here: they leave the scope open AND
// keep their session mutations, because canonical writes exist and
// recovery owns the reconciliation.
func abortPreCanonical(ctx context.Context, state *State, turnID string, promptBytes int, preTurn sessionState) {
	preTurn.restore(state)
	// The abort may itself be a context cancellation; the log line must
	// still land.
	_ = state.Ops.Log(context.WithoutCancel(ctx), memops.LogCategorySystem, "turn-aborted",
		"turn="+turnID+" bytes="+strconv.Itoa(promptBytes))
	releaseAbortedTurn(ctx, state, turnID)
}

// releaseAbortedTurn releases the turn's crash-recovery scope after a
// PRE-CANONICAL abort (journal failure, model-consult failure, stream
// failure): nothing canonical was written, so ReleaseTurn truncates the
// journal (the scope release) WITHOUT a commit. The event log is
// dirty on every turn, so a commit-shaped release was never empty — a
// provider-outage retry loop emitted one real (logs-only) commit per
// error; the markerless log dirt instead absorbs into the next
// successful turn's commit, exactly as recovery's cell-3/logs carve-out
// treats it. Without any release, the in-flight journal would survive
// the abort and the NEXT turn's JournalTurn would refuse the
// conflicting scope, wedging the session on a transient model error.
//
// Post-canonical failures never come here — they leave the scope open
// (journal non-empty) so the turn fails loudly into the ≤1-loss
// recovery path (Reconcile).
//
// context.WithoutCancel: the abort may itself be a context cancellation
// (SIGINT mid-stream); the release — and the forensic log line on a
// release failure — is cleanup that must still run. A release failure
// is logged, never propagated — the abort's original error is the one
// the caller needs, and an unreleased scope heals at the next Reconcile.
func releaseAbortedTurn(ctx context.Context, state *State, turnID string) {
	rctx := context.WithoutCancel(ctx)
	if err := state.Ops.ReleaseTurn(rctx, turnID); err != nil {
		_ = state.Ops.Log(rctx, memops.LogCategorySystem, "turn-abort-release-error",
			"turn="+turnID+" err="+memops.SanitizeDetail(err.Error()))
	}
}

// ErrMarkerRetained tags a turn failure that deliberately left the
// turn's in-flight scope OPEN — the non-empty journal, the op=turn
// signal (a CommitTurn failure: canonical writes
// exist that no recovery point covers). Retrying in-session cannot
// succeed — every subsequent JournalTurn refuses the conflicting scope
// — so callers key on this to advise a restart, and to warn that prompts
// typed in the wedged window are not captured.
var ErrMarkerRetained = errors.New("turn recovery marker retained")

// TurnInfo carries cheaply-available per-turn measurements a caller may
// observe without re-deriving them from the substrate or the event log.
// It is populated by RunWithInfo and intentionally minimal: only fields
// available for free from the in-flight turn belong here.
//
// PromptTokens is the provider's reported prompt-token count for the
// fully-assembled request (system prompt + history + userInput + any
// pre-prompt/tool-result deltas) — model.Response.Usage.PromptTokens from
// the turn's chat round-trip. It is the only honest measurement of the
// assembled-request size; the byte budget and composed-memory-only counts
// are true-by-construction and cannot stand in for it. On the mock path it
// is whatever Usage the mock client reports (often a canned value or 0):
// no special-casing — the number flows through honestly.
//
// It is 0 when the provider reported no usage — every turn streams, and a
// streamed response carries no usage block unless the request asked for one
// (model.encodeRequest's stream_options.include_usage). 0 therefore means
// "unmeasured", never "an empty request"; the turn logs
// system.context-ceiling-unenforceable when that happens with a ceiling
// configured, and a consumer of this field must not read it as a count.
//
// TurnID is the per-turn transaction id stamped into the commit
// trailer; CommitDuration is the measured wall-clock cost of the turn's
// CommitTurn call — the per-turn-commit latency the crash-stability
// design's measurement plan requires (the harness records it into the
// turn_commit_ms histogram). JournalDuration is the summed wall-clock
// cost of the turn's two fsynced JournalTurn appends (prompt +
// response) — the other, previously un-instrumented half of the
// measured ~160ms/turn crash-stability overhead (the harness records it
// into the turn_journal_ms histogram beside turn_commit_ms).
// GCDuration is the wall-clock cost of the post-commit loose-object
// pressure gc (MemoryOps.MaybeGC) — measured
// OUTSIDE the CommitDuration window so a repack never contaminates
// turn_commit_ms (the harness records it into turn_gc_ms). On the common
// turn the throttled check returns early and it is a few microseconds or
// less.
type TurnInfo struct {
	PromptTokens    int
	TurnID          string
	CommitDuration  time.Duration
	JournalDuration time.Duration
	GCDuration      time.Duration
	// Barrier is the pre-turn day-barrier poll's result.
	// Zero on the common same-day turn; when the poll sealed a day the
	// caller (the sim harness) records the duration gauges from it —
	// the seal happens INSIDE the turn call, so this is the only place
	// the measurements surface.
	Barrier memops.DayBarrierResult
	// Telemetry is the provider's non-standard extended inference-timing
	// block for this turn's chat round-trip (model.Usage.Telemetry): the
	// prefill-vs-generation split, the provider's own throughput figures.
	// Zero on every provider that does not send it — absence is normal;
	// gate on model.Usage.HasTelemetry at the source, not on a field here.
	Telemetry model.InferenceTelemetry
}

// Run drives one complete user turn end-to-end. It is a thin
// wrapper around RunWithInfo with no pre-prompt deltas, dropping the
// TurnInfo; see RunWithDeltas for the step-by-step contract.
func Run(ctx context.Context, state *State, userInput string, out io.Writer) (string, error) {
	body, _, err := RunWithInfo(ctx, state, nil, userInput, out)
	return body, err
}

// RunWithDeltas drives one complete user turn with an
// optional slot for pre-prompt deltas. It is a thin wrapper around
// RunWithInfo that drops the TurnInfo, preserving the existing
// (body, err) signature for callers that do not need the per-turn
// measurements. See RunWithInfo for the step-by-step contract.
func RunWithDeltas(ctx context.Context, state *State, preEvents []Delta, userInput string, out io.Writer) (string, error) {
	body, _, err := RunWithInfo(ctx, state, preEvents, userInput, out)
	return body, err
}

// RunWithInfo drives one complete user turn with an
// optional slot for pre-prompt deltas, returning the response body, a
// TurnInfo with cheaply-available per-turn measurements (notably
// usage.prompt_tokens for the fully-assembled request), and any error.
// It is the turn phases (BeginTurn, ComposeRequest, IngestModelResponse,
// CloseTurn, AbortTurn) plus the consult loop, the only part that reads
// state.Client. Step ordering:
//
//  1. Bump TurnNumber, journal the prompt (fsync — opens the turn's
//     recovery scope: the non-empty journal IS the in-flight-turn
//     signal), then window-close GC on staging.
//  2. Fire each preEvent through the hook chain. preEvents are emitted
//     AFTER staging GC but BEFORE the user.prompt delta, sharing the
//     same TurnNumber. Use for tool.result, user.shell-capture,
//     thread.fetched, and other non-user.prompt context-modification
//     events that need to stage symbols for the same-turn user.prompt
//     to cite.
//  3. Fire user.prompt context-modify event.
//  4. Compose working-set + build system prompt.
//  5. Stream the model response via state.Client.ConsultStream, writing
//     chunks through a topic-tag stream filter to out as they arrive.
//     If the model's topic tag references a thread not in Layer B, the
//     in-flight stream is aborted, the missing thread is fetched, and the
//     request is re-issued with augmented context. If the response lacks
//     a tag while file edits are buffered, the stream is aborted and
//     re-issued with prompt.TopicTagReminder appended. If the response
//     has zero visible content — on any turn — it is re-issued with
//     prompt.EmptyResponseReminder appended.
//     Re-prompts are capped at 1 per cause, ≤ 3 per turn (see the bound
//     comment above NewState).
//  6. Fire model.response context-modify event (parses topic tag,
//     accumulates symbols, defers engagement) after the stream completes.
//     The model.response delta fires once with the full body, not per
//     chunk.
//  7. Journal the response (fsync, before any canonical write), then
//     close-out the turn: fire engagement updates with the coalesced
//     symbol set, run the closure scan, and land the
//     per-turn CommitTurn recovery point. Archival and the
//     working-set save run strictly AFTER CommitTurn, outside the turn's
//     scope window.
//  8. Return the response body with the topic tag stripped (matches what
//     the user saw on out).
//
// Errors at any step are wrapped and returned. The coalesce buffer is
// reset at the start of each call so per-turn accumulation is fresh.
//
// out receives the streamed response body with the topic tag
// suppressed; pass io.Discard to keep the streaming behavior without
// presenting tokens (e.g. tests that only assert on side-effects).
func RunWithInfo(ctx context.Context, state *State, preEvents []Delta, userInput string, out io.Writer) (_ string, info TurnInfo, err error) {
	if state == nil {
		return "", TurnInfo{}, errors.New("turn: nil state")
	}
	if state.Client == nil {
		return "", TurnInfo{}, errors.New("turn: nil model client")
	}
	if out == nil {
		out = io.Discard
	}

	t, err := BeginTurn(ctx, state, preEvents, userInput)
	if t != nil {
		// Every return from here carries the turn's id, the error ones
		// included, so a caller that aborts a turn can name it. An error
		// before CloseTurn starts the canonical writes rolls the session back
		// and releases the turn's scope; after that, recovery owns it.
		defer func() {
			if err != nil {
				AbortTurn(ctx, t)
			}
			if info.TurnID == "" {
				info.TurnID = t.turnID
			}
		}()
	}
	if err != nil {
		return "", TurnInfo{}, err
	}

	messages, err := ComposeRequest(ctx, t)
	if err != nil {
		return "", TurnInfo{}, fmt.Errorf("turn: compose working set: %w", err)
	}
	recompose := func() error {
		var cerr error
		if messages, cerr = ComposeRequest(ctx, t); cerr != nil {
			return fmt.Errorf("turn: recompose working set: %w", cerr)
		}
		return nil
	}

	// LLM round-trip (streaming) with mid-turn re-prompt.
	// State.Model is the only source: a provider names no models (the
	// pool entry's `defaultModel` was removed as a field that goes stale
	// with every provider catalogue rotation), so the session resolves
	// the model once at open and stores it here.
	chosenModel := state.Model

	// Per-cause re-prompt caps (see the mid-turn re-prompt bound comment
	// above NewState). fetchReprompted is loop-local; the tag cause lives
	// on State because the close-time owner-default reads it.
	fetchReprompted := false

	var full model.Response
	for attempt := 0; ; attempt++ {
		req := model.DefaultRequest(chosenModel, messages)
		// State-level overrides — when set, they win over the defaults.
		if state.Temperature != 0 {
			req.Temperature = state.Temperature
		}
		if state.MaxTokens != 0 {
			req.MaxTokens = state.MaxTokens
		}

		sr, err := state.Client.ConsultStream(ctx, req)
		if err != nil {
			return "", TurnInfo{}, fmt.Errorf("turn: model consult: %w", err)
		}

		pre, err := readPreamble(sr)
		if err != nil {
			_ = sr.Close()
			return "", TurnInfo{}, fmt.Errorf("turn: read preamble: %w", err)
		}

		// Empty-response re-prompt (cause: empty-response): the stream
		// ended with ZERO visible content — nothing to tag, bind, or show.
		// A protocol failure on ANY turn (binding or conversational), so
		// this check precedes the tag-oriented branches below. Abort
		// (already-ended) stream handling and re-issue with the reminder
		// appended. Once per turn for this cause; a second empty response
		// falls through — drained as-is, then at close: a binding turn hits
		// the owner-default (empty excerpt), a conversational turn surfaces
		// the empty body to the caller; either way the system.empty-response
		// forensic line below records it.
		emptyResponse := preambleIsEmpty(pre)
		if emptyResponse && !state.emptyReprompted {
			state.emptyReprompted = true
			_ = sr.Close()
			_ = state.Ops.Log(ctx, memops.LogCategoryTopic, "re-prompt",
				"cause=empty-response attempt="+strconv.Itoa(attempt+1))
			if err := recompose(); err != nil {
				return "", TurnInfo{}, err
			}
			continue
		}

		// Mid-turn fetch (cause: missing-thread): if the preamble is a
		// topic tag referencing a thr_<n> not in Layer B, abort the stream,
		// fetch the thread, and re-prompt. Once per turn for this cause.
		if !fetchReprompted && pre.tag != nil {
			missing := missingFromActiveB(pre.tag.Threads, state.ActiveThreads)
			fetched := 0
			for _, thrID := range missing {
				if fetchThreadForReprompt(ctx, state, thrID) {
					fetched++
				}
			}
			if fetched > 0 {
				fetchReprompted = true
				_ = sr.Close()
				_ = state.Ops.Log(ctx, memops.LogCategoryTopic, "re-prompt",
					"cause=missing-thread fetched="+strconv.Itoa(fetched)+" attempt="+strconv.Itoa(attempt+1))
				if err := recompose(); err != nil {
					return "", TurnInfo{}, err
				}
				continue
			}
		}

		// Tag re-prompt (cause: missing-tag): the response conclusively
		// lacks a leading topic tag AND this turn's deltas require owner
		// binding (buffered file edits — complete by now, since fs.*
		// deltas arrive as pre-prompt events; nothing after the stream adds
		// to the buffer). Abort the stream and re-issue with the reminder
		// appended (buildSystemPrompt reads state.tagReprompted). Once per
		// turn for this cause; a still-tag-less second response falls
		// through to the close-time owner-default. A tag-less turn WITHOUT
		// buffered edits is deliberately not re-prompted — it proceeds
		// tag-less (see closeTurnAndUpdateEngagement's conversational
		// branch). Mutually exclusive with the fetch branch above within
		// one attempt (that one requires pre.tag != nil). Gated on
		// !emptyResponse: a persistent-empty response is tag-less only
		// vacuously — the empty-response cause above owns it, and spending
		// a tag reminder on a model that twice produced no content would
		// re-run the just-failed intervention class (see the bound comment
		// above NewState); it falls through to the owner-default directly.
		if !emptyResponse && !state.tagReprompted && len(state.fileEdits) > 0 && preambleLacksTag(pre) {
			state.tagReprompted = true
			_ = sr.Close()
			_ = state.Ops.Log(ctx, memops.LogCategoryTopic, "re-prompt",
				"cause=missing-tag attempt="+strconv.Itoa(attempt+1))
			if err := recompose(); err != nil {
				return "", TurnInfo{}, err
			}
			continue
		}

		// No re-prompt — drain the stream through the filter, starting
		// with the buffered preamble. The filter independently locates and
		// suppresses the tag line within the same bounded preamble region
		// while forwarding the surrounding text.
		filter := prompt.NewStreamFilter(out)
		if _, werr := filter.Write(pre.head); werr != nil {
			_ = sr.Close()
			return "", TurnInfo{}, fmt.Errorf("turn: filter write head: %w", werr)
		}
		var streamErr error
		if !pre.ended {
			streamErr = streamThroughFilter(sr, filter)
		}
		// Always flush the filter (even on error) so any buffered non-tag
		// content reaches the user before we surface the failure.
		flushErr := filter.Close()
		closeErr := sr.Close()

		if streamErr != nil {
			return "", TurnInfo{}, fmt.Errorf("turn: stream: %w", streamErr)
		}
		if flushErr != nil {
			return "", TurnInfo{}, fmt.Errorf("turn: flush stream filter: %w", flushErr)
		}
		if closeErr != nil {
			// Close-after-EOF errors are usually benign (e.g. the body was
			// already drained); surface them but don't lose the response.
			_ = state.Ops.Log(ctx, memops.LogCategoryModel, "stream-close-warn", closeErr.Error())
		}
		full = sr.Final()
		break
	}

	// The silent-turn guard. A turn that ended on a persistently empty
	// response renders zero bytes — the user gets their prompt back and
	// cannot tell a working system from a broken one. It speaks before turn
	// close, while the user is still watching the stream. The brackets make
	// the line unmistakably not model output.
	if strings.TrimSpace(stripTopicTag(full.Content)) == "" {
		fmt.Fprint(out, "\n[mempro: the model returned no reply text this turn]\n")
	}

	if err := IngestModelResponse(ctx, t, full.Content, full.Usage); err != nil {
		return "", TurnInfo{}, err
	}
	return CloseTurn(ctx, t)
}
