# P18 Port trims: git-only fields leave the port

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** "Port surface" in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
  the `ArchiveEntry` fields, `PendingCompletion` and `RecoveryReport.Pending`, the
  `DayBarrierResult` concession comment, and the package doc.
- **Facts:**
  - `ArchiveEntry` is at `internal/memops/memops_archive.go:28`.
  - After P14,
    `git grep -n -E '\.(CommitHash|ParentCommitHash|TreeHash|OriginalPath)\b' -- cmd internal/turn internal/scenarios`
    returns no use of these fields. `turn/chain.go:162` matches, but it is `isCommitHash`.
  - `PendingCompletion` and `RecoveryReport.Pending` (`memops_recovery.go:49-75`) are used in
    `fileadapter_barrier.go`, `fileadapter_recovery.go`, `internal/recovery/recovery.go` and
    `fileadapter_barrier_test.go`. The harness read at `restart.go:154` left in P15.
  - `DayBarrierResult`'s git-only fields are at `memops_barrier.go:27-37`.
- **Scope:**
  - The four hash fields move to a git-backend archive record. `archive/index.jsonl` keeps its
    JSON keys and form, which `archive_index_test.go` pins.
  - `PendingCompletion` moves into `recovery`.
- **Done-line:** `just build`, `just test` pass.

