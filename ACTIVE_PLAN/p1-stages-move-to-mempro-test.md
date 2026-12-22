# P1 Stages move to `../mempro-test/`

- **Lifetime:** persistent. **Rating:** expert (the `stage-tmux-down` recipe; the live check).
- **Implements:** [Code delta: Live-session stage](../ACTIVE_DESIGN.md#live-session-stage-1);
  ARCHITECTURE deltas [Live-session stage](../ACTIVE_DESIGN.md#live-session-stage),
  [Testing as the measurement instrument](../ACTIVE_DESIGN.md#testing-as-the-measurement-instrument),
  [ARCHITECTURE entry point](../ACTIVE_DESIGN.md#architecture-entry-point). Test entry: the
  `**TEST:**` part of the first.
- **Facts:**
  - The old stage location:
    `git grep -n -F '.devpro-temp' -- justfile tools/test/stage-integration-test.sh tools/test/staged_session.py tools/test/recall-session.md README.md`
    → `justfile:575`, `:579`, `:593`, `:741`; `stage-integration-test.sh:2`, `:14`, `:400`;
    `staged_session.py:3`, `:109`, `:718`; `recall-session.md:22`, `:37`, `:53`, `:59`, `:122`,
    `:128`; `README.md:330`, `:357`. Of these, `justfile:741` (a roadmap-check example),
    `stage-integration-test.sh:14` and `recall-session.md:22` (the opencode build), and
    `recall-session.md:59`, `:122` (the driver's own logs) stay.
  - The recipe prefixes: `justfile:643` `STAGED_SESSION := "PYTHONPATH=. python3 tools/test/staged_session.py"`,
    `:644` `RECALL_SESSION := "PYTHONPATH=. python3 tools/test/recall_session.py"`.
  - `stage_for` callers: `git grep -l 'stage_for' -- tools` → `tools/test/recall_session.py`
    (`:488`), `tools/test/staged_session.py` (`:108`, the definition). Its signature does not
    change.
  - Fixtures: `tools/test/test_staged_session.py:38` `class TempStage`;
    `tools/test/test_stage_integration.py:52` `class ScratchTest`, `:61` `class StageTreeTest`.
  - Incumbent search for `stage-tmux-down`'s kill-and-verify:
    `git grep -n -E 'kill-server|pgrep -P|pane_pid|kill -0' -- justfile tools/test` → only
    `stage-integration-test.sh:233`-`:242`, `stop_pid`, which reaps one pid with `wait` and so
    serves only the script's own children, and `:276`, a liveness check on a preflight process.
    Neither serves tmux's pane processes, which are not the script's children. The new recipe follows
    [Spawned processes: verified dead](../PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/spawned-processes-verified-dead.md).
  - `parent_directory` is available: `just --version` → `just 1.60.0`.
- **Scope, by part:**
  - `devpro:shell-dsl-coder`: `justfile` (`STAGE_ROOT`, `stage-integration-test`, `stage-tmux-up`,
    the two prefixes, new `stage-tmux-down`, recipe comments and `[doc]` lines),
    `tools/test/stage-integration-test.sh`, the new test in `tools/test/test_stage_integration.py`,
    and the three ARCHITECTURE deltas, applied verbatim (new leaf
    `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/live-session-stage.md`; its
    `index.md`; `PROJECT_DOCS/ARCHITECTURE/entry-point.md`).
  - `devpro:python-coder`: `tools/test/staged_session.py` (`stage_for`, module docstring, `name`
    help) and the new test in `tools/test/test_staged_session.py`.
  - `devpro:prompt-engineer`: `AGENTS.md` "Scratch space" names `../mempro-test/` as the one
    exception to keeping scratch in `.devpro-temp/`; `tools/test/recall-session.md` as the code
    delta directs (stage, `evidence/` and `report.md` under `../mempro-test/recall-test/`; the run
    ends with `just stage-tmux-down recall-test`).
  - `devpro:tech-writer`: `README.md:330` and `:357` name the stage under `../mempro-test/NAME/`.
  - The four parts' files are disjoint; they may run concurrently. Each part runs only its own
    failure observation below; a failure in another part's test file while the parts run is not a
    finding.
- **Failure before the change completes:**
  - Python part: with the new `test_staged_session.py` test written and `stage_for` unchanged,
    `just py-test` fails it: the set case's root is under `.devpro-temp/`, and the unset and empty
    cases raise a `StageError` that does not name `MEMPRO_STAGE_ROOT`.
  - Shell part: with the new `test_stage_integration.py` test written and `check_inputs`
    unchanged, `just py-test` fails it: the exit is non-zero but stderr names `MEMPRO_LIVE_URL`,
    not `MEMPRO_STAGE_ROOT`.
  - `stage-tmux-down` has no prior failure short of a missing recipe; the live check's step 4 is
    its evidence.
- **Done-line** (the session runs it once, after every part returns and before the live check):
  `just py-test`, `just lint-shell` and `just docs-check-links` pass. A non-zero exit is a stop.
- **Live check** (the session runs it, after the done-line): the four steps of the test entry's
  integration item, in order. A step that does not hold is a stop; the report quotes the step's
  failing log line.
- **Retires:** ROADMAP ticket "Live-session stages sit inside the repository."

