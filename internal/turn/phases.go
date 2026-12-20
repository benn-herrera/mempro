package turn

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mempro/internal/clock"
	"mempro/internal/compose"
	"mempro/internal/crashpoint"
	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/prompt"
)

// Turn is one in-flight turn, from BeginTurn to CloseTurn or AbortTurn.
// The phases read and write its State; none of them reads State.Client, so
// a caller that owns the model call itself drives them on a State built
// with no client. Phase calls on one State must be serialized.
type Turn struct {
	state      *State
	userInput  string
	turnID     string
	preTurn    sessionState
	barrier    memops.DayBarrierResult
	journalDur time.Duration

	canonicalStarted bool
	aborted          bool

	// newest and newestModelText are the tool results ingested and the
	// model text handed over since the last composition: what the next
	// composition's recall query adds to the prompt.
	newest          []Delta
	newestModelText []string
	// recallFired is the threads composition recall fetched; their
	// recall_fires increments land at turn close, so an aborted turn
	// records none, and only for threads the turn did not engage.
	recallFired []string

	response string
	usage    model.Usage
	body     string

	closed    bool
	closeBody string
	closeInfo TurnInfo
	closeErr  error
}

// BeginTurn opens a turn: budget, live-turn reject, day barrier, per-turn
// resets, pre-turn snapshot, TurnNumber++, prompt journal, staging GC,
// preEvents and the user.prompt delta. A nil Turn means the failure came
// before the snapshot and nothing needs undoing; a non-nil Turn with an
// error must be passed to AbortTurn.
func BeginTurn(ctx context.Context, state *State, preEvents []Delta, userInput string) (*Turn, error) {
	if state == nil {
		return nil, errors.New("turn: nil state")
	}
	// Ensure the budget is materialized before any live-turn bounding so
	// the reject check below and the post-flight ceiling assertion read a
	// real ceiling, not the zero value.
	if state.Budget.Total == 0 {
		state.Budget = memops.DefaultBudget()
	}
	// Live-turn reject: a single user-authored userInput that exceeds its
	// live-turn reserve is rejected BEFORE any chain step fires — rejecting
	// after staging GC / delta emission would leave half-applied side
	// effects. Non-user-authored live-turn components (tool.result deltas,
	// the history tail) are bounded by truncation/recency, not rejected.
	if err := checkUserInput(userInput, state.Budget); err != nil {
		return nil, err
	}
	// The day barrier is a between-turns batch op, so it must fire BEFORE
	// this turn's recovery scope opens (the prompt journal below). When a
	// barrier ran, threads its archival drain removed are evicted from the
	// working set here: an archived id lingering in ActiveThreads or
	// DormantThreads would be persisted by SaveWorkingSet pointing at a
	// thread that no longer exists. A barrier error fails the turn; the
	// substrate's own marker makes the next open complete the barrier.
	bres, berr := state.Ops.MaybeDayBarrier(ctx)
	if berr != nil {
		return nil, fmt.Errorf("turn: day barrier: %w", berr)
	}
	for _, id := range bres.ArchivedThreads {
		evictThread(state, id)
	}
	if state.coalesce == nil {
		state.coalesce = newCoalesceBuffer()
	}
	if state.staging == nil {
		state.staging = newStagingBuffer()
	}
	state.coalesce.reset()
	state.fileEdits = state.fileEdits[:0]
	state.turnOwner = ""
	state.ownerExcerptTurn = 0
	state.tagReprompted = false
	state.emptyReprompted = false
	state.structuralCreates = 0
	state.structuralRetires = 0

	// The snapshot point sits after the barrier's archived-thread eviction,
	// which must not be undone, and before the first mutation this turn
	// makes (see rollback.go). TurnNumber is bumped before any chain step so
	// every delta of the turn observes the in-flight turn number, which the
	// staging window-close GC keys off.
	t := &Turn{state: state, userInput: userInput, barrier: bres}
	t.preTurn = snapshotSession(state)
	state.TurnNumber++
	t.turnID = newTurnID(state.TurnNumber)

	// Journaling the prompt (fsync, before the model call and every
	// canonical write) opens the turn's recovery scope: the non-empty
	// journal is the in-flight-turn signal.
	journalStart := clock.Profiling()
	jerr := state.Ops.JournalTurn(ctx, t.turnID, memops.TurnContentPrompt, []byte(userInput))
	t.journalDur = clock.Since(journalStart)
	if jerr != nil {
		return t, fmt.Errorf("turn: journal prompt: %w", jerr)
	}

	// Window-close GC runs BEFORE the user.prompt delta so a same-turn
	// citation cannot observe (and promote) an entry that was due to expire.
	if n := pruneStaging(state); n > 0 {
		_ = state.Ops.Log(ctx, memops.LogCategoryStaging, "evicted",
			fmt.Sprintf("count=%d turn=%d", n, state.TurnNumber))
	}

	// preEvents precede the user.prompt delta so they share its TurnNumber
	// and can stage task-class symbols for the prompt to cite.
	if _, err := IngestToolResult(ctx, t, preEvents); err != nil {
		return t, err
	}
	if err := onContextDelta(ctx, state, Delta{Source: memops.SourceUserPrompt, Content: userInput}); err != nil {
		return t, err
	}
	return t, nil
}

