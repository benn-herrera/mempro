# [File layout — `internal/scenarios/`](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/file-layout-internal-scenarios.md)

**As it stands:**

```
`TestCrashPointCoverageGate` enumerates `crashpoint.RegisteredNames()` against it. |
```

**Becomes:**

```
`TestCrashPointCoverageGate` enumerates `crashpoint.RegisteredNames()` against it. The SQLite backend's crash points join the same table, each mapped to a scenario that runs it against the SQLite backend. |
```

**As it stands:**

```
from the authoritative archive index (`store.LoadArchiveIndex`, entries with `RecoveredAt == ""`)
```

**Becomes:**

```
from the authoritative archive index (`MemoryOps.ListArchivedThreads`, entries with `RecoveredAt == ""`)
```
