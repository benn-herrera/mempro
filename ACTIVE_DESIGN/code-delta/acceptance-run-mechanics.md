# [Acceptance-run mechanics](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md)

**CODE:** Remove backend selection from the simulation and the staging:
- `justfile`: delete `STORE_BACKEND`, its comment, and every `-sim.store-backend=` argument and
  `STORE_BACKEND=` assignment (`sim`, `_sim-baseline-run`, `sim-profile`,
  `sim-completeness-rung`, `sim-tokenceiling-rung`, `stage-integration-test`); delete the
  `bench-profile` example comment naming `fileadapter/internal/autogit`.
- `tools/test/stage-integration-test.sh`: delete `STORE_BACKEND`, its check and the `[store]`
  block it writes into the staged `config.toml`.
- `internal/scenarios/sim/sim_test.go`: delete the `-sim.store-backend` flag, its baseline-write
  guard, the label comparison in the baseline check, the `backend.Git` gauge assertion in
  `reportSleepCycles` (it keeps the `sleep_cycles` count assertion and drops the `git_dir_bytes`
  log line), and the removed keys from `baselineNoiseKeys`. `sim_rung_test.go`: delete
  `sc.StoreBackend` and the four barrier gauge records.
- `internal/scenarios`: delete `Scenario.StoreBackend`, `Harness.StoreBackend`,
  `LabelStoreBackend`, `BackendSpecificMetricKeys`, and the keys `morning_init_duration_ms`,
  `day_commit_bytes`, `daily_loose_object_count`, `daily_index_entries`, `turn_gc_ms`,
  `pressure_gc_runs`, `git_packed_bytes_{pre,post}_gc`, `git_dir_bytes_{pre_gc,post_gc,reclaimed}`
  and `{final_,}git_loose_objects*`, with their records in `harness_run.go` and
  `harness_setup.go`; `runSleepCycle` keeps `Consolidate`, `gc_repack_ms`, the cache sweep and the
  tree rebuild. `harness_setup.go` opens `backend.Default`; `crash_matrix_test.go`'s
  `buildThreeThreadHome` and `storeOpener` lose their backend parameter.
- `internal/scenarios/sim/telemetry.go`: drop the daily record's index-entries field, which reads
  `daily_index_entries`.
- Re-record `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json` with `just
  DURATION=1d sim-baseline` and `just DURATION=1w sim-baseline`: the committed blobs were recorded
  under the git default and carry its keys.

**TEST:**
- Changed: `internal/scenarios/sim/sim_test.go`'s baseline-comparison table test drops its
  label-mismatch cases (the rows built on `LabelStoreBackend` and `"another-backend"`) and its
  rows over the removed keys; the remaining rows keep their expectations.
- Changed: the daily-record tag pin `TestMetricKeyTagsMatchRegistry` follows the removed field
  with no new expectation.
- The done-line run of `just DURATION=1d sim-fidelity` against the re-recorded baseline shows the
  harness unchanged in every other key; it is a run, not a new test.