// ComposeRequest runs recall over the turn's content so far, fetching each
// accepted thread into the active set, then composes the working set and
// assembles the request's messages: the system prompt, the replayed
// history tail, the user prompt. Once a tag or empty-response re-prompt
// has fired this turn, every composition re-appends that cause's
// reminder, tag before empty.
func ComposeRequest(ctx context.Context, t *Turn) ([]model.Message, error) {
	modelText := strings.Join(t.newestModelText, "\n\n")
	t.recallFired = append(t.recallFired, recallAtComposition(ctx, t.state, t.userInput, t.newest, modelText)...)
	t.newest, t.newestModelText = nil, nil
	sp, historyTail, err := ComposeContext(ctx, t.state)
	if err != nil {
		return nil, err
	}
	messages := make([]model.Message, 0, 2+len(historyTail))
	messages = append(messages, model.Message{Role: "system", Content: sp})
	messages = append(messages, historyTail...)
	messages = append(messages, model.Message{Role: "user", Content: t.userInput})
	return messages, nil
}

// AddModelText hands the turn model text produced within it since the
// last composition, for a caller that owns the model call: the next
// ComposeRequest's recall query carries it. Empty text is ignored. The
// text is not a delta; the full response enters at IngestModelResponse.
func (t *Turn) AddModelText(text string) {
	if strings.TrimSpace(text) != "" {
		t.newestModelText = append(t.newestModelText, text)
	}
}

// ComposeContext composes what a request carries ahead of its turn's own
// messages: the working-set system prompt and the bounded history tail.
// It reads only state, so a request no open turn accounts for is composed
// the same way as one that a turn does.
func ComposeContext(ctx context.Context, state *State) (string, []model.Message, error) {
	ws, err := compose.WorkingSet(ctx, state.Ops, memops.WorksetInput{
		ActiveProject:  state.ActiveProject,
		ActiveThreads:  state.ActiveThreads,
		DormantThreads: state.DormantThreads,
		Budget:         state.Budget,
	})
	if err != nil {
		return "", nil, err
	}
	sp := prompt.BuildSystemPrompt(prompt.SystemPromptElements{
		LayerE:  ws.LayerE,
		LayerA1: ws.LayerA1,
		LayerA2: ws.LayerA2,
		LayerB:  ws.LayerB,
		LayerC:  ws.LayerC,
	})
	if state.tagReprompted {
		sp += "\n\n" + prompt.TopicTagReminder
	}
	if state.emptyReprompted {
		sp += "\n\n" + prompt.EmptyResponseReminder
	}
	// Only the replayed slice is bounded, to its live-turn share
	// (pair-aligned); State.History keeps the full FIFO-capped record.
	return sp, boundHistoryTail(state.History, state.Budget), nil
}

