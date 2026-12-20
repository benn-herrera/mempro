# P35 The port names no backend mechanism

- **Lifetime:** shipped. **Rating:** expert.
- **Review:** R6, and the review note on comments that cite history.
- **Precondition:** P34 landed. Both edit
  `internal/memops/fileadapter/internal/recovery/recovery_test.go`.
- **Facts:**
  - [Port-and-adapter at the memory store boundary](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md)
    `:23-25`: the port "never names the mechanism: git repositories, commits and trees are the git
    backend's, transactions the SQLite backend's". Its concession list (`:51-54`) names only
    `DayBarrierResult`'s `DailyLooseObjects`, `DailyIndexEntries` and `MorningInitDuration`.
  - `git grep -n -E 'git|thread\.md|autogit|Folds in|future SQLite|SQLite adapter would|worktree|cell-3|\.git' -- internal/memops/memops.go`
    → 35 lines: `:9`, `:11`, `:25`, `:58`, `:78`, `:80`, `:90`, `:97`, `:100`, `:116`, `:166`,
    `:173`, `:183`, `:198`, `:199`, `:206`, `:246`, `:261`, `:270`, `:288`, `:316`, `:347`, `:357`,
    `:362`, `:363`, `:381`, `:456`, `:469`, `:477`, `:495`, `:503`, `:506`, `:507`, `:522`, `:530`.
    These are git mechanics, "Folds in store.X" clauses naming a package the port cannot import, and
    "a future SQLite adapter". `:28` says "The current adapter ignores the field."
  - `memops.go:24-25` names three concessions: `RecoveryReport.AdoptCommit`,
    `ArchiveResult.CommitHash` and the `DayBarrierResult` measures.
  - `ArchiveResult.CommitHash` (`internal/memops/memops_archive.go:69-71`, doc at `:13`):
    `git grep -n -E '(res|result|r)\.CommitHash' -- '*.go'` →
    `internal/memops/fileadapter/fileadapter_archive.go:506` (set), and
    `internal/memops/fileadapter/fileadapter_test.go:1101`, `:1144`, `:1145`, `:1189` (read). There
    is no reader outside the git adapter. The archive index entries carry the same hash
    (`store.ArchiveEntry.CommitHash`, `internal/memops/fileadapter/internal/store/archive_index.go:31`).
  - `RecoveryReport.AdoptCommit` (`internal/memops/memops_recovery.go:109-111`, doc at `:11-12`,
    read by `Quiet` at `:135`): `git grep -n 'AdoptCommit' -- '*.go'` → set at
    `internal/memops/fileadapter/internal/recovery/recovery.go:677`, and read at
    `recovery_test.go:885` and `:988`. Both reads check only that it is non-empty.
  - Comments that cite history, against AGENTS.md "Coding" (a comment never cites a decision,
    review id or project document):
    - `git grep -n -E 'TODO\(phase-2-yaml\)|MAD coding-standards|R4 recovery matrix' -- '*.go'` →
      `internal/directive/entrymax.go:25`,
      `internal/memops/fileadapter/internal/store/atomic.go:11` and `:38`.
    - `internal/atomicfile/atomicfile.go:2` says "the store's own writes go through the store
      package", which names a package now internal to the git adapter.
- **Scope:**
  - `internal/memops/memops.go`:
    - Each doc comment that the search above returns is restated in the port's terms, or deleted.
      Each keeps what the method guarantees its caller and drops how a backend achieves it. For the
      seven methods the port leaf names (`JournalTurn`, `CommitTurn`, `ReleaseTurn`, `Reconcile`,
      `MaybeDayBarrier`, `ArchiveThreads`, `RecoverThread`), it states the leaf's outcome.
    - A git detail the `fileadapter` method's doc lacks moves there.
    - `MaybeGC` and `Consolidate` are described as store maintenance, best-effort.
    - The package doc names both adapters.
    - `:24-25` names `DayBarrierResult`'s measures as the one concession.
  - `ArchiveResult.CommitHash` leaves the port. `fileadapter_test.go` reads the batch's deletion
    commit from the archive index entries, which `:1144` already compares against.
  - `RecoveryReport.AdoptCommit` becomes `Adopted bool`. It is set where `recovery.go:677` sets
    the hash, and read by `Quiet` and by `recovery_test.go:885` and `:988`. The concession comments
    at `memops_archive.go:13` and `memops_recovery.go:11-12` are deleted.
  - Comments:
    - `entrymax.go:25` states what the line-grep does not handle, without the tag;
    - `atomic.go:11` and `:38` drop the review and matrix citations;
    - `atomicfile.go:2` states what the package is for, without naming another package.
  - The port leaf's concession list stays as it is. It already names only `DayBarrierResult`.
- **Check:**
  `git grep -n -i -E 'thread\.md|autogit|folds in|future SQLite|SQLite adapter would|worktree|cell-3|\.git|git (deletion|commit|history|tree|init)|go-git|packfile|loose .*object' -- internal/memops/memops.go`.
  At `f52f978` it returns 31 lines: `:11`, `:78`, `:80`, `:90`, `:97`, `:100`, `:116`, `:166`,
  `:173`, `:183`, `:198`, `:199`, `:206`, `:246`, `:261`, `:270`, `:288`, `:316`, `:347`, `:362`,
  `:363`, `:381`, `:382`, `:456`, `:477`, `:495`, `:503`, `:506`, `:507`, `:522`, `:530`. After the
  package it returns no output.
- **TEST:** none. Behavior is unchanged. The changed reads in `fileadapter_test.go` and
  `recovery_test.go` keep their expectations, and the done-line confirms that nothing else breaks.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
