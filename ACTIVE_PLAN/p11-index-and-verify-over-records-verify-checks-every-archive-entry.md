# P11 `index` and `verify` over records; `Verify` checks every archive entry

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - "Shared logic" in
    [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
    `BuildSymbols` and `BuildDigests` take records, `SymbolRecord` moves to `index`, and
    `verify`'s record checks take records.
  - [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): CODE (the git half), and the
    git run of the binary TEST.
- **Facts:** `git grep -l` per name →
  - `SymbolRecord`: `internal/index/{digests,index,index_test,symbols,symbols_test}.go`,
    `internal/memops/fileadapter/fileadapter_barrier_test.go`,
    `internal/store/{jsonl,jsonl_test,types}.go`.
  - `BuildSymbols`, `BuildDigests`: only in `internal/index`.
  - `checkSpine`, `checkProjectMeta`: only in `internal/verify/verify.go`.
  - `VerifyArchiveResolvable`'s check is at `internal/scenarios/invariants.go:438`.
- **Scope:**
  - `index` and `verify` expose pure functions over records and project metas.
  - The path-taking wrappers (`index.Rebuild`, `index.Check`, the file-structure checks,
    `verify.Verify(paths)`) stay where they are until P19. `internal/recovery` and
    `internal/autogit` import them, and those two packages cannot import from under
    `fileadapter/internal/` until they move there.
  - `fileadapter.Verify` resolves each archive entry's capture commit and compares the subtree
    hash. It takes no depth option.
  - New binary test, git run: build the store through the port with one archived thread, and let
    `fileadaptertest` corrupt that thread's archived bytes.
    - On the corrupted store, `mempro verify` exits non-zero and names the thread.
    - On the intact store, it exits 0.
- **Done-line:** `just build`, `just test` pass. P14 names this run as its precondition.

