# [Port-and-adapter at the memory store boundary](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md)

**As it stands:**

```markdown
every test outside an adapter. Two adapters implement it, one per backend:
`internal/memops/fileadapter`, the git backend (JSONL + markdown + YAML frontmatter + TOML + go-git
on the store directory), and `internal/memops/sqliteadapter`, the SQLite backend (see "SQLite
backend"). `internal/memops/backend` opens the one the store directory and the `[store] backend`
setting select (SPEC §8.2.2), and defines the setting's key, its values and the default once.
Outside the adapters, their test-support packages and `internal/memops/backend`, no package imports
an adapter or spells a backend name.

**The boundary is the compiler's.** Each adapter keeps its storage packages under its own
`internal/` directory — the git backend's `store`, `autogit`, `recovery`, `derived` (derived-file
read/write) and `structcheck` (file-structure checks) — so Go refuses an import of them from outside
the adapter.
```

**Becomes:**

```markdown
every test outside an adapter. One adapter implements it: `internal/memops/sqliteadapter`, the
SQLite backend (see "SQLite backend"). `internal/memops/backend` opens it for the `[store]
backend` setting (SPEC §8.2.2) and defines the setting's key, its one value and the default once.
Outside the adapter, its test-support package and `internal/memops/backend`, no package imports an
adapter or spells a backend name. The port and its contract suite are kept so that another backend
can replace this one behind them.

**The boundary is the compiler's.** The adapter keeps its storage code under its own `internal/`
directory, so Go refuses an import of it from outside the adapter.
```

**As it stands:**

```markdown
archived threads restore against an integrity hash (`ArchiveThreads`, `RecoverThread`). It never
names the mechanism: git repositories, commits and trees are the git backend's, transactions the
SQLite backend's.

**Logic both backends need is written once, outside them:** pure policy and record checks in
```

**Becomes:**

```markdown
archived threads restore against an integrity hash (`ArchiveThreads`, `RecoverThread`), and the
sealed days and the records as of any of them read back (`ListSealedDays`, `DumpRecords`). It
never names the mechanism: transactions, tables and history rows are the adapter's.

**Logic a backend needs beyond storage is written once, outside it:** pure policy and record checks in
```

**As it stands:**

```markdown
transactions and recovery, and calls those. `internal/memops/memopstest` holds the port's contract
suite, which each adapter's tests run, so both backends answer to one set of expectations.

**The event log is outside the port.** It is an append-only file per day under `logs/`, written by
`internal/eventlog` for both backends. It is a record of decisions, not memory store data: a line
survives a turn rollback under either backend, and a person reads it with the same tools whichever
backend holds the store. `MemoryOps.Log` and `EmitDelta` are the application's handle to it; the
git backend also commits the day's log file with each turn, because git tracks the whole store
directory.
```

**Becomes:**

```markdown
transactions and recovery, and calls those. `internal/memops/memopstest` holds the port's contract
suite, which the adapter's tests run, and which any replacement backend answers to as well.

**The event log is outside the port.** It is an append-only file per day under `logs/`, written by
`internal/eventlog`. It is a record of decisions, not memory store data: a line survives a turn
rollback, and a person reads it with ordinary text tools. `MemoryOps.Log` and `EmitDelta` are the
application's handle to it.
```

**As it stands:**

```markdown
The harness's backend-specific footprint measures (the git backend's loose objects and packed
bytes) come from that backend's test-support package (`fileadapter/fileadaptertest`); the
backend-neutral `store_bytes_final` walks the store directory.

**Port concessions** (Port abstraction policy, rule 4): `DayBarrierResult`'s `DailyLooseObjects`,
`DailyIndexEntries` and `MorningInitDuration` are git-backend measures sampled inside the day
rollover, where no probe reaches; other backends leave them zero. Revisit when the
turn-repository re-baseline trigger is wired or dropped.
```

**Becomes:**

```markdown
The harness's store footprint measure, `store_bytes_final`, walks the store directory.
```

