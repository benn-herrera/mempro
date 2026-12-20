// Package memops defines the memory-operations port that the mempro
// application layer uses to talk to its memory store.
//
// # Port-and-adapter boundary
//
// The application layer (cmd, internal/turn, internal/compose,
// internal/recall, internal/memservice) depends on MemoryOps, not on any
// storage package. internal/memops/backend opens the configured backend:
// internal/memops/fileadapter, the git backend, or
// internal/memops/sqliteadapter, the SQLite backend. Each alone sees its
// own storage details.
//
// # Port abstraction policy
//
// Four rules govern what belongs at this layer: backend-agnostic naming
// by default, no ceremony for hypothetical backends, a mutable API
// surface, and explicit case-by-case concessions.
//
// Method names and types describe abstract operations and records (load
// a thread's metadata, list spine records, engage a thread). Names tied
// to a storage format — paths, file extensions, on-disk layout, a
// backend's recovery tokens — stay on the adapter side. The one
// concession to backend-specific terminology is DayBarrierResult's
// git-backend measures, commented where they are declared.
//
// Every delta-emit operation carries a RetentionClass so the interface
// is forward-compatible with the transient-data lifecycle work. No
// adapter acts on the field yet.
//
// # What is on the port and what is not
//
// Catalogued: thread CRUD, project CRUD, recall queries, symbol-index
// rebuild/check, the reads working-set composition needs,
// context-modification event emission, bootstrap and verification.
//
// Deliberately not on the port:
//
//   - The per-delta pipeline itself (application-layer control flow that
//     composes primitives from the port).
//   - Working-set composition (internal/compose, over the port's reads).
//   - Normalize / DominantSource (pure functions that do not depend on
//     substrate state — they live in package memops alongside the domain
//     model, not on the MemoryOps port).
//   - MemproPaths in any signature (paths are the adapter's secret;
//     application code does not see them).
//
// # Data-model types
//
// SpineRecord, ThreadMeta, Thread, ProjectMeta, Provider, the
// thread/symbol enums, the sentinel errors — these are real definitions
// in memops_model.go. The port owns its domain types outright; the
// adapters depend on memops for them, so the dependency arrow runs
// backend → port.
//
// # Context.Context
//
// Every method takes context.Context first. An adapter may not honor
// cancellation inside every op, but the contract requires the context
// so any adapter can. Callers pass a real context.
package memops

import (
	"context"
)

