# [Port-and-adapter at the memory store boundary](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md)

**As it stands:**

```
Application code (`internal/turn`, `internal/recall/measure`, `cmd/*`) depends on `memops.MemoryOps` — the conceptual operations port — not on the
memory store directly. One adapter ships (`internal/memops/fileadapter`: JSONL + markdown +
YAML frontmatter + TOML + go-git on the store directory); callers and tests depend only on the interface.

Pure renderers (`internal/workset.Compose`, `internal/recall/scoring`) are **store-independent**:
they import `memops`'s plain domain types (`SpineRecord`, `Budget`, `ThreadMeta`, ...) but never
the `MemoryOps` port itself, operating only on data the caller already fetched. They import nothing from `internal/store`; the pure helpers they use (`Normalize`, `DominantSource`) are in `memops`. The scenario harness and its invariants read the memory store directly (`h.Paths`; `store.LoadArchiveIndex` for the archived thread set) — the test-side validator pattern, not an application-code exception.
```

**Becomes:**

```
Every reader and writer of memory store data outside a backend goes through `memops.MemoryOps`,
the conceptual operations port: the application code (`internal/turn`, `internal/recall/measure`,
`internal/compose`, `internal/memservice`, `cmd/*`), the scenario harness and its invariants, and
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

**Durability is the adapter's.** The port says what the memory logic needs: a turn's writes commit
together (`JournalTurn`, `CommitTurn`, `ReleaseTurn`), an open recovers to the last commit point
(`Reconcile`), each day rollover seals the day before it into permanent history at most once, a gap
of days folded into that one seal (`MaybeDayBarrier`), and
archived threads restore against an integrity hash (`ArchiveThreads`, `RecoverThread`). It never
names the mechanism: git repositories, commits and trees are the git backend's, transactions the
SQLite backend's.

**Logic both backends need is written once, outside them:** pure policy and record checks in
`memops` and `internal/verify`, symbol and digest derivation in `internal/index`, the tracked-file
update rule in `internal/dedup`, working-set composition in `internal/compose` over port reads,
directive reading, and the operational files both keep beside the store in `internal/opstate`
(see "Module map"). An adapter holds storage,
transactions and recovery, and calls those. `internal/memops/memopstest` holds the port's contract
suite, which each adapter's tests run, so both backends answer to one set of expectations.

**The event log is outside the port.** It is an append-only file per day under `logs/`, written by
`internal/eventlog` for both backends. It is a record of decisions, not memory store data: a line
survives a turn rollback under either backend, and a person reads it with the same tools whichever
backend holds the store. `MemoryOps.Log` and `EmitDelta` are the application's handle to it; the
git backend also commits the day's log file with each turn, because git tracks the whole store
directory.

Pure renderers (`internal/workset.Compose`, `internal/recall/scoring`) are **store-independent**:
they import `memops`'s plain domain types (`SpineRecord`, `Budget`, `ThreadMeta`, ...) but never
the `MemoryOps` port itself, operating only on data the caller already fetched. The pure helpers
they use (`Normalize`, `DominantSource`) are in `memops`.

The harness's backend-specific footprint measures (the git backend's loose objects and packed
bytes) come from that backend's test-support package (`fileadapter/fileadaptertest`); the
backend-neutral `store_bytes_final` walks the store directory.

**Port concessions** (Port abstraction policy, rule 4): `DayBarrierResult`'s `DailyLooseObjects`,
`DailyIndexEntries` and `MorningInitDuration` are git-backend measures sampled inside the day
rollover, where no probe reaches; other backends leave them zero. Revisit when the
turn-repository re-baseline trigger is wired or dropped.
```

