# P22 SQLite crash points and the crash matrix under each backend

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [SQLite backend](../ACTIVE_DESIGN/code-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md.md):
    the TEST item "every registered crash point is walked";
  - the leaf's "Crash points";
  - [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md): each matrix
    scenario runs against the backend whose point it walks.
- **Facts:** `TestCrashPointCoverageGate` is at `internal/scenarios/crash_matrix_test.go:132`, with
  `crashScenarioCoverage` in the same file. `crashpoint.RegisteredNames` is in
  `internal/crashpoint/crashpoint.go`.
- **Scope:** `sqliteadapter` registers the leaf's crash points. Each one joins
  `crashScenarioCoverage`, mapped to a scenario run under SQLite.
- **Done-line:** `just build`, `just test` pass.

