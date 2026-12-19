# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**CODE:**
- `Verify` always checks every archive entry; it takes no depth option, and `mempro verify` and
  the harness call the same operation.
  - The git backend moves `VerifyArchiveResolvable`'s check into its `Verify`: resolve the capture
    commit and compare the subtree hash.
  - The SQLite backend recomputes each entry's hash.
- The harness records a `verify_ms` histogram, one sample per `Verify` call, among the noise keys.
- Plan-facing measurement: the plan runs `just DURATION=28d sim` at the commit before its first
  package and again after its last, and records both wall times and the second run's `verify_ms` in
  the commit.

**TEST:**
- New — integration through the built `mempro` binary on a store with one archived thread whose
  archived bytes the backend's test support corrupted. `mempro verify` exits non-zero and names
  the thread; on the intact store it exits 0.
  - Oracle: the §4.1 line.
  - Setup: the real binary with `--home`, the store built through the port; run once per backend.
  - Fails on a `Verify` that skips archived threads.
- Obsolete — the harness's separate `VerifyArchiveResolvable` invariant, deleted.

