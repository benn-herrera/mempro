### SQLite backend

Standard pattern: THESIS "The building blocks", row "Durability and crash recovery".

`internal/memops/sqliteadapter` implements `MemoryOps` over one SQLite database, `mempro.db` in
the store directory, through `modernc.org/sqlite`. It meets SPEC §3.11 and §4.5.8 with
transactions: ≤1-turn durability, recovery of the turn journal's bytes, day-grain permanent
history with no day sealed twice, cold storage restorable against an integrity hash, and recovery that
needs no clean shutdown. The memory service can be hard-killed at any instant, so recovery is a
deterministic cold-start reconciliation: no signal handler, no model and no user
acknowledgement; the on-disk state alone decides its outcome. Under opencode the ≤1-turn bar is
judged against turns the user saw complete (SPEC §4.5.8 (10)): a turn opencode recorded as
terminal that memory rolled back is lost until it is re-ingested when the plugin connects (see
"Start order and resume").

**Store directory.** See "Store directory layout".

**Connection and reads.** WAL journal mode, `synchronous=FULL`, foreign keys on.
- One writer per store directory (SPEC §4.1). `mempro serve`, `index rebuild` and `archive recover`
  open through `reconciledOps` (`cmd/main.go`). After the format check's read, and before the
  open's first write (the event log's bootstrap line, then `Reconcile`), it takes an exclusive,
  non-blocking `flock` on `writer.lock` in the store directory, and refuses, naming the store
  directory, when another process holds it. A directory holding no store gets no lock file. Closing
  the store or the process exiting releases the lock, so a killed service leaves no stale lock.
- Opening an existing store writes nothing, so a second process can open it beside a running
  service and read under SQLite's shared locks alone. The read verbs (`verify`, `index check`,
  `archive list`, `thread show`, `store days`, `store dump`) open through `openStoreForRead`, an
  adapter from `sqliteadapter.NewReadOnly` whose connection SQLite opens with `mode=ro`, and run no
  `Reconcile`: they see the last commit point and never touch a live turn's journal.
  - WAL mode is persistent in the database file, so it is set only when the store is created;
  - `synchronous` and `foreign_keys` are per-connection settings;
  - the open runs no migration (the format check is under "Maintenance").
- Every read sees every write the adapter has accepted, committed or not, from any goroutine.
  Composition and the recall indexer rely on this.
- `database/sql` documents no concurrent-use guarantee for a `Tx`, so the adapter relies on none.
  One adapter mutex serializes every database access. While a turn's transaction is open, a read
  runs on it under the mutex; otherwise it runs on the database.
- A read drains its rows before it releases the mutex, so no `Rows` stays open across calls. The
  newest-first excerpt walk reads bounded pages, each drained under the mutex, and calls its
  callback outside the mutex.

**Tables.**
- Current-state tables hold the thread registry, thread metadata, excerpts, the tracked-file index
  and content, projects, archive entries, and the derived symbol and project-digest tables. They
  are mutable working state.
- Each record is stored as JSON text, the `memops` type's JSON encoding (its fields: "Storage and
  record formats"), beside the key columns its queries use; an excerpt is stored as its bytes. The
  `sqlite3` shell reads a record's fields with `json_extract`. `CheckDerivedState` names drift as
  `<db>#symbols` and `<db>#digests/<project id>`.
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
- A value superseded within a day before its seal is not kept.
- The tracked-file index and content never enter history (SPEC §3.9.1), so their removals leave no
  tombstone.
- The schema the `sqlite3` shell's `.schema` prints is the inspection surface (SPEC §2.1). The
  schema is one SQL file under the adapter's `internal/`, embedded in the binary.

**Turn transaction.**
1. `JournalTurn` appends to the turn journal (`internal/opstate`, fsync per append): the prompt
   before the model call, the response before any write. A journal-append failure aborts the turn
   before any write.
2. The first write after the journal is armed opens the turn's transaction; every write until
   `CommitTurn` or `ReleaseTurn` joins it.
3. `CommitTurn` records the turn id as the last committed turn inside the transaction, commits, then
   truncates the journal. `ReleaseTurn` commits a transaction that holds writes, as `CommitTurn`
   does, and otherwise only truncates the journal.

