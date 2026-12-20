# [Port-and-adapter at the memory store boundary](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md)

**CODE:** Delete `internal/memops/fileadapter/` and everything under it (`internal/store`,
`autogit`, `recovery`, `derived`, `structcheck` and the test support `fileadaptertest`). Remove from the port what only the git backend gave meaning to:
- `memops.RecoveryReport`: delete `ScopedRestored`, `ResetPerformed`, `RevertedPaths`,
  `DebrisSwept`, `TmpSwept`, `QuarantineDir`, `Quarantined`, `StampRepaired`, `Unrepairable` and
  `Adopted`, and their terms in `Quiet`.
- `memops.DayBarrierResult`: delete `MorningInitDuration`, `DayCommitBytes`, `DailyLooseObjects`
  and `DailyIndexEntries`, and the port-concession comment.
- `MemoryOps.MaybeGC`: delete from the interface, from `sqliteadapter` (`turn.go`, a no-op), and
  its call in `internal/turn/phases.go`; delete `GCDuration` from the turn info in
  `internal/turn/turn.go` and `phases.go`.
- `internal/memops/event_log.go`: delete `LogCategoryBarrier` and `LogCategoryConsolidate`.

Comments that name the git backend go or are reworded where they describe what the code does
alone: `internal/memops/memops.go`, `memops_barrier.go`, `memops_types.go`, `homeformat.go`,
`internal/memops/sqliteadapter/{sqliteadapter,seal,threads,turn}.go`,
`internal/opstate/journal.go`, `internal/index/symbols.go`, `internal/version/version.go`,
`internal/scenarios/restart.go`, `internal/recall/scoring/scoring_test.go` (the comment naming
`fileadapter.TestProposeRecall_PassThrough`) and `internal/turn/archival_test.go` (the comment
placing crash windows in `internal/memops/fileadapter`).

Reference searches: `git grep -l 'fileadapter' -- '*.go' ':!internal/memops/fileadapter'`
returns 19 files: `cmd/reconcile_test.go`, `cmd/store_backend_test.go`, `cmd/verify_test.go`,
`cmd/version_test.go`, `internal/compose/compose_test.go`, `internal/memops/backend/backend.go`,
`internal/memops/memops.go`, `internal/opstate/journal.go`,
`internal/recall/scoring/scoring_test.go`, `internal/scenarios/crash_matrix_test.go`,
`internal/scenarios/harness_run.go`, `internal/scenarios/invariants_test.go`,
`internal/scenarios/scenarios_test.go`, `internal/scenarios/sim/sim_barrier_test.go`,
`internal/turn/archival_test.go`, `internal/turn/checkpoint_test.go`,
`internal/turn/pipeline_test.go`, `internal/turn/turn_test.go`, `internal/version/version.go`.
The deleted report and result fields are read outside the adapters
only in `internal/turn/pipeline_test.go` (`ResetPerformed`), `internal/scenarios/harness_run.go`
and `internal/scenarios/sim/sim_rung_test.go` (the four barrier fields); `MaybeGC` is called only
in `internal/turn/phases.go`.

