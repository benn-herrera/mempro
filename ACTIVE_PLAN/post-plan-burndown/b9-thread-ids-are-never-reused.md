# B9 Thread ids are never reused

- **Fixes:** PR-07.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** mechanical.
- **Scope:** `internal/memops/sqliteadapter/threads.go` (`NextThreadID`),
  `internal/memops/memops_records.go`, `internal/memops/memopstest/contract.go`.
- **Work.** `NextThreadID` is one past the highest id over the thread registry and the archive
  entries together.
- **Facts.** `sed -n 294,301p internal/memops/sqliteadapter/threads.go` → max over the live
  registry only. `git grep -n 'NextThreadID(' -- '*.go' ':!*_test.go' ':!internal/memops/memopstest/*'`
  → `memops.go:164`, `memops_records.go:32`, `threads.go:295,300`, `internal/turn/engage.go:675`.
- **Test entry.** New contract case `ThreadIDNotReusedAfterArchival`: seed two threads, archive the
  higher-numbered one; `NextThreadID` returns neither id. Integration over the port; oracle: an id
  names one thread (SPEC §2.2). Fails on the registry-only max.
- **Check:** `just test-run ./internal/memops/sqliteadapter 'TestPortContract/ThreadIDNotReusedAfterArchival'`
  fails before the change completes.
- **Done-line:** `just test` passes.

