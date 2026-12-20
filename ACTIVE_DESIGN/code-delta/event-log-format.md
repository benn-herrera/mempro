# [Event log format](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md)

**CODE:**
- Both adapters emit the `store.*` lines at the port operations the row names, through
  `internal/eventlog`, with `backend=` last; its value comes from `internal/memops/backend`'s
  names.
- Each `store.*` line is written after the commit point it records. Its name comes from the
  adapter's constructor argument, which `internal/memops/backend` supplies:
  `fileadapter.New(dir, name)`.
- Under the git backend, the clean-tree test that gates `Checkpoint` and every other commit made
  only for a dirty tree ignores changes confined to `logs/` (ARCHITECTURE "Commit cadence",
  "Log-only changes").
- The git backend keeps its `recovery.*` and `barrier.*` lines.
- The SQLite backend emits `recovery.journal-recovered` where SPEC §4.5.8 requires it, and the
  `archive.*`, `dedup.*`, `project.created` and `workset.warning` lines the git backend emits for
  the same events. It never emits `recovery.unrepairable`: SPEC §4.5.8 requires that line for an
  archive entry that recovery cannot repair, and SQLite's archival is one transaction, so it
  leaves none ("SQLite backend", "Recovery").

**TEST:**
- New, in the contract suite — the scripted sequence's `store.*` lines carry the adapter's backend
  name, and there is one `turn-committed` per committed turn. Oracle: the event-log row. Fails on a
  missing or misnamed line.
- The cross-backend equality test also fails on a backend-specific event name.
- Kept as invariants: `TestCheckpoint_CleanTreeIsBenignNoOp`
  (`internal/memops/fileadapter/fileadapter_checkpoint_test.go`) and
  `TestCheckpoint_SessionCloseBackstopIsNoOp` (`internal/turn/checkpoint_test.go`) keep their
  expectations. A `store.*` line that left the tree dirty would make the checkpoint commit and
  fail them.

