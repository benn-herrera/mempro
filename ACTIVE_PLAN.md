# Plan: Retire the git memory-store backend

Written from the accepted design [ACTIVE_DESIGN/entry-point.md](ACTIVE_DESIGN/entry-point.md).
Plan base: commit `7793199`.

## Kickoff decisions

- **Lifetimes.** Code under `cmd/` and `internal/` (the simulation harness included, per
  [Sim harness gates](PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)) is
  shipped. Recipes, project documents, THESIS, CONVENTIONS, ROADMAP, README and the recall-session
  guide are persistent. The live session and the post-plan review are persistent.
- **Retirement precondition.** The SQLite backend has done the git backend's job while the git
  backend was still in place, so P1 removes the git backend with no new proving run before it:
  - `git show -s --format='%h %s' 8c4d3c9 1b2a38e 0721cb2` →
    `8c4d3c9 P21: backend opens SQLite; the SQLite binary runs; the parity run`,
    `1b2a38e P22: SQLite crash points and the crash matrix under each backend`,
    `0721cb2 P27: live recall session on the SQLite backend (acceptance gate): PASS`.
- **Pre-release.** `git tag` → no output. Mechanisms are replaced outright: no shim, flag,
  fallback or dual path, and no format migration (CONVENTIONS
  [Pre-production](PROJECT_DOCS/CONVENTIONS/repo-state/pre-production-no-transition-scaffolding.md)
  as P8 leaves it). Existing dev and sim stores written by the git backend are recreated, not
  converted.
- **The removal is complete.** Every site that describes the git store — code, comments, help
  text, tests, recipes, documents, ROADMAP — is deleted or rewritten. Each package that sweeps a
  surface runs a residual search whose output at `7793199` is stated, so the search can fail.
- **Pending the user's approval at plan approval.** No brief carries these out before the plan is
  approved:
  - P1's re-record of `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json` under
    SQLite (both were recorded under the git backend and carry its keys).
  - P8's three THESIS rows.
- **Version.** The semver PATCH moves once, in P11
  ([Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md)).
- **End-to-end acceptance.** P12, a live staged recall session on the SQLite-only build, is the
  last package before the post-plan review.

## Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is genuinely in doubt, and run the smallest test that could
  fail (`just test-run <pkg> <regexp>`, the edit gate). The done-line battery runs once, at the
  package's end. Known costs:
  - `just test` (the checkpoint gate): 74 s at `7793199`, exit 0, with some Go packages reported
    `(cached)`, so a cold run takes longer. It runs `build`, `fmt-check`, `recall-madlibs`, then
    `go vet` over `./cmd/... ./internal/... ./opencode-plugin` and `go test` over each of those
    packages except `internal/scenarios/sim` (`command grep -n '^test' justfile` →
    `219:test: _test-body`).
  - `just DURATION=1d sim-fidelity` and `just DURATION=1d sim-baseline`: about 22 s each.
  - `just DURATION=1w sim-baseline`: about 150 s. Run it in the background.
  - `just test-run ./internal/scenarios/sim '<regexp>'` over two table tests: seconds.
  - `just docs-check-links`, `just roadmap-check`, `just devpro-check-roadmap` and the
    `devpro-check-design*` recipes: seconds each.
- Packages that share the Go build run one at a time: P1, P2, P3, P4, P5 and P11, in that order.
- No package edits `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` or `ACTIVE_DESIGN/`.
- A package that applies a `## Code delta` entry implements its `**CODE:**` part and writes or
  changes exactly the tests its `**TEST:**` part designs. A test that fails on behavior its package
  does not say it changes is reported as a finding, never edited to pass.
- Use the runner targets; never invoke the Go toolchain directly. The reference search is
  `git grep -l '<name>' -- '*.go'`.
- Every clock read goes through `internal/clock`. Run stores under `test/rundata/` are emptied,
  never replaced ([Two gates](PROJECT_DOCS/CONVENTIONS/build-test/two-gates-do-not-conflate-them.md)).
- `memopstest` imports `internal/memops/backend`, which imports `sqliteadapter`, so the adapter's
  tests that use `memopstest` stay in the external test package `sqliteadapter_test`.
- Shell utilities run through `command` (`command rm`, `command ls`, `command diff`,
  `command jq`). Scratch goes in `.devpro-temp/`. No git command that rewrites the working tree
  (`stash`, `checkout`, `clean`, working-tree `restore` or `reset`). Files are created or changed
  with the edit and write tools; deleting a file or directory with `git rm` is allowed.
- Never read `~/.api_keys/*` or print an API key's value.
- **Commits.** A dispatched agent does not commit and does not edit the status table. Its report
  lists every path it changed, created or removed with `git rm`, and the output of its done-line
  run and checks. After acceptance the session sets the row through `edit-plan-ticket`, `git add`s
  the new files and the status document, and makes the package's one closing commit; with
  concurrent packages it commits only that package's paths (`git commit -- <paths>`). The commit
  has a body, ending with this paragraph and no `Co-Authored-By` trailer:
  `ai assisted by [devpro](https://github.com/benn-herrera/devpro) on claude code. submitter takes full responsibility.`

## Sequence

Concurrency cap: 4.

1. P1, then P2, P3, P4, P5, one at a time (shared Go build).
2. After P4, P6 and P8 may run concurrently with each other and with P5. P10 starts after P5.
   P7 follows P6; P9 follows P7.
3. P11 after P5.
4. P12 after every package from P1 to P11 has landed.
5. P13, then P14.

## P1 The git backend leaves: selector, port and adapter, simulation

- **Lifetime:** shipped. **Rating:** expert.
- **Pending the user's approval at plan approval:** the baseline re-record below. Not dispatched
  before then.
