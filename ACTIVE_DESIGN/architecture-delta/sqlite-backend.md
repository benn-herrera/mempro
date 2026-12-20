# [SQLite backend](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md)

**As it stands:**

```markdown
`internal/memops/sqliteadapter` implements `MemoryOps` over one SQLite database, `mempro.db` in
the store directory, through `modernc.org/sqlite`. It meets the outcomes the git backend meets:
≤1-turn durability, recovery of the turn journal's bytes, day-grain permanent history sealed once
per day, cold storage restorable against an integrity hash, and recovery that needs no clean
shutdown. Where the git backend uses the turn and history repositories, the operation marker and gc
scheduling (see "Crash recovery and the turn and history repositories"), it uses transactions.

**Store directory.** `mempro.db` (with its `-wal` and `-shm` files), `logs/`, `directives/`
(files, as under the git backend), and the operational files `internal/opstate` keeps for both
backends (see "Module map"), with `recovery/` and `.recall-cache/`. There is no `.git/`.
```

**Becomes:**

```markdown
`internal/memops/sqliteadapter` implements `MemoryOps` over one SQLite database, `mempro.db` in
the store directory, through `modernc.org/sqlite`. It meets SPEC §3.11 and §4.5.8 with
transactions: ≤1-turn durability, recovery of the turn journal's bytes, day-grain permanent
history sealed once per day, cold storage restorable against an integrity hash, and recovery that
needs no clean shutdown. The memory service can be hard-killed at any instant, so recovery is a
deterministic cold-start reconciliation: no signal handler, no model and no user
acknowledgement; the on-disk state alone decides its outcome. Under opencode the ≤1-turn bar is
judged against turns the user saw complete (SPEC §4.5.8 (10)): a turn opencode recorded as
terminal that memory rolled back is lost until reconcile re-ingests it (see "Start order and
resume").

**Store directory.** See "Store directory layout".
```

**As it stands:**

```markdown
  - the open runs no migration. A store behind the current home-format revision is migrated only
    when the caller acts on the format gate's `StampFormat`, as under the git backend.
- Every read sees every write the adapter has accepted, committed or not, from any goroutine.
  Composition and the recall indexer rely on this, as they rely on the git backend's working tree.
```

**Becomes:**

```markdown
  - the open runs no migration (the format check is under "Maintenance").
- Every read sees every write the adapter has accepted, committed or not, from any goroutine.
  Composition and the recall indexer rely on this.
```

**As it stands:**

```markdown
- Current-state tables hold what the git backend's working tree holds: the thread registry, thread
  metadata, excerpts, the tracked-file index and content, projects, archive entries, and the
  derived symbol and project-digest tables. They are mutable working state.
- Each record is stored as JSON text in the record shape the git backend's files carry (the
  `memops` types' JSON field names), beside the key columns its queries use. Both backends then
  hand the port one serialization, and the `sqlite3` shell reads a record's fields with
  `json_extract`. `CheckDerivedState` names drift as `<db>#symbols` and `<db>#digests/<project
  id>`.
```

**Becomes:**

```markdown
- Current-state tables hold the thread registry, thread metadata, excerpts, the tracked-file index
  and content, projects, archive entries, and the derived symbol and project-digest tables. They
  are mutable working state.
- Each record is stored as JSON text, the `memops` type's JSON encoding (its fields: "Storage and
  record formats"), beside the key columns its queries use; an excerpt is stored as its bytes. The
  `sqlite3` shell reads a record's fields with `json_extract`. `CheckDerivedState` names drift as
  `<db>#symbols` and `<db>#digests/<project id>`.
```

**As it stands:**

```markdown
- A value superseded within a day before its seal is not kept, as under the git backend.
```

**Becomes:**

```markdown
- A value superseded within a day before its seal is not kept.
```

**As it stands:**

```markdown
1. `JournalTurn` appends to the turn journal (`internal/opstate`, fsync), the same file the git
   backend uses, so the prompt and response are durable before the model call and before any
   write.
2. The first write after the journal is armed opens the turn's transaction; every write until
   `CommitTurn` or `ReleaseTurn` joins it.
3. `CommitTurn` records the turn id as the last committed turn inside the transaction, commits, then
   truncates the journal. `ReleaseTurn` commits a transaction that holds writes, as the git
   backend falls back to `CommitTurn`, and otherwise only truncates the journal.
```

**Becomes:**

```markdown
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
```

**As it stands:**

```markdown
  is kept raw, as `recovery/torn-journal-<sha8>.jsonl`, and reported as
  `recovery.journal-recovered` too, under both backends.

`Reconcile` also completes a torn final line of the event log through `internal/eventlog`, as
under the git backend (SPEC §4.5.8). It emits no `recovery.unrepairable`: archival commits its
entry and its history rows in one transaction, so no crash leaves an archive entry to repair. A
corrupted entry is refused at restore and reported by `Verify`.
```

**Becomes:**

```markdown
  is kept raw, as `recovery/torn-journal-<sha8>.jsonl`, and reported as
  `recovery.journal-recovered` too.

