# B13 Go defects no other item fixes

- **Fixes:** PR-46; PR-50's code variants ("substrate", "with a checkpoint").
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/recall/measure/veccache.go`; `internal/opstate/workingset.go`,
  `internal/opstate/artifact.go` and their callers (`sqliteadapter/threads.go:421`,
  `sqliteadapter/turn.go:268,276`); `internal/dedup/update.go` and `sqliteadapter/threads.go`
  (`trackedContent`); `internal/memservice/service.go`; `internal/turn/phases.go`
  (`ComposeRequest`) and its callers; `ReleaseTurn`'s error label; `threadRows.bodyBytes`;
  `internal/frontmatter/frontmatter.go`; `cmd/main.go:199`, `cmd/version.go:17`, `cmd/serve.go`
  command text, `internal/version/version.go:139`; their tests.
- **Work.**
  - R1-W9: delete `writeFileAtomic`; call `atomicfile.Write`.
  - R7-W1: drop `opstate`'s injected writer; it calls `atomicfile.Write`.
  - R7-W2: the tracked-content reader returns not-found apart from an error; not-found keeps the
    no-diff change; an error fails `UpdateTracked` and rolls the write back.
  - R1-N3: `ComposeRequest` returns the system prompt and history; `RunWithInfo` appends the user
    message; the service stops slicing by position.
  - R1-N4: a session's closed ids are pruned once a later turn closes; a load's `eventSeq` and
    `connected` entries go when a newer load connects.
  - R7-N1, R7-N2, R7-N3: `ReleaseTurn` names its own failure; `bodyBytes` returns the error;
    `frontmatter.Split` finds the closing delimiter in one pass.
  - Command text says "memory store" and "commit point" (inventory).
- **Facts.**
  - `git grep -n 'writeFileAtomic' -- internal` → `veccache.go:155,359,430`.
  - `git grep -n 'ComposeRequest(' -- '*.go'` → `internal/memservice/service.go:377`,
    `internal/turn/turn.go:598,604`, `internal/turn/phases_test.go:28,75`,
    `internal/turn/recall_test.go:431`.
  - `git grep -n -e 'opstate.SaveWorkingSet(' -e 'WriteRecoveredJournal(' -e 'PreserveTornJournal(' -e 'SaveWorkingSet(path' -e 'SaveWorkingSet(""' -- '*.go'`
    → `sqliteadapter/threads.go:421`, `sqliteadapter/turn.go:268,276`, `opstate/artifact.go:25,46`,
    `opstate/workingset.go:23`, `opstate/workingset_test.go:22,59`.
  - `git grep -n 'UpdateTracked(' -- '*.go'` → `dedup/update.go:37`, `dedup/update_test.go` (seven
    calls), `sqliteadapter/threads.go:524`.
  - `git grep -n -i substrate -- cmd internal/version ':!*_test.go'` → `cmd/main.go:199`,
    `cmd/version.go:17`, `internal/version/version.go:139` among comments.
- **Test entry.**
  - New `TestUpdateTrackedFailsOnCorruptPrevious` (`internal/dedup`): a `prev` returning a
    hash-mismatch error fails the update; not-found records the change with no diff. Unit. Fails on
    any swallowed error.
  - New `TestClosedIDsPrunedAfterLaterClose` (`internal/memservice`): after turn 2 of a session
    closes, a late event for turn 1's assistant message is not dropped as closed, and the set holds
    turn 2's ids only. Unit through the harness. Fails on an unpruned set.
  - Changes `version_test.go:81` to the new field label.
- **Check:** `just test-run ./internal/dedup TestUpdateTrackedFailsOnCorruptPrevious` and
  `just test-run ./internal/memservice TestClosedIDsPrunedAfterLaterClose` fail before the change
  completes.
- **Done-line:** `just test` passes.

