# B8 Life events come from committed store state, inside the seal

- **Fixes:** PR-05, PR-06, PR-08.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/memops/sqliteadapter/seal.go`, `internal/eventlog/lifecycle.go` (deleted
  where nothing else calls it), `internal/memops/memopstest/contract.go`, its referencing tests;
  ARCHITECTURE `mechanisms/sqlite-backend.md` (*Day rollover* step 5).
- **Work.** The seal derives each thread's created, retired and archived events and each project's
  created event from the committed rows it seals — the state since the previous seal — in the seal's
  transaction, recording each under the seal that folds its day. The event log is not read.
- **Facts.**
  - `sed -n 199,210p internal/memops/sqliteadapter/seal.go` → `eventlog.LifecycleEvents` read from
    the logs, `INSERT OR IGNORE INTO lifecycle_events`.
  - `git grep -n 'LifecycleEvents' -- '*.go'` → `seal.go:201` and its definition only.
  - `internal/eventlog/lifecycle.go:41-52` maps only `thread.created` and skips lines dated off the
    sealed day; `internal/turn/engage.go:760` logs `created-meta-only`.
- **Test entry.**
  - Changes `sealedDaysAndDump` (`memopstest/contract.go:748`): its `ops.Log(... "created" ...)`
    calls go; its expected days stay.
  - New contract case `LifeEventsOnlyForCommittedState`: a thread created inside a turn that is
    released, not committed, has no created event after the seal. Fails on any log-sourced event.
  - New contract case `LifeEventsOnFoldedGapDays`: a thread created on day 1 and closed on day 2,
    sealed once on day 4, has both events under that seal. Fails on a day filter.
  - Both: tier integration over the port; oracle SPEC §2.1 and §4.5.8 (5); setup the contract
    suite's `Open` and `SeedThread`.
- **Check:** `just test-run ./internal/memops/sqliteadapter 'TestPortContract/(LifeEventsOnlyForCommittedState|LifeEventsOnFoldedGapDays)'`
  fails before the change completes.
- **Done-line:** `just test` and `just docs-check-links` pass.

