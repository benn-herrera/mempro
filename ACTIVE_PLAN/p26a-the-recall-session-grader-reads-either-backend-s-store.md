# P26a The recall-session grader reads either backend's store

- **Lifetime:** persistent. **Rating:** expert. **Agent:** `devpro:python-coder`.
- **Design:** [§2.1 Storage layout](../ACTIVE_DESIGN/code-delta/2-1-storage-layout.md), CODE and
  TEST. The table and columns read are the ones the SQLite adapter's schema defines (P20, under
  `internal/memops/sqliteadapter/internal/`), per the leaf
  [SQLite backend](../ACTIVE_DESIGN/architecture-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md-new-leaf.md)
  "Tables".
- **Facts:**
  - `Stage.spine` returns `mempro_home / "spine.jsonl"` (`tools/test/staged_session.py:77-78`).
  - `tools/test/recall_session.py:249` calls `spine_record(self.stage, THREAD)`; `:251` reports
    "no {THREAD} in spine.jsonl"; `:396` copies `self.stage.spine` into the evidence; `:428-431`
    is `spine_record`, which reads only `spine.jsonl`.
  - `tools/test/test_recall_session.py:126`, `:179` and `:226` write or expect `spine.jsonl`.
  - `tools/test/stage-integration-test.sh:299` runs `mempro init`, so a staged store exists
    before the session starts.
- **Defect it fixes:** on a SQLite stage the grader reports "no thr_1" and fails the setup check
  whatever the session did.
- **Scope:** `tools/test/staged_session.py`, `tools/test/recall_session.py`,
  `tools/test/test_recall_session.py`. Python stdlib only.
- **Done-line:** `just py-test` passes.

