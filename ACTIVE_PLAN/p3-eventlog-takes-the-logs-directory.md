# P3 `eventlog` takes the logs directory

- **Lifetime:** shipped. **Rating:** mechanical.
- **Design:** "Bypasses routed" in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:**
  - Three functions take `store.MemproPaths`: `eventlog.Log`
    (`internal/eventlog/eventlog.go:36`), `LogContextModified` (`:92`) and `LogBootstrap`
    (`bootstrap.go:26`).
  - `git grep -l -E 'eventlog\.(Log|LogBootstrap|LogContextModified)\(' -- '*.go'` lists their
    callers outside the package:
    - `cmd/main.go`;
    - in `internal/memops/fileadapter/`: `fileadapter.go`, `fileadapter_archive.go`,
      `fileadapter_barrier.go`, `fileadapter_barrier_test.go`;
    - in `internal/recovery/`: `recovery.go`, `recovery_test.go`.
  - `git grep -n -E '(Log|LogBootstrap|LogContextModified)\(' -- internal/eventlog` lists the
    in-package callers: `bootstrap.go:44`, `eventlog.go:93`, and the tests `bootstrap_test.go` and
    `eventlog_test.go`.
- **Scope:** the three functions take the logs directory. Every caller passes `paths.LogsDir`.
- **Check:** `git grep -l '"mempro/internal/store"' -- internal/eventlog` → empty.
- **Done-line:** `just build`, `just test` pass.

