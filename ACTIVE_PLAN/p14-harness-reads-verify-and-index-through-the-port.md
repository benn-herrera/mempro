# P14 Harness reads, verify and index through the port

- **Lifetime:** shipped (harness code). **Rating:** expert.
- **Precondition:** P11's done-line run.
- **Design:**
  - "Harness through the port" in
    [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
    `ReadSpine`, the frontmatter loads, `LoadArchiveIndex`, `ListProjects`/`LoadProjectMeta`,
    `ReadTrackedIndex`, `verify.Verify`, and `index.Rebuild`/`Check`.
  - [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): the `verify_ms` histogram, and
    "Obsolete — `VerifyArchiveResolvable`".
- **Facts:**
  - F1's rows for `harness.go`, `harness_run.go`, `invariants.go`, `sim/tagfidelity.go` and
    `sim/telemetry.go`.
  - `git grep -l 'VerifyArchiveResolvable' -- '*.go'` → `internal/scenarios/invariants.go`,
    `invariants_test.go`, `restart.go`, `scenarios_test.go`.
  - `sim/sim_barrier_test.go:107` reads `ArchiveEntry.CommitHash`. That field leaves the port in
    P18, so this read goes through `fileadaptertest`.
- **Scope:** the files above, and the scenario and sim tests that read the store through them.
  - The harness calls `MemoryOps.Verify`.
  - One `verify_ms` sample is recorded per `Verify` call. The key joins `baselineNoiseKeys` (F9).
  - Delete `VerifyArchiveResolvable`, its tests and its call sites.
  - `invariants.go` drops `autogit`.
- **Done-line:** `just build`, `just test`, `just DURATION=1d sim-fidelity` pass.