`Reconcile` also completes a torn final line of the event log through `internal/eventlog`
(SPEC §4.5.8). SPEC §4.5.8 (4)'s unrepairable archive entry cannot arise here, so nothing logs
`recovery.unrepairable`: archival commits its entry and its history rows in one transaction, so
no crash leaves an archive entry to repair. A corrupted entry is refused at restore and reported
by `Verify`.
```

**As it stands:**

```markdown
Derived tables are rebuilt when a commit has landed since the last rebuild. That is the git
backend's derived-stale rule, so composition reads the same digests under both backends.

**Day seal.** Each poll, `MaybeDayBarrier` seals the day before the current clock day if it is
unsealed. That is the git backend's barrier, so the two backends seal the same days and write the
same `store.day-sealed` lines.

The seal is anchored the way the git backend's is, on its turn repository's latest commit:
```

**Becomes:**

```markdown
Derived tables are rebuilt when a commit has landed since the last rebuild.

**Day seal.** The day seal is SPEC's day rollover (SPEC §4.5.8 (5)); this document calls it the
day seal. Each poll, `MaybeDayBarrier` seals the day before the current clock day if it is
unsealed, and writes one `store.day-sealed` line per sealed day.

The seal is anchored on the store's committed turns:
```

**As it stands:**

```markdown
- after the first seal, the seal follows the last sealed day and no longer consults the commit
  day, as the git backend follows its last sealed day. A write after midnight never holds back
  yesterday's seal.
```

**Becomes:**

```markdown
- after the first seal, the seal follows the last sealed day and no longer consults the commit
  day. A write after midnight never holds back yesterday's seal.
```

**As it stands:**

```markdown
5. record the day's lifecycle events, read from the sealed day's event log the way the git backend
   derives its tags (`internal/eventlog`), in a table keyed by kind, id and event. The seal's own
   `archive.archived` lines are written after it commits, so they are recorded at the next seal.
   An unreadable log is warned about and does not refuse the seal, as under the git backend;
```

**Becomes:**

```markdown
5. record the day's lifecycle events in a table keyed by kind, id and event, read from the event
   log by `eventlog.LifecycleEvents`: `thread.created` as a thread created, `retire.complete` as a
   thread retired and `project.created` as a project created, each on the sealed day, and
   `archive.archived` as a thread archived, on any day. The seal's own `archive.archived` lines
   are written after it commits, so they are recorded at the next seal. An unreadable log is
   warned about and does not refuse the seal;
```

**As it stands:**

```markdown
- `Consolidate` runs a WAL checkpoint, and `MaybeGC` is best-effort and may do nothing.
- SPEC §3.11 "gc cadence" under SQLite: the history tables only grow, as permanent history does
  under git. Nothing accumulates beside the content for compaction to remove. Rows are stored in
```

**Becomes:**

```markdown
- `Consolidate` runs a WAL checkpoint.
- SPEC §3.11 "gc cadence": the history tables only grow, as permanent history does. Nothing
  accumulates beside the content for compaction to remove. Rows are stored in
```

**As it stands:**

```markdown
- The home-format revision is stored in the database and follows the same revision line as the git
  backend's. Stamping a store from below revision 5 adds the archive entries' positions in the
  stamp's transaction, filling each existing entry's with its thread's latest non-tombstone
  history rows.
```

**Becomes:**

```markdown
- The home-format revision is stored in the database (SPEC §9.1). `Init` records the current
  revision when it creates the store, and nothing rewrites it. The format check
  (`memops.GateHomeFormat`) proceeds on the current revision, refuses a newer one unless
  `--allow-newer-home` is given, and refuses an older one, naming both revisions. A populated
  store whose revision is unrecorded (`home_format` NULL) is refused as an invalid revision. A
  store directory with no `mempro.db` holds no store: `mempro init` creates one there, leaving any
  other file alone; every other verb writes nothing there and fails at its first store read with
  the adapter's `no store database` error. A `mempro.db` whose schema a failed first `Init` never
  committed is treated the same, and `mempro init` completes it. Not built (ROADMAP "Store format
  migration and adoption"): adopting a store written in an earlier format revision into the
  current format and into permanent history, as SPEC §9.1 and §4.5.8 (8) require; it is required
  before release.
```

**As it stands:**

```markdown
Each is walked by the crash scenarios both backends run, and each joins `crashScenarioCoverage`.
The harness models a kill by closing the crashed adapter's database, which abandons its open
transaction, before it reopens the store.
```

**Becomes:**

```markdown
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
  current-state tables and the `directives/` files. Given a sealed day N, it reads, per key, the
  latest history row from a seal at or before N, omitting a key whose latest row is a tombstone,
  and the latest `directive_history` row at or before N. A day with no `days` row is refused with
  `memops.ErrDayNotSealed`. Derived tables and the tracked-file tables are never yielded.

`cmd/store.go` prints each day as one JSON line
`{"day":<index>,"date":"<YYYY-MM-DD>","events":[{"kind":…,"id":…,"event":…,"at":…}]}` and each
record as one JSON line `{"kind":…,"key":…,"record":<the stored JSON>}`, or, for an excerpt or a
directive, `{"kind":…,"key":…,"text":"<its bytes>"}`.
```

