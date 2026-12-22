# P14 `stage_for` refuses a relative stage root

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:python-coder`.
- **Scope:** `stage_for` in `staged_session.py`; `test_staged_session.py`.
- **Facts:** `tools/test/staged_session.py:114` `if not root:` in `stage_for` (signature
  unchanged); the shell's refusal, `tools/test/stage-integration-test.sh:58`, "must be an absolute
  path"; `tools/test/test_staged_session.py:51` `class StageForTest(TempStage):`.
- **Test entry:**

  **CODE:** After the unset-or-empty check, `stage_for` raises `StageError` for a root that is not
  absolute:
  `MEMPRO_STAGE_ROOT '<root>' must be an absolute path; run through the justfile's recipes, which set it`.

  **TEST:** New, `StageForTest.test_relative_root_raises_naming_variable`: with
  `MEMPRO_STAGE_ROOT=mempro-test`, `stage_for("stage")` raises `StageError` matching
  `MEMPRO_STAGE_ROOT.*absolute`. Unit tier. Oracle: the shell's rule. Fails on: `4a64b46`'s
  `no stage at mempro-test/stage`.
- **Failure before the change completes:** with the test written and `stage_for` unchanged,
  `just py-test` fails it: the message does not match.
- **Done-line:** `just py-test` passes.

