# P33 A failed first SQLite `init` is repaired by the next `init`

- **Lifetime:** shipped. **Rating:** mechanical.
- **Review:** R4.
- **Precondition:** P32 landed. Both edit `internal/memops/sqliteadapter/sqliteadapter.go`. P30
  creates `internal/memops/sqliteadapter/homeformat_test.go`, which this package extends.
- **Facts:**
  - `sqliteadapter.Init` (`internal/memops/sqliteadapter/sqliteadapter.go`) does these steps in
    order:
    1. opens the database file, which creates it;
    2. queries `sqlite_master` for `store_state`;
    3. sets WAL;
    4. creates the schema and the `store_state` row in one transaction.

    A failure after step 1 and before step 4's commit leaves a `mempro.db` with no `store_state`
    table.
  - `HomeFormat` (`sqliteadapter.go:297`) returns `found=false` only when the file is absent.
    Otherwise it runs `SELECT home_format FROM store_state` (`:303`), which errors with no such
    table.
  - `mempro init` runs `checkHomeFormat` (`cmd/init.go:44`) before `ops.Init` (`:53`). The error
    refuses `init`, so `Init` never reaches its own `store_state` check and never builds the
    schema.
  - `backend.detect` (`internal/memops/backend/backend.go:84`) classes any directory holding
    `mempro.db` as a SQLite store, so changing the setting cannot get past the refusal.
- **Scope:** `sqliteadapter.HomeFormat` returns `(false, 0, nil)` for a database that has no
  `store_state` table, the same answer as for an absent file. It finds this through `sqlite_master`,
  not by matching error text. The doc comment says so. Verbs other than `init` still refuse such
  a database, now with the stamp's error: `GateHomeFormat` (`internal/memops/homeformat.go:95-98`)
  treats an absent stamp as one to write, and `openHome` (`cmd/main.go:99-102`) then fails in
  `StampHomeFormat`. Nothing else changes.
- **TEST:**
  - New in `internal/memops/sqliteadapter/homeformat_test.go`:
    - Steps: write a zero-byte `sqliteadapter.DBFile` into a fresh directory. `HomeFormat` →
      `(false, 0, nil)`. Then `Init`, then `HomeFormat` → `(true, version.CurrentHomeFormat, nil)`.
    - Tier: unit (the port's format-read interface).
    - Oracle: SPEC §8.1: `mempro init` is idempotent and creates the store directory, so a database
      with no store state is a store `init` has not finished creating.
    - Fails on: today's `HomeFormat`, which errors on the missing table.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
