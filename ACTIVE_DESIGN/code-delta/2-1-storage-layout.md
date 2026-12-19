# [§2.1 Storage layout](../../PROJECT_DOCS/SPEC/2-data-model/2.1-storage-layout/index.md)

**CODE:**
- The recall-session grader reads the thread record through the backend's inspection surface
  (this design's [§2.1 entry](../spec-delta/2-1-storage-layout.md), "Inspecting the store"):
  `spine.jsonl` under the git backend, the database through Python's stdlib `sqlite3` under the
  SQLite backend.
  - `tools/test/staged_session.py`: `mempro.db` present in the stage's `mempro-home/` means
    SQLite, matching `backend.Open`'s first detection branch; otherwise git, read as today. The
    stage returns a thread's registry record in the `spine.jsonl` record shape (`id`, `summary`,
    `anchors` as a list) from whichever store it holds.
  - Under SQLite it reads the thread-registry table the schema file
    `internal/memops/sqliteadapter/internal/schema/schema.sql` defines (see the
    [SQLite backend](sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md.md)
    entry). It opens the database with a plain `sqlite3.connect(path)` and runs only `SELECT`s. A
    `mode=ro` open fails on a WAL-mode database whose `-shm` file is absent, as after a clean
    shutdown. `immutable=1` skips a WAL that a running or crashed service left behind.
  - `tools/test/recall_session.py`: the setup check (`thr_1`'s summary and anchors without the
    fact) goes through that read. Under git a missing record reports as today; under SQLite it
    reports `no thr_1 in mempro.db`. The evidence holds `spine.jsonl` under git. Under SQLite it
    holds `registry.jsonl`: one JSON object per registry row, in the `spine.jsonl` record shape.
  - `tools/test/recall-session.md`'s Setup criterion names "`thr_1`'s registry summary and
    anchors".
  - The scripts stay Python stdlib only (CONVENTIONS "Auxiliary scripts: Python, stdlib only").
  - Known pair that changes together: the marker name `mempro.db` is defined in Go
    (`internal/memops/backend`) and restated in `staged_session.py`. The live session's setup
    check (`mempro.db` present, no `.git/`, no `spine.jsonl`) catches a drift.

**TEST:**
- New — the grader on a SQLite stage. The fixture is a temp stage whose `mempro-home/` holds a
  `mempro.db` and no `spine.jsonl`.
  - The test builds the fixture with stdlib `sqlite3` by executing the shared schema file. It
    then inserts the registry rows and leaves the database in WAL mode, checkpointed and closed,
    with no `-wal` or `-shm` file, as the adapter leaves it.
  - Inserting into the schema file's columns fails loudly if a column is renamed.
  - Tier: unit. Oracle: the values the test writes into the fixture. Setup: real files; nothing
    faked.

  Cases:
  - (a) `thr_1` with a summary and anchors free of the fact: the setup check passes. Fails on a
    grader that reads only `spine.jsonl`.
  - (b) `thr_1` with a clean summary and one anchor `45-second timeout`: the setup check fails,
    naming the anchor. Fails on a grader that reads only `spine.jsonl`, or that returns anchors as
    the stored JSON string.
  - (c) the fixture holds `thr_2` and no `thr_1`: `grade()` returns, and the setup check fails
    with `no thr_1 in mempro.db`.
  - (d) the evidence's `registry.jsonl` parses line by line as JSON, and its `thr_1` record has
    the fixture's summary and anchors. Fails on copying `mempro.db` itself.
- Changed — the existing `tools/test/test_recall_session.py` cases that write `spine.jsonl` keep
  their expectations. They now also show the git branch of the backend detection.
