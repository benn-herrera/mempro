# P30 SQLite archive entries hash the rows their archival captured

- **Lifetime:** shipped. **Rating:** expert.
- **Review:** R1.
- **Facts:**
  - `archivedRows` (`internal/memops/sqliteadapter/seal.go:543-561`) reads, per history table, the
    thread's latest non-tombstone row (`ORDER BY hid DESC LIMIT 1`; for excerpts, `max(hid)` per
    turn). `RecoverThread` (`:566`) and the archive loop of `Verify` (`:869-882`) both hash its
    result against `archive_entries.hash`. After a restore, the next seal copies the restored rows
    into history (`historyInserts`, `:137-145`), so `archivedRows` returns them and `Verify` reports
    a hash mismatch on a healthy store.
  - `archiveIn` (`seal.go:425`) captures with three `INSERT INTO threads_history` /
    `thread_meta_history` / `excerpts_history … WHERE … seq > ?2` statements, then writes the entry
    with `ON CONFLICT (thr_id) DO UPDATE SET hash = excluded.hash, record = excluded.record`.
  - `git grep -n -A6 'CREATE TABLE archive_entries (' -- internal/memops/sqliteadapter/internal/schema/schema.sql`
    → columns `thr_id`, `hash`, `record`, `seq`, `prov`. Nothing records how far the capture
    reached; no other table does either.
  - `schema.sql:173-176`: `CREATE TRIGGER archive_entries_rewritten AFTER UPDATE OF hash, record ON archive_entries`
    increments `store_state.seq` and stamps it on the entry. The seal copies an entry into
    `archive_entries_history` only when its `seq` exceeds the last seal's (`seal.go:142`).
  - History tables are insert-only: `schema.sql:316`, `:318`, `:320` define
    `threads_history_insert_only_update`, `thread_meta_history_insert_only_update` and
    `excerpts_history_insert_only_update`.
  - The git backend's behavior is the reference. `archivedContentProblem`
    (`internal/memops/fileadapter/fileadapter_archive.go:750-770`) hashes the subtree at the entry's
    stored capture commit, so a later restore and seal do not change what it checks.
  - `git grep -n 'Verify(' -- internal/memops/memopstest/contract.go` → no output. The contract
    suite never calls `Verify`.
  - `sqliteadaptertest.CorruptArchivedBytes`
    (`internal/memops/sqliteadapter/sqliteadaptertest/sqliteadaptertest.go:21`) inserts a newer
    `excerpts_history` row. `git grep -n 'CorruptArchivedBytes' -- '*.go'` → `cmd/verify_test.go:24`,
    `:25`, `internal/memops/fileadapter/contract_test.go:14`,
    `internal/memops/sqliteadapter/contract_test.go:24`, and the two definitions.
  - `internal/version/version.go:38`: `const CurrentHomeFormat = 4`.
    `internal/memops/homeformat.go:44`:
    `var homeFormatMigrations = []HomeFormatMigration{{From: 1, To: 2}, {From: 2, To: 3}, {From: 3, To: 4}}`.
  - [Pre-production: no transition scaffolding](../../PROJECT_DOCS/CONVENTIONS/repo-state/pre-production-no-transition-scaffolding.md):
    a stored-format change "still writes a format migration … so existing dev and sim memory stores
    keep opening".
  - `sqliteadapter.StampHomeFormat` (`internal/memops/sqliteadapter/sqliteadapter.go:318`) updates
    `store_state.home_format` in one write.
  - `git grep -l 'CurrentHomeFormat' -- '*.go'` → `cmd/main.go`, `cmd/thread.go`,
    `cmd/version_test.go`, `internal/eventlog/bootstrap.go`, `internal/eventlog/bootstrap_test.go`,
    `internal/memops/fileadapter/fileadapter_homeformat_test.go`,
    `internal/memops/fileadapter/internal/store/init.go`,
    `internal/memops/fileadapter/internal/store/init_test.go`, `internal/memops/homeformat.go`,
    `internal/memops/homeformat_test.go`, `internal/memops/sqliteadapter/sqliteadapter.go`,
    `internal/version/version.go`, `internal/version/version_test.go`.
  - `git grep -n -A12 'older home with no registered step is refused' -- internal/memops/homeformat_test.go`
    → `:92-97`, with `onDisk: 4, current: 5, wantErr: ErrHomeFormatNoMigration`; and `:98-104`,
    "chain breaks partway", with `onDisk: 1, current: 5, wantErr: ErrHomeFormatNoMigration`.
