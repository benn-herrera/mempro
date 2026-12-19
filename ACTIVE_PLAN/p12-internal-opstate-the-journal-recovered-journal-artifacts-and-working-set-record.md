# P12 `internal/opstate`: the journal, recovered-journal artifacts and working-set record

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** "Shared logic" (the `opstate` item) in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md);
  [Module map](../ACTIVE_DESIGN/code-delta/module-map.md).
- **Facts:** the sources move with their tests:
  - `internal/store/journal.go`: `JournalKind`, `JournalRecord`, `AppendJournal`,
    `JournalOwner`, `ScanJournal`, `TruncateJournal`;
  - `internal/store/workingset_ops.go`: `SaveWorkingSet`, `LoadWorkingSet`;
  - `internal/recovery/artifact.go`: the unexported `preserveJournalContent`,
    `quarantineTornJournal`, `renderArtifact` and `sanitizeName`.

  `git grep -l -w <name> -- '*.go'` lists the references (files in `internal/memops/fileadapter/`
  are given by base name):
  - `AppendJournal`: `fileadapter_archive_marker_test.go`, `fileadapter_checkpoint_test.go`,
    `fileadapter_recovery.go`, `internal/recovery/recovery_test.go`,
    `internal/turn/pipeline_test.go`.
  - `JournalOwner`: `cmd/reconcile_test.go`, `fileadapter_recovery.go`,
    `fileadapter_recovery_test.go`, `internal/store/marker.go`, `pipeline_test.go`.
  - `ScanJournal`: `cmd/reconcile_test.go`, `fileadapter_recovery_test.go`,
    `internal/recovery/recovery.go`, `recovery_test.go`, `pipeline_test.go`.
  - `TruncateJournal`: `fileadapter_checkpoint_test.go`, `fileadapter_recovery.go`,
    `fileadapter_recovery_test.go`, `recovery.go`, `recovery_test.go`.
  - `JournalKind`: `fileadapter_recovery.go`.
  - `store.SaveWorkingSet`: `fileadapter.go`.
  - `store.LoadWorkingSet`: `fileadapter.go`, `internal/memservice/recall_return_live_test.go`.
- **Scope:** move the sources and update every reference. `opstate` imports neither `store` nor
  `recovery`; it takes directories and file paths. File names and on-disk forms do not change.
- **Done-line:** `just build`, `just test` pass.

