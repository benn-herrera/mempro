# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**CODE:**
- `Verify` always checks every archive entry; it takes no depth option, and `mempro verify` and
  the harness call the same operation.
  - The git backend moves `VerifyArchiveResolvable`'s check into its `Verify`: resolve the capture
    commit and compare the subtree hash.
  - The SQLite backend recomputes each entry's hash.
- The harness records a `verify_ms` histogram, one sample per `Verify` call, among the noise keys.
- `mempro thread show <thr_id>`: a new `thread` command with a `show` subcommand, in a new
  `cmd/thread.go`, following the cobra pattern of `cmd/archive.go`.
  - It opens the store as `version` does (`openStore`, which is `backend.Open`). It never runs
    `Reconcile` and calls no port write.
  - It runs `checkHomeFormat` and acts on the decision without writing:
    - a gate error exits non-zero with that error;
    - `StampFormat != 0` exits non-zero, naming the on-disk format;
    - `NewerAccepted` prints a stderr warning and writes no event-log entry.

    It never calls `StampHomeFormat` or `internal/eventlog`.
  - It reads the record through the existing `MemoryOps.FindThread`. The record is printed as one
    line of JSON with the field names and shape a `spine.jsonl` line has, so the git backend's
    output parses to the same JSON value as that thread's `spine.jsonl` line.
  - An id no thread has exits with status 2 and a stderr message naming the id. Every other
    failure exits 1. The status 2 is a named constant in `cmd/thread.go`.
  - The verb's words appear once, in the cobra `Use:` strings, as the other verbs' do.
- The recall-session grader takes `thr_1`'s summary and anchors from that verb, with no read of
  the store of its own.
  - `tools/test/staged_session.py` runs the repository's `bin/mempro thread show <id>` with the
    stage's environment: `HOME` set to the stage's `user-home/` and `MEMPRO_HOME` to its
    `mempro-home/`, as `env.sh` sets them. It returns the parsed record, or none when the verb
    exits 2 (not found). Any other non-zero exit, or a binary that cannot run, raises the module's
    `StageError` carrying the verb's stderr. The binary's path is defined once in that module.
    `Stage.spine` is deleted.
  - `tools/test/recall_session.py`:
    - the setup check reads the record through it, and reports `no thr_1` only on exit 2;
    - a `StageError` from the verb is a setup failure, reported with the verb's stderr;
    - the evidence holds the verb's output as `thr_1.jsonl`, in place of the `spine.jsonl` copy.
  - No backend detection, no `sqlite3` read and no store-marker names in the scripts. They stay
    Python stdlib only (CONVENTIONS "Auxiliary scripts: Python, stdlib only").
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
- New — `mempro thread show` through the built binary, as `cmd/store_backend_test.go` runs it.
  - Oracle: the §4.1 line, and the record the test wrote through the port.
  - Setup: the real binary with `--home`, the store built through the port; nothing faked.

  Cases:
  - A seeded thread prints exactly one line. That line and the record `FindThread` returns,
    marshalled, both decode into `any` with `encoding/json` and are `reflect.DeepEqual`. Under the
    git backend the same holds against the thread's `spine.jsonl` line. Fails on a verb that reads
    another thread, or prints a different shape or several lines.
  - An unknown id exits with status 2, names the id on stderr, and prints nothing on stdout.
    Fails on a verb that prints an empty record and exits 0, or that exits 1 like any other
    failure.
  - Store directory unchanged: the store directory's file listing and modification times are
    identical before and after a run, including over a store with a torn turn's journal. Fails on
    a verb that runs `Reconcile`, stamps the format or writes an event-log line.
  - Under the SQLite backend (added with that backend's run of these tests): the seeded-thread
    and unknown-id cases run unchanged. Fails on a verb that reads `spine.jsonl` directly.
- New — the grader through the verb (`tools/test/test_recall_session.py`). Each test writes a
  stub executable into its temp stage that prints a given line, or exits with a given status and
  stderr, and points the
  module's binary path at it: a fake at the collaborator's public interface, the CLI.
  - Tier: unit. Oracle: the record the stub prints.
  - Cases:
    - (a) a record whose summary and anchors are free of the fact: the setup check passes.
    - (b) a clean summary and one anchor `45-second timeout`: the setup check fails, naming the
      anchor.
    - (c) the verb exits 2: `grade()` returns, and the setup check fails with `no thr_1`.
    - (c2) the verb exits 1 with a stderr message, and in a second case the binary path does not
      exist. Either is a setup failure reporting the verb's stderr (or the missing path), never
      `no thr_1`. Fails on a grader that reads every non-zero exit as "not found".
    - (d) the evidence's `thr_1.jsonl` holds the verb's line.

    Each fails on a grader that reads `spine.jsonl` itself, and (b) also on one that returns
    anchors as a string.
- Changed — the existing `test_recall_session.py` cases that write `spine.jsonl` (`:126`, `:226`)
  supply the record through the stub instead. The evidence assertion (`:179`) expects
  `thr_1.jsonl`.
- Obsolete — the harness's separate `VerifyArchiveResolvable` invariant, deleted.

