package memops

import "errors"

// Crash-stability port types: the turn-content
// journal kinds and the RecoveryReport that Reconcile returns. Kept in
// their own file as a self-contained concern, like the archival types.
//
// Substrate-agnostic naming policy: the report speaks in abstract
// recovery outcomes (a cleared in-flight turn, preserved content).

// ErrConflictingMarker is wrapped by every adapter refusal caused by a
// turn's journal owning the crash-recovery scope: JournalTurn, CommitTurn
// and ReleaseTurn are refused when a different turn's journal owns it, and
// Checkpoint, Consolidate, ArchiveThreads and MaybeDayBarrier are refused
// while any turn's journal owns it. The text is
// the exact phrase the refusal messages already carried, so wrapping it
// changes no message — it only makes the class errors.Is-detectable:
// the chat layer keys on it to say "restart to recover" instead of
// implying a retry will work, and to skip the session-close checkpoint
// without treating the refusal as a fault.
var ErrConflictingMarker = errors.New("conflicting in-flight marker")

// ClearedOpTurn is RecoveryReport.ClearedOp for a turn whose journal was
// in flight when the store was last closed; it is the only non-empty
// value ClearedOp takes.
const ClearedOpTurn = "turn"

// TurnContentKind distinguishes the two per-turn journal appends: the
// user prompt (journaled before the model call) and the model response
// (journaled before canonical writes).
type TurnContentKind string

const (
	TurnContentPrompt   TurnContentKind = "prompt"
	TurnContentResponse TurnContentKind = "response"
)

// RecoveryReport describes what Reconcile did, phase by phase. It is
// informational: a non-nil Reconcile error is the only refuse-to-open
// signal; the report on a nil error is always a substrate that is safe
// to open. The chat layer renders the report as a terse banner.
type RecoveryReport struct {
	// ClearedOp is ClearedOpTurn when recovery found a turn's journal in
	// flight, or "" when none was. Non-empty means the previous session
	// shut down uncleanly inside that turn's scope.
	ClearedOp string
	// ClearedTurn is the turn id the in-flight journal named, or "".
	ClearedTurn string

	// LogTailsHealed are the event-log files whose torn final line was
	// capped with a newline (additive heal, never truncation).
	LogTailsHealed []string

	// PreservedContentPath is the artifact file holding the rolled-back
	// turn's journaled content, or "" when nothing needed preserving.
	// The content is surfaced, never replayed into canonical.
	PreservedContentPath string
	// PreservedTurn is the turn id the preserved content belongs to.
	PreservedTurn string
	// TornJournalRecords counts malformed/torn journal lines skipped
	// while scanning (forensic; the well-formed records are preserved).
	TornJournalRecords int

	// DerivedRebuilt reports whether derived state was regenerated (and
	// the watermark advanced) during this reconcile.
	DerivedRebuilt bool
}

// Quiet reports whether the reconcile was routine — nothing a user needs
// to see. A no-op and a derived refresh are quiet; anything that cleared
// an in-flight turn, healed a log tail or preserved content is
// banner-worthy.
func (r RecoveryReport) Quiet() bool {
	return r.ClearedOp == "" &&
		len(r.LogTailsHealed) == 0 &&
		r.PreservedContentPath == "" &&
		r.TornJournalRecords == 0
}
