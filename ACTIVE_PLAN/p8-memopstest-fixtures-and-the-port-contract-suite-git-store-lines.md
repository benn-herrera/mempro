# P8 `memopstest`: fixtures and the port contract suite; git `store.*` lines

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
    - "Port surface", the `ThreadExcerpt.Text` item;
    - TEST: the contract suite, the "Changed" item for trimmed-read tests, and "Obsolete —
      `TestFileAdapter_ImplementsMemoryOps`".
  - [Event log format](../ACTIVE_DESIGN/code-delta/event-log-format.md):
    - CODE: the git backend's `store.*` lines, written after their commit point, and the
      clean-tree rule for log-only changes;
    - TEST: the contract-suite case and the two checkpoint no-op invariants.
  - The `memopstest` and `fileadaptertest` items of the
    [Module map](../ACTIVE_DESIGN/code-delta/module-map.md) code entry.
  - The log-only rule is stated in the
    [Commit cadence](../ACTIVE_DESIGN/architecture-delta/commit-cadence-project-docs-architecture-mechanisms-crash-recovery-and-the-turn-and-history-repositories-commit-cadence-md-new-leaf.md)
    leaf ("Log-only changes").
- **Facts:**
  - `git grep -n '"store\.' -- '*.go'` → only `t.Fatalf` messages, so no `store.*` line exists
    today.
  - `TestFileAdapter_ImplementsMemoryOps` is in `internal/memops/fileadapter/fileadapter_test.go`.
  - `internal/memops/memops_model.go:206` documents `Text` as "the excerpt body; trailing newline
    trimmed".
  - `internal/store/folio.go:257-266`: `readExcerptText` trims with `strings.TrimRight(…, "\n")`.
  - `internal/store/thread_io.go:500-520`: `AppendThreadTurn` appends `"\n"` when the excerpt
    lacks one.
  - `git grep -l 'ThreadExcerpt' -- '*.go' | grep -v _test.go` →
    - `internal/memops/fileadapter/fileadapter.go`, `workset_compose.go`;
    - `internal/memops/memops.go`, `memops_model.go`;
    - `internal/recall/exact/exact.go`;
    - `internal/recall/measure/measure.go`, `veccache.go`;
    - `internal/store/thread_io.go`.

    These are the candidate consumers of `Text` for the trim helper.
  - The checkpoint invariants: `TestCheckpoint_CleanTreeIsBenignNoOp`
    (`fileadapter_checkpoint_test.go:86`) and `TestCheckpoint_SessionCloseBackstopIsNoOp`
    (`internal/turn/checkpoint_test.go:186`).
- **Scope:**
  - `fileadapter.New(dir, name string)` takes the backend name, which `internal/memops/backend`
    passes. `backend` imports `fileadapter`, so the adapter cannot reference `backend`'s
    constant, and the name stays defined once.
  - New `internal/memops/memopstest`:
    - port fixtures: open a fresh store of a named backend, in a given directory or a temp one,
      and seed it through the port. The harness needs the given-directory form for
      `test/rundata/<scenario>` (P13);
    - `Run(t, memopstest.Backend{Name, CorruptArchive})`, with every case the TEST entry lists.
  - New `internal/memops/fileadapter/fileadaptertest`, holding the archived-bytes corruption hook.
  - `fileadapter` emits the `store.*` lines the
    [event-log row](../ACTIVE_DESIGN/architecture-delta/event-log-format.md) names, through
    `internal/eventlog`, with `backend=` last, each after its commit point.
  - The git backend's clean-tree test ignores changes confined to `logs/`.
  - Excerpt text round-trips as written:
    - `AppendThreadTurn` stops appending a newline, and `readExcerptText` stops trimming;
    - the `Text` doc line says "the excerpt body as written";
    - one `memops` helper trims trailing newlines, and every consumer in the list above that
      renders, embeds or hashes excerpt text calls it. The composition consumer is
      `workset_compose.go`, and P9 moves it with that file.
  - An external test file in `fileadapter` runs `memopstest.Run`.
  - Delete `TestFileAdapter_ImplementsMemoryOps`.
- **Done-line:** `just build`, `just test`, `just DURATION=1d sim-fidelity` pass. A moved
  `sim-fidelity` key is a finding, never re-recorded: the trim must leave composition, recall and
  vectors as they were.
