# P23 Cross-backend equality

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** the cross-backend equality TEST items in
  [SQLite backend](../ACTIVE_DESIGN/code-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md.md)
  and [Event log format](../ACTIVE_DESIGN/code-delta/event-log-format.md).
- **Scope:** one new test, in a test package outside both adapters. It runs one scripted port
  sequence on both backends, then compares these across them:
  - `ListThreads`;
  - `LoadThread` of every thread;
  - `ListArchivedThreads`, without timestamps;
  - the `store.*` lines, without `backend=`.

  The git backend is the oracle.
- **Stop:** a difference where the git answer is the one in doubt is a finding to report.
  SQLite adapter defects the test exposes are fixed in this package.
- **Done-line:** `just build`, `just test` pass.

