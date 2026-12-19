# [Hook-driven turn phases](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/index.md)

**As it stands:**

```
`workset.Compose` is a pure renderer reached through the `MemoryOps.ComposeWorkingSet` port.
```

**Becomes:**

```
`workset.Compose` is a pure renderer called by `internal/compose` over port reads.
```