- **Design:** three `## Code delta` entries, applied together so that no commit between them
  leaves the build broken:
  - [§8.2.2 mempro settings](ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [Port-and-adapter at the memory store boundary](ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md)
  - [Acceptance-run mechanics](ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md)

  The §8.2.2 entry's *Documentation, for the plan* list is P10's, not this package's.
- **Precondition:** the three commits under *Kickoff decisions*, "Retirement precondition".
- **Scope:**
  - `internal/memops/backend/backend.go` and its tests; `cmd/init.go` (`Long` text);
    `cmd/store_backend_test.go`, `cmd/thread_test.go`, `cmd/verify_test.go`,
    `cmd/reconcile_test.go`, `cmd/version_test.go`.
  - `git rm -r internal/memops/fileadapter` (the directory and everything under it).
  - `internal/memops/memops.go`, `memops_recovery.go` (`RecoveryReport` and its `Quiet`),
    `memops_barrier.go` (`DayBarrierResult`), `memops_types.go`, `homeformat.go` (comments only),
    `event_log.go`; `internal/memops/sqliteadapter/{sqliteadapter,seal,threads,turn}.go`;
    `internal/memops/sqliteadapter/sqliteadaptertest/` (the new test hooks the entry names:
    `CorruptDatabase`, `CorruptTrackedIndex`, `CorruptTrackedContent`, `CorruptSymbolIndex`,
    `IndexedSymbols`, `RemoveThreadMeta`).
  - `internal/turn/phases.go`, `turn.go`, `pipeline_test.go`, `checkpoint_test.go`,
    `turn_test.go`, `archival_test.go`; `internal/compose/compose_test.go`;
    `internal/opstate/journal.go`, `internal/index/symbols.go`, `internal/version/version.go`,
    `internal/recall/scoring/scoring_test.go` (comments only).
  - `internal/scenarios/`: `harness.go`, `harness_run.go`, `harness_setup.go`, `metric_keys.go`,
    `restart.go`, `invariants.go`, `crash_matrix_test.go`, `invariants_test.go`,
    `scenarios_test.go`; `internal/scenarios/sim/`: `sim_test.go`, `sim_rung_test.go`,
    `telemetry.go`; `git rm internal/scenarios/sim/sim_barrier_test.go`.
  - `justfile` and `tools/test/stage-integration-test.sh`, the sites the Acceptance-run mechanics
    entry lists.
  - **Git-store text the design's entries do not name,** rewritten to describe the SQLite store
    (records and tables, not files); these are help text, error locations and comments:
    - `cmd/index.go` `indexCmd`, `indexRebuildCmd` and the check subcommand: every "derived
      files", `symbols.jsonl`, `digest.json` and `spine.jsonl` in `Short`, `Long` and comments
      (`:20-22`, `:28-34`, `:50-52` at `7793199`). The help says "derived records (the symbol
      index and each project's digest)" and that `rebuild` regenerates them from the
      authoritative records.
    - `cmd/thread.go:30` (at `7793199`): "field names and shape of a spine.jsonl line, under
      either backend." becomes "field names and shape of a thread registry record (SPEC §2.2)."
    - `cmd/main.go:164` (comment, "derived files" → "derived records").
    - `internal/verify/records.go:20` and `:32` (at `7793199`): the location `spine.jsonl[%d]`
      becomes `registry[%d]`, in both the location and the duplicate-id message;
      `internal/memops/memops_types.go:614-615`'s example follows (`"registry[42]"`).
      `git grep -n -E 'spine\.jsonl\[' -- '*_test.go' tools` → no output: no test pins it.
    - `internal/memops/memops_model.go:70` ("SpineRecord is one line of spine.jsonl") and
      `internal/memops/memops_types.go:85`, `:97`, `:435`: name the thread registry record, not
      the file or the git backend.
    - `internal/scenarios/harness_run.go:1063`, `internal/scenarios/invariants.go:99-101`,
      `internal/scenarios/metric_keys.go:35`, `internal/scenarios/sim/sim_test.go:401`,
      `internal/scenarios/invariants_test.go:154`, `internal/compose/compose_test.go:31`,
      `internal/turn/turn_test.go:29`, `cmd/store_backend_test.go:140`,
      `internal/memops/backend/backend.go:88` (all at `7793199`).
    - `internal/turn/rollback.go:78` and the `internal/turn/turn.go` `newTurnID` and `TurnInfo`
      comments: they say "store handle" and "the store's last committed turn" where they named
      git and the commit trailer.
  - **Recovery-report terms only the git backend set.** `memops.RecoveryReport.CellsHit` is
    deleted: after this package no adapter sets it. `git grep -n 'CellsHit' 7793199 -- '*.go' ':!internal/memops/fileadapter'`
    → `cmd/main.go:193`, `internal/memops/memops_recovery.go:52`, `:55`,
    `internal/scenarios/restart.go:161`, `:165`, `internal/turn/pipeline_test.go:250`, `:434`.
    The two `pipeline_test.go` reads go with the tests the Port-and-adapter entry deletes or
    changes. The prose "cells hit" in the `memops_recovery.go` file comment (the "recovery
    outcomes (cells hit, preserved content)" line) goes too; `git grep` for the identifier does
    not find it.
    - `cmd/main.go`: the recovery stderr line drops its "(cells: …)" part.
    - `internal/scenarios/restart.go` `AssertPostRecovery`: after the recovering open it runs two
      further reconciles, each asserting `Quiet()`. Delete `maxPasses`, `prevCells`, `stable` and
      the "did not reach a stable reconcile classification" error. The function's doc comments
      that speak of a stable fixed point or "two identical consecutive passes" say instead that
      further reconciles are quiet.
    - The `memops.ErrConflictingMarker` comment names the refusals that remain. A turn verb is
      refused because a different turn's journal owns the scope. `Checkpoint`, `Consolidate`,
      `ArchiveThreads` and `MaybeDayBarrier` are refused while any turn's journal owns it (each
      calls `sqliteadapter`'s `checkNoInFlightScope`). The comment drops the archival and sleep
      markers. The `RecoveryReport.ClearedOp` and `ClearedOpTurn` comments give `ClearedOp` as
      `ClearedOpTurn` or `""`.
  - **Tests that open `backend.Default`.** `command grep -n 'Default\s*=' internal/memops/backend/backend.go`
    → `31:const Default = Git`. This package sets it to `SQLite`, so every test that opens
    `backend.Default` now runs under SQLite: `git grep -l 'backend.Default' -- '*.go' ':!internal/memops/fileadapter'`
    → 22 files, `cmd/archive_test.go` and `internal/turn/turn_test.go` among them. An assertion
    that observes only git-store evidence — a `barrier.*` or `consolidate.*` log line (the entry
    deletes both categories), a `.git` path, `spine.jsonl` — is deleted, and the report lists it.
    Known at `7793199`: `internal/turn/archival_test.go:170-176` (the "Barrier evidence in the
    forensic log" loop in `TestDayBarrier_PreTurnDrainsColdestRetired`) and its doc comment's
    day-commit sentence at `:92-93`; `:270-272` (the `barrier.begin` check in
    `TestDayBarrier_NoOpSameDay`, whose thread-count assertion stays its oracle). Any other test
    that fails under SQLite is a finding.
  - `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json`, re-recorded as the
    last code step: `just DURATION=1d sim-baseline`, then `just DURATION=1w sim-baseline`.
- **Facts** (at `7793199`):
  - `git grep -l -w 'backend.Git' -- '*.go' ':!internal/memops/fileadapter'` →
    `cmd/store_backend_test.go`, `cmd/thread_test.go`, `cmd/verify_test.go`,
    `internal/compose/compose_test.go`, `internal/memops/backend/crossbackend_test.go`,
    `internal/scenarios/harness_run.go`, `internal/scenarios/sim/sim_test.go`.
  - `git grep -l 'fileadapter' -- '*.go' ':!internal/memops/fileadapter'` → the 19 files the
    Port-and-adapter entry lists, and no others.
  - `git grep -l -E '<name>' -- '*.go' ':!internal/memops/fileadapter'`, per removed name:
    - `ScopedRestored`, `RevertedPaths`, `DebrisSwept`, `TmpSwept`, `QuarantineDir`,
      `Quarantined`, `StampRepaired`, `Unrepairable`, `Adopted` → `internal/memops/memops_recovery.go`.
    - `ResetPerformed` → `internal/memops/memops_recovery.go`, `internal/turn/pipeline_test.go`.
    - `MorningInitDuration`, `DayCommitBytes` → `internal/memops/memops_barrier.go`,
      `internal/scenarios/harness_run.go`, `internal/scenarios/metric_keys.go`,
      `internal/scenarios/sim/sim_barrier_test.go`, `sim_rung_test.go`, `sim_test.go`.
    - `DailyLooseObjects` → the same files less `sim_test.go`; `DailyIndexEntries` → the same
      files as `MorningInitDuration` plus `internal/scenarios/sim/telemetry.go`.
    - `MaybeGC` → `internal/memops/memops.go`, `internal/memops/sqliteadapter/turn.go`,
      `internal/scenarios/harness_run.go`, `internal/scenarios/metric_keys.go`,
      `internal/turn/phases.go`, `internal/turn/turn.go`.
    - `GCDuration` → `internal/scenarios/harness_run.go`, `internal/turn/phases.go`,
      `internal/turn/turn.go`.
    - `LogCategoryBarrier`, `LogCategoryConsolidate` → `internal/memops/event_log.go`.
    - `StoreBackend` → `internal/scenarios/crash_matrix_test.go`, `harness.go`, `harness_run.go`,
      `harness_setup.go`, `metric_keys.go`, `sim/sim_barrier_test.go`, `sim/sim_rung_test.go`,
      `sim/sim_test.go`.
    - `LabelStoreBackend` → `internal/scenarios/harness_setup.go`, `metric_keys.go`,
      `sim/sim_test.go`; `BackendSpecificMetricKeys` → `internal/scenarios/metric_keys.go`,
      `sim/sim_test.go`.
  - `git grep -n 'var _ memops.MemoryOps' -- '*.go'` →
    `internal/memops/fileadapter/fileadapter.go:172`, `internal/memops/sqliteadapter/sqliteadapter.go:56`.
    After this package `sqliteadapter.Adapter` is the port's one implementation.
  - `git grep -n -P '^\t+(memops\.)?MemoryOps\s*$' -- '*.go' ':!internal/memops/fileadapter'` →
    `internal/memservice/service_test.go:30`, `internal/turn/chain_taskclass_test.go:22`,
    `internal/turn/pipeline_test.go:30`, `internal/turn/turn_test.go:1431`. These embed the
    interface; removing `MaybeGC` needs no change to them.
  - `git grep -n -E 'STORE_BACKEND|store-backend' -- justfile tools/test/stage-integration-test.sh`
    → `justfile:465`, `:494`, `:500`, `:531`, `:547`, `:559`, `:583`, `:591` (and the comment at
    `:462-464`); `tools/test/stage-integration-test.sh:5`, `:26`, `:61`, `:345-347`.
  - `git grep -n 'fileadapter' -- justfile` → `:276`, `:279`, `:404`, `:412`. This package deletes
    `:412` (the `bench-profile` example); `:276`, `:279` and `:404` are P5's.
  - `command grep -n -E 'func (TestDiffBaselineKeys|TestMetricKeyTagsMatchRegistry)\(|^var baselineNoiseKeys' internal/scenarios/sim/sim_test.go`
    → `:1280 var baselineNoiseKeys`, `:1375 TestDiffBaselineKeys`,
    `:1648 TestMetricKeyTagsMatchRegistry`. `just test` does not run the sim package's tests
    (`_test-body` filters `mempro/internal/scenarios/sim` out of `go test`).
- **Tests:** as the three entries' `**TEST:**` parts direct. No test is added; changed tests keep
  their behavior and oracle unless the entry states a new one:
  - `TestInitRefusesUnknownBackendSetting` becomes a table over `"git"` and one unknown name;
    fails on a selector that still accepts `"git"` or falls back to SQLite for an unknown name.
  - `TestInitWithoutBackendSettingCreatesGitStore` becomes
    `TestInitWithoutBackendSettingCreatesSQLiteStore`; fails on a default that names no backend.
  - The four `internal/turn/pipeline_test.go` ordering tests observe through the journal and the
    port; they fail on a pipeline that writes before journaling the response or truncates the
    journal before the commit lands.
  - `TestVerbRefusesUnreconcilableHome` fails on a verb that recreates or overwrites the database;
    `TestVersionSubcommandReportsUnreadableStamp` fails on a `version` that exits non-zero on an
    unreadable database.
  - `TestCrashPointCoverageGate` keeps its form and fails on any SQLite crash point left without
    a row.
  - `TestDiffBaselineKeys` (the design's "baseline-comparison table test") drops its
    label-mismatch rows (those built on `LabelStoreBackend` and `"another-backend"`) and its rows
    over removed keys; `TestMetricKeyTagsMatchRegistry` follows the removed daily-record field.
  - Deleted: every test the entries name as pinning the git mechanism or comparing two backends,
    `internal/memops/backend/crossbackend_test.go` and `internal/scenarios/sim/sim_barrier_test.go`
    included; and the git-evidence assertions under "Tests that open `backend.Default`".
  - Deleted here rather than in P2: `cmd/version_test.go` `TestUnversionedHomeIsAdoptedForward`.
    It pins the adopt-forward path P2 deletes, and under SQLite its setup cannot produce an
    unstamped store that the stamp accepts. No `sqliteadaptertest` hook replaces
    `fileadaptertest.RemoveHomeFormat`; if the working tree holds one (the hook P1 added to
    `sqliteadaptertest`), delete it.
  - `internal/turn/checkpoint_test.go`: `TestCheckpoint_ThreadCreateCommitsOnce`,
    `TestCheckpoint_CloseCommitsOnce` and `TestCheckpoint_CloseAndCreateCoalesceToOneCommit`
    count `store.turn-committed` event-log lines. `sqliteadapter`'s `finishCommit` writes that
    line once per commit, and `memopstest` `storeLines` reads it. The tests keep their
    expectation of exactly one per turn, and fail on a pipeline that commits a turn zero times or
    twice. `TestCheckpoint_SessionCloseBackstopIsNoOp` is deleted: `sqliteadapter`'s
    `Adapter.Checkpoint` only logs `store.checkpoint` and never commits a turn, so no
    implementation in the tree can fail it.
  - Test support in `sqliteadaptertest`: the unexported helpers `execRows` and `withDB` serve
    the hooks above. `CorruptTrackedIndex` and `CorruptSymbolIndex` insert a malformed row,
    because the tests' stores hold no row to overwrite. Each test that uses them asserts that it
    observes the corruption before the heal or warning it tests:
    - `internal/compose/compose_test.go` `TestComposeWorkingSet_CorruptIndexWarnsAndRendersThread`
      already does: its `workset.warning … thr_1` assertion fires only if the corrupt index was
      read.
    - `internal/scenarios/invariants_test.go` `TestVerifyIndexFresh_RebuildHealsDrift` gains a
      pre-heal assertion. After `CorruptSymbolIndex` and before `VerifyIndexFresh`, `h.Ops.CheckDerivedState`
      must return an error or a result with `!OK()`. It fails on a hook that corrupts nothing.
  - `crashScenarioCoverage`: the `fs.applyEvents.preIndex` row goes with its point, which only
    the deleted adapter registered.
- **Baseline check** (pending the user's approval of the re-record), after the re-record and
  before the done-line. The mock simulation is deterministic per seed, and
  `git show -s --format=%b 8c4d3c9` → "Parity gate: STORE_BACKEND=sqlite sim-fidelity at 1d and
  1w match the git baselines on every compared key". So only keys this package removes, and keys
  in `baselineNoiseKeys` at `7793199` (`git show 7793199:internal/scenarios/sim/sim_test.go`,
  from `:1280`), may differ. Run, for `D` in `1d` and `1w` and `S` in `counters` and `gauges`:
  `command diff <(git show 7793199:internal/scenarios/testdata/baselines/sim-$D.json | command jq -S .$S) <(command jq -S .$S internal/scenarios/testdata/baselines/sim-$D.json)`.
  `git show 7793199:internal/scenarios/testdata/baselines/sim-1d.json | command jq -r keys` →
  `counters`, `ended_at`, `gauges`, `histograms`, `labels`, `started_at`; the 1d counters hold
  `pressure_gc_runs`, a removed key, so the diff is non-empty and can fail. Every differing line
  names a removed key (for example `pressure_gc_runs`, `final_git_loose_objects`) or a
  `baselineNoiseKeys` key. Any other difference is a finding: report it and stop. The report
  carries the four diffs for the commit body.
- **Residual code search:**
  `git grep -n -i -E 'spine\.jsonl|history repository|history-repository|turn repository|turn-repository|git backend|git-backend|either (store )?backend|both backends|\.git-daily|quarantin|day-commit|day commit|autogit|go-git|folio|files\.jsonl|derived files' -- '*.go'`.
  At `7793199`, outside `internal/memops/fileadapter`, it returns 86 lines in 34 files (`cmd/index.go`
  7, `cmd/thread_test.go` 9, `internal/memops/memops_recovery.go` 11,
  `internal/scenarios/sim/sim_barrier_test.go` 7, `internal/verify/records.go` 2, …). After this
  package it returns `internal/dedup/identifier.go:6` (the go-git import, P4's) and nothing else.
- **Breakage this package leaves:** `just bench` with no arguments names the deleted package
  (P5 resolves it). `README.md` and `tools/test/recall-session.md` still describe `STORE_BACKEND`
  and the git backend (P10 resolves them). `go.mod` still requires `go-billy` (P4 resolves it).
- **Done-line:** `just test`,
  `just test-run ./internal/scenarios/sim 'TestDiffBaselineKeys|TestMetricKeyTagsMatchRegistry'`
  and `just DURATION=1d sim-fidelity` pass; the baseline check and the residual code search hold.

## P2 The format check keeps only its refusals

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** [SQLite backend](ACTIVE_DESIGN/code-delta/sqlite-backend.md).
- **Precondition:** P1 landed (`internal/memops/fileadapter/fileadapter_homeformat.go` implemented
  `StampHomeFormat`).
- **Scope:** `internal/memops/homeformat.go`, `homeformat_test.go`, `memops.go`;
  `internal/version/version.go`, `version_test.go`; `internal/memops/sqliteadapter/sqliteadapter.go`
  (`HomeFormat`, `archivePositionsFormat`, `StampHomeFormat`, `addArchivePositions`; at `:308`,
  `:337`, `:366` at `7793199`), `internal/memops/sqliteadapter/homeformat_test.go`;
  `internal/memops/sqliteadapter/sqliteadaptertest/` (`SetHomeFormat`); `cmd/main.go`
  (`openHome`, `checkHomeFormat`, the `home-format-migrated` log line, `:130` at `7793199`),
  `cmd/thread.go`, `cmd/version_test.go`.
- **Facts** (at `7793199`):
  - `git grep -l -E 'UnversionedHomeFormat|StampHomeFormat|StampFormat|MigratedFrom|homeFormatMigrations|ErrHomeFormatNoMigration|HomeFormatMigration' -- '*.go' ':!internal/memops/fileadapter'`
    → `cmd/main.go`, `cmd/thread.go`, `cmd/version_test.go`, `internal/memops/homeformat.go`,
    `internal/memops/homeformat_test.go`, `internal/memops/memops.go`,
    `internal/memops/sqliteadapter/homeformat_test.go`,
    `internal/memops/sqliteadapter/sqliteadapter.go`, `internal/version/version.go`,
    `internal/version/version_test.go`. After this package the same search returns nothing.
  - `command grep -n 'CurrentHomeFormat\s*=' internal/version/version.go` →
    `40:const CurrentHomeFormat = 5`. Its value is unchanged.
  - `git grep -n 'format4Store' -- '*.go'` → `internal/memops/sqliteadapter/homeformat_test.go:19`,
    `:23`, `:60`.
- **Tests,** as the entry's `**TEST:**` part directs:
  - Changed: `TestGateHomeFormat`. The unstamped rows become one row (no revision: zero decision,
    no error); the migration rows become two rows (older revision, with and without
    `allowNewer`, each `ErrHomeFormatOlder`). Fails on a gate that proceeds on an older store or
    refuses a store with no revision.
  - New: `TestGateHomeFormatOlderErrorNamesBothNumbers`; fails on a refusal that names neither
    revision.
  - New: `cmd/version_test.go` `TestGateRefusesOlderHome`; fails on an open that rewrites the
    stored revision.
  - New: `internal/memops/sqliteadapter/homeformat_test.go`
    `TestHomeFormatOfUnrecordedRevision`; fails on an adapter that reports a store with a NULL
    `home_format` as holding no store.
  - New: `cmd/version_test.go` `TestOpenOfNonStoreDirectoryWritesNothing`, over an empty
    directory and over one holding only an unrelated file; fails on an open that writes a
    `system.bootstrap` line or creates `logs/` before refusing.
  - Changed: `writeHomeFormat` calls `sqliteadaptertest.SetHomeFormat`; the three tests using it
    keep their expectations.
  - Deleted: `TestHomeFormatMigrationChainReachesCurrent`, `TestUnversionedHomeFormatIsPinned`,
    `TestStampHomeFormatAddsArchivePositions` (P1 deleted `TestUnversionedHomeIsAdoptedForward`).
    `TestHomeFormatOfUnfinishedInit` is kept as is.
- **Done-line:** `just test` passes, and the facts' first search returns nothing.

## P3 `mempro store days` and `mempro store dump`

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** [§4.1 CLI command surface](ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md). The
  output and ordering it implements are the "Reading history" paragraph of the
  [SQLite backend](ACTIVE_DESIGN/architecture-delta/sqlite-backend.md) ARCHITECTURE entry.
- **Precondition:** P2 landed (both edit `internal/memops/memops.go`; P2 removes the open path's
  stamp branch the new verbs must not take).
- **Scope:** new `cmd/store.go` and `cmd/store_test.go`; `internal/memops/memops.go`
  (`MemoryOps` gains `ListSealedDays` and `DumpRecords`); the port types `SealedDay`,
  `LifecycleEvent`, `StoreRecord` and the sentinel `ErrDayNotSealed` in `internal/memops` (the
  file is the coder's call); the `sqliteadapter` implementation (the file is the coder's call);
  `internal/memops/memopstest/contract.go` (case `SealedDaysAndDump`).
- **Facts:**
  - After P1, `git grep -n 'var _ memops.MemoryOps' -- '*.go'` →
    `internal/memops/sqliteadapter/sqliteadapter.go:56` alone: the one implementation to extend.
  - The four interface-embedding test types listed under P1's facts compile unchanged when
    methods are added.
  - `git grep -n -E 'Use: *"store' -- cmd` → no output: no `store` command exists
    (`git grep -n -E 'Use: *"thread' -- cmd` → `cmd/thread.go:22`, so the pattern matches a
    command that exists).
  - Helpers the entry names: `git grep -n -E 'func (openStore|exitClosed|runBuiltMempro|storeListing|DayIndexOf)\(' -- cmd internal/memops/memops_records.go`
    → `cmd/main.go:42 openStore`, `cmd/main.go:59 exitClosed`,
    `cmd/store_backend_test.go:28 runBuiltMempro`, `cmd/thread_test.go:134 storeListing`,
    `internal/memops/memops_records.go:19 DayIndexOf`.
- **Tests,** as the entry's `**TEST:**` part directs (all new):
  - `memopstest` case `SealedDaysAndDump`, run by `sqliteadapter`'s `TestPortContract`; fails on
    a dump that reads current rows for a past day or keeps a tombstoned key, or a day list out of
    order or missing its events.
  - `TestStoreDumpDiffsTwoDays`; fails on unordered output or a dump that prints derived or
    tracked-file rows.
  - `TestStoreDumpUnsealedDay`; fails on a verb that prints the current state for an unsealed
    day.
  - `TestStoreVerbsLeaveStoreUnchanged`; fails on a verb that reconciles, writes the format
    revision or logs.
- **One home per form.**
  - The directive key (the slash-separated path under `directives/`) is built in one place,
    `sqliteadapter`'s `directiveFiles`. `DumpRecords` and `sealDirectives` both read through it.
    A seal therefore reads every directive file before it writes, and inserts in sorted-path
    order. The rows a seal writes and their contents are unchanged; only their `hid` order
    within one seal may differ.
  - `cmd/thread.go` `thread show` opens the store through `cmd/store.go`'s `openStoreForRead`
    rather than repeating its read-open sequence inline.
  - `cmd/store_test.go` and `cmd/thread_test.go` share one helper for the store-listing diff
    loop, beside `storeListing`.
- **Done-line:** `just test` passes.

## P4 `ContentID` computes the git blob id itself; go-git leaves the module graph

- **Lifetime:** shipped. **Rating:** mechanical.
- **Design:** [§3.9.1 Persistent storage and retention](ACTIVE_DESIGN/code-delta/3-9-1-persistent-storage-and-retention.md).
- **Precondition:** P1 landed (the adapter's go-git imports are gone).
- **Scope:** `internal/dedup/identifier.go` `ContentID`: hex of `crypto/sha1` over
  `"blob " + decimal length + "\x00" + data`, replacing
  `plumbing.ComputeHash(plumbing.BlobObject, data).String()` and the go-git import. Then
  `just tidy-dependencies` (`go.mod`, `go.sum`).
- **Facts:**
  - After P1, `git grep -l 'go-git' -- '*.go'` → `internal/dedup/identifier.go`.
  - `git show 7793199:go.mod | command grep -n 'go-git'` →
    `7: github.com/go-git/go-billy/v5 v5.9.2`, `8: github.com/go-git/go-git/v5 v5.19.3`,
    `22: github.com/go-git/gcfg ... // indirect` (count 3).
- **Tests:** none (the entry's `**TEST:**` part). `internal/dedup/identifier_test.go`
  `TestContentID` pins the id against `git hash-object` output and passes unchanged.
- **Done-line:** `just test` and `just DURATION=1d sim-fidelity` pass;
  `command grep -c 'go-git' go.mod` prints `0`; P1's residual code search returns nothing.

## P5 The `bench` recipe and the race-detector notes name no deleted package

- **Lifetime:** persistent. **Rating:** mechanical.
- **Design:** none; the design's justfile list omits these sites. Text below. `bench` and
  `bench-profile` stay as general wrappers that take a package argument (`bench-profile` already
  has no default package). Port-level benchmarks are ROADMAP's ("Storage cost has no benchmark or
  regression check."), not this plan's.
- **Precondition:** P1 landed.
- **Facts:**
  - `git grep -n '^func Benchmark' -- '*.go' ':!internal/memops/fileadapter'` → no output: after
    P1 no benchmark is left in the tree, so `bench` keeps no default package.
  - `git grep -n 'fileadapter' -- justfile` (after P1) → `:276`, `:279`, `:404`.
- **Scope:** `justfile` only.
  - The comment block above `bench` and its header:

    ```
    # Defaults hit the recall hot path the #93 frontmatter cache accelerates —
    # warm cache.LoadAll should sit far below the uncached
    # LoadAllThreadFrontmatter baseline.
    #   just bench
    #   just bench ./internal/recall/scoring .
    #
    # Run benchmarks only (no unit tests); pkg/bench_re select the target.
    bench pkg='./internal/memops/fileadapter' bench_re='BenchmarkProposeRecall': build
    ```

    becomes

    ```
    # Run benchmarks only (no unit tests); pkg/bench_re select the target.
    bench pkg bench_re='.': build
    ```
  - In the `RACEPKGS` comment, delete the three lines from
    `#   internal/memops/fileadapter has real shared state but a 229s` through
    `#     the packages above under their concurrent tests.`, and
    `#   internal/turn, internal/memops/fileadapter/internal/store, internal/index,` becomes
    `#   internal/turn, internal/index,`.
- **Done-line:** `just test` passes, and `git grep -n 'fileadapter' -- justfile` prints nothing
  (at `7793199` it prints four lines).

## P6 Apply the SPEC delta

- **Lifetime:** persistent. **Rating:** mechanical.
- **Design:** every entry under [SPEC delta](ACTIVE_DESIGN/spec-delta/index.md).
- **Precondition:** P1 to P4 landed (the entries describe the code they leave).
- **Scope:** each target the entries' headings link, under `PROJECT_DOCS/SPEC/`. Replace each
  `**As it stands:**` block with its `**Becomes:**` block, verbatim. The fenced text is written
  relative to its target; a link `just docs-check-links` reports is rebased to resolve from the
  target and changed in no other way.
- **Pair check.** `just devpro-check-design-deltas-applied` prints one line per pair not landed,
  `<design leaf>:<line>: <state>: <target>`, then a summary, and exits 1 while any pair is
  pending; the ARCHITECTURE pairs stay pending until P7, so P6 reads the lines, not the exit.
  `just devpro-check-design-deltas-applied 2>&1 | command grep -E 'spec-delta/.*: (pending|drifted|conflicting):'`
  → at `7793199`, 20 lines (the first:
  `ACTIVE_DESIGN/spec-delta/2-data-model.md:3: pending: PROJECT_DOCS/SPEC/2-data-model/index.md`,
  paths absolute in the output).
- **Done-line:** `just docs-check-links` passes, and the pair-check pipeline prints no line.

## P7 Apply the ARCHITECTURE delta; ROADMAP ticket for store format migration

- **Lifetime:** persistent. **Rating:** mechanical.
- **Design:** every entry under [ARCHITECTURE delta](ACTIVE_DESIGN/architecture-delta/index.md).
- **Precondition:** P6 landed.
- **Scope:**
  - Each target the entries' headings link, under `PROJECT_DOCS/ARCHITECTURE/`, applied as P6
    states.
  - `git rm -r PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories`:
    its eight leaves are the targets of the eight entries that state the leaf is removed.
    `git ls-files <that directory>` → `commit-cadence.md`, `day-rollover.md`, `index.md`,
    `mechanism-names.md`, `observables.md`, `recovery-cases.md`, `repository-invariants.md`,
    `turn-transaction-and-journal.md`. Their inbound links are in
    `PROJECT_DOCS/ARCHITECTURE/entry-point.md` and `PROJECT_DOCS/ARCHITECTURE/mechanisms/index.md`
    (`git grep -l 'crash-recovery-and-the-turn-and-history-repositories' -- PROJECT_DOCS README.md tools`),
    which the "ARCHITECTURE entry point" and "Mechanisms" entries change.
  - `ROADMAP.md`, category `## Near-term`: a new ticket after the ticket
    `### Named §9.4 scenarios and churn tests are missing.` and before the `---` that closes the
    category. The "SQLite backend" entry's "Not built" item cites it by this title:

    ```markdown
    ### Store format migration and adoption.
    Not built: adopting a store written in an earlier format revision into the current format and
    into permanent history, as SPEC §9.1 and §4.5.8 (8) require. The format check refuses every
    older revision (ARCHITECTURE "SQLite backend", "Maintenance"), and dev and sim stores are
    recreated instead until CONVENTIONS "Pre-production: no transition scaffolding" declares the
    project ready for migrations. Required before release.
    ```
- **Residual check:** `git grep -n -i -E 'fileadapter|go-git|go-billy|internal/(store|autogit|recovery|derived|structcheck)([^A-Za-z_]|$)|git backend|both backends|either (store )?backend|history repository|turn repository|\.git-daily' -- PROJECT_DOCS/SPEC PROJECT_DOCS/ARCHITECTURE`.
  At `7793199` it returns 145 lines in 26 files; its `internal/(...)` part alone matches
  `.../crash-recovery-and-the-turn-and-history-repositories/mechanism-names.md` and
  `recurring-patterns/automatic-vs-model-controlled.md` (2 lines each). The report carries its
  output for the commit body. A remaining hit is a finding reported to the session, not edited.
- **Done-line:** `just devpro-check-design-deltas-applied` reports every pair landed (exit 0);
  `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap` pass.

## P8 THESIS and CONVENTIONS describe one store

- **Lifetime:** persistent. **Rating:** mechanical.
- **Pending the user's approval at plan approval:** the three THESIS rows. Not dispatched before
  then.
- **Design:** none; THESIS and CONVENTIONS changes are the plan's. Text below.
- **Precondition:** P1 to P4 landed (the rows describe the SQLite-only store and its inspection
  verbs).
- **Scope**, each line as it stands at `7793199` and its replacement:
  - `PROJECT_DOCS/entry-point.md` (THESIS), "The building blocks":
    - `:36` `| The memory store | Human-readable text files under version control | A database engine; or a mirror of the user's repository: the project's files and history stay in its own version control |`
      becomes
      `| The memory store | One embedded database file (SQLite), with day-grain history kept as insert-only rows | A database server or data platform; or a mirror of the user's repository: the project's files and history stay in its own version control |`
    - `:38` `| Indexes | Derived index files, rebuildable from the authoritative files | A search engine or a catalog service |`
      becomes
      `| Indexes | Derived index tables, rebuildable from the authoritative records | A search engine or a catalog service |`
    - `:47` `| The CLI | A subcommand tree for maintenance of the store | An interactive front end |`
      becomes
      `| The CLI | A subcommand tree for maintenance and inspection of the store | An interactive front end |`
  - `PROJECT_DOCS/CONVENTIONS/repo-state/pre-production-no-transition-scaffolding.md:3-4`
    "Replacing a mechanism before a release still writes a format migration when a stored format
    changes, so existing dev and sim memory stores keep opening." becomes "A stored format change
    writes no migration until this document declares the project ready for them; until then
    existing dev and sim stores are recreated, and the declaration restarts format numbering at 1."
  - `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/serialized-data-is-debuggable.md:9`:
    "`git diff` isolates the changed one" becomes "`diff` isolates the changed one".
  - `PROJECT_DOCS/CONVENTIONS/document-conventions.md:9`: "`[derived]` — regenerated from
    authoritative files; never hand-edited." becomes "`[derived]` — regenerated from
    authoritative records; never hand-edited."
  - `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/opencode-clone-referent-only.md:6-8`: the
    bullet `- **Open:** U11 — …`, through "(ARCHITECTURE "One inspection location")." is deleted.
    U11 closes as moot: nothing in the SQLite store quarantines files (P9 removes its ROADMAP
    ticket).
  - `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/match-the-data-model.md:3`: "Thread registry
    records, thread frontmatter, the symbol index, project metadata" becomes "Thread registry
    records, thread metadata, the symbol index, project metadata" ("Thread metadata" is the
    record the ARCHITECTURE "Thread record" entry names).
- **Check:** `git grep -n -F -e 'Human-readable text files under version control' -e 'Derived index files, rebuildable' -e 'subcommand tree for maintenance of the store |' -e 'still writes a format migration' -e '`git diff` isolates' -e 'regenerated from authoritative files' -e 'quarantines untracked files' -e 'thread frontmatter' -- PROJECT_DOCS/entry-point.md PROJECT_DOCS/CONVENTIONS`
  → at `7793199`, 8 lines, one per edited site; after this package, none.
- **Done-line:** `just docs-check-links` passes, and the check prints nothing.

## P9 ROADMAP and parked designs match the SQLite-only store

- **Lifetime:** persistent. **Rating:** expert (the restated tickets need a reading of the current
  code).
- **Design:** none; ROADMAP is the plan's. **Precondition:** P7 landed (it edits `ROADMAP.md`).
- Tickets are named by heading; line numbers in `ROADMAP.md` move with every insertion.
- **Scope:** `ROADMAP.md`, and five parked designs.
  - Removed — accomplished, moot, or describing only git-backend machinery:
    1. `### B27. Compare the store backends; decide whether the git backend retires.` —
       accomplished by this plan.
    2. `### U11 CONVENTIONS rule` — moot: nothing in the SQLite store quarantines files.
    3. `### Tracked-file content in the history repository.`
    4. `### \`digest.json\` is tracked in both repositories.`
    5. `### Wire the mid-day re-baseline arming trigger.` — a turn-repository knob.
    6. Any other ticket the executor finds, by the facts search below, whose whole subject is
       git-backend machinery; the report names each and why.
  - Parked designs, removed with `git rm`: `ROADMAP_DESIGNS/folio-deferred-shrink.md`,
    `ROADMAP_DESIGNS/crash-stability-implementation.md`, `ROADMAP_DESIGNS/dual-repo-barrier.md`,
    `ROADMAP_DESIGNS/recoverable-archival.md`, `ROADMAP_DESIGNS/recoverable-archival-review.md`;
    and, under `### Parked plans in ROADMAP_DESIGNS`, the list item for `folio-deferred-shrink.md`
    (the only one of the five that list names). `git grep -n -E 'folio-deferred-shrink|crash-stability-implementation|dual-repo-barrier|recoverable-archival' -- ':!ROADMAP_DESIGNS'`
    → `ROADMAP.md` (that list item) and `OPENCODE_RESEARCH/OPENCODE_INTEGRATION_OPTIONS.md:53`
    (a research record, left as it is).
  - Restated, text given:
    7. `### B26. No checkpoint is taken after a project is created.`: "(ARCHITECTURE "Turn
       transaction and journal", "Commit cadence".)" becomes "(ARCHITECTURE "SQLite backend".)"
       — P7 removed both cited leaves.
    8. `### \`Verify\` re-hashes every archived thread.`: delete the sentence "B27 compares
       `verify_ms` across the two backends."
  - Restated by the executor to what the current code does, each citation checked with
    `git grep`, the command and answer in the report; a ticket whose subject no longer holds is
    removed instead, and the report says why:
    9. `### No production trigger for consolidation.`: its citation of
       `internal/memops/fileadapter/fileadapter_recovery.go` goes. After P1,
       `git grep -n '\.Consolidate(' -- '*.go'` → `internal/memops/memopstest/contract.go:794`,
       `internal/scenarios/harness_run.go:862`.
    10. Far-horizon `### Memory consolidation.`: "git gc/repack" names what `Consolidate` did
        under git; the ARCHITECTURE "Memory consolidation" entry states what it does now (a WAL
        checkpoint).
    11. `### A8. Resume and recovery.`, `### A11b. Whole-thread reads grow with thread length.`,
        `### B13. \`mempro init\` refuses an existing store directory.`,
        `### B14. Rune-safe truncation of thread descriptions and summaries.`,
        `### Anchor projection can emit an anchor \`mempro verify\` rejects.` and
        `### Closing summaries are not length-bounded before they are written.`: each names
        `spine.jsonl`, a `store.*` function, `FileAdapter`, quarantine or the day-commit. The day
        seal's record checks are in `internal/memops/sqliteadapter/seal.go`
        (`command grep -n 'verify.Check' internal/memops/sqliteadapter/seal.go` →
        `:259 verify.CheckProjectMeta`, `:261 verify.CheckSpine`).
    12. `### "Six-month" phrasings in Go comments.`: the list names two `fileadapter`
        directories that P1 deletes.
    13. `### The sim never resolves a project.`:
        `git grep -n 'SaveProjectMeta' -- internal/scenarios/harness_setup.go` → no output; the
        citation is already stale.
    14. `### Event-log rotation.`: both citations are `fileadapter` files.
- **Facts search:** `git grep -n -i -E 'fileadapter|store\.[A-Z]|turn repository|turn-repository|history repository|history-repository|day-commit|day commit|quarantin|loose object|gitignore|repack|spine\.jsonl|git backend|both backends|two backends|B27|autogit' -- ROADMAP.md`
  → 36 lines at `7793199`.
- **Done-line:** `just roadmap-check` and `just devpro-check-roadmap` pass; the facts search
  returns only lines the report accounts for, each named with the reason it stays.

## P10 README and the recall-session guide describe one backend

- **Lifetime:** persistent. **Rating:** expert. **Agent:** `devpro:tech-writer`.
- **Design:** the *Documentation, for the plan* list in
  [§8.2.2 mempro settings](ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md),
  read against the code P1 to P5 leave.
- **Precondition:** P1 to P5 landed.
- **Scope:** `README.md` and `tools/test/recall-session.md`. The design's list, plus:
  - `README.md` gains `mempro store days` and `mempro store dump` under "Other Commands", as
    SPEC §4.1 states them.
  - `README.md:315` (at `7793199`), `just bench                # recall hot-path benchmarks (pkg
    and bench_re arguments)`, describes `just bench <pkg> [bench_re]`: benchmarks of the named
    package, which P5 made required.
- **Search:** `command grep -n -i -E 'git backend|either (store )?backend|STORE_BACKEND|\.git-daily|go-git|go-billy|fileadapter|Crash recovery and the turn|"git"` \(the default\)|backend it was created|names the other backend' README.md tools/test/recall-session.md`
  → at `7793199`: `README.md:219`, `:220`, `:221`, `:263`, `:375`, `:377`, `:379`, `:411`,
  `:419`, `:428`, `:430`, `:436`, `:459`, `:460`; `tools/test/recall-session.md:37`, `:168`,
  `:169`.
- **Done-line:** `just docs-check-links` passes, and the search prints nothing.

## P11 Version 0.2.12

- **Lifetime:** shipped. **Rating:** mechanical.
- **Precondition:** P1 to P5 landed.
- **Scope:** `internal/version/version.go:29`, `const Substrate = "0.2.11"` → `"0.2.12"`.
  `git grep -n '0\.2\.11' -- ':!ROADMAP_DESIGNS'` → `internal/version/version.go:29` alone.
- **Done-line:** `just test` passes, and
  `git grep -n '0\.2\.11' -- ':!ROADMAP_DESIGNS' ':!ACTIVE_PLAN.md'` prints nothing (this plan
  quotes the old value).

## P12 Live recall session on the SQLite-only build (end-to-end acceptance)

- **Lifetime:** persistent. **Rating:** expert. **Driven by:** the main session, through tmux. No
  agent is dispatched: dispatched agents lack the tmux tools.
- **Precondition:**
  - P1 to P11 landed.
  - The chat endpoint (`MEMPRO_LIVE_URL`, reaper) is reachable and lists the chat model; the
    embedding endpoint (`MEMPRO_LIVE_EMBEDDING_URL`, imp, provider
    `MEMPRO_LIVE_EMBEDDING_PROVIDER=imp`) is reachable and lists `Qwen3-Embedding-8B`. The
    staging preflight checks both; nothing else probes them.
  - The staging script's default `OPENCODE_MEMPRO_BIN` is executable (it is the opencode v2.6.6
    embed build the host side follows); the staging preflight checks it.
- **Steps:**
  1. Drive [tools/test/recall-session.md](tools/test/recall-session.md) end to end, as P10 left
     it. No `STORE_BACKEND` is set anywhere.
  2. Before the guide's step 1.2, confirm that
     `.devpro-temp/recall-test/user-home/.config/mempro/config.toml` holds no `[store]` block and
     an `[embedding] model` of `imp/Qwen3-Embedding-8B`. After step 1.6's
     `session-wait-ready --run 1` passes, confirm that `.devpro-temp/recall-test/mempro-home/`
     holds `mempro.db` and none of `.git`, `.git-daily` or `spine.jsonl`, and that the session
     log's `recall.embed-ready` line reads `model=imp/Qwen3-Embedding-8B`. Otherwise stop: a
     setup failure.
  3. `just session-grade-recall recall-test`.
- **Never** read `~/.api_keys/*` or print a key; the staging recipe reads the key files itself.
- **Stop:** a failing grade criterion stops the plan; report it to the user with the grade's
  failing lines.
- **Done-line:** `just session-grade-recall recall-test` exits 0. The commit carries the status
  row alone; its body records the grade's PASS line, the chat and embedding models and the
  `mempro version` line.

## P13 Post-plan review

- **Lifetime:** persistent. **Rating:** expert.
- **Steps, before the reviewers start:** run `just DURATION=1d sim-fidelity`; a failure is a
  finding of this review
  ([Sim harness gates](PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)).
- **Scope:** the post-plan reviewers review the diff `7793199..HEAD`, given the project documents
  and the design, not this plan:
  - `devpro:go-coder`: `cmd/`, `internal/`, `go.mod`;
  - `devpro:shell-dsl-coder`: the `justfile` and `tools/test/stage-integration-test.sh` changes;
  - `devpro:architect`: structure, and the project documents' claims about the code;
  - `devpro:tech-writer`: `README.md`, `tools/test/recall-session.md`;
  - `devpro:prompt-engineer`: the project documents (THESIS, SPEC, ARCHITECTURE, CONVENTIONS) and
    `ROADMAP.md`.

  Each reviewer writes a review in `.devpro-temp/`. The session merges them into
  `ACTIVE_PLAN_REVIEW.md`.
- **Done-line:** `ACTIVE_PLAN_REVIEW.md` exists, and `just docs-check-links` passes.

## Post-plan burndown

### P14 Post-plan burndown: draft the items

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
