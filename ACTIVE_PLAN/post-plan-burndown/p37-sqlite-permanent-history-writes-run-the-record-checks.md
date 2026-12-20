# P37 SQLite permanent-history writes run the record checks

- **Lifetime:** shipped. **Rating:** expert.
- **Review:** R9, and the review note on the discarded return at `seal.go:219`.
- **Precondition:** P33 and P34 landed (P30 and P32 before them). P30, P34 and this package edit
  `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`; P30 and this package edit
  `internal/memops/sqliteadapter/seal.go`.
- **Facts:**
  - [§8.3](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.3-memory-store-validation-in-automatic-git-operations/index.md):
    "Every write to permanent history leaves the memory store structurally sound (what
    `mempro verify` checks)".
  - The git backend is the reference. Its history writes run `autogit.CheckSpineIntegrity`, which
    is `structcheck.Verify`
    (`internal/memops/fileadapter/internal/structcheck/structcheck.go:47`). That function calls
    `verify.CheckSpine` (`:67`) and `verify.CheckProjectMeta` (`:362`). The day commit passes the
    flag at `internal/memops/fileadapter/fileadapter_barrier.go:919` and `:944`. Standalone
    archival passes it at `internal/memops/fileadapter/fileadapter_archive.go:402` (capture),
    `:502` and `:524`.
  - SQLite:
    - `sealHistory` (`internal/memops/sqliteadapter/seal.go:176`) checks through `checkRegistry`
      (`:232`), which runs `verify.CheckSpine` only.
    - `ArchiveThreads` (`:395`) runs `archiveIn` with no record check.
    - `Verify` (`:826`) runs `verify.CheckProjectMeta` for each stored project, then
      `verify.CheckSpine`.
    - `sealHistory` discards the directive fallback finding:
      `entryMax, _ := directive.EntryMaxChars(directive.Dir(a.dir))` (`:219`). `Verify`
      (`:828-831`) reports the same finding as a warning.
  - `git grep -n 'ArchiveThreads(' -- '*.go' | grep -v _test` → the two adapters and the port
    declaration only. Production archives only inside the day seal; standalone `ArchiveThreads`
    is called by tests.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`: seal step 6 (`:113`) reads "check
    registry integrity". The standalone-archival paragraph is at `:127-128`.
- **Scope** (`internal/memops/sqliteadapter/seal.go`):
  - One function runs the record checks that `Verify` runs over current rows:
    `verify.CheckProjectMeta` for each stored project, then `verify.CheckSpine` with the known
    projects.
    - `Verify` uses it for its record pass.
    - `sealHistory` refuses on any `Errors` it returns, naming the first. This replaces
      `checkRegistry`.
    - `ArchiveThreads` runs it inside its transaction after `archiveIn`, and refuses on `Errors`.
      The transaction then rolls back.
  - `sealHistory` passes the directive fallback finding to `pnlog.Warn`, not to `_`.
  - `sqlite-backend.md` step 6 says "run the record checks `Verify` runs (registry and project
    records)". The standalone-archival paragraph says it runs the same checks.
- **TEST:**
  - New in `internal/memops/sqliteadapter/seal_test.go` (external test package): a seal over a
    store holding an invalid project record.
    - Steps: write a project record whose `current_root_path` is empty, through SQL. Advance the
      pinned clock one day and call `MaybeDayBarrier` → an error naming the project check. Repair
      the record and call again: `DaysSealed` holds the day, so the refused call sealed nothing.
    - Behavior: SPEC §8.3.
    - Tier: integration over the adapter.
    - Oracle: SPEC §8.3, with the git backend's history-write checks as the reference.
    - Fails on: today's seal, which checks the registry only.
  - New in the same file: standalone `ArchiveThreads` over the same invalid store refuses, and the
    thread is still in the registry. Fails on: today's `ArchiveThreads`, which checks nothing.
- **Done-line:** `just build`, `just test`, `just STORE_BACKEND=sqlite DURATION=1d sim-fidelity`
  and `just docs-check-links` pass.
- **Close:** one commit.
