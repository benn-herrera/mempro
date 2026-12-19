# P10 Pure rules: the tracked-file update and the file-event check

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** "Shared logic" (the `dedup` and `checkFileEvents` items) and the TEST item
  "Changed — `fileadapter/recordfileevents_test.go`" in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:**
  - `git grep -l 'ApplyFileEvents' -- '*.go'` → `internal/memops/fileadapter/fileadapter.go`,
    `fileadapter_barrier_test.go`, `internal/store/trackedfiles.go`, `trackedfiles_test.go`,
    `internal/verify/verify_test.go`.
  - `checkFileEvents` appears only in `fileadapter.go`.
- **Scope:**
  - Add a pure `dedup` function over entries and events. It returns the new entries plus the
    blobs and diffs to store, and reads previous content through a callback.
    `store.ApplyFileEvents` keeps the storage and calls it.
  - `checkFileEvents` becomes a pure `memops` function.
  - In `recordfileevents_test.go`, the entry-update cases become unit tests of the `dedup`
    function with the same expectations. The storage cases stay.
- **Done-line:** `just build`, `just test` pass.