// MemoryOps is the port that the application layer uses to talk to its
// memory store. internal/memops/backend opens the configured
// implementation.
//
// Methods are grouped below by concern (threads, projects, symbol
// index, working set, event log, bootstrap, configuration).
type MemoryOps interface {

	// ---------- Thread operations ----------

	// CreateThread atomically creates a new thread: its metadata from
	// w.Meta, w.TurnExcerpt as turn w.Meta.TurnCount, and its spine
	// record.
	//
	// `w.Spine.ID` must already be allocated via NextThreadID; the
	// adapter returns ErrDuplicateThreadID (sentinel via errors.Is) if
	// it collides.
	//
	// Atomicity is the adapter's responsibility: write ordering and what
	// happens when one write fails are its choice. Application code
	// passes a fully-built ThreadWrite and trusts the adapter.
	CreateThread(ctx context.Context, w ThreadWrite) error

	// EngageThread atomically updates an existing thread: its metadata
	// from w.Meta, w.TurnExcerpt appended as turn w.Meta.TurnCount, and
	// its spine record. An empty w.TurnExcerpt is a meta-only update (the
	// closure path).
	//
	// Adapter owns the missing-thread recovery. When `w.Spine.ID` exists
	// in the spine but the thread itself is missing (drift state), the
	// adapter materializes the thread from w.Meta rather than failing.
	// The application never sees this recovery path
	// — it doesn't synthesize meta from spine, doesn't deal with
	// ErrThreadFileNotFound on engagement.
	//
	// Returns ErrThreadNotFound (sentinel) only when the spine itself
	// has no record matching `w.Spine.ID`.
	EngageThread(ctx context.Context, w ThreadWrite) error

	// LoadThread returns the full thread (metadata + recency-windowed
	// body) for the given ID.
	// ErrThreadFileNotFound is returned (via errors.Is) when no stored
	// thread exists for the ID; callers distinguish "fresh thread about
	// to be created" from a parse failure.
	//
	// LoadThread assembles the body from the thread's most recent
	// turn-excerpts, up to the assembly window. For callers that only
	// need metadata, LoadThreadMeta is the cheaper choice — it never
	// reads the turn-excerpts.
	LoadThread(ctx context.Context, threadID string) (Thread, error)

	// LoadThreadMeta returns only the thread's metadata block — it reads
	// the small bounded thread metadata slot and skips the thread's
	// excerpts entirely. This is the workhorse for the engagement-update
	// path, which rewrites metadata and appends one turn excerpt without
	// ever loading the prior body. ErrThreadFileNotFound semantics match
	// LoadThread.
	LoadThreadMeta(ctx context.Context, threadID string) (ThreadMeta, error)

	// LoadThreadExcerpts returns every retained turn-excerpt of the thread
	// as discrete per-turn units, in turn-number order. Unlike LoadThread,
	// which assembles the excerpts into a single joined body, this
	// preserves the per-turn boundary the fine-tier embedding index
	// (intra-thread recall) chunks on — splitting the joined body would be
	// lossy because an excerpt's own text can contain the blank-line
	// separator the join uses. A thread with no excerpts yet returns
	// (nil, nil).
	LoadThreadExcerpts(ctx context.Context, threadID string) ([]ThreadExcerpt, error)

	// LoadDebtWindowExcerpts returns ONLY the bounded "embedding-debt window"
	// of a thread: at most maxN retained turn-excerpts that have scrolled out
	// of the most-recent assembly window but sit immediately below it — the
	// recent tail that is durable on disk yet may not yet be in the
	// fine-tier embedding index. It is the recall-completeness floor: the
	// recall path lexically scans this bounded set so durable
	// content in the async-flush lag window stays findable, with no unbounded
	// per-query scan. Unlike LoadThreadExcerpts (which loads the full retained
	// set), this reads at most maxN excerpts, so the per-query cost does not
	// grow with thread age. maxN <= 0, or a thread shorter than the
	// assembly window (nothing scrolled out), returns (nil, nil). Excerpts are
	// returned in turn-number order.
	LoadDebtWindowExcerpts(ctx context.Context, threadID string, maxN int) ([]ThreadExcerpt, error)

	// WalkThreadExcerptsNewestFirst calls yield with the thread's excerpts
	// in the most-recent assembly window (ThreadTurnWindow), newest first,
	// reading each only when it is reached; it stops when yield returns
	// false. A thread with no excerpts calls yield never and returns nil.
	WalkThreadExcerptsNewestFirst(ctx context.Context, threadID string, yield func(ThreadExcerpt) bool) error

	// FindThread looks up the spine record for threadID. The second
	// return is false when no record exists. A failure to read the spine
	// is the only failure mode.
	FindThread(ctx context.Context, threadID string) (SpineRecord, bool, error)

	// ListThreads returns spine records matching the filter, sorted by
	// thread ID ascending. An empty (zero-value) filter returns the
	// full spine.
	//
	// ALT: consider exposing a streaming variant for very large spines
	// — revisit on first adapter implementation if six-month-sim spine
	// length pushes past a few thousand records.
	ListThreads(ctx context.Context, filter ThreadFilter) ([]SpineRecord, error)

	// NextThreadID returns the next available thr_<n> id, scanning the
	// full spine so the new id never collides with a thread in a
	// sibling project.
	NextThreadID(ctx context.Context) (string, error)

	// RecordRecallFire increments the RecallFires counter for threadID —
	// a recall match that the user accepted into the working set.
	// Updates the spine record and the thread's metadata block
	// together so the two stay in sync. Returns ErrThreadNotFound if no
	// spine record exists for threadID.
	RecordRecallFire(ctx context.Context, threadID string) error

	// ArchiveThreads moves a batch of retired threads off the active
	// spine into recoverable storage, atomically per batch: it records an
	// integrity hash of each thread's content, removes every thread and
	// its spine record, appends sorted archive-index entries, and
	// regenerates derived state. An archived thread stays restorable
	// against that hash (RecoverThread); the index is the lookup. Returns
	// per-thread outcomes (ArchiveResult)
	// so a partial/skip is visible — a thread absent from the spine is
	// recorded as a skip, not a batch failure. Order-independent; the
	// adapter sorts internally.
	ArchiveThreads(ctx context.Context, threadIDs []string) (ArchiveResult, error)

	// RecoverThread restores an archived thread against the integrity
	// hash recorded when it was archived: it restores the thread's
	// content, verifies it against that hash, re-adds a fresh spine
	// record (state=wip, last_engaged=now) built from the recovered
	// metadata, and makes the recovery durable. The archive-index entry is
	// RETAINED as a breadcrumb with RecoveredAt stamped. Returns
	// ErrArchiveEntryNotFound if thrID is not in the archive index, and
	// ErrArchiveIntegrity if the recovered content does not match the
	// stored hash (the partial restore is removed and never reaches the
	// spine). Returns the recovered SpineRecord on success.
	RecoverThread(ctx context.Context, thrID string) (SpineRecord, error)

	// ListArchivedThreads returns the archive index — every archived thread's
	// lookup entry, sorted by thr_id. A recovered thread RETAINS its entry
	// (RecoveredAt stamped), so the list is the full archival history, not
	// only currently-cold threads. An empty index returns a nil slice, not an
	// error. Read-only: it is the forensic lookup.
	ListArchivedThreads(ctx context.Context) ([]ArchiveEntry, error)

	// ---------- Project operations ----------

	// ListProjects returns every known project, sorted by ID.
	ListProjects(ctx context.Context) ([]ProjectMeta, error)

	// LoadProjectDigest returns projectID's derived digest. found=false,
	// with a nil error, when the project has none; a digest present but
	// unreadable is an error.
	LoadProjectDigest(ctx context.Context, projectID string) (digest ProjectDigest, found bool, err error)

	// LoadDirectives returns project's directive sections in render order:
	// defaults, user, then the project's own. A missing source contributes
	// nothing. A source that cannot be read is left out and its error
	// joined into the returned error, which comes back alongside the
	// sections that were read.
	LoadDirectives(ctx context.Context, project ProjectMeta) ([]DirectiveSection, error)

	// ---------- Symbol index operations ----------

	// ProposeRecall runs the layer-1 symbolic Jaccard recall pre-filter
	// over the spine and per-thread metadata symbol sets.
	//
	// `query` is the set of query symbols, already normalized by the
	// caller. Empty query → empty result, no error.
	ProposeRecall(ctx context.Context, query []string, opts RecallOptions) ([]RecallCandidate, error)

	// RegenerateDerivedState regenerates every derived artifact from
	// canonical sources. The application doesn't distinguish how —
	// derived state is substrate-internal and the adapter decides how to
	// materialize it.
	//
	// ALT: callers may want a fine-grained "rebuild only this
	// project's digest" variant; v0.1 has no such caller, so the
	// full-rebuild form is the only entry point on the port.
	RegenerateDerivedState(ctx context.Context, opts IndexBuildOptions) error

	// CheckDerivedState computes what RegenerateDerivedState would
	// write and compares it to what is currently materialized, reporting
	// any drift. Never mutates.
	CheckDerivedState(ctx context.Context, opts IndexBuildOptions) (CheckResult, error)

	// ---------- Session working set ----------

	// SaveWorkingSet persists the session working-set membership — the
	// Layer B (activeThreads) and Layer C (dormantThreads) ordered ID
	// lists — so a clean shutdown→relaunch cycle resumes the working set
	// instead of cold-starting it empty. Both lists are most-recently-
	// engaged-first; the adapter persists them verbatim, order included.
	//
	// Only these two lists are persisted. Session-volatile state
	// (turn counter, coalesce/staging buffers) is
	// deliberately not persisted — it correctly resets on restart. The
	// active project is not persisted: it is resolved from the directory.
	//
	// The artifact is volatile session state, rewritten every turn; it is
	// not part of any turn's committed writes, so per-turn LRU churn never
	// counts as a store change.
	SaveWorkingSet(ctx context.Context, activeThreads, dormantThreads []string) error

	// LoadWorkingSet returns the persisted session working-set membership
	// — the Layer B (activeThreads) and Layer C (dormantThreads) ordered
	// ID lists, in most-recently-engaged-first order.
	//
	// A missing artifact returns (nil, nil, nil): the fresh-launch state,
	// not an error. The error return is reserved for a present but
	// unreadable or malformed artifact.
	LoadWorkingSet(ctx context.Context) (activeThreads, dormantThreads []string, err error)

	// ---------- Context-modification event logging ----------

	// EmitDelta records one context-modification event on the
	// substrate side: increments any per-source counters the adapter
	// maintains and writes the event-log line. The per-delta pipeline
	// itself stays in internal/turn (application-layer control flow);
	// this method is the substrate side of that pipeline's logging step
	// plus the future transient-data symbol staging hook.
	//
	// The Retention field on Delta is forward-compatibility for the
	// transient-data lifecycle work. No adapter acts on it yet — every
	// delta is treated as persistent.
	EmitDelta(ctx context.Context, delta Delta) error

	// Log writes a general-purpose event-log line. `category` and
	// `action` form the event name;
	// `details` is free-form (newlines and tabs are sanitized by the
	// adapter).
	Log(ctx context.Context, category, action, details string) error

	// ---------- Tracked-file content ----------

	// RecordFileEvents applies one turn's read/write events, in order, to
	// threadID's tracked-file store. turn is the owner excerpt number and
	// at its RFC3339 header timestamp. Inputs are validated first: a
	// thread that does not exist, turn <= 0, an unparsable at, a kind other
	// than read or write, or an empty path or one containing "\n" is
	// logged and rejected with an error, and nothing is written.
	RecordFileEvents(ctx context.Context, threadID string, turn int, at string, events []FileEvent) error

	// LoadTrackedFiles returns threadID's tracked-file index in path
	// order. A thread with no tracked files returns (nil, nil).
	LoadTrackedFiles(ctx context.Context, threadID string) ([]TrackedFileEntry, error)

	// LoadTrackedContent returns the bytes of threadID's tracked content
	// whose content id is id, checked against that id.
	LoadTrackedContent(ctx context.Context, threadID, id string) ([]byte, error)

	// LoadTrackedDiff returns threadID's kept diff from content id from to
	// content id to.
	LoadTrackedDiff(ctx context.Context, threadID, from, to string) ([]byte, error)

	// ---------- Substrate recovery points ----------

	// Checkpoint creates a durable recovery point of the store's current
	// state. Nothing in production calls it: every turn commits through
	// CommitTurn, and the clean-stop checkpoint belongs to the plugin
	// route's service. `reason` is recorded with the recovery point for
	// forensics (the caller builds it from event counts, never from user
	// content).
	//
	// Nothing changed since the last recovery point is a benign no-op:
	// the method returns nil (no error, no recovery point) — e.g. a stop
	// after the last turn's commit already made everything durable.
	Checkpoint(ctx context.Context, reason string) error

	// Consolidate runs an offline store-maintenance pass that keeps the
	// store's on-disk footprint bounded across long-lived sessions.
	//
	// `reason` is folded into the consolidation event log line for
	// forensics (the caller builds it from schedule context, never from
	// user content). Maintenance is best-effort: a maintenance failure is
	// non-fatal — the adapter logs it and returns nil — because a pass
	// that cannot reclaim space must never abort the session it runs
	// inside. Production does not yet schedule this; only the sim triggers
	// it, on its day-off idle window.
	Consolidate(ctx context.Context, reason string) error

	// MaybeGC is store maintenance on PRESSURE — the per-turn counterpart
	// to Consolidate's CADENCE trigger: it runs a maintenance pass only
	// when the store needs one, so a long session that never crosses a
	// day-off consolidation still keeps its footprint bounded. The turn
	// pipeline calls it once after each CommitTurn (outside the turn's
	// recovery scope, which CommitTurn already released). Deliberately
	// called from the pipeline rather than folded into CommitTurn so its
	// cost never contaminates the CommitTurn latency measurement
	// (turn_commit_ms). It runs synchronously and is strictly best-effort
	// — every failure is swallowed, so there is nothing to return and it
	// can never fail a turn.
	MaybeGC(ctx context.Context)

	// MaybeDayBarrier is the new-day poll: at a day rollover it seals the
	// day before the poll's clock day into permanent history, when no day
	// at or after it is sealed yet, archiving threads first if the store
	// is under pressure. Days of a gap since the last seal are folded into
	// that one seal, so each day is sealed at most once. The poll is
	// guarded and idempotent: once a day is sealed it
	// can never re-fire (targets advance strictly forward), so calling it
	// at session open AND before every turn is cheap — the common call is
	// a no-op.
	//
	// The returned result names any threads the barrier's archival drain
	// removed (the caller evicts them from its in-memory working set)
	// plus duration gauges. A barrier error is recoverable: the next
	// Reconcile detects and completes the interrupted barrier, so the
	// caller's only obligation is to
	// surface the error (refuse-to-open at session open; fail the turn
	// pre-journal on the per-turn check).
	MaybeDayBarrier(ctx context.Context) (DayBarrierResult, error)

	// ---------- Crash-stability ----------

	// Reconcile recovers the store to its last commit point after any
	// unclean shutdown and is called on EVERY open, between Init and the
	// first session read (Init → Reconcile → LoadSession). The clean path
	// is a cheap no-op; a crash-open rolls torn state back to the last
	// per-turn recovery point (≤1 turn structural loss), preserves the
	// rolled-back turn's journaled content as a surfaced artifact (never
	// auto-replayed into canonical), repairs archival residue, and
	// reconciles derived state. The returned RecoveryReport says what
	// happened; a non-nil error means the substrate is NOT safe to open —
	// the caller must refuse the session, and a retry is idempotent.
	Reconcile(ctx context.Context) (RecoveryReport, error)

	// JournalTurn appends one durable record of in-flight turn content —
	// the prompt before the model call, the response before canonical
	// writes — so a crash at any later instant can recover the bytes.
	// With CommitTurn and ReleaseTurn it makes a turn's writes commit
	// together: the FIRST call of a turn marks the turn in-flight on the
	// substrate as part of the same durable append (there is no Begin/End
	// bracket on the port). The append is durable before return. A
	// failure here aborts the turn before any canonical write — cheap,
	// nothing to undo.
	JournalTurn(ctx context.Context, turnID string, kind TurnContentKind, content []byte) error

	// CommitTurn creates the per-turn durability recovery point: it
	// commits the turn's canonical writes together (tagged with turnID so
	// Reconcile can tell a committed turn from a torn one) and releases
	// the turn's in-flight scope, journaled content included. A turn that
	// changed nothing canonical still completes (the empty recovery point
	// is skipped; the scope is still released). On failure the scope is
	// left open, so the turn
	// fails loudly into the ≤1-loss recovery path at next open rather
	// than half-landing. `reason` is folded into the recovery point's
	// forensic message (built from event counts, never user content).
	CommitTurn(ctx context.Context, turnID, reason string) error

	// ReleaseTurn releases an ABORTED turn's crash-recovery scope, its
	// journaled content included, WITHOUT creating a recovery point: the
	// turn wrote nothing canonical (journal failure, model-consult
	// failure, stream failure), so there is nothing to make durable. The
	// event log is not canonical, so lines the aborted turn wrote stay as
	// written, and a provider-outage retry loop makes no recovery point
	// per error. If the store unexpectedly carries uncommitted canonical
	// changes (a caller bug, or a hand-edit made mid-turn), the adapter
	// commits them as CommitTurn would, so torn-looking state is never
	// left with its scope released. A scope belonging to a different
	// turn is refused (ErrConflictingMarker), never released.
	ReleaseTurn(ctx context.Context, turnID string) error

	// ---------- Home on-disk format ----------

	// HomeFormat reads the substrate's canonical on-disk format revision —
	// the integer layout version its bytes were written in. found=false is
	// the legitimate "substrate predates versioning" state, NOT an error;
	// callers feed (found, format) straight into GateHomeFormat. A present
	// but corrupt/unreadable stamp IS an error: silently downgrading
	// corruption to "unversioned" would let a garbled revision be
	// overwritten with a wrong one.
	//
	// ORDERING INVARIANT (load-bearing): call this — and act on the gate's
	// decision — BEFORE Reconcile. Reconcile is crash recovery and rolls
	// the store back to a recovery point; running it against a layout this
	// binary does not understand is exactly the wrong move. The open
	// sequence is Init → HomeFormat/GateHomeFormat (+ StampHomeFormat) →
	// Reconcile → LoadSession.
	//
	// Reading the stamp before Reconcile is safe by construction: the
	// artifact is written only by Init (touch-if-missing) and by migration,
	// never on a turn path, so no mid-turn crash can leave it torn — and
	// its write is atomic besides.
	HomeFormat(ctx context.Context) (found bool, format int, err error)

	// StampHomeFormat records `format` as the substrate's on-disk revision,
	// replacing any existing stamp. Two callers only: the adopt-forward arm
	// and the migration arm of GateHomeFormat, both acted on by openHome.
	// Nothing on a turn path may call it — see HomeFormat's ordering note
	// for why that discipline is what makes the pre-Reconcile read safe.
	//
	// The write is idempotent, which is what makes it safe to run before
	// Reconcile: if recovery subsequently rolls the store back past an
	// uncommitted stamp, the next open simply re-stamps.
	StampHomeFormat(ctx context.Context, format int) error

	// ---------- Bootstrap and verification ----------

	// Init scaffolds the substrate for first-run use. Idempotent: a
	// second call is safe when the substrate is already initialized.
	//
	// Substrate-internal setup is the adapter's secret; callers just ask
	// for the substrate to be ready.
	Init(ctx context.Context, opts InitOptions) error

	// Close releases what the adapter holds open on the substrate. Nothing
	// is called on the port after it.
	Close(ctx context.Context) error

	// Verify performs a read-only structural validation pass over the
	// canonical state, checking every archive entry's archived content
	// against its integrity hash, and returns a report. Errors-or-drift in the
	// report drive non-zero exit codes; the returned error itself
	// signals an I/O or programming failure that prevented validation
	// from completing.
	Verify(ctx context.Context) (VerifyReport, error)

	// ResolveActiveProject resolves the active project from the
	// directory alone: the project rooted there, else a
	// new project rooted there and named for the directory's base name,
	// else prj_default when no directory is given. It reads nothing
	// inside the directory. On StepCreated the adapter logs
	// project.created.
	ResolveActiveProject(ctx context.Context, hints BootstrapHints) (BootstrapResult, error)
}
