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

The items below are drafted from [ACTIVE_PLAN_REVIEW.md](ACTIVE_PLAN_REVIEW.md), one package per
root-cause group (R1 to R10), except where noted. The review's "Settled, not burndown" items and
its "Outside this plan" item have no package. Facts are stated at HEAD `0f90cb3`. Line numbers
are HEAD's. Where an earlier package in the sequence has edited a file, find the site by the
symbol or text the package names, not by its line number.

**Burndown rules,** beside "Every package":
- The semver PATCH moved in P11 and does not move again in this plan
  ([Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md):
  once per plan).
- A package whose scope includes `ROADMAP.md` or `README.md` starts only once
  `git diff --quiet -- <that file>` exits 0, so its closing commit carries only its own work.
- These packages edit leaves that `ACTIVE_DESIGN/` entries target. After P15,
  `just devpro-check-design-deltas-applied` reports those pairs as drifted. That check is P7's, and
  no burndown done-line runs it.

**Sequence.** The Go packages run one at a time, in this order: P15, P16, P17, P18, P19, P20 and
P26 (P26's done-line builds). The document packages run one at a time, in this order: P21, P22,
P23 and P25. P21 starts after P15, P16, P17 and P18 have landed. P27 starts after P20 has
landed. P24 has no order constraint. A document package may run while a Go package runs.

### P14 Post-plan burndown: draft the items

- **Lifetime:** persistent. **Rating:** expert.
- **Work:** the items below, drafted by `devpro:architect` from `ACTIVE_PLAN_REVIEW.md`, then one
  `devpro:prompt-engineer` usability review over them together and its revision.
- **Done-line:** `just devpro-check-plan` reports no problems.

### P15 `store dump` reads one snapshot (R1)

- **Lifetime:** shipped. **Rating:** expert.
- **Requirement:** SPEC §4.1: without `--day`, `store dump` prints "the records as of the last
  commit point", and it is safe to run while the memory service runs.
- **Defect:** `DumpRecords` runs one query per record kind through `Adapter.read`, which runs on
  the bare `*sql.DB` when no turn transaction is open:
  `command sed -n 123,130p internal/memops/sqliteadapter/sqliteadapter.go` →
  `if a.tx != nil { return fn(a.tx) }` … `return fn(db)`. Each query takes its own snapshot, so a
  turn that commits between two kinds produces a dump that mixes two commit points.
- **Scope:**
  - `internal/memops/sqliteadapter/history.go` `DumpRecords`: when no turn transaction is open, run
    every kind's query inside one read-only transaction (`BeginTx` with `ReadOnly: true`), rolled
    back at the end. The driver accepts this: `modernc.org/sqlite v1.64.0` (`go.mod:8`),
    `tx.go` `newTx`, issues a plain deferred `begin` for a read-only transaction
    (`if !opts.ReadOnly && c.beginMode != "" { sql = "begin " + c.beginMode }`), and under WAL its
    first read fixes the snapshot. Under an open turn transaction it keeps reading on that transaction. The
    directive files are read from disk and stay outside the snapshot.
  - The new test below, in a new file `internal/memops/sqliteadapter/history_test.go`
    (package `sqliteadapter_test`).
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`, "Reading history", the
    `DumpRecords` bullet: after "Given no day, it reads the current-state tables and the
    `directives/` files." add "The current-state tables are read in one read transaction, so the
    records are one commit point's; the directive files are outside it."
- **Facts:**
  - `git grep -n 'func (a \*Adapter) DumpRecords' -- internal/memops/sqliteadapter` →
    `history.go:102`.
  - `git grep -n -E 'func (Open|Reopen)\(' -- internal/memops/memopstest/memopstest.go` →
    `:20 func Open(t testing.TB, name string) (memops.MemoryOps, string)`, which returns the
    store directory the second adapter opens.
  - `RecordRecallFire` writes the registry record and the thread metadata in one write
    (`command sed -n 305,327p internal/memops/sqliteadapter/threads.go`: `putRecord`, then
    `putMeta`, inside one `a.write`).
- **Tests:**
  - New: `TestDumpRecordsIsOneSnapshot`. Behavior: SPEC §4.1, a current-state dump is the records
    as of one commit point. Tier: adapter integration test, because it needs a second connection to
    the same database file. Setup: real SQLite. `memopstest.Open` creates the store, and
    `memopstest.SeedThread` writes one thread. The test calls `DumpRecords(ctx, nil, yield)`. On
    the first `thread` record, `yield` calls `RecordRecallFire` for that thread through a second
    adapter, `sqliteadapter.New(dir, backend.SQLite)`, and the dump continues. Oracle: the
    registry record and the thread metadata are written together, so in one snapshot the dumped
    `thread` record's `recall_fires` equals the dumped `thread-meta` record's. Fails on the HEAD
    implementation: the `thread` record shows 0 and the `thread-meta` record shows 1.
  - Observe the failure before the `DumpRecords` edit:
    `just test-run ./internal/memops/sqliteadapter TestDumpRecordsIsOneSnapshot` fails, and its
    message names the two counts.
- **Done-line:** `just test` and `just docs-check-links` pass.

### P16 A deleted directive leaves day history; archive entries dump in snake_case (R2, and R3's archive-entry item)

- **Lifetime:** shipped. **Rating:** expert.
- **Requirement:** SPEC §4.1: `store dump --day` prints the records "as they stood after that UTC
  day's seal". A directive file deleted before that seal is not among them.
- **Settled:** recording deletions changes the schema. The change bumps the store format and
  carries no migration; existing dev and sim stores are recreated (SPEC §4.1, CONVENTIONS
  [Pre-production](PROJECT_DOCS/CONVENTIONS/repo-state/pre-production-no-transition-scaffolding.md)).
  The review's R3 item on archive-entry key casing also changes the stored format, so it lands
  here, under the same bump.
- **Scope:**
  - `internal/memops/sqliteadapter/internal/schema/schema.sql` `directive_history`
    (`:299-305`): add `tombstone INTEGER NOT NULL DEFAULT 0`, and make `content` nullable, as the
    other history tables make `record`. Update the table's comment (`:297-298`) to describe the
    tombstone.
  - `internal/memops/sqliteadapter/seal.go` `sealDirectives` (`:263`). It keeps the insert for a
    changed file. It also inserts a tombstone row for each path whose latest `directive_history`
    row is not a tombstone and that `directiveFiles` no longer lists. A file that reappears after
    a tombstone is inserted again.
  - `internal/memops/sqliteadapter/history.go`, the directive `past` query (`:93-94`): skip a path
    whose latest row is a tombstone, as the other kinds' `past` queries do (`tombstone = 0`).
  - `internal/memops/memops_archive.go` `ArchiveEntry`: json tags `thr_id`, `archived_at`,
    `spine_summary`, `anchors`, `project`, `recovered_at`.
  - `internal/version/version.go:33` `const CurrentHomeFormat = 5` → `6`.
  - `internal/memops/memopstest/contract.go` `sealedDaysAndDump` (`:746`), as the test entry below
    directs.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`. Seal step 4's bullet "insert the bytes
    of each directive file that differs from its latest history row;" gains "and a tombstone for
    each directive whose file is gone". In "Reading history", "and the latest `directive_history`
    row at or before N" becomes "and the latest `directive_history` row at or before N, omitting a
    path whose latest row is a tombstone".
- **Facts:**
  - `command sed -n 299,305p internal/memops/sqliteadapter/internal/schema/schema.sql | command grep -c tombstone`
    → `0`: `directive_history` has no tombstone column.
  - `git grep -n 'CurrentHomeFormat' -- '*_test.go'`: every test reads the constant, and none
    spells `5`.
  - `git grep -n -E '"(ThrID|ArchivedAt|RecoveredAt|SpineSummary)"' -- . ':!ACTIVE_*'` → no
    output: nothing parses the Go field names.
  - `just DURATION=1d sim-fidelity` compares `store_bytes_final`, a `baselineNoiseKeys` key
    (`command grep -n 'MetricStoreBytesFinal' internal/scenarios/sim/sim_test.go` → `:1267`).
    The schema change may move that value and no other.
- **Tests:**
  - Changed: memopstest case `SealedDaysAndDump`, run by `sqliteadapter`'s `TestPortContract`.
    Behavior: SPEC §4.1, a dated dump holds the records as they stood after that day's seal. Tier:
    contract (port-level integration). Setup: real store. The case keeps the store directory
    `Open` returns. On day 1, before the first seal, it writes the user directive file
    (`filepath.Join(directive.Dir(dir), directive.UserFile)`). On day 2, before the second seal,
    it deletes the file. Oracle: the content the case wrote, and the day it deleted the file. The
    day-1 dump holds a `directive` record keyed `directive.UserFile` with that content. The day-2
    dump and the current dump hold no such key. `dumpOf` keeps leaving directives out, and the
    case reads the directive key in its own yield. Fails on a seal that records no deletion: the
    day-2 dump still holds the file.
  - Same case: the archived thread's dumped `archive-entry` record, decoded as a JSON object, has
    a `thr_id` member equal to the archived thread's id. `store dump` prints this record to users,
    so its key form is output. Fails on an `ArchiveEntry` with no json tags.
  - Observe both failures before the schema, seal and `ArchiveEntry` tag edits:
    `just test-run ./internal/memops/sqliteadapter 'TestPortContract/SealedDaysAndDump'` fails.
- **Done-line:** `just test`, `just DURATION=1d sim-fidelity` and `just docs-check-links` pass.

### P17 Git-era residue leaves code, help text, output and names (R3, and R6's Go comment)

- **Lifetime:** shipped. **Rating:** expert (comment rewording).
- **Rule:** comments and help describe the SQLite store in record terms (registry record, thread
  metadata, project metadata, project digest, symbol index record, turn journal), never in file or
  git terms. Each rewrite says what the code does now; where nothing true is left to say, the
  comment is deleted.
- **Scope**, by item; line numbers at `0f90cb3`:
  - **Help text and output** (exact text):
    - `cmd/archive.go:55-59` `archiveRecoverCmd.Long` becomes "Restore an archived topic from
      permanent history, verify it against its archive entry's integrity hash, and re-add it to the
      thread registry as wip. The archive entry is retained as a breadcrumb (its restore instant
      set).
      Fails without recovering if the integrity check does not match." The comments at `:33-35`
      and `:65-67` become: "Reconcile first, so a torn turn is rolled back before the store is
      read."
    - `cmd/store.go:40`, `cmd/store.go:82` and `cmd/thread.go:30`: "A read: it never reconciles,
      stamps the format or writes the event log," becomes "A read: it never reconciles or writes
      the event log,". `cmd/thread_test.go:126` changes to match.
    - `internal/verify/records.go:51`: the message becomes
      `"missing project metadata for %s; using default display_name"`; the comment at `:49` says
      "missing project metadata". `git grep -n 'missing meta.json' -- '*_test.go'` → no output.
    - `cmd/version.go`: the row label `"home stamp"` (`:42`) becomes `"on disk"`. It cannot be
      `"home format"`, which `version.Long()` already prints for the binary
      (`internal/version/version.go:139`). The `Long` text (`:19`) says "the format revision
      recorded there". The comment at `:40-41` and the function `homeStampLabel` (`:48-50`, renamed
      `storeFormatLabel`) say "format revision". `internal/version/home.go:22` says "format
      revision".
  - **Port surface** (`internal/memops`):
    - Delete `ErrProjectNotFound` (`memops_model.go:290-292`). `git grep -n ErrProjectNotFound -- '*.go'`
      → its own definition alone.
    - Rename `ErrThreadFileNotFound` to `ErrThreadNotStored`, with the text
      `"store: thread not stored"`. Reference search:
      `git grep -l 'ErrThreadFileNotFound' -- '*.go'` → `internal/memops/memops.go`,
      `internal/memops/memops_model.go`, `internal/memops/sqliteadapter/threads.go`,
      `internal/scenarios/invariants.go`, `internal/turn/engage.go`, `internal/turn/turn_test.go`.
      `git grep -n 'thread file not found' -- . ':!ACTIVE_*'` → the definition alone.
    - Delete the 22 `yaml:"…"` struct tags: `git grep -c 'yaml:"' -- '*.go'` →
      `internal/memops/memops_model.go:22`; `git grep -n -i yaml -- go.mod` → no output.
    - `RecoveryReport.ClearedOp` goes. The edits:
      - In `internal/memops/memops_recovery.go`, delete `ClearedOpTurn` (`:24-27`) and the
        `ClearedOp` field with its comment (`:44-47`).
      - `Quiet` (`:75`), which reads `return r.ClearedOp == "" &&`, becomes
        `return r.ClearedTurn == "" &&`.
      - `ClearedTurn`'s comment (`:48`) becomes: "the turn id the in-flight journal's first
        record named, or "" when no journal was in flight or its first record named none".
      - `internal/memops/sqliteadapter/turn.go:232`,
        `rep.ClearedOp, rep.ClearedTurn = memops.ClearedOpTurn, owner`, becomes
        `rep.ClearedTurn = owner`.

      `git grep -n -E 'ClearedOp|ClearedTurn' -- '*.go'` → those lines alone; nothing outside
      `Quiet` reads either field.

      **Behavior is unchanged, settled from the code.** `Reconcile` (`turn.go:221-243`) clears a
      journal when `len(records) > 0 || torn > 0`. It sets `owner` to `records[0].Turn` when there
      are records. So it clears a journal with no owning turn (`owner == ""`) in two cases, and in
      both `Quiet` stays false without `ClearedOp`:
      1. Only torn lines: `torn > 0`, so `TornJournalRecords > 0`.
      2. Well-formed records whose first names no turn. `opstate.ScanJournal`
         (`internal/opstate/journal.go:185-195`) accepts any line that unmarshals, `{}` included.
         Then `owner == ""` takes the `preserveJournal` branch (`turn.go:233-234`), which sets
         `PreservedContentPath` for records (`turn.go:276-280`).

      When `owner != ""`, `ClearedTurn` is non-empty.
    - Port docs in `memops.go`:
      - `Checkpoint` (`:320-325`): `internal/memservice/service.go` calls it at a clean stop;
        under a store that commits every write it records nothing.
      - `Consolidate` (`:333-343`): optional store maintenance (the adapter runs a WAL checkpoint);
        drop "keeps the store's on-disk footprint bounded".
      - `MaybeDayBarrier` (`:356-358`): a failed seal leaves nothing, and the next poll runs it
        again.
      - `Reconcile` (`:385`): drop "repairs archival residue".
      - `:424`: names the renamed error.
    - `memops_barrier.go:17` (`DaysSealed`): a poll seals at most one day. `:25-26` become "whole
      seal wall time" and "history-copy portion".
    - Port type docs in record terms: `memops_model.go:116`, `:156-161`, `:230`, `:248`, `:265`;
      `memops_types.go:35-38`, `:71`, `:439`, `:595`, `:612` (example `"project prj_3"`), and the
      `Drift.Path` doc ("absolute path to the derived file"; the adapter emits `<db>#symbols`). On
      `RetentionClass` and `Delta.Retention`, state what `sqliteadapter` does with the field (read
      `EmitDelta`, `internal/memops/sqliteadapter/threads.go:480`).
  - **Event-log vocabulary:**
    - `internal/memops/sqliteadapter/turn.go:256`: drop the `"completed=-"` field from the
      `store.reconciled` line. `git grep -n 'completed=' -- '*.go'` → that line alone; no test
      reads it.
    - `internal/scenarios/harness_run.go:757-758`: drop the `archive.recovered-record` clause.
      Nothing emits that line: `git grep -n 'recovered-record' -- '*.go'` → `harness_run.go:758`
      alone. The comment at `:745-746` changes to match.
    - `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md`:
      - `:34`: drop `` `recovered-record`, ``;
      - `:36`: drop `` , `completed=day-seal\|archival\|-` ``;
      - `:37`: drop `` `prune-skip`, ``;
      - `:42`: "the day rollover tags it `project/<id>/created`" becomes "the day rollover
        records it as a project created".
      `git grep -n -E 'prune-skip' -- '*.go'` → no output.
  - **Names:**
    - Crash point `turn.betweenCanonicalRenames` becomes `turn.betweenCanonicalWrites`, and
      `cpBetweenCanonicalRenames` becomes `cpBetweenCanonicalWrites`. The crash-matrix subtests
      `betweenRenames.k1`-`k3` become `betweenWrites.k1`-`k3`.
      `git grep -n -i -E 'BetweenCanonicalRenames|betweenRenames' -- '*.go'` →
      `internal/turn/turn.go:28`, `:34`; `internal/turn/engage.go:214`, `:227`, `:238`;
      `internal/scenarios/crash_matrix_test.go:46`, `:89`, `:147`, `:168`, `:186`, `:187`, `:188`;
      `internal/scenarios/restart.go:31`.
    - Metric `MetricGCRepackMs` / `"gc_repack_ms"` becomes `MetricConsolidateMs` /
      `"consolidate_ms"`. `git grep -n -E 'gc_repack_ms|MetricGCRepackMs' -- . ':!ACTIVE_*'` →
      `internal/scenarios/harness_run.go:838`, `internal/scenarios/metric_keys.go:49`, `:51`,
      `internal/scenarios/sim/sim_test.go:1266`,
      `internal/scenarios/testdata/baselines/sim-1w.json:42`. The baseline key is renamed with the
      edit tool, and its value is unchanged. This is not a re-record.
    - `turn.ErrMarkerRetained` (`internal/turn/turn.go:447-454`, text "turn recovery marker
      retained") becomes `ErrJournalRetained`, text "turn journal retained".
      `memops.ErrConflictingMarker` (`memops_recovery.go:12-22`, text "conflicting in-flight
      marker") becomes `ErrJournalConflict`, text "conflicting in-flight turn journal".
      `git grep -l -E 'ErrMarkerRetained|ErrConflictingMarker' -- '*.go'` →
      `internal/memops/memops.go`, `internal/memops/memops_recovery.go`,
      `internal/memops/sqliteadapter/turn.go`, `internal/memservice/service.go`,
      `internal/turn/phases.go`, `internal/turn/turn.go`. `git grep -n -E 'marker retained|conflicting in-flight marker' -- . ':!ACTIVE_*' ':!*.go'`
      → no output: no other program reads the text. The test
      `TestPipeline_CommitFailureLeavesMarkerThenRecovers`
      (`internal/turn/pipeline_test.go:202`) becomes `TestPipeline_CommitFailureLeavesJournalThenRecovers`.
  - **`eventlog.DayLogRel`** (`internal/eventlog/eventlog.go:86-93`) is deleted. Its two callers,
    `internal/memops/memopstest/contract.go:925` and `internal/memops/sqliteadapter/turn_test.go:114`,
    build the day log's path from SPEC §2.8's name instead:
    `filepath.Join(eventlog.Dir(dir), at.Format("2006-01-02")+".log")`.
    `git grep -n 'DayLogRel' -- '*.go'` → those three sites. P16 edits `contract.go` first, so
    find the call by `DayLogRel`, not by line.
  - **Comments**, each rewritten as the rule above directs:
    - `cmd/init.go:39-42`: a pointer to `checkHomeFormat`.
    - `cmd/main.go`: `openHome` (`:79-83`) names the other open paths (`init`,
      `openStoreForRead`). `reconciledOps` (`:144-150`) lists `store days` and `store dump` with
      `version` and `thread show`.
    - `cmd/verify.go:33` ("marker-gated rollback").
    - `cmd/reconcile_test.go:26` ("cell 6").
    - `internal/turn/turn.go:386-389`: "defeating recovery's journal-turn == last-committed-turn
      equality, so an uncommitted journal would be truncated as redundant".
    - `internal/scenarios/harness.go:62`, `:278-280` ("drives h.Ops.Consolidate and records its
      cost (consolidate_ms)"); `internal/scenarios/sim/workload.go:1503`;
      `internal/scenarios/harness_run.go:132`, `:935` ("tree hash" → "integrity hash");
      `internal/scenarios/metric_keys.go:32-33`; `internal/scenarios/invariants.go:126`;
      `internal/scenarios/scenarios_test.go:58`, `:680`.
    - `internal/recall/measure/measure.go:431`; `veccache.go:24`, `:37-38`, `:51`; `treecache.go:14`,
      `:19` ("gitignored" → "operational, never authoritative"; drop the git clauses).
    - `internal/recall/exact/exact.go:54`, `:70`, `:76-81`, `:112`; `exact_test.go:174`;
      `internal/recall/scoring/scoring.go:140`; `internal/index/symbols.go:8`, `:35`;
      `internal/turn/chain.go:102`, `engage.go:544`, `excerpt.go:23`, `closure.go:259`,
      `staging_test.go:166`, `ownership_test.go:212`; `internal/memops/memops_recall.go:13`;
      `internal/opstate/journal.go:108-110`; `internal/memservice/service.go:484`.
    - `internal/crashpoint/crashpoint.go:29`, `:71`: the example names a registered point instead
      of the deleted `store.WriteFileAtomic`.
    - `internal/memops/sqliteadapter/sqliteadapter.go:217` ("stamped at").
    - `internal/version/version.go:16-18`: its importers are `cmd`, `internal/eventlog` and
      `internal/memops/sqliteadapter`, not `internal/memops` (R6):
      `git grep -l '"mempro/internal/version"' -- '*.go' ':!*_test.go'` → `cmd/main.go`,
      `cmd/store.go`, `cmd/version.go`, `internal/eventlog/bootstrap.go`,
      `internal/memops/sqliteadapter/sqliteadapter.go`. ":17 lets the substrate stamp a version"
      becomes "lets the store record its format revision".
  - **Accepted, comment-only, beside the listed sites:**
    - the `internal/turn/engage.go` `updateExistingThread` comment, rewritten to match its code;
    - `internal/scenarios/invariants.go` "has no thread file" → "has no thread metadata";
    - the `ErrJournalConflict` doc drops "the exact phrase the refusal messages already carried";
    - the `ErrJournalRetained` doc drops "the op=turn signal";
    - the `ThreadMeta` doc drops its YAML/frontmatter paragraphs, together with the tags;
    - the `internal/crashpoint/crashpoint.go` torn-write comment names
      `sqliteadapter.JournalTurn.preAppend`, a registered point
      (`internal/memops/sqliteadapter/turn.go:24`);
    - the `internal/scenarios/harness_run.go` `foldEventLines` comment names `archive.archived`
      and `archive.recovered`.
  - **Also in scope** (git-era text the list above missed; the removal is complete):
    - `cmd/archive.go` `archiveCmd.Long` (`:20-23`, "recoverable git-based archive", "git deletion
      commits", `archive/index.jsonl`). It becomes: "Operate on mempro's recoverable archive
      (SPEC §3.8). Retired topics drained from the thread registry are kept in permanent history,
      each with an archive entry. 'list' shows the entries; 'recover' restores a topic to the
      thread registry as wip."
    - `cmd/archive.go` `archiveRecoverCmd.Short` (`:53`): "restore an archived topic to the
      spine" becomes "restore an archived topic to the thread registry".
    - `internal/turn/turn.go` `releaseAbortedTurn` comment (`:421-426`): the span from "The event
      log is dirty on every turn" through "exactly as recovery's cell-3/logs carve-out treats it."
      becomes, in substance: "ReleaseTurn disarms the turn and truncates its journal; a
      transaction already holding writes is committed as CommitTurn commits it." The
      commit-per-error account goes with it.
    - `internal/recall/exact/exact.go`:
      - `:106`, `GrepThreads` doc: drop the "mirroring store.LoadAllThreadFrontmatter's …"
        clause and keep "tolerate-and-continue".
      - `:55`, `metaTurnNumber`: "§ AppendThreadTurn rejects <= 0" names a function that no
        longer exists. It becomes: the adapter's `putThread` refuses a turn number `<= 0` for an
        excerpt (`internal/memops/sqliteadapter/threads.go:70-73`).
    - `internal/memops/memops.go` `EngageThread` doc (`:90-95`). `sqliteadapter.EngageThread`
      (`threads.go:46-59`) refuses with `ErrThreadNotFound` when no registry record exists, and
      otherwise upserts `w.Meta`, the excerpt and the registry record (`putThread`). The
      application does handle missing thread metadata: `internal/turn/engage.go`
      `updateExistingThread` builds it from the registry record on `ErrThreadNotStored`. The doc
      states those two facts and drops the "drift state" paragraph.
    - Search:
      `git grep -n -E 'markerless|cell-3|LoadAllThreadFrontmatter|AppendThreadTurn|git-based archive|deletion commits|topic to the spine|materializes the thread from w\.Meta' -- '*.go'`
      → 9 lines in the working tree P17 returned: `cmd/archive.go:20`, `:22`, `:23`, `:53`;
      `internal/memops/memops.go:92`; `internal/turn/turn.go:424`, `:425`;
      `internal/recall/exact/exact.go:55`, `:106`. After this package it prints nothing.
  - **Out of scope:** the order of `consolidate_ms` among the keys in `sim-1w.json`. Key order
    carries no meaning, and the next re-record sorts it. The `session.warning` text in
    `event-log-format.md` ("recovery marker") is P21's.
- **Residual search:**
  `git grep -n -i -E 'file adapter|gitignored|parses or writes git|no git, no paths|HEADTURN|cell-5|cell 6|\.git footprint|store\.WriteFileAtomic|turns/<n>\.md|thread\.md|symbols\.jsonl|meta\.json|digest\.json|B0→B6|B2 portion|stamp-repair|stamps the format|format stamp|unstamped entry|substrate gc|marker-gated|op=turn marker|marker-set|git deletion|tree hash|Nothing in production calls|repairs archival|completes the interrupted|one barrier each|frontmatter history|thread.s frontmatter|home stamp|gc_repack|GCRepack|BetweenCanonicalRenames|betweenRenames|MarkerRetained|ConflictingMarker|ErrProjectNotFound|ErrThreadFileNotFound|ClearedOp|DayLogRel|recovered-record|completed=|yaml:"' -- '*.go'`
  → at `0f90cb3`, 154 lines in 50 files. After this package it returns only three lines, about
  the repository's own ignored directories: `internal/scenarios/harness_paths.go:25`, `:82`, and
  `internal/testsupport/env.go:40`.
- **Tests:** none added. Changed, each keeping its oracle:
  - `cmd/version_test.go:75` `TestVersionSubcommandNeverGates` asserts that the output contains
    `version.Row("on disk", "99")`, not a hand-spaced string.
  - The two `DayLogRel` callers, as above.
  - The renamed crash-point rows and the renamed test.
  - `TestDiffBaselineKeys` and `TestMetricKeyTagsMatchRegistry` follow the renamed metric.
  Any other test that fails is a finding.
- **Done-line:** `just test`, `just docs-check-links`,
  `just test-run ./internal/scenarios/sim 'TestDiffBaselineKeys|TestMetricKeyTagsMatchRegistry'`,
  `just DURATION=1d sim-fidelity` and `just DURATION=1w sim-fidelity` pass (the 1w run takes
  about 150 s; run it in the background). The residual search holds, and the "Also in scope"
  search prints nothing. When the coder returns to finish the "Also in scope" items, which are
  comment and help text only, the done-line rerun is `just test`.

### P18 Tests regain their oracles; `store days` output is pinned (R4, and R6's test import)

- **Lifetime:** shipped (test code under `cmd/` and `internal/`, per *Kickoff decisions*).
  **Rating:** mechanical.
- **Precondition:** P17 landed (it renames `TestPipeline_CommitFailureLeavesMarkerThenRecovers`
  beside these tests).
- **Scope:**
  - `internal/turn/checkpoint_test.go`: `turnCommits` (`:16`) becomes a call to a new
    `storeLineCount(t, home, action string) int`, which counts the lines whose second field is
    `action`.
  - `internal/turn/pipeline_test.go` `TestPipeline_JournalFailureAbortsPreCanonical` (`:150`).
  - `internal/turn/archival_test.go` `TestDayBarrier_NoOpSameDay` (`:237`) and
    `TestDayBarrier_PreTurnDrainsColdestRetired` (`:92`).
  - `cmd/store_test.go`: the new test below.
  - Tests outside the adapter and the contract suite open the store with `backend.Default`.
    `memopstest.Open` / `OpenInClosable` calls that pass `backend.SQLite` become
    `backend.Default`: `cmd/store_test.go:37`, `:135`; `cmd/thread_test.go:33`, `:63`, `:136`;
    `cmd/verify_test.go:18`; `internal/compose/compose_test.go:38`;
    `internal/scenarios/crash_matrix_test.go:270`. `backendConfig(backend.SQLite)` and
    `cmd/store_backend_test.go` keep `backend.SQLite`: there the value is the setting itself.
  - `internal/memops/sqliteadapter/sqliteadaptertest/sqliteadaptertest.go` gains
    `DBPath(dir string) string`. `cmd/reconcile_test.go:72` uses it, and its import of
    `mempro/internal/memops/sqliteadapter` (`:14`) goes. ARCHITECTURE "Module map" then holds:
    "Outside the adapter, its test-support package and `internal/memops/backend`, no package
    imports an adapter".
- **Facts:**
  - `git grep -l '"mempro/internal/memops/sqliteadapter"' -- cmd` → `cmd/reconcile_test.go`.
    After this package, no output.
  - `git grep -n -E 'memopstest\.(Open|OpenIn|OpenInClosable|Reopen)\(t, *backend\.SQLite' -- '*.go' ':!internal/memops/sqliteadapter'`
    → the eight lines listed under Scope. After this package, no output.
- **Tests** (changed or new; each oracle is a log line or value the test does not compute from the
  code under test):
  - Changed: `TestPipeline_JournalFailureAbortsPreCanonical` counts `turnCommits` before and after
    `Run` and asserts they are equal. Behavior: an aborted turn commits nothing. Fails on a
    `ReleaseTurn` that commits through the `CommitTurn` path on every abort.
  - Changed: `TestDayBarrier_NoOpSameDay` asserts that no `store.day-sealed` line
    (`memops.LogCategoryStore + "." + memops.StoreDaySealed`) was logged during the turn. Fails on
    a same-day poll that seals the current day without draining.
  - Changed: `TestDayBarrier_PreTurnDrainsColdestRetired` asserts exactly one `store.day-sealed`
    line after the turn. Fails on a drain run outside the seal.
  - New: `TestStoreDaysListsSealedDays` in `cmd/store_test.go`, over `seedTwoSealedDays`.
    Behavior: SPEC §4.1, one line per sealed day with its day index, UTC date and events. Tier:
    CLI integration, through the built binary as the file's other tests run it. Oracle: the
    constants `storeDate1` and `storeDate2`, and the literal day indices `20574` and `20575`. Those
    are whole UTC days since the epoch for 2026-05-01 and 2026-05-02:
    `date -j -u -f '%Y-%m-%d %H:%M:%S' '2026-05-01 00:00:00' +%s` → `1777593600`, and
    1777593600 / 86400 = 20574. It asserts two lines, in that order, whose `date` and `day` match, and whose `events` is a
    JSON array (the raw value opens with `[`). Fails on a `dayDate` off by one, or on `null`
    events. It runs at HEAD and passes; it pins the output before P19 moves `dayDate`'s
    arithmetic.
- **Done-line:** `just test` passes, and both facts' searches print nothing.

### P19 One home for the day index's inverse, the life-event vocabulary and the read open (R5)

- **Lifetime:** shipped. **Rating:** mechanical.
- **Precondition:** P18 landed (its `store days` test pins `dayDate`).
- **Scope:**
  - `internal/memops/memops_records.go`: add `DayStart(day int) time.Time` beside `DayIndexOf`
    (`:19`), the UTC start of that day. `cmd/store.go:149-151` `dayDate` and
    `internal/eventlog/lifecycle.go:85` (`time.Unix(int64(d)*86400, 0)`) call it.
    `git grep -n -E 'time\.Unix\(int64\((day|d)\)' -- '*.go'` → `cmd/store.go:150`,
    `internal/eventlog/lifecycle.go:85`; after this package, no output.
  - The life-event kind and event constants move from `internal/eventlog/lifecycle.go:14-21`
    (`LifecycleThread`, `LifecycleProject`, `LifecycleCreated`, `LifecycleRetired`,
    `LifecycleArchived`) to `internal/memops/memops_history.go`, beside `LifecycleEvent`. That
    type's doc (`memops_history.go:19-21`) now spells the values in prose; rewrite it to cite the
    constants. `eventlog` uses the `memops.` names; it already imports `memops`
    (`git grep -n '"mempro/internal/memops"' -- internal/eventlog` → `bootstrap.go:8`,
    `lifecycle.go:10`).
    `git grep -n -E 'Lifecycle(Thread|Project|Created|Retired|Archived)([^A-Za-z_]|$)' -- '*.go'`
    → 10 lines, all in `internal/eventlog/lifecycle.go`: the definitions `:16`, `:17`, `:19`,
    `:20`, `:21`, and the uses `:53`, `:55`, `:57`, `:59`, `:63`. After this package the same
    search over `internal/eventlog` prints nothing.
  - `openStoreForRead` moves from `cmd/store.go` to `cmd/main.go`, beside `openHome`. At HEAD it
    is at `cmd/store.go:122-143`, but P17 edits both files first, so find it by name.
- **Tests:** none. Behavior is unchanged, and the done-line run confirms it.
- **Done-line:** `just test` passes. The `time.Unix` search prints nothing, and so does
  `git grep -n -E 'Lifecycle(Thread|Project|Created|Retired|Archived)([^A-Za-z_]|$)' -- internal/eventlog`.

### P20 `[store] backend = ""` refuses to open (R7's code item)

- **Lifetime:** shipped. **Rating:** mechanical.
- **Requirement:** SPEC §8.2.2: "Any other value, `"git"` included, makes the memory service and
  every CLI verb refuse to open the store".
- **Defect:** `cmd/settings.go:56-70` `storeBackend` returns `""` both for an absent key and for
  `backend = ""`, and `internal/memops/backend/backend.go:53` treats `""` as absent.
- **Scope:** `storeBackend` returns `backend.Default` when the key is absent, and the value as
  written when it is present. `backend.Open` refuses every setting other than `SQLite`, `""`
  included; its doc drops "An empty setting means the setting is absent". Callers of
  `backend.Open`: `git grep -n 'backend\.Open(' -- '*.go'` → `cmd/main.go:46`,
  `internal/memops/memopstest/memopstest.go:54`, `:65`; no caller passes `""`
  (`git grep -n -E 'memopstest\.(Open|OpenIn|OpenInClosable|Reopen)\(t, *""' -- '*.go'` → no
  output).
- **Tests:** changed: `cmd/store_backend_test.go` `TestInitRefusesUnknownBackendSetting` (`:113`)
  gains a `""` row. Its check that stderr names the value looks for `strconv.Quote(value)` in every
  row, as the refusal prints `%q`. Fails on the HEAD behavior: init under `backend = ""` exits 0.
  Observe it before the edit:
  `just test-run ./cmd TestInitRefusesUnknownBackendSetting` fails on the `""` row.
- **Done-line:** `just test` passes.

### P21 ARCHITECTURE claims match the code (R6)

- **Lifetime:** persistent. **Rating:** mechanical.
- **Precondition:** P15, P16, P17 and P18 landed.
- **Scope** (text at `0f90cb3`):
  - `PROJECT_DOCS/ARCHITECTURE/module-map.md:6`: "it imports only `internal/version`" becomes "it
    imports no mempro package".
    `git grep -l '"mempro/' -- 'internal/memops/*.go' ':!internal/memops/*/**'` → no output.
  - `PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md:27`:
    "the operational files both keep beside the store" becomes "the operational files kept beside
    the store".
  - `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md`, the
    `store` row: "`backend=` last on the line with the backend's configured name, so runs on a
    replacement backend compare line for line" becomes "`backend=` last on the line, the configured
    backend's name".
  - The same file, the `session` row's `warning` entry: "a failed turn commit left the turn's
    recovery marker" becomes "a failed turn commit left the turn's journal in place". P17 renamed
    the error `ErrJournalRetained`.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`, "Crash points": add the turn
    pipeline's two points, `turn.postJournalPreCanonical` and `turn.betweenCanonicalWrites`
    (`git grep -n 'crashpoint.Register' -- internal/turn/turn.go`).
  - `PROJECT_DOCS/ARCHITECTURE/storage-non-negotiables/index.md:7-8`: the `What` cells of the
    "Storage" and "Records" rows become `see "SQLite backend", "Tables"`; the `Why` cells stay.
- **Done-line:** `just docs-check-links` passes.

### P22 SPEC outcomes the prototype does not meet carry "Not built" marks (R7)

- **Lifetime:** persistent. **Rating:** mechanical.
- **Precondition:** P21 landed; `git diff --quiet -- ROADMAP.md` exits 0.
- **Rule:** SPEC states the product and is not weakened. Each unmet outcome gets
  "Not built (ROADMAP X)" in ARCHITECTURE, with X an existing ROADMAP ticket or the one this
  package adds.
- **Scope:**
  - `PROJECT_DOCS/SPEC/3-core-algorithms/3.11-memory-store-commit-cadence/gc-cadence.md:1`:
    `#### gc cadence` becomes `#### Compaction`. The leaf path stays. The two contents lines that
    name it change to `[§3.11 Compaction]`: `PROJECT_DOCS/SPEC/3-core-algorithms/3.11-memory-store-commit-cadence/index.md:11`
    and `PROJECT_DOCS/SPEC/entry-point.md:97`. `git grep -n -i 'gc cadence' -- PROJECT_DOCS` → those
    three lines and `ARCHITECTURE/mechanisms/sqlite-backend.md:153`.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`, "Maintenance":
    - The bullet at `:153-158` opens `SPEC §3.11 "Compaction":` and ends, in place of
      "`Consolidate` truncates the log only when a caller asks; under SQLite, production never
      does.", with: "`Consolidate` truncates the log only when a caller asks, and production never
      does. Not built (ROADMAP "The store file is never compacted."): compacting the store as it
      grows, as SPEC §3.11 requires."
    - The format-check bullet's closing sentence (`:170-173`) becomes: "Not built (ROADMAP "Store
      format migration and adoption"): adopting a store written in an earlier format revision, or
      with none, into the current format and into permanent history, and the
      `system.home-format-migrated` event, as SPEC §9.1 and §4.5.8 (8) require; it is required
      before release."
  - `ROADMAP.md`, category `## Mid-term`: a new ticket right after the ticket
    `### No production trigger for consolidation.`:

    ```markdown
    ### The store file is never compacted.
    SPEC §3.11 "Compaction" requires the store to be compacted automatically as it grows. The
    SQLite store reuses the pages that rewrites and deletes free, but the file never shrinks: it
    runs with no `auto_vacuum` and no `VACUUM` (ARCHITECTURE "SQLite backend", "Maintenance").
    Add an automatic compaction step outside a turn, with a trigger and a cost bound the
    simulation measures.
    ```
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap`
  pass; `git grep -n -i 'gc cadence' -- PROJECT_DOCS` prints nothing.

### P23 One name per referent in the documents (R8 wording)

- **Lifetime:** persistent. **Rating:** mechanical.
- **Precondition:** P22 landed; `git diff --quiet -- ROADMAP.md` exits 0.
- **Scope:**
  - **"Day rollover", SPEC's name, throughout ARCHITECTURE and ROADMAP.** Every "day seal" (the
    noun) and "day barrier" becomes "day rollover", and "the day seal's" becomes "the day
    rollover's". In `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md:94-95`, "**Day seal.**
    The day seal is SPEC's day rollover (SPEC §4.5.8 (5)); this document calls it the day seal.
    Each poll," becomes "**Day rollover** (SPEC §4.5.8 (5)). Each poll,". The verb "seal" and
    code names (`store.day-sealed`, `MaybeDayBarrier`) stay. `ROADMAP.md`
    `### B22. Turn close and the day barrier run inside the next prompt's hook RPC.` takes "day
    rollover" in its heading and body. In
    `### Storage cost has no benchmark or regression check.`, the phrase "a day" + newline +
    "seal." (`ROADMAP.md:538-539`) becomes "a day rollover.". The search below is line-bound and
    misses this site.
    Search: `git grep -n -i -P 'day seal(?!ed)|day barrier' -- PROJECT_DOCS ROADMAP.md` → at
    `0f90cb3`, 19 lines: 13 in ARCHITECTURE (`closing-a-thread.md` 2, `sqlite-backend.md` 5,
    `project-metadata.md` 1, `store-directory-layout.md` 2, `thread-directory-threads-thr-id.md` 2,
    `storage-non-negotiables/index.md` 1) and 6 in `ROADMAP.md`. P15 and P16 may add lines.
  - **Thread metadata, not files:**
    - `PROJECT_DOCS/ARCHITECTURE/mechanisms/symbol-extraction-two-passes-ordered-cheapest-first/anchors-and-symbol-history.md:6`:
      "stored in the thread registry record and frontmatter" becomes "stored in the thread
      registry record and the thread metadata".
    - `PROJECT_DOCS/ARCHITECTURE/mechanisms/closing-a-thread.md:13`: "the thread file and thread
      registry record written together" becomes "the thread metadata and thread registry record
      written together".
    - `PROJECT_DOCS/SPEC/3-core-algorithms/3.1-working-set-composition/mid-turn-fetch-budget.md:11`:
      "an unloadable thread file" becomes "an unloadable thread record".
  - **"Backend" defined in SPEC:** `PROJECT_DOCS/SPEC/2-data-model/2.1-storage-layout/index.md:4`:
    after "in the **SQLite** backend ([§8.2.2](…))" insert ", the storage format the memory store
    is kept in". The link stays as it is.
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap`
  pass; the search prints nothing, and
  `git grep -n -i -E 'and frontmatter|thread file and|unloadable thread file' -- PROJECT_DOCS`
  prints nothing (3 lines at `0f90cb3`).

### P24 THESIS's memory-store row states the pattern, not the mechanism (R8 THESIS item)

- **Lifetime:** persistent. **Rating:** mechanical.
- **Authorization:** THESIS text is the user's. The user approved this fix: "re: thesis fix, also
  approved".
- **Scope:** `PROJECT_DOCS/entry-point.md:36`, as it stands:
  `| The memory store | One embedded database file (SQLite), with day-grain history kept as insert-only rows | A database server or data platform; or a mirror of the user's repository: the project's files and history stay in its own version control |`
  becomes
  `| The memory store | One embedded database, with day-grain history kept append-only | A data platform; or a mirror of the user's repository: the project's files and history stay in its own version control |`.
  SQLite stays named in SPEC §8.2.2 and ARCHITECTURE. The single file is a property of the
  mechanism, and ARCHITECTURE "Storage non-negotiables" already states it ("one file to back
  up"). "A database server" stays in the memory-service row (`:35`).
- **Check:** `git grep -n -F -e '(SQLite), with day-grain' -e 'A database server or data platform' -- PROJECT_DOCS/entry-point.md`
  → at `0f90cb3`, `:36` only; after this package, nothing.
- **Done-line:** `just docs-check-links` passes, and the check prints nothing.

### P25 ROADMAP: dangling decisions, a dead parked design, git-era measurements (R9)

- **Lifetime:** persistent. **Rating:** mechanical.
- **Precondition:** P23 landed; `git diff --quiet -- ROADMAP.md` exits 0.
- **Settled by the record:**
  - U8 was decided and removed: `git show 564d666 -- ROADMAP.md` removes "- [x] **U8 Interrupted
    prompts and retraction: Personant's rule.** A retracted prompt never enters memory". SPEC
    §4.3.3 "The retraction rule" now states the rule.
  - U10 was removed in favour of A13: `git show e1d3b0c -- ROADMAP.md` removes `### U10 Model
    family`, and A13 says it "closes" U10.
  - The server-replacement route that `code-mode-support.md` depends on was removed as a dead
    plan: `git show --stat 6a20e5b` → `ROADMAP_PLANS/OPENCODE_SERVER_REPLACEMENT.md | 80 ---`
    ("removed dead plan"). Under the ROADMAP ticket "Parked designs in `ROADMAP_DESIGNS/` hold
    obsolete text." ("Delete each design that no longer applies"), the design goes.
  - The git-era measurements in A11b and the `Verify` ticket go. AGENTS.md, "Project documents":
    "A problem you record for later states the fact, not its surroundings … evidence belongs
    where it is dated". The measurements describe a backend that no longer exists.
- **Scope** (tickets named by heading):
  - `### A8. Resume and recovery.`: "(**U8**)" becomes "(SPEC §4.3.3, "The retraction rule")".
  - `### A13. Thread switching through memory tools, not a topic tag.`: "is removed and U10
    closes;" becomes "is removed;".
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/index.md:3`, as it stands:

    ```
    **Open:** U10 — whether one model family is tuned for the memory prompts (the prompts that ask the model for narrow memory judgments: topic tagging, summary drafting, clustering, recognition) or every model opencode runs is supported and measured per family (ROADMAP U10). Until decided, the Gemma family, served locally via the `reaper` provider, is the tuning target for the memory prompts.
    ```

    becomes

    ```
    Whether one model family is tuned for the memory prompts (the prompts that ask the model for narrow memory judgments: topic tagging, summary drafting, clustering, recognition) or every model opencode runs is supported and measured per family is not decided; ROADMAP A13 removes the per-family memory prompts. Until then, the Gemma family, served locally via the `reaper` provider, is the tuning target for the memory prompts.
    ```
  - `git rm ROADMAP_DESIGNS/code-mode-support.md`, and under `### Parked plans in ROADMAP_DESIGNS`
    delete its two-line list item. `git grep -n 'code-mode-support' -- . ':!ACTIVE_PLAN*' ':!.devpro-temp'`
    → `ROADMAP.md` (that item) alone.
  - `` ### `meta.json` `thread_count` is never written. `` becomes
    `` ### Project metadata's `thread_count` is never written. ``; in its body, "the live count is
    `digest.json`'s" becomes "the live count is the project digest's".
  - `### Storage cost has no benchmark or regression check.`: "run by each backend package through
    a one-line `Benchmark…` wrapper" becomes "run by the adapter package
    (`internal/memops/sqliteadapter`) through a one-line `Benchmark…` wrapper";
    "`just bench <backend package>`" becomes "`just bench ./internal/memops/sqliteadapter`"; "a
    committed baseline per backend" becomes "a committed baseline".
  - `### A11b. Whole-thread reads grow with thread length.`: delete from "Measured under the git
    backend," through "not yet re-measured under SQLite." The fact and the citation "(SPEC §9.1.)"
    stay.
  - `` ### `Verify` re-hashes every archived thread. ``: "so its cost grows with the archive:
    `verify_ms` rose roughly linearly to about 2.8 s over 28 simulated days (git backend,
    `just DURATION=28d sim`), projecting to about 12 s at four months." becomes "so its cost grows
    with the archive."
  - `` ### `last_active` is never refreshed. ``: "`meta.json` `last_active`" becomes "Project
    metadata's `last_active`".
  - `### "Not built" markers outside the CONVENTIONS form`: delete the bullet
    `- "Store directory layout": `logs/archive/`, "moving old day files there is not built".`
    `git grep -n 'logs/archive' -- PROJECT_DOCS` → no output.
  - The ticket `### SPEC leaf slugs predate their headings.` and its body are replaced by:

    ```markdown
    ### Project-document leaf slugs predate their headings.
    The SPEC leaves for §2.2, §2.3, §2.4, §2.5.1, §2.5.2, §3.11 per-turn, §3.11 per-day, §3.11
    Compaction and §8.3, and the ARCHITECTURE leaves "Thread registry record", "Thread record",
    "Symbol index" and "Archive entry" (under `storage-and-record-formats/`), keep directory and
    file names drawn from headings they no longer carry. A rename moves each leaf to the slug of
    its current heading and updates every inbound link; `just docs-check-links` confirms them.
    Taken up once no active design links to these paths.
    ```

    `git grep -l 'SPEC leaf slugs' -- . ':!ACTIVE_PLAN*'` → `ROADMAP.md` alone.
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap`
  pass, and
  `git grep -n -E '\*\*U8\*\*|U10|meta\.json|digest\.json|each backend package|per backend|git backend|moving old day files' -- ROADMAP.md PROJECT_DOCS`
  prints nothing. At `0f90cb3` it prints 11 lines, all in the tickets and the leaf above.

### P26 The race-detector notes name the store adapter; `bench` quotes its arguments (R10 recipes)

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:shell-dsl-coder`.
- **Precondition:** P20 landed (the done-line builds).
- **Fact behind the note:** the race detector instruments every package linked into a raced test
  binary, as the RACEPKGS comment states (`justfile:259-261`). `sqliteadapter` is linked into two
  RACEPKGS members' test binaries:
  - `git grep -n '"mempro/internal/memops/sqliteadapter"' -- internal/memops/backend/backend.go`
    → `:11`;
  - `git grep -l -E '"mempro/internal/memops/(memopstest|backend)"' -- internal/memservice 'internal/scenarios/*.go'`
    → `internal/memservice/service_test.go`, `internal/scenarios/crash_matrix_test.go`,
    `internal/scenarios/harness_setup.go`, `internal/scenarios/invariants_test.go`.
  Both packages are in `RACEPKGS` (`justfile:279-281`).
- **Scope:** `justfile` only.
  - In the RACEPKGS comment, under `# EXCLUDED so nobody "fixes" this later by broadening it:`,
    after the `internal/scenarios/sim` entry (`:273-275`), add:

    ```
    #   internal/memops/sqliteadapter has a mutex over its open transaction; it
    #     IS instrumented, as a linked dependency of internal/memservice and
    #     internal/scenarios under their concurrent tests.
    ```
  - `bench` (`:396`) and `bench-profile` (`:406`): `go test {{ pkg }} -run '^$' -bench '{{ bench_re }}'`
    becomes `go test {{ quote(pkg) }} -run '^$' -bench {{ quote(bench_re) }}`.
- **Done-line:** `just bench ./internal/dedup` and `just bench-profile ./internal/dedup .` exit 0
  (no package has a benchmark, so each reports no tests and exits 0). `just test` passes.

### P27 README storage text (R10 README)

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:tech-writer`.
- **Precondition:** P20 landed (the new "Backend" text states that any other value refuses,
  `""` included); `git diff --quiet -- README.md` exits 0.
- **Scope:** `README.md`, lines at `0f90cb3`:
  - "Storage Layout" (`:409-411`): re-wrap the paragraph to the file's width (about 100
    characters); the words are unchanged. `command awk 'NR==409{print length}' README.md` → 122.
  - "Backend" (`:416-418`) becomes: "SQLite is the only backend, so `[store] backend` in
    `~/.config/mempro/config.toml` need not be set. Set, it takes one value, `"sqlite"`; any other
    value makes `init`, `serve` and every verb refuse to open the store, naming the value
    ([`SPEC.md`](SPEC.md) §8.2.2)." The TOML block stays.
  - "Other Commands" (`:261-263`): after "per record naming its kind and key" insert "(the kinds:
    [`SPEC.md`](SPEC.md) §4.1)".
- **Done-line:** `just docs-check-links` passes.
