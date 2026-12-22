# B6 One writer: a store lock for `serve` and the writing verbs; read verbs open read-only

- **Fixes:** PR-02 (the lock and the read-only opens).
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `cmd/main.go`, `cmd/serve.go`, `cmd/verify.go`, `cmd/index.go`, `cmd/archive.go`,
  `cmd/reconcile_test.go`, a new `cmd` test file; `internal/memops/sqliteadapter` (a read-only
  open); SPEC `4.1-cli-command-surface.md`; ARCHITECTURE `mechanisms/sqlite-backend.md`
  (*Connection and reads*), `module-map.md` (`cmd/` row).
- **Work.** `serve` takes an exclusive advisory lock on a file in the store directory for its run,
  before Reconcile, and refuses to start when it is held, naming the store. `index rebuild` and
  `archive recover` take the same lock and refuse while it is held. `verify`, `index check` and
  `archive list` open the store read-only and run no Reconcile, as `thread show` does. SPEC §4.1
  says so of each verb. No dependency: the standard library's `syscall.Flock` serves.
- **Facts.**
  - `git grep -n -i -e flock -e pidfile -e 'already running' -e O_EXCL -- '*.go'` → only
    `internal/directive/seed.go:24` (`O_EXCL` on `user.md`): no lock exists.
  - `git grep -n -e 'reconciledOps()' -e 'reconciledOpsWith(' -- cmd ':!*_test.go'` →
    `archive.go:35,66`, `index.go:35,58`, `verify.go:36`, `serve.go:47`, `main.go:188,192`.
  - `git grep -n -e 'mode=ro' -e query_only -- internal ':!*_test.go'` → no output: no read-only
    open exists.
  - `cmd/serve.go:47` reconciles before `net.Listen` (`:51`).
- **Test entry.**
  - Changes `TestVerifyReconcilesUncleanHome` (`cmd/reconcile_test.go:26`) to its opposite,
    renamed `TestVerifyLeavesLiveJournal`: shows SPEC §4.1's read. Integration, through the built
    binary. Oracle: the journal's owner and records before the run equal those after; nothing is
    added under `recovery/`. Fails on a `verify` that still reconciles.
  - New `TestWritingVerbRefusedWhileServeRuns`: shows the single writer. Integration: `mempro serve`
    from the built binary on a free loopback port, then `serve` again, `index rebuild` and `archive
    recover` against the same store; each exits non-zero naming the store, and the database bytes
    are unchanged. The served process is stopped and verified dead. Fails on a lock taken after
    Reconcile, or one only `serve` checks.
  - `TestVerbRefusesUnreconcilableHome` keeps its expectation for every verb it lists.
- **Check:** `just test-run ./cmd 'TestVerifyLeavesLiveJournal|TestWritingVerbRefusedWhileServeRuns'`
  fails before the change completes (the journal is moved; the second writer runs).
- **Done-line:** `just test` and `just docs-check-links` pass.

