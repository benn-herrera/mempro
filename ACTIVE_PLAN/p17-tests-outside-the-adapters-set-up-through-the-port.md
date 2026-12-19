# P17 Tests outside the adapters set up through the port

- **Lifetime:** persistent. **Rating:** expert.
- **Design:** "Tests outside the adapters", and the TEST item "Changed — the tests listed under
  'Tests outside the adapters'", in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:** F3's command, restricted to `cmd`, `internal/eventlog`, `internal/memservice`,
  `internal/recall/exact`, `internal/recall/measure` and `internal/turn`, lists 48 files. The
  `internal/index` and `internal/verify` tests change with their wrappers in P19.
- **Scope:** those 48 files. They set up and observe through the port with `memopstest`
  fixtures, and their assertions stay. A test that checks a file format moves, unchanged, into a
  `fileadapter` test package.
- **Check:** F3's command over the same six directories → empty.
- **Done-line:** `just build`, `just test` pass.

