### SQLite backend

Standard pattern: THESIS "The building blocks", row "Durability and crash recovery".

`internal/memops/sqliteadapter` implements `MemoryOps` over one SQLite database, `mempro.db` in
the store directory, through `modernc.org/sqlite`. It meets the outcomes the git backend meets:
≤1-turn durability, recovery of the turn journal's bytes, day-grain permanent history sealed once
per day, cold storage restorable against an integrity hash, and recovery that needs no clean
shutdown. Where the git backend uses the turn and history repositories, the operation marker and gc
scheduling (see "Crash recovery and the turn and history repositories"), it uses transactions.

**Store directory.** `mempro.db` (with its `-wal` and `-shm` files), `logs/`, `directives/`
(files, as under the git backend), and the operational files `internal/opstate` keeps for both
backends (see "Module map"), with `recovery/` and `.recall-cache/`. There is no `.git/`.

**Connection and reads.** WAL journal mode, `synchronous=FULL`, foreign keys on.
- Opening an existing store writes nothing, so a second process can open it beside a running
  service and read under SQLite's shared locks alone (`mempro thread show`, SPEC §4.1):
  - WAL mode is persistent in the database file, so it is set only when the store is created;
  - `synchronous` and `foreign_keys` are per-connection settings;
  - the open runs no migration. A store behind the current home-format revision is migrated only
    when the caller acts on the format gate's `StampFormat`, as under the git backend.
- Every read sees every write the adapter has accepted, committed or not, from any goroutine.
  Composition and the recall indexer rely on this, as they rely on the git backend's working tree.
- `database/sql` documents no concurrent-use guarantee for a `Tx`, so the adapter relies on none.
  One adapter mutex serializes every database access. While a turn's transaction is open, a read
  runs on it under the mutex; otherwise it runs on the database.
- A read drains its rows before it releases the mutex, so no `Rows` stays open across calls. The
  newest-first excerpt walk reads bounded pages, each drained under the mutex, and calls its
  callback outside the mutex.

**Tables.**
- Current-state tables hold what the git backend's working tree holds: the thread registry, thread
  metadata, excerpts, the tracked-file index and content, projects, archive entries, and the
  derived symbol and project-digest tables. They are mutable working state.
- Each record is stored as JSON text in the record shape the git backend's files carry (the
  `memops` types' JSON field names), beside the key columns its queries use. Both backends then
  hand the port one serialization, and the `sqlite3` shell reads a record's fields with
  `json_extract`. `CheckDerivedState` names drift as `<db>#symbols` and `<db>#digests/<project
  id>`.
- Change tracking uses a store-wide write sequence:
  - every current-state row carries the sequence number of its last write;
  - a removed row's table and key go into a removals table, with the sequence number of the
    removal.

  Triggers on the current-state tables maintain both, so no write path can bypass them. Each day
  row records the sequence number its seal reached.
- History tables are insert-only: triggers abort any `UPDATE` or `DELETE` on them. Each history
  row carries the day it was sealed in and its provenance (the turns or the operation that wrote
  it). A removal is a **tombstone**: a history row marking its key removed as of that seal.
- The store as it stood at day N is, per key, the latest history row at or before N; a tombstone
  means the key is absent then, so an archived thread shows as archived. History never loses data.
- A value superseded within a day before its seal is not kept, as under the git backend.
- The tracked-file index and content never enter history (SPEC §3.9.1), so their removals leave no
  tombstone.
- The schema the `sqlite3` shell's `.schema` prints is the inspection surface (SPEC §2.1). The
  schema is one SQL file under the adapter's `internal/`, embedded in the binary.

**Turn transaction.**
1. `JournalTurn` appends to the turn journal (`internal/opstate`, fsync), the same file the git
   backend uses, so the prompt and response are durable before the model call and before any
   write.
2. The first write after the journal is armed opens the turn's transaction; every write until
   `CommitTurn` or `ReleaseTurn` joins it.
3. `CommitTurn` records the turn id as the last committed turn inside the transaction, commits, then
   truncates the journal. `ReleaseTurn` commits a transaction that holds writes, as the git
   backend falls back to `CommitTurn`, and otherwise only truncates the journal.

A write made while no journal is armed commits on its own.

**Recovery.** SQLite discards an uncommitted transaction when the database next opens.
`Reconcile` then reads the journal:
- a journal whose turn is the last committed turn is redundant and is truncated;
- any other non-empty journal is a torn turn: its bytes are preserved as a recovery artifact,
  reported as `recovery.journal-recovered`, and truncated. A journal with no well-formed record
  is kept raw, as `recovery/torn-journal-<sha8>.jsonl`, and reported as
  `recovery.journal-recovered` too, under both backends.

`Reconcile` also completes a torn final line of the event log through `internal/eventlog`, as
under the git backend (SPEC §4.5.8). It emits no `recovery.unrepairable`: archival commits its
entry and its history rows in one transaction, so no crash leaves an archive entry to repair. A
corrupted entry is refused at restore and reported by `Verify`.