- **Scope:**
  - Archival records how far its capture reached: for each of `threads_history`,
    `thread_meta_history` and `excerpts_history`, the thread's highest `hid` after the capture
    inserts. `archivedRows` takes the entry's positions and reads the latest non-tombstone rows at
    or below them. `RecoverThread` and `Verify` keep calling `archivedRows`. A re-archival replaces
    the positions together with the hash.
  - The positions are three columns on `archive_entries`, one per history table, in `schema.sql`.
    `archive_entries_history` gains the same columns, and the `archive_entries` statement in
    `historyInserts` (`seal.go:142`) copies them. The trigger `archive_entries_rewritten`
    (`schema.sql:173`, `AFTER UPDATE OF hash, record`) lists the three columns as well, so writing
    positions alone moves the entry's `seq`, as any rewrite of the entry does.
  - Format 5:
    - `CurrentHomeFormat` becomes 5. Its doc comment says what format 5 adds.
    - `{From: 4, To: 5}` joins `homeFormatMigrations`. `HomeFormatMigration`'s doc
      (`homeformat.go:41`) names 4→5 as the first step that changes bytes: the SQLite stamp adds the
      position storage, and the git stamp is a restamp.
    - When `sqliteadapter.StampHomeFormat` raises a store from below 5, it adds the columns to both
      tables and re-creates `archive_entries_rewritten` with the three columns, in the stamp's
      transaction. It then fills each existing entry's positions with the thread's current highest
      non-tombstone `hid` per table, which is what `archivedRows` reads today.
    - The position storage includes `archive_entries_history`'s copy. Existing history rows keep
      none, because history is insert-only. The fill writes the position columns, which fires the
      re-created `archive_entries_rewritten`, so each entry's `seq` moves past the last seal and
      the next seal records the positions in permanent history.
    - The git backend's stamp is unchanged.
  - `sqliteadaptertest.CorruptArchivedBytes` changes the text, in place, of the archived excerpt row
    that the entry's positions cover. To do that it drops `excerpts_history_insert_only_update`.
    Its doc comment says so.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`:
    - "Cold storage" step 2 says the entry also records the capture's positions.
    - The sentence at `:130` ("reads the thread's latest history rows before its tombstones") says
      that `RecoverThread` reads the rows at or below the entry's positions.
- **TEST:**
  - New contract case in `internal/memops/memopstest/contract.go`, beside `ArchiveAndRestore`, run
    for both backends.
    - Steps: archive a thread, restore it, advance the pinned clock one day, call
      `MaybeDayBarrier`, then `Verify` → no `Errors`. Then archive the same thread again, restore,
      advance a day, seal, `Verify` → no `Errors`. The second restore's excerpts read back as
      written.
    - Behavior: SPEC §3.8.1 (archived content is verifiable against the hash recorded at
      archival), and the port's `Verify` doc.
    - Tier: integration over the port.
    - Oracle: the hash recorded at archival covers the rows archived, so a healthy store verifies
      clean.
    - Setup: real adapters through `memopstest.Open`; the clock through `pinClock`.
    - Fails on: today's `archivedRows`, which reads the restored rows that the seal copied in.
  - New SQLite adapter test, in a new `internal/memops/sqliteadapter/homeformat_test.go` (external
    test package).
    - Steps: build a format-4 store: a fresh store with one archived thread, its position storage
      removed through SQL and `home_format` set to 4. Call `StampHomeFormat(ctx, 5)`. Then
      `Verify` → no `Errors`, and `RecoverThread` restores the thread.
    - Tier: unit (the migration is an interface step).
    - Oracle: an archive entry made before format 5 verifies and restores as it did before.
    - Fails on: a migration that leaves positions empty or zero, so that restore refuses or `Verify`
      reports an error.
  - Changed, in `internal/memops/homeformat_test.go`:
    - "older home with no registered step is refused" (`:92-97`) moves past the new step
      (`onDisk: 5, current: 6`);
    - "chain breaks partway" (`:98-104`, `onDisk: 1, current: 5`) moves to `current: 6`, since the
      chain from 1 now reaches 5;
    - a new case, "format 4 home migrates to 5", goes beside "format 3 home migrates to 4"
      (`:85-90`).
  - Kept passing through the changed `CorruptArchivedBytes`: `ArchiveAndRestore`'s
    corrupted-restore half and the SQLite row of `cmd/verify_test.go`.
- **Done-line:** `just build`, `just test`, `just STORE_BACKEND=sqlite DURATION=1d sim-fidelity`
  and `just docs-check-links` pass.
- **Close:** one commit.