// IngestToolResult bounds task-class result content (truncate-with-marker,
// since it is not user-authored) and fires each delta through the hook
// chain in the order given. It returns the deltas as bounded, which is
// the content a request built by its caller must carry.
func IngestToolResult(ctx context.Context, t *Turn, deltas []Delta) ([]Delta, error) {
	bounded := boundTaskResultDeltas(deltas, t.state.Budget)
	for _, d := range bounded {
		if err := onContextDelta(ctx, t.state, d); err != nil {
			return nil, err
		}
	}
	t.newest = append(t.newest, bounded...)
	return bounded, nil
}

// IngestModelResponse takes the turn's full response content and the
// provider's usage: tag strip, response journal, ceiling check, the
// inference-telemetry and empty-response lines, and the model.response
// delta, fired once with the full content.
func IngestModelResponse(ctx context.Context, t *Turn, content string, usage model.Usage) error {
	state := t.state
	t.response = content
	t.usage = usage
	t.body = stripTopicTag(content)

	// Journaling the response (fsync, before any canonical write) gives the
	// journal the turn's full (prompt, response) pair; from here to
	// CommitTurn a crash recovers the content from the journal.
	journalStart := clock.Profiling()
	jerr := state.Ops.JournalTurn(ctx, t.turnID, memops.TurnContentResponse, []byte(content))
	t.journalDur += clock.Since(journalStart)
	if jerr != nil {
		return fmt.Errorf("turn: journal response: %w", jerr)
	}
	crashpoint.At(cpPostJournalPreCanonical)

	// usage.PromptTokens is the only authoritative count of the assembled
	// request; a count above the ceiling means the byte-driven pre-flight
	// bounding under-estimated. A zero count is an absent measurement (a
	// streamed response carries no usage unless the request asked for it),
	// so it gets its own line rather than reading as a pass, and it is
	// deliberately not estimated.
	switch {
	case state.Budget.TokenCeiling <= 0:
	case usage.PromptTokens == 0:
		_ = state.Ops.Log(ctx, memops.LogCategorySystem, "context-ceiling-unenforceable",
			fmt.Sprintf("reason=usage-unavailable ceiling=%d turn=%d",
				state.Budget.TokenCeiling, state.TurnNumber))
	case usage.PromptTokens > state.Budget.TokenCeiling:
		_ = state.Ops.Log(ctx, memops.LogCategorySystem, "context-ceiling-breach",
			fmt.Sprintf("prompt_tokens=%d ceiling=%d turn=%d",
				usage.PromptTokens, state.Budget.TokenCeiling, state.TurnNumber))
	}

	// Nothing is written when the provider sends no telemetry: it is a
	// non-standard extension, and an all-zero line every turn would train
	// the reader to skip the event.
	if usage.HasTelemetry() {
		_ = state.Ops.Log(ctx, memops.LogCategoryModel, "inference-telemetry",
			usage.TelemetryLogDetail()+" turn="+strconv.Itoa(state.TurnNumber))
	}

	// An empty body shows the user nothing, so without this line a blank
	// turn would be forensically invisible.
	if strings.TrimSpace(content) == "" {
		reprompted := "no"
		if state.emptyReprompted {
			reprompted = "yes"
		}
		_ = state.Ops.Log(ctx, memops.LogCategorySystem, "empty-response",
			"reprompted="+reprompted+" turn="+strconv.Itoa(state.TurnNumber))
	}

	return onContextDelta(ctx, state, Delta{Source: memops.SourceModelResponse, Content: content})
}

// CloseTurn lands the turn: engagement and turn-close recall, the
// recall_fires increments of the threads composition recall fetched and
// the turn did not engage,
// closing scan, CommitTurn, gc,
// working-set save and the history append. It returns the tag-stripped
// body. A second call returns the first call's result.
//
// Engagement is the turn's first canonical write: from there on a failure
// leaves the recovery scope open for Reconcile, and AbortTurn no longer
// rolls back.
func CloseTurn(ctx context.Context, t *Turn) (string, TurnInfo, error) {
	if !t.closed {
		t.closed = true
		t.closeBody, t.closeInfo, t.closeErr = closeTurn(ctx, t)
	}
	return t.closeBody, t.closeInfo, t.closeErr
}

