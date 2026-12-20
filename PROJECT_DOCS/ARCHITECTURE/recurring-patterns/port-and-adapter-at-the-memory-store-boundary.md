### Port-and-adapter at the memory store boundary

Every reader and writer of memory store data outside a backend goes through `memops.MemoryOps`,
the conceptual operations port: the application code (`internal/turn`, `internal/recall/measure`,
`internal/compose`, `internal/memservice`, `cmd/*`), the scenario harness and its invariants, and
every test outside an adapter. One adapter implements it: `internal/memops/sqliteadapter`, the
SQLite backend (see "SQLite backend"). `internal/memops/backend` opens it for the `[store]
backend` setting (SPEC §8.2.2) and defines the setting's key, its one value and the default once.
Outside the adapter, its test-support package and `internal/memops/backend`, no package imports an
adapter or spells a backend name. The port and its contract suite are kept so that another backend
can replace this one behind them.

**The boundary is the compiler's.** The adapter keeps its storage code under its own `internal/`
directory, so Go refuses an import of it from outside the adapter.

**Durability is the adapter's.** The port says what the memory logic needs: a turn's writes commit
together (`JournalTurn`, `CommitTurn`, `ReleaseTurn`), an open recovers to the last commit point
(`Reconcile`), each day rollover seals the day before it into permanent history at most once, a gap
of days folded into that one seal (`MaybeDayBarrier`), and
archived threads restore against an integrity hash (`ArchiveThreads`, `RecoverThread`), and the
sealed days and the records as of any of them read back (`ListSealedDays`, `DumpRecords`). It
never names the mechanism: transactions, tables and history rows are the adapter's.

**Logic a backend needs beyond storage is written once, outside it:** pure policy and record checks in
`memops` and `internal/verify`, symbol and digest derivation in `internal/index`, the tracked-file
update rule in `internal/dedup`, working-set composition in `internal/compose` over port reads,
directive reading, and the operational files both keep beside the store in `internal/opstate`
(see "Module map"). An adapter holds storage,
transactions and recovery, and calls those. `internal/memops/memopstest` holds the port's contract
suite, which the adapter's tests run, and which any replacement backend answers to as well.

**The event log is outside the port.** It is an append-only file per day under `logs/`, written by
`internal/eventlog`. It is a record of decisions, not memory store data: a line survives a turn
rollback, and a person reads it with ordinary text tools. `MemoryOps.Log` and `EmitDelta` are the
application's handle to it.

Pure renderers (`internal/workset.Compose`, `internal/recall/scoring`) are **store-independent**:
they import `memops`'s plain domain types (`SpineRecord`, `Budget`, `ThreadMeta`, ...) but never
the `MemoryOps` port itself, operating only on data the caller already fetched. The pure helpers
they use (`Normalize`, `DominantSource`) are in `memops`.

The harness's store footprint measure, `store_bytes_final`, walks the store directory.

---