**TEST:** The `**CODE:**` part keeps the port's behavior; `memopstest.Run` through
`sqliteadapter`'s `TestPortContract` is the existing test that shows it, unchanged. Tests that
pinned the git mechanism are deleted; tests that used `fileadaptertest` to observe a
backend-neutral behavior are moved to the port, `internal/opstate` or `sqliteadaptertest`:
- Deleted, because they pin the git mechanism: `internal/scenarios/crash_matrix_test.go`
  `TestCrashMatrix_WTurn`, `TestCrashMatrix_WTurnFileEvents` and `TestCrashMatrix_MorningInit`,
  and every `crashScenarioCoverage` row naming a `fileadapter`, `store`, `folio`, `barrier`,
  `archiveBatch`, `archival`, `morninginit` or `recovery` point (the turn points keep
  `TestCrashMatrix_SQLiteTurn`); `internal/scenarios/sim/sim_barrier_test.go`
  (`TestSimBarrier2Day`; the contract suite's `DaySeal` and `SealAnchoredOnCommittedTurns` cover
  sealing); `internal/turn/checkpoint_test.go` `TestCheckpoint_ContentOnlyTurnCommitsOnce`;
  `internal/turn/pipeline_test.go` `TestPipeline_TrailerAndInfo` and
  `TestTurnID_CrossSessionCrashLandsCell6NotCell5`; `internal/compose/compose_test.go`
  `TestComposeWorkingSet_LeavesExcerptsByteIdentical` (excerpt tiers are gone; the contract
  suite's `ThreadReadsBackAsWritten` pins byte identity).
- Changed: `TestCrashPointCoverageGate` keeps its form; with the git points unregistered it fails
  on any SQLite point left without a row.
- Changed, observing through the journal and the port instead of git: `internal/turn/
  pipeline_test.go` `TestPipeline_JournalModelCommitOrdering`,
  `TestPipeline_JournalFailureAbortsPreCanonical`,
  `TestPipeline_CommitFailureLeavesMarkerThenRecovers` and
  `TestPipeline_BarrierRunsBeforeTurnScope`. Behavior: the ordering "SQLite backend", "Turn
  transaction", states (prompt journaled before the model call, response before any write, commit
  after the writes; a journal failure aborts before any write; a commit failure leaves the journal
  non-empty and `Reconcile` preserves it). Tier: unit over the turn pipeline (tricky ordering
  logic). Oracle: the order of port calls the existing `opsRecorder` wrapper records around the
  real adapter; the journal, read with `opstate.ScanJournal` and `opstate.JournalOwner`, where the
  tests read the turn repository's head or the operation marker today (an aborted or committed
  turn leaves no journal in flight); and the thread registry read through the port. Setup: the
  real SQLite adapter; the model is the scripted mock, and the journal failure is
  `opsRecorder`'s existing `failJournalKind`. Fails on a pipeline that writes before journaling
  the response, or that truncates the journal before the commit lands. The barrier test asserts
  the seal's `MaybeDayBarrier` call precedes the prompt's `JournalTurn` call.
- Changed: `cmd/reconcile_test.go` `TestVerifyReconcilesUncleanHome` reads the journal and the
  recovery directory through `opstate.JournalPath` and `opstate.RecoveryDir`, unchanged otherwise.
  `TestVerbRefusesUnreconcilableHome` corrupts `mempro.db` through a new
  `sqliteadaptertest.CorruptDatabase` (non-database bytes over the file); behavior: a verb that
  reads the store refuses to operate on a store it cannot open (SPEC §4.5.8); oracle: each verb
  exits non-zero and the file's bytes are unchanged afterwards; fails on a verb that recreates or
  overwrites the database.
- Changed: `cmd/version_test.go` `TestVersionSubcommandReportsUnreadableStamp` corrupts the store
  through `sqliteadaptertest.CorruptDatabase`; behavior: `version` never fails on a broken store
  (SPEC §4.1); oracle: exit 0, the version lines printed, and the home's format row reports the
  store unreadable; fails on a `version` that exits non-zero on an unreadable database.
- Changed, under SQLite through new `sqliteadaptertest` hooks that write the named current-state
  row directly: `cmd/verify_test.go` `TestVerifyChecksArchivedThreads` (its `backend.Git` row
  deleted; the SQLite row stays); `internal/compose/compose_test.go`
  `TestComposeWorkingSet_CorruptIndexWarnsAndRendersThread` and the `corruptBlob` helper
  (`CorruptTrackedIndex`, `CorruptTrackedContent`), opening `backend.SQLite`;
  `internal/scenarios/invariants_test.go` `TestVerifyIndexFresh_RebuildHealsDrift`
  (`CorruptSymbolIndex`); `internal/scenarios/scenarios_test.go` `assertSymbolIndexExcludes`
  (`IndexedSymbols`, reading the symbols table); `internal/turn/turn_test.go`
  `TestRunRePromptSkippedWhenFetchFails` (`RemoveThreadMeta`, deleting the thread's metadata and
  excerpt rows). Each keeps its behavior and oracle; each hook is test support, the corruption the
  git hook made, expressed on the table.
- Changed: `cmd/thread_test.go` `TestThreadShowPrintsRecord` and `TestThreadShowUnknownID` run
  once, under SQLite; the `spine.jsonl` comparison and `spineLine` are deleted.
- Changed: `internal/turn/pipeline_test.go` no longer reads `ResetPerformed`; it asserts the
  rollback through `PreservedTurn`.

