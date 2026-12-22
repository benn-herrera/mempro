# B15 Embedding flushes write a decision line

- **Fixes:** PR-54 (R11-F4, the service's half). Runs only where the
  [decision line](decisions-for-the-user-at-approval.md) on new read surfaces is accepted; declined,
  B15 is dropped.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/recall/measure/measure.go`, its tests; ARCHITECTURE
  `testing-as-the-measurement-instrument/event-log-format.md` (`recall` row),
  `storage-and-record-formats/store-directory-layout.md` (`working-set.json`'s `active_threads` as
  the active set's read surface).
- **Work.** A completed flush of a thread's vectors logs `recall.indexed thr=<id>`.
- **Facts.** `git grep -n 'LogCategoryRecall' -- internal/recall/measure/measure.go` → `index-error`,
  `flush-backlog`, `W1-diag*`, no success line. `internal/opstate/workingset.go:15` →
  `active_threads`.
- **Test entry.** New `TestFlushLogsIndexed`, beside the existing flush tests
  (`incremental_flush_internal_test.go`): a
  completed flush logs one `recall.indexed` line for the thread; a failed embed logs none. Unit.
  Fails on a line written before the cache write.
- **Check:** `just test-run ./internal/recall/measure TestFlushLogsIndexed` fails before the line is written: no `recall.indexed` line.
- **Done-line:** `just test` and `just docs-check-links` pass.

