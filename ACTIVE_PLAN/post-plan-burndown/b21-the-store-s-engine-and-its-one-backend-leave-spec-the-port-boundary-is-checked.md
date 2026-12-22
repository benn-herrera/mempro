# B21 The store's engine and its one backend leave SPEC; the port boundary is checked

- **Fixes:** PR-24, PR-25, PR-42. Waits on cold read 2 and B12.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/memops/backend/backend.go`, `cmd/settings.go` (`storeBackend`),
  `cmd/main.go`, `cmd/store_backend_test.go`, `internal/memops/event_log.go` (`StoreLogDetails`),
  `internal/memops/memopstest/`, `internal/memops/sqliteadapter/` (`New`'s name argument), and every
  referencing file below; a new import test beside `internal/clock/reads_test.go`; SPEC
  `2.1-storage-layout/index.md`, `8.2.2-…config-toml.md`; ARCHITECTURE `mechanisms/sqlite-backend.md`,
  `module-map.md`, `recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md`,
  `testing-as-the-measurement-instrument/event-log-format.md` (`store` row).
- **Work.** `[store] backend` goes from SPEC and the code: no setting, no `backend=` field on
  `store.*` lines, and no backend-name parameter where its only value was `sqlite`. SPEC §2.1 states
  the inspection outcome without naming the engine, its shell or `.schema`; ARCHITECTURE "SQLite
  backend" names them. The port-and-adapter text says only the schema is under the adapter's
  `internal/`, and the import test fails on any package outside the adapter, its test support and
  `internal/memops/backend` importing `mempro/internal/memops/sqliteadapter`. Scope also holds
  `internal/scenarios/testdata/baselines/sim-1d.json`, for the re-baseline step.
- **Facts.**
  - `git grep -l -e 'backend\.Default' -e 'backend\.SQLite' -e 'backend\.Open' -e 'backend\.Table'
    -e 'backend\.Key' -- '*.go'` → 33 files: `cmd/{archive,reconcile,store_backend,store,thread,verify,version}_test.go`,
    `cmd/main.go`, `cmd/settings.go`, `internal/compose/compose_test.go`,
    `internal/memops/memopstest/memopstest.go`,
    `internal/memops/sqliteadapter/{contract,history,homeformat,seal,turn}_test.go`,
    `internal/memservice/service_test.go`, `internal/recall/exact/exact_test.go`, nine
    `internal/recall/measure/*_test.go`, `internal/scenarios/{crash_matrix_test,harness_setup,invariants_test}.go`,
    `internal/scenarios/sim/slowembed_test.go`, `internal/turn/{archival,turn}_test.go`.
  - `git grep -l -e 'memopstest\.Open' -e 'memopstest\.Reopen' -e 'sqliteadapter\.New(' -- '*.go'`
    → 30 files: `internal/memops/backend/backend.go` and 29 of the files above.
  - `git grep -l 'StoreLogDetails' -- '*.go'` → `event_log.go`, `memopstest/contract.go`,
    `sqliteadapter/sqliteadapter.go`.
  - `ls internal/memops/sqliteadapter/internal` → `schema` only.
- **Test entry.**
  - Deleted: `cmd/store_backend_test.go`'s cases for a setting that names no backend (the
    behavior goes).
  - Changes `memopstest/contract.go` `storeLines`: `store.*` lines end without `backend=`.
  - New `TestStoreAdapterImports` in `internal/memops/sqliteadapter`, on the parse approach of
    `internal/clock/reads_test.go`: shows the ARCHITECTURE import rule; an invariant test, passing
    from the start. Unit. Oracle: the rule's allowed importer list. Fails on a new importer outside
    it.
- **Check:** `just test-run ./internal/memops/sqliteadapter 'TestPortContract/StoreLines'` fails
  once `storeLines`' expectation changes and before `StoreLogDetails` does.
- **Re-baseline step**, as the [decision line](decisions-for-the-user-at-approval.md) answers it.
  Proposed: when `just DURATION=1d sim-fidelity` fails only on the metrics B7–B11 are expected to
  move — B7: `projection_churn`,
  `ever_central_*`, `superseded_*`, `store_bytes_final` and the recall gauges (`wander_*`, `drift_*`,
  `abandoned_premise_*`, `vague_match_*`, `recall_fidelity_*`, `layerb_shadow_*`); B8, B9:
  `store_bytes_final`; B10, B11: the recall gauges — run `just DURATION=1d sim-baseline`, commit
  `internal/scenarios/testdata/baselines/sim-1d.json` with the item, and record each moved metric,
  old → new, with the item that moved it, in the commit body. A difference on any other metric
  blocks B21.
- **Done-line:** `just test` and `just docs-check-links` pass, then `just DURATION=1d sim-fidelity`
  (the plan's simulation fidelity run) passes, once, after the re-baseline step where it applied.
