# [The composed request and its slots](../../PROJECT_DOCS/ARCHITECTURE/the-composed-request-and-its-slots/index.md)

**As it stands:**

```
- **File content.** `ComposeWorkingSet` loads each active-set thread's `files.jsonl` and runs one
```

**Becomes:**

```
- **File content.** `internal/compose` reads each active-set thread's tracked-file index through the port and runs one
```

**As it stands:**

```
  its excerpt, and `ComposeWorkingSet` returns a structured report of what rendered.
```

**Becomes:**

```
  its excerpt, and `internal/compose` returns a structured report of what rendered.
```
