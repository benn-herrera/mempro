# P8 `memopstest`: fixtures and the port contract suite; git `store.*` lines

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md)
    TEST: the contract suite, and "Obsolete — `TestFileAdapter_ImplementsMemoryOps`".
  - [Event log format](../ACTIVE_DESIGN/code-delta/event-log-format.md): CODE for the git backend's
    `store.*` lines, and TEST for the contract-suite case.
  - The `memopstest` and `fileadaptertest` items of the
    [Module map](../ACTIVE_DESIGN/code-delta/module-map.md) code entry.
- **Facts:**
  - `git grep -n '"store\.' -- '*.go'` → only `t.Fatalf` messages, so no `store.*` line exists
    today.
  - `TestFileAdapter_ImplementsMemoryOps` is in `internal/memops/fileadapter/fileadapter_test.go`.
- **Scope:**
  - New `internal/memops/memopstest`:
    - port fixtures: open a fresh store of a named backend, in a given directory or a temp one,
      and seed it through the port. The harness needs the given-directory form for
      `test/rundata/<scenario>` (P13);
    - `Run(t, open)`, with every case the TEST entry lists.
  - New `internal/memops/fileadapter/fileadaptertest`, holding the archived-bytes corruption hook.
  - `fileadapter` emits the `store.*` lines the
    [event-log row](../ACTIVE_DESIGN/architecture-delta/event-log-format.md) names, through
    `internal/eventlog`, with `backend=` last. Its value comes from `backend`'s name constant.
  - An external test file in `fileadapter` runs `memopstest.Run`.
  - Delete `TestFileAdapter_ImplementsMemoryOps`.
- **Done-line:** `just build`, `just test` pass.

