# [Automatic vs model-controlled](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/automatic-vs-model-controlled.md)

**As it stands:**

```
- The service owns the store directory's git repositories through `internal/autogit` (in-process
```

**Becomes:**

```
- Under the git backend, the service owns the store directory's git repositories through
  `internal/memops/fileadapter/internal/autogit` (in-process
```

**As it stands:**

```
`internal/autogit/autogit.go:60`
```

**Becomes:**

```
`internal/memops/fileadapter/internal/autogit/autogit.go`
```
