# [§2.1 Storage layout](../../PROJECT_DOCS/SPEC/2-data-model/2.1-storage-layout/index.md)

**CODE:**
- The recall-session grader reads the thread record through the backend's inspection surface
  (this design's [§2.1 entry](../spec-delta/2-1-storage-layout.md), "Inspecting the store"): `spine.jsonl`
  under the git backend, the database through Python's stdlib `sqlite3` under the SQLite backend.
  - `tools/test/staged_session.py`: the stage detects its backend from the markers in its
    `mempro-home/` (`mempro.db` is SQLite; `.git/` or `spine.jsonl` is git) and returns a thread's
    registry record — its id, summary and anchors — from whichever store it holds. Under SQLite it
    reads the thread-registry table the SQLite adapter's schema defines ("SQLite backend",
    "Tables"), opening the database read-only.
  - `tools/test/recall_session.py`: the setup check (`thr_1`'s summary and anchors without the
    fact) and the evidence copy go through that read. The evidence holds `spine.jsonl` under git;
    under SQLite it holds the registry records read from the database, one JSON record per line.
  - The scripts stay Python stdlib only (CONVENTIONS "Auxiliary scripts: Python, stdlib only").

**TEST:**
- New — the grader reads `thr_1`'s record from a SQLite stage. A stage whose `mempro-home/` holds
  a fixture `mempro.db` (built by the test with `sqlite3`, the registry table as the adapter's
  schema defines it, `thr_1` with a summary and anchors) and no `spine.jsonl`: the setup check
  reports the record's summary and anchors, and the evidence holds the registry records.
  - Tier: unit.
  - Oracle: the values the test writes into the fixture.
  - Setup: a temp stage directory; nothing faked.
  - Fails on a grader that reads only `spine.jsonl`, which reports "no thr_1" on a SQLite stage.
- Changed — the existing `tools/test/test_recall_session.py` cases that write `spine.jsonl` keep
  their expectations; they now also show the git branch of the backend detection.
