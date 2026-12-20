# P39 The grader validates `thread show` output at the boundary

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:python-coder`.
- **Review:** R11.
- **Facts:**
  - `staged_session.thread_show` (`tools/test/staged_session.py:149-165`) returns
    `result.stdout.strip()` on exit 0, without checking it. It returns `None` on
    `THREAD_NOT_FOUND_EXIT`, and raises `StageError` on any other failure.
  - The grader (`tools/test/recall_session.py`):
    - `:250` defines the check id as a local, `check_id = f"setup: {THREAD} summary and anchors without the fact"`;
    - `:259` runs `json.loads(self.thread_line)` and then `record.get(...)`;
    - `:406-407` writes `self.thread_line` to `evidence/thr_1.jsonl`;
    - `:253` and `:488` catch `ss.StageError` only.

    So exit-0 output that is not one JSON object raises `JSONDecodeError` or `AttributeError`,
    before `report.md` and `evidence/` are written.
  - `grep -rn 'thread_show' tools/ --include='*.py'` → `tools/test/staged_session.py:149` (the
    definition) and `tools/test/recall_session.py:252` (the one caller).
  - `grep -n 'setup: ' tools/test/test_recall_session.py` → `:250`, `:260`, `:299`, `:309`, each
    restating the check id's text.
  - `write_stub_mempro` (`tools/test/test_recall_session.py:61`) takes `stdout`, `stderr` and
    `status`. `setup_check` (`:255-260`) runs the grader against it.
- **Scope:**
  - `thread_show` parses the stripped stdout and returns the line together with its parsed record,
    or `None` for not found. Output that does not decode, or decodes to anything but a JSON object,
    raises `StageError` carrying the output.
  - The grader reads the record from what `thread_show` returns and writes the line to the
    evidence file as it does now.
  - The check id becomes a module constant in `recall_session.py`, used by `grade_setup` and by
    the four test sites.
- **TEST:**
  - New in `tools/test/test_recall_session.py`, two cases through `setup_check`: a stub that exits
    0 printing `not json`, and one that exits 0 printing `[]`.
    - Expected: the setup check fails, its detail text contains the stub's output, and `grade()`
      writes `report.md` and raises nothing.
    - Behavior: the design's contract for the reader
      ([§4.1 code delta](../../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md) `:30-36`): the
      reader returns the parsed record, and a `StageError` is a setup failure reported with its
      evidence.
    - Tier: unit, against a stub at the CLI boundary.
    - Oracle: the stub's output.
    - Fails on: today's `json.loads` in the grader.
  - Changed: the four sites at `:250`, `:260`, `:299` and `:309` use the constant. Their
    expectations are unchanged.
- **Done-line:** `just py-test` passes.
- **Close:** one commit.
