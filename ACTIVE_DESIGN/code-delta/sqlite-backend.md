# [SQLite backend](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md)

**CODE:** The format check keeps only its refusals, as "SQLite backend", "Maintenance", states;
the adoption it omits is the "Not built" item there, and nothing in this entry builds it.
- `internal/memops/homeformat.go`: delete `HomeFormatMigration`, `homeFormatMigrations`,
  `nextHomeFormat` and `ErrHomeFormatNoMigration`, and the `StampFormat` and `MigratedFrom` fields
  of `HomeFormatDecision`. `GateHomeFormat(found, onDisk, current, allowNewer)` returns: for
  `found == false`, a zero decision and no error (no store; `Init` records the revision); for
  `onDisk <= 0`, `ErrHomeFormatInvalid`; for `onDisk == current`, proceed; for `onDisk >
  current`, `ErrHomeFormatNewer` unless `allowNewer`, which sets `NewerAccepted`, as today; for
  `onDisk < current`, a new `ErrHomeFormatOlder`, its message naming both revisions, whatever
  `allowNewer` says.
- `internal/version/version.go`: delete `UnversionedHomeFormat`. `CurrentHomeFormat` keeps its
  value; its comment says only that it is the revision this binary writes and accepts.
- `sqliteadapter.HomeFormat`: a `store_state` row whose `home_format` is NULL reports
  `found = true, format = 0`, so the gate refuses it with `ErrHomeFormatInvalid`. No database,
  and a database with no `store_state` table, still report `found = false`.
- `MemoryOps.StampHomeFormat`: delete from the interface (`internal/memops/memops.go`, with the
  open-sequence comment that names it) and from `sqliteadapter` (`sqliteadapter.go`, including
  the archive-position fill it runs when raising a store from below revision 5).
- `cmd/main.go` `openHome`: delete the stamp branch and the `system.home-format-migrated` log
  line. When the decision carries no revision (`Format == 0`), return the opened store without
  logging, as for an absent directory, so nothing is written into a directory that holds no
  store; the first store read fails. `cmd/thread.go`: delete the `StampFormat` refusal; the
  newer-store warning stays. `mempro init` is unchanged: `Init` records the current revision when
  it creates the store.
- Delete `archivePositionsFormat` and `addArchivePositions` (`sqliteadapter.go`) and the test
  const `format4Store` (`sqliteadapter/homeformat_test.go`). Comments that describe a stamp, a
  migration or an adopt-forward arm say what the code now does: the `HomeFormat` doc in
  `internal/memops/memops.go`; `openHome` and `checkHomeFormat` in `cmd/main.go`; the open
  comment in `cmd/thread.go`.
- `internal/memops/sqliteadapter/sqliteadaptertest`: add `SetHomeFormat(dir string, n int)
  error`, which writes `store_state.home_format` directly, for tests outside the adapter.

Reference search, `git grep -l -E 'UnversionedHomeFormat|StampHomeFormat|StampFormat|MigratedFrom|homeFormatMigrations|ErrHomeFormatNoMigration|HomeFormatMigration' -- '*.go' ':!internal/memops/fileadapter'`:
`cmd/main.go`, `cmd/thread.go`, `cmd/version_test.go`, `internal/memops/homeformat.go`,
`internal/memops/homeformat_test.go`, `internal/memops/memops.go`,
`internal/memops/sqliteadapter/homeformat_test.go`, `internal/memops/sqliteadapter/sqliteadapter.go`,
`internal/version/version.go`, `internal/version/version_test.go`.

**TEST:**
- Changed: `internal/memops/homeformat_test.go` `TestGateHomeFormat`. Behavior: the format check
  of "SQLite backend", "Maintenance". Tier: unit (a pure decision function). Oracle: the table's
  hand-stated decisions. The rows "unstamped home adopts forward", "unstamped home adopts forward
  under allow-newer too" and "unstamped home migrates forward" become one row: no revision gives a
  zero decision and no error. The rows "older home migrates forward", "older home migrates forward
  under allow-newer", "format 2 home migrates to 3", "format 3 home migrates to 4", "format 4 home
  migrates to 5", "older home with no registered step is refused" and "chain breaks partway"
  become two rows, an older revision with and without `allowNewer`, each expecting
  `ErrHomeFormatOlder`. The other rows keep their expectations. Fails on a gate that proceeds on an
  older store, or that refuses a store with no revision (which would refuse `mempro init`).
- New: `TestGateHomeFormatOlderErrorNamesBothNumbers`, a sibling of the existing
  `TestGateHomeFormatNewerErrorNamesBothNumbers`. Oracle: both integers appear in the message.
  Fails on a refusal that names neither revision.
- New, `cmd/version_test.go` `TestGateRefusesOlderHome`, beside `TestGateRefusesNewerHome`.
  Behavior: a verb that opens the store refuses an older revision and leaves the store unchanged.
  Tier: integration through the built binary. Oracle: a non-zero exit, both revisions in stderr,
  and the stored revision unchanged when read back. Setup: a real store whose revision a new
  `sqliteadaptertest.SetHomeFormat(dir, n)` hook sets below the current one. Fails on an open
  that rewrites the stored revision.
- New, `internal/memops/sqliteadapter/homeformat_test.go` `TestHomeFormatOfUnrecordedRevision`.
  Behavior: a populated store whose revision is unrecorded is refused as invalid ("SQLite
  backend", "Maintenance"). Tier: unit at the adapter's `HomeFormat`, with the decision checked
  through `memops.GateHomeFormat`. Oracle: `found = true, format = 0` from `HomeFormat`, then
  `ErrHomeFormatInvalid` from the gate. Setup: a real store from `Init`, its `home_format` set to
  NULL with a direct `UPDATE`. Fails on an adapter that reports such a store as holding no store,
  so that the gate opens a layout of unknown revision.
- New, `cmd/version_test.go` `TestOpenOfNonStoreDirectoryWritesNothing`. Behavior: a verb that
  opens a directory with no `mempro.db` writes nothing there and fails ("SQLite backend",
  "Maintenance"). Tier: integration through the built binary. Oracle: a non-zero exit with
  `no store database` in stderr, and the directory listing (the `storeListing` helper in
  `cmd/thread_test.go`) unchanged; run once over an empty directory and once over one holding
  only an unrelated file. Fails on an open that writes a `system.bootstrap` line, or creates
  `logs/`, before refusing.
- Changed: `cmd/version_test.go` `writeHomeFormat`, used by `TestVersionSubcommandNeverGates`,
  `TestGateRefusesNewerHome` and `TestAllowNewerHomeOverrideLeavesATrace`, calls
  `sqliteadaptertest.SetHomeFormat` instead of the deleted `StampHomeFormat`. Their expectations
  are unchanged.
- Deleted: `internal/memops/homeformat_test.go` `TestHomeFormatMigrationChainReachesCurrent`,
  `internal/version/version_test.go` `TestUnversionedHomeFormatIsPinned`,
  `internal/memops/sqliteadapter/homeformat_test.go` `TestStampHomeFormatAddsArchivePositions`
  and `cmd/version_test.go` `TestUnversionedHomeIsAdoptedForward`, which each pin the deleted
  migration path. `TestHomeFormatOfUnfinishedInit` is kept as is.
