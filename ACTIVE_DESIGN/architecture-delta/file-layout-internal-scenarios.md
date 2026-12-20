# [File layout — `internal/scenarios/`](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/file-layout-internal-scenarios.md)

**As it stands:**

```markdown
(thread registry integrity, index drift, project refs, frontmatter-registry sync, engagement consistency,
```

**Becomes:**

```markdown
(thread registry integrity, index drift, project refs, thread metadata–registry sync, engagement consistency,
```

**As it stands:**

```markdown
`TestCrashPointCoverageGate` enumerates `crashpoint.RegisteredNames()` against it. The SQLite backend's crash points join the same table, each mapped to a scenario that runs it against the SQLite backend. |
```

**Becomes:**

```markdown
`TestCrashPointCoverageGate` enumerates `crashpoint.RegisteredNames()` against it. |
```

