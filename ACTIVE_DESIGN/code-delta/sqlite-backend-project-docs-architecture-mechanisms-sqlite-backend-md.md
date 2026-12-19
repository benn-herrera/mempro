# SQLite backend (`PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`)

**CODE:**
- Add `modernc.org/sqlite` with `just add-dependency`, its vetting record in the commit message
  (CONVENTIONS "Dependencies").
- `internal/memops/sqliteadapter` implements every `MemoryOps` method as the leaf states:
  - its schema and migrations sit under its `internal/`. The full schema a fresh store gets is
    one SQL file, `internal/memops/sqliteadapter/internal/schema/schema.sql`, which the adapter
    embeds with `//go:embed`. The recall-session grader's test executes the same file to build
    its fixture (see the §2.1 entry);
  - insert-only triggers guard the history tables;
  - the turn transaction opens at the first write after the journal is armed;
  - reads run through the open transaction from any goroutine;
  - the day seal and archival each run as one transaction, and the seal leaves tracked-file
    content out of history and copies directive bytes in;
  - `RecallCacheDir` is provided;
  - the crash points the leaf names are registered;
  - shared logic is called from `memops`, `index`, `verify`, `dedup`, `opstate` and the directive
    reader, never copied.
- `ProposeRecall` loads the registry and thread metadata and calls `scoring.ProposeFromIndex`.
- `sqliteadaptertest` provides the contract suite's corruption hook.

**TEST:**
- New — `sqliteadapter` runs `memopstest.Run`.
- New — cross-backend equality. One scripted port sequence runs on both backends: threads created
  and engaged in two projects, file events recorded, threads closed and archived under pressure
  across a day seal, one thread restored. After it:
  - `ListThreads`, `LoadThread` of every thread, `ListArchivedThreads` without timestamps, and the
    `store.*` lines without `backend=` are equal across the two backends.
  - Tier: integration at the port.
  - Oracle: the git backend's answers, which `sim-fidelity` pins against the committed baselines.
  - Setup: two real adapters on fresh temp stores, one pinned clock.
  - Fails on a SQLite adapter that rebuilds digests at a different point, orders a list
    differently, or seals a different row set.
- New — history is insert-only. After a seal, an `UPDATE` and a `DELETE` on each history table
  fail and the rows are unchanged; no tracked-file content row is in history.
  - Tier: unit, a schema invariant.
  - Oracle: the leaf and SPEC §3.9.1.
  - Fails on a missing trigger or a seal that copies tracked content.
- New — read-your-writes. While a turn's transaction holds an excerpt write, a read of that thread
  from another goroutine returns the excerpt.
  - Tier: unit.
  - Oracle: the leaf's connection paragraph.
  - Fails on a separate read connection.
- New — every registered crash point is walked: crash, close, reopen, `Reconcile`, then
  `AssertPostRecovery`. The coverage gate (`crashpoint.RegisteredNames`) fails the suite on an
  unwalked point.
  - Tier: integration through the port.
  - Oracle: the pre-crash snapshot (≤1 turn lost), the journaled bytes, and one sealed day per
    day.
  - Fails on a seal or archival that writes outside its transaction.

