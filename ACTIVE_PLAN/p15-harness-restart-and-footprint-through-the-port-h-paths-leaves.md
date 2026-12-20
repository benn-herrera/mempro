# P15 Harness restart and footprint through the port; `h.Paths` leaves

- **Lifetime:** shipped (harness code). **Rating:** expert.
- **Design:**
  - "Harness through the port" in
    [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
    `RestartWithCrash`, `AssertPostRecovery`, the footprint measures and `h.Paths`.
  - [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md): close
    before reopen, and `store_bytes_final`.
- **Facts:**
  - `RestartWithCrash(t, paths store.MemproPaths, …)` is at `internal/scenarios/restart.go:35`,
    and `AssertPostRecovery(t, paths, ops, oracle)` at `:104`. `restart.go:154` reads
    `rep.Pending`. The `recovery.Cell*` uses are F1's `restart.go` row.
  - `git grep -l 'RestartWithCrash\|AssertPostRecovery' -- '*.go'` → `restart.go`,
    `crash_matrix_test.go` (calls at lines 258, 261, 305, 306, 447, 448) and
    `internal/crashpoint/crashpoint.go:18` (a comment).
  - `git grep -l 'h.Paths' -- '*.go'` → in `internal/scenarios/`: `crash_matrix_test.go`,
    `harness.go`, `harness_run.go`, `invariants.go`, `invariants_test.go`,
    `recall_fidelity_test.go`, `recall_madlibs_test.go`, `scenarios_test.go`; in
    `internal/scenarios/sim/`: `sim_barrier_test.go`, `sim_live_test.go`, `sim_test.go`,
    `telemetry.go`.
  - The git gauges are read in `harness_run.go`. Their keys are at `metric_keys.go:44-79`.
- **Scope:** every non-test and test file under `internal/scenarios` and
  `internal/scenarios/sim`, because the Check covers both directories and P17 excludes them. That
  includes `invariants_test.go`, `recall_fidelity_test.go`, `recall_madlibs_test.go`,
  `scenarios_test.go`, `sim_barrier_test.go`, `sim_live_test.go` and `slowembed_test.go`.
  - `RestartWithCrash` and `AssertPostRecovery` take a backend opener and assert neutral report
    fields only: `rep.Quiet()` and convergence. The `rep.Pending` read goes; P18 trims `Pending`
    from the port.
  - The forbidden-cells and convergence check that names recovery cells moves into the git
    backend's `TestTurnCrash_ReconcileConverges` (`fileadapter_recovery_test.go`).
  - `RestartWithCrash` calls `MemoryOps.Close` on the crashed adapter before it reopens the
    store.
  - The git gauges and git-history reads come from new `fileadaptertest` probes:
    `LooseObjectCount`, `PackedBytes`, `RepoBytes`, `ThreadStoreAtDailyHead`, `RemoveDaily`,
    `CorruptSymbolIndex`, `IndexedSymbols`, `DayIndex`, `ReadDayHistory` (with `DayHistory` and
    `LifecycleTag`). `ReadDayHistory` counts a day commit only when the commit has the day trailer
    and its subject matches `autogit.DayCommitMessage`. That is stricter than the old
    "day " prefix, and 1d `sim-fidelity` is unchanged by it.
  - Fixtures are made through the port:
    - real `ArchiveThreads`/`RecoverThread` in place of fake archive entries;
    - an `EngageThread` whose halves differ, for the registry/meta mismatch;
    - `CreateThread` for seeded threads;
    - `ResolveActiveProject` for `prj_2`, which is therefore named `p2`.

    `TestLogTailer_MissingLogsDir` builds its own tailer. No assertion changes except values the
    fixture itself now derives, such as that project name.
  - The `store_bytes_final` gauge joins `baselineNoiseKeys` (F9).
  - `h.Paths` gives way to the store directory's path.
- **Check:** `git grep -l -E '"mempro/internal/(store|recovery|autogit|memops/fileadapter)"' -- internal/scenarios`
  → empty.
- **Done-line:** `just build`, `just test`, `just DURATION=1d sim-fidelity` pass.