The journal is `turn-journal.jsonl` in the store directory, one record per line,
`{turn, kind: prompt|response, at, bytes}`. The truncate at turn commit carries no fsync
(`opstate.TruncateJournal`): a truncated journal that power loss resurrects names the last
committed turn, which recovery recognizes as redundant. A torn final line is skipped by the scan,
never parsed. Journal bytes are never replayed into the store, because a turn's derivation (tag
parse, symbol extraction, engagement) is not replayable.

A write made while no journal is armed commits on its own.

**Recovery.** SQLite discards an uncommitted transaction when the database next opens.
`Reconcile` then reads the journal:
- a journal whose turn is the last committed turn is redundant and is truncated;
- any other non-empty journal is a torn turn: its bytes are preserved as a recovery artifact,
  reported as `recovery.journal-recovered`, and truncated. A journal with no well-formed record
  is kept raw, as `recovery/torn-journal-<sha8>.jsonl`, and reported as
  `recovery.journal-recovered` too.

`Reconcile` also completes a torn final line of the event log through `internal/eventlog`
(SPEC §4.5.8). SPEC §4.5.8 (4)'s unrepairable archive entry cannot arise here, so nothing logs
`recovery.unrepairable`: archival commits its entry and its history rows in one transaction, so
no crash leaves an archive entry to repair. A corrupted entry is refused at restore and reported
by `Verify`.

Derived tables are rebuilt when a commit has landed since the last rebuild.

Not built: refusing to open on missing or corrupt permanent history (SPEC §4.5.8 (7)). `Reconcile`
reads no history table, and `PRAGMA integrity_check` runs only in `Verify`.

**Day rollover** (SPEC §4.5.8 (5)). Each poll, `MaybeDayBarrier` seals the day before the current clock day if it is
unsealed, and writes one `store.day-sealed` line per sealed day. The writers — `serve`, `index rebuild` and
`archive recover` — poll at open, after `Reconcile` and before their own work, so their writes never seal into
the pending day (`cmd/main.go`). Each turn polls again before it opens, for a service run that crosses midnight.

The seal is anchored on the store's committed turns:
- the store records a commit day, read from `internal/clock`, at `Init` and at each
  `CommitTurn`. A standalone write outside a turn (a project created by `ResolveActiveProject`,
  for one) does not move it;
- before the store's first seal, a day is sealable once the commit day is on or before it;
- after the first seal, the seal follows the last sealed day and no longer consults the commit
  day. A write after midnight never holds back yesterday's seal.

A store created under one clock and used under another seals by the clock of its committed turns. The seal runs in one transaction, in this order:
1. archival under size pressure (`memops.SelectArchivalCandidates`);
2. tracked-file retention (`dedup.Retain`);
3. rebuild the derived tables, so the rebuilt rows reach history in the next step;
4. into the history tables:
   - insert every current-state row whose sequence number exceeds the last seal's (tracked-file
     index and content excepted);
   - insert a tombstone for every entry in the removals table whose key has a history row;
   - clear the removals table;
   - insert the bytes of each directive file that differs from its latest history row, and a
     tombstone for each directive whose file is gone;
5. record the life events of the history rows written since the last seal, under the sealed day,
   in a table keyed by kind, id and event: each thread row as the thread created at its `created`,
   and, in a retired state, as the thread retired at its `state_changed`; each project row as the
   project created at its `created`; each archive entry as the thread archived at its
   `archived_at`. The event log is not read, so a turn that never commits records nothing, the
   events of every day the seal folds are recorded with it, and the seal's own archivals are
   recorded under it. An event already recorded keeps its first instant; one whose instant does
   not parse is warned about and does not refuse the seal;
6. run the record checks `Verify` runs (registry and project records);
7. insert the day row with the sequence number reached; its uniqueness seals each day at most once.

A crash before the commit leaves nothing of the seal, and the next poll runs it again. A failed
record check rolls the seal back and refuses the open, naming the check (SPEC §4.5.8 (5)).

**Cold storage.** Archival, inside the day rollover's transaction:
1. inserts into history the thread's current rows whose sequence number exceeds the last seal's,
   so its latest values are sealed (capture before removal);