func closeTurn(ctx context.Context, t *Turn) (string, TurnInfo, error) {
	state := t.state
	t.canonicalStarted = true
	if err := closeTurnAndUpdateEngagement(ctx, state, t.userInput, t.response); err != nil {
		return "", TurnInfo{TurnID: t.turnID}, fmt.Errorf("turn: close: %w", err)
	}
	// A thread the turn engaged is not a recall candidate, so its
	// composition fetch earns no recall fire. A held id was loaded and
	// fetched within this project, so it resolves at engagement: being in
	// the turn's tagged threads is being engaged.
	for _, id := range t.recallFired {
		if _, engaged := state.coalesce.threads[id]; !engaged {
			recordRecallFire(ctx, state, id)
		}
	}

	// The closure scan runs on every turn, including turns that engaged no
	// thread, because a thread decays regardless of this turn's activity.
	// Opportunistic: a failure is logged and swallowed.
	if err := surfaceClosureCandidates(ctx, state); err != nil {
		_ = state.Ops.Log(ctx, memops.LogCategoryRetire, "error", memops.SanitizeDetail(err.Error()))
	}

	// CommitTurn must follow the closure scan: closure writes must be on disk
	// when CommitTurn stages them. A CommitTurn failure leaves the scope open
	// (never half-released): canonical writes exist that no recovery point
	// covers, and the next Reconcile rolls back to the last committed turn.
	reason := ""
	if n := state.structuralCreates + state.structuralRetires; n > 0 {
		reason = fmt.Sprintf("structural: +%d thread, -%d retired",
			state.structuralCreates, state.structuralRetires)
	}
	commitStart := clock.Profiling()
	if cerr := state.Ops.CommitTurn(ctx, t.turnID, reason); cerr != nil {
		return "", TurnInfo{TurnID: t.turnID}, fmt.Errorf("turn %s: commit: %w [%w]", t.turnID, cerr, ErrMarkerRetained)
	}
	commitDur := clock.Since(commitStart)

	// gc is timed apart from the commit so a repack never contaminates
	// turn_commit_ms; CommitTurn already released the turn's scope.
	gcStart := clock.Profiling()
	state.Ops.MaybeGC(ctx)
	gcDur := clock.Since(gcStart)

	// The save follows the closure scan, which can evict threads even on a
	// turn that engaged none. A save failure is logged and non-fatal.
	if err := state.Ops.SaveWorkingSet(ctx, state.ActiveThreads, state.DormantThreads); err != nil {
		_ = state.Ops.Log(ctx, memops.LogCategorySession, "working-set-save-error", memops.SanitizeDetail(err.Error()))
	}

	// History grows by whole user+assistant pairs and is trimmed by whole
	// pairs from the front, so roles always alternate.
	state.History = append(state.History,
		model.Message{Role: "user", Content: t.userInput},
		model.Message{Role: "assistant", Content: t.response},
	)
	if histCap := 2 * sessionHistoryCapTurns; len(state.History) > histCap {
		drop := len(state.History) - histCap
		state.History = append(state.History[:0:0], state.History[drop:]...)
	}

	return t.body, TurnInfo{
		PromptTokens:    t.usage.PromptTokens,
		TurnID:          t.turnID,
		CommitDuration:  commitDur,
		JournalDuration: t.journalDur,
		GCDuration:      gcDur,
		Barrier:         t.barrier,
		Telemetry:       t.usage.Telemetry,
	}, nil
}

// AbortTurn rolls the session back to its pre-turn snapshot and releases
// the turn's recovery scope. It does nothing for a nil Turn, once CloseTurn
// has started the canonical writes, or on a second call.
func AbortTurn(ctx context.Context, t *Turn) {
	if t == nil || t.canonicalStarted || t.aborted {
		return
	}
	t.aborted = true
	abortPreCanonical(ctx, t.state, t.turnID, len(t.userInput), t.preTurn)
}

// stripTopicTag returns content without its leading topic tag and trailing
// newlines: the text the user is shown.
func stripTopicTag(content string) string {
	body := content
	if pr, err := prompt.Parse(content); err == nil {
		body = pr.Body
	}
	return strings.TrimRight(body, "\n")
}
