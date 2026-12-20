# P26a The recall-session grader reads `thr_1` through `mempro thread show`

- **Lifetime:** persistent. **Rating:** expert. **Agent:** `devpro:python-coder`.
- **Precondition:** P17a landed. This package needs nothing from the SQLite work; the run order
  places it before P27, which uses it.
- **Design:** [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): the grader item of
  CODE, and the TEST items "New — the grader through the verb" and the matching "Changed" item.
- **Facts:**
  - `Stage.spine` returns `mempro_home / "spine.jsonl"` (`tools/test/staged_session.py:77-78`).
    `REPO` is defined at `staged_session.py:32`.
  - `git grep -n '\.spine\b\|spine_record' -- tools/` →
    - `tools/test/recall_session.py:249`, `396`, `428`, `429`, `431`;
    - `tools/test/test_recall_session.py:126`, `226`.
  - `recall_session.py:251` reports "no {THREAD} in spine.jsonl". `test_recall_session.py:179`
    expects `evidence/spine.jsonl`.
  - The staging script sets `MEMPRO_BIN="${REPO}/bin/mempro"`
    (`tools/test/stage-integration-test.sh:16`). Its `env.sh` exports `MEMPRO_HOME` as
    `<stage>/mempro-home` (`:186`), and runs `mempro serve` with `HOME` set to the stage's
    `user-home/` (`:190`).
  - `tools/test/recall-session.md:135` reads "**Setup**: `thr_1`'s spine summary and anchors do
    not match the fact pattern."
  - No test in `tools/test/` stubs a command today. The tests build temp stages from files, so
    the stub executable is a new pattern, written into the temp stage.
- **Defect it fixes:** on a SQLite stage the grader reports "no thr_1" whatever the session did,
  because it reads only `spine.jsonl`.
- **Scope:**
  - `tools/test/staged_session.py`, `tools/test/recall_session.py` and
    `tools/test/test_recall_session.py`. `Stage.spine` is deleted.
  - Exit handling (P17a's verb exits 2 for "not found", 1 for anything else):
    - exit 2 means no record, and the setup check reports `no thr_1`;
    - any other non-zero exit, or a `bin/mempro` that is missing or cannot run, is a setup
      failure reported with the verb's stderr (or the missing path), never `no thr_1`.

    Test case (c2) of the design entry pins this.
  - `tools/test/recall-session.md:135`: "`thr_1`'s spine summary and anchors" becomes
    "`thr_1`'s registry summary and anchors".
- **Check:** `git grep -n 'spine\.jsonl' -- 'tools/test/*.py'` → empty.
- **Done-line:** `just py-test` passes.
