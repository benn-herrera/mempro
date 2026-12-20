# P20 `internal/memops/sqliteadapter`

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [SQLite backend](../ACTIVE_DESIGN/code-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md.md):
    CODE, and the TEST items `memopstest.Run`, "history is insert-only" and "read-your-writes".
  - Behavior: the new leaf
    [SQLite backend](../ACTIVE_DESIGN/architecture-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md-new-leaf.md),
    read as the specification. P24 writes it into ARCHITECTURE.
  - [Event log format](../ACTIVE_DESIGN/code-delta/event-log-format.md): the SQLite backend's lines.
- **Dependency:** first write the vetting record that
  [Dependencies](../PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/dependencies.md) requires, then
  run `just add-dependency modernc.org/sqlite`. Plan-time figures, to be re-measured:
  - pkg.go.dev shows v1.64.0, published 2026-12-01, and flags a newer latest version;
  - imported by 10,072 modules;
  - license BSD-3-Clause;
  - not deprecated;
  - its `go.mod` requires 5 direct and 6 indirect modules.
- **Scope:**
  - New `internal/memops/sqliteadapter`, with its schema and migrations under its `internal/`.
    The full schema a fresh store gets is one file,
    `internal/memops/sqliteadapter/internal/schema/schema.sql`, embedded with `//go:embed`.
  - Opening an existing store writes nothing, as the leaf's "Connection and reads" states:
    - WAL mode is set only at creation;
    - `synchronous` and `foreign_keys` are per-connection settings;
    - no migration runs on open.

    So `mempro thread show` can read beside a running service.
  - New `sqliteadaptertest`, holding the corruption hook.
  - `ProposeRecall` calls `scoring.ProposeFromIndex`.
  - Shared logic is called, never copied: `memops`, `index`, `verify`, `dedup`, `opstate` and the
    directive reader. Logic both adapters need is extracted from the git adapter and called by
    both:
    - in `memops` (`memops_records.go`): `DayIndexOf`, `NextThreadID`, `NextProjectID`,
      `DefaultProjectMeta`, `ResolveProject`, `ThreadBody`, `RestoredThread`, and also
      `ThreadFilter.Match`, `ClearedOpTurn`, and the event-log action constants and renderers;
    - `opstate/paths.go`;
    - `directive/seed.go`, and `directive/entrymax.go` (moved from `structcheck`);
    - `eventlog/lifecycle.go` (`LifecycleEvents`).

    `store.NextThreadID` and `NextProjectID` stay only as one-line wrappers over the `memops`
    functions.
  - `backend.SQLite` (`"sqlite"`) and a `backend.Open` branch to `sqliteadapter.New` land here,
    because `memopstest.Run` opens a backend by name. Detection, the marker, the refusals,
    `init` and the `cmd` cases stay in P21. Until P21, a store with no setting opens as git, and
    nothing outside tests creates a SQLite store.
  - The leaf's "Recovery", "Day seal" and "Cold storage" paragraphs state what this package
    implements:
    - derived tables rebuilt before the history copy;
    - one day sealed per poll, matching the git backend;
    - lifecycle reads best-effort;
    - standalone archival labelled with today's day;
    - restore leaves the tracked-file index empty;
    - a malformed journal kept raw;
    - records stored as JSON text;
    - no `recovery.unrepairable` line.
  - `Reconcile` completes a torn final event-log line through `internal/eventlog`, as SPEC
    §4.5.8 requires of both backends. The draft that came back from execution lacked this.
  - No crash points yet; they are P22.
- **Commit body:**
  - the vetting record;
  - why the format sits outside
    [Serialized data is debuggable](../PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/serialized-data-is-debuggable.md):
    a backend you can switch to for iteration speed, inspected with the `sqlite3` shell.
- **Done-line:** `just build`, `just test` pass.

