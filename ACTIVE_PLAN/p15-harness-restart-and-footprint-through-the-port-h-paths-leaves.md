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
- **Scope:**
  - `RestartWithCrash` and `AssertPostRecovery` take a backend opener and assert the neutral
    report fields.
  - `RestartWithCrash` calls `MemoryOps.Close` on the crashed adapter before it reopens the
    store.
  - Assertions that name recovery cells move into `fileadapter`'s own crash tests.
  - The git gauges come from new footprint probes in `fileadaptertest`.
  - The `store_bytes_final` gauge joins `baselineNoiseKeys` (F9).
  - `h.Paths` gives way to the store directory's path.
- **Check:** `git grep -l -E '"mempro/internal/(store|recovery|autogit|memops/fileadapter)"' -- internal/scenarios`
  → empty.
- **Done-line:** `just build`, `just test`, `just DURATION=1d sim-fidelity` pass.