2. appends an archive entry carrying an integrity hash, SHA-256 over the thread's records in a
   canonical serialization, and the capture's positions: the thread's highest row id in each of
   the registry, metadata and excerpt history tables once its rows are captured;
3. deletes the thread's current rows, which the removals table records and step 4 of the seal
   turns into tombstones.

An archival outside a day rollover (an `ArchiveThreads` call) runs the same steps in its own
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
- `Consolidate` runs a WAL checkpoint.
- SPEC §3.11 "Space reuse": rows are stored in place, and later writes reuse the pages that
  rewrites and deletes in the current tables free; the history tables only grow, as permanent
  history does. With no `auto_vacuum` and no `VACUUM`, the file never shrinks. SQLite's automatic
  checkpoint folds the write-ahead log into the database as it grows. `Consolidate` truncates the
  log only when a caller asks, and production never does.
- `Checkpoint`, the commit point outside a turn (SPEC §3.11), has nothing uncommitted to capture.
- `Verify` runs `PRAGMA integrity_check` and the shared record checks (`internal/verify`), and
  recomputes every archive entry's integrity hash.
- The home-format revision is stored in the database (SPEC §9.1). `Init` records the current
  revision when it creates the store, and nothing rewrites it. The format check
  (`memops.GateHomeFormat`) proceeds on the current revision, refuses a newer one unless
  `--allow-newer-home` is given, and refuses an older one, naming both revisions. A populated
  store whose revision is unrecorded (`home_format` NULL) is refused as an invalid revision. A
  store directory with no `mempro.db` holds no store: `mempro init` creates one there, leaving any
  other file alone; every other verb writes nothing there and fails at its first store read with
  the adapter's `no store database` error. A `mempro.db` whose schema a failed first `Init` never
  committed is treated the same, and `mempro init` completes it. Not built (ROADMAP "Store format
  migration and adoption"): adopting a store written in an earlier format revision, or with none,
  into the current format and into permanent history, and the `system.home-format-migrated`
  event, as SPEC §9.1 and §4.5.8 (8) require; it is required before release.

**Crash points** are registered at:
- the journal append;
- between the turn commit and the journal truncate;
- inside the day rollover and archival, before their commit;
- inside restore, before its commit;
- the turn pipeline's two points, `turn.postJournalPreCanonical` and
  `turn.betweenCanonicalWrites`.

Each is walked by a crash scenario and joins `crashScenarioCoverage`.
The harness models a kill by closing the crashed adapter's database, which abandons its open
transaction, before it reopens the store.

**Reading history.** `mempro store days` and `mempro store dump` (SPEC §4.1, `cmd/store.go`) read
through two port operations, `ListSealedDays` and `DumpRecords`. Both are reads that write
nothing, so they run beside a live service under SQLite's shared locks, as `mempro thread show`
does.
- `ListSealedDays` returns the `days` rows in ascending day order, each with the
  `lifecycle_events` rows recorded with that day, ordered by instant, then kind, id and event.
- `DumpRecords` yields the authoritative records ordered by kind (thread, thread-meta, excerpt,
  project, archive-entry, directive) and then by key ascending. The key is the thread, project or
  archived thread's id; for an excerpt, the thread id and the turn number zero-padded to seven
  digits, joined by `/`; for a directive, its path under `directives/`. Given no day, it reads the
  current-state tables and the `directives/` files. The current-state tables are read in one read
  transaction, so the records are one commit point's; the directive files are outside it. Given a
  sealed day N, it reads, per key, the
  latest history row from a seal at or before N, omitting a key whose latest row is a tombstone,
  and the latest `directive_history` row at or before N, omitting a path whose latest row is a
  tombstone. A day with no `days` row is refused with
  `memops.ErrDayNotSealed`. Derived tables and the tracked-file tables are never yielded.

`cmd/store.go` prints each day as one JSON line
`{"day":<index>,"date":"<YYYY-MM-DD>","events":[{"kind":…,"id":…,"event":…,"at":…}]}` and each
record as one JSON line `{"kind":…,"key":…,"record":<the stored JSON>}`, or, for an excerpt or a
directive, `{"kind":…,"key":…,"text":"<its bytes>"}`.