Derived tables are rebuilt when a commit has landed since the last rebuild. That is the git
backend's derived-stale rule, so composition reads the same digests under both backends.

**Day seal.** Each poll, `MaybeDayBarrier` seals the day before the current clock day if it is
unsealed. That is the git backend's barrier, so the two backends seal the same days and write the
same `store.day-sealed` lines.

The seal is anchored the way the git backend's is, on its turn repository's latest commit:
- the store records a commit day, read from `internal/clock`, at `Init` and at each
  `CommitTurn`. A standalone write outside a turn (a project created by `ResolveActiveProject`,
  for one) does not move it;
- before the store's first seal, a day is sealable once the commit day is on or before it;
- after the first seal, the seal follows the last sealed day and no longer consults the commit
  day, as the git backend follows its last sealed day. A write after midnight never holds back
  yesterday's seal.

A store created under one clock and used under another seals by the clock of its committed turns. The seal runs in one transaction, in this order:
1. archival under size pressure (`memops.SelectArchivalCandidates`);
2. tracked-file retention (`dedup.Retain`);
3. rebuild the derived tables, so the rebuilt rows reach history in the next step;
4. into the history tables:
   - insert every current-state row whose sequence number exceeds the last seal's (tracked-file
     index and content excepted);
   - insert a tombstone for every entry in the removals table whose key has a history row;
   - clear the removals table;
   - insert the bytes of each directive file that differs from its latest history row;
5. record the day's lifecycle events, read from the sealed day's event log the way the git backend
   derives its tags (`internal/eventlog`), in a table keyed by kind, id and event. The seal's own
   `archive.archived` lines are written after it commits, so they are recorded at the next seal.
   An unreadable log is warned about and does not refuse the seal, as under the git backend;
6. run the record checks `Verify` runs (registry and project records);
7. insert the day row with the sequence number reached; its uniqueness seals each day at most once.

A crash before the commit leaves nothing of the seal, and the next poll runs it again. A failed
record check rolls the seal back and refuses the open, naming the check (SPEC §4.5.8 (5)).

**Cold storage.** Archival, inside the day seal's transaction:
1. inserts into history the thread's current rows whose sequence number exceeds the last seal's,
   so its latest values are sealed (capture before removal);
2. appends an archive entry carrying an integrity hash, SHA-256 over the thread's records in a
   canonical serialization, and the capture's positions: the thread's highest row id in each of
   the registry, metadata and excerpt history tables once its rows are captured;
3. deletes the thread's current rows, which the removals table records and step 4 of the seal
   turns into tombstones.

An archival outside a day seal (an `ArchiveThreads` call) runs the same steps in its own
transaction, and labels the history rows it captures with the current clock day. Before it
commits, it runs the same record checks as seal step 6; any error rolls it back.

`RecoverThread` reads the thread's latest non-tombstone history rows at or below the entry's
positions, so rows a later seal adds after a restore do not change them, and recomputes the
hash; `Verify` reads and hashes the same rows. On a mismatch it refuses (`ErrArchiveIntegrity`); otherwise it re-inserts the rows in state
`wip`. The thread's tracked-file index and content are not restored: they never enter history
(SPEC §3.9.1), and file content a thread no longer keeps is not mempro's to recover (SPEC §3.8.3).
The thread restarts with an empty tracked-file index.

**Determinism.** Every list query orders by the key the port documents. No SQL time function is
called: timestamps come from `internal/clock`.

**Maintenance.**
- `Consolidate` runs a WAL checkpoint, and `MaybeGC` is best-effort and may do nothing.
- SPEC §3.11 "gc cadence" under SQLite: the history tables only grow, as permanent history does
  under git. Nothing accumulates beside the content for compaction to remove. Rows are stored in
  place, and later writes reuse the pages that rewrites and deletes in the current tables free.
  With no `auto_vacuum` and no `VACUUM`, the file never shrinks. SQLite's automatic checkpoint
  folds the write-ahead log into the database as it grows. `Consolidate` truncates the log only
  when a caller asks; under SQLite, production never does.
- `Checkpoint` has nothing uncommitted to capture outside a turn.
- `Verify` runs `PRAGMA integrity_check` and the shared record checks (`internal/verify`), and
  recomputes every archive entry's integrity hash.
- The home-format revision is stored in the database and follows the same revision line as the git
  backend's. Stamping a store from below revision 5 adds the archive entries' positions in the
  stamp's transaction, filling each existing entry's with its thread's latest non-tombstone
  history rows.

**Crash points** are registered at:
- the journal append;
- between the turn commit and the journal truncate;
- inside the day seal and archival, before their commit;
- inside restore, before its commit.

Each is walked by the crash scenarios both backends run, and each joins `crashScenarioCoverage`.
The harness models a kill by closing the crashed adapter's database, which abandons its open
transaction, before it reopens the store.
