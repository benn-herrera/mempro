# P26a The recall-session grader reads either backend's store

- **Lifetime:** persistent. **Rating:** expert. **Agent:** `devpro:python-coder`.
- **Precondition:** P20 landed. The fact marked "after P20" below has been filled in.
- **Design:** [§2.1 Storage layout](../ACTIVE_DESIGN/code-delta/2-1-storage-layout.md), CODE and
  TEST. The table and columns read are the ones P20's schema file
  `internal/memops/sqliteadapter/internal/schema/schema.sql` defines. That includes how anchors
  are stored. The leaf
  [SQLite backend](../ACTIVE_DESIGN/architecture-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md-new-leaf.md)
  "Tables" names neither.
- **Facts:**
  - After P20: the thread-registry table name, its id, summary and anchors columns, and the
    anchors encoding, read from `schema.sql`. To be filled in once P20 lands.
  - `Stage.spine` returns `mempro_home / "spine.jsonl"` (`tools/test/staged_session.py:77-78`).
  - `git grep -n '\.spine\b\|spine_record' -- tools/` →
    - `tools/test/recall_session.py:249`, `396`, `428`, `429`, `431`;
    - `tools/test/test_recall_session.py:126`, `226`.
  - `recall_session.py:251` reports "no {THREAD} in spine.jsonl".
  - `tools/test/recall-session.md:135` reads "**Setup**: `thr_1`'s spine summary and anchors do
    not match the fact pattern."
  - `tools/test/stage-integration-test.sh:299` runs `mempro init`, so a staged store exists
    before the session starts.
  - The two opens behave differently on a WAL-mode database left with no `-wal` or `-shm` file.
    Measured with Python's `sqlite3` (SQLite 3.51.0):
    - `sqlite3.connect('file:<db>?mode=ro', uri=True)` fails with "unable to open database file",
      in a writable directory and in a read-only one;
    - a plain `sqlite3.connect(<db>)` reads the rows.

    The design entry's plain open follows from this, and case (a) of its test exercises it on
    exactly that fixture.
- **Defect it fixes:** on a SQLite stage the grader reports "no thr_1" and fails the setup check
  whatever the session did.
- **Scope:**
  - `tools/test/staged_session.py`, `tools/test/recall_session.py` and
    `tools/test/test_recall_session.py`.
  - `tools/test/recall-session.md:135`: change "`thr_1`'s spine summary and anchors" to
    "`thr_1`'s registry summary and anchors".
- **Done-line:** `just py-test` passes.
