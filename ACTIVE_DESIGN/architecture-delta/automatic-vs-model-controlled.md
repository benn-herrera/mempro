# [Automatic vs model-controlled](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/automatic-vs-model-controlled.md)

**As it stands:**

```markdown
The service performs many operations the model cannot. Most notably **git**:

- Under the git backend, the service owns the store directory's git repositories through
  `internal/memops/fileadapter/internal/autogit` (in-process
  go-git) at the cadence of the turn and history repositories (see "Crash recovery and the turn
  and history repositories"). No git hook: systemic checks `CheckDerivedFresh` (wraps
  `mempro index check`) and `CheckSpineIntegrity` (wraps `mempro verify`), parameterized
  only by paths, are passed per call as `GitCheckFlags` (`preFlags`/`postFlags`, 64 slots: a `uint64` bitmask of check functions; `internal/memops/fileadapter/internal/autogit/autogit.go`) and are
  applied to history-repository writes; turn-repository commits run none. Operation-tied
  verifications live in purpose-specific wrappers composing `autogit.Checkout`.
- Commits take their author and committer identity from the memory store's git config, falling back to `mempro <mempro@localhost>`; they are not cryptographically signed
  (`store.CommitSignature`).
- The service never reads the user's workspace repository; its only git is the store directory's
  turn and history repositories.
- The memory service exposes no git tool for the store directory. The agent has opencode's shell,
  which can reach it, and nothing blocks it; crash recovery treats a broken hand-edit as legitimate
  (quarantine, never delete). The service is the only writer of the store directory by
  design; enforcing it is ROADMAP B12.
```

**Becomes:**

```markdown
The service performs many operations the model cannot. Most notably the memory store's
**commits**:

- The service commits the store itself, at the turn and day-seal cadence of "SQLite backend",
  with no user acknowledgement and no model. Every write to permanent history runs the record
  checks `mempro verify` runs first (SPEC §8.3); a turn's commit runs none.
- The service never reads the user's workspace repository.
- The memory service exposes no tool for the store directory. The agent has opencode's shell,
  which can reach it, and nothing blocks it. The service is the only writer of the store directory
  by design; enforcing it is ROADMAP B12.
```

