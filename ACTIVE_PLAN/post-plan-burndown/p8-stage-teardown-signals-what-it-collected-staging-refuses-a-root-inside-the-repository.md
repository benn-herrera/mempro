# P8 Stage teardown signals what it collected; staging refuses a root inside the repository

- **Lifetime:** persistent. **Rating:** expert (signalling and verifying tmux's pane processes).
  **Agent:** `devpro:shell-dsl-coder`.
- **Facts:**
  - `justfile:676` `tmux -L "${name}" kill-server < /dev/null` (the one signal); `:653`
    `if ! panes="$(tmux -L "${name}" list-panes -a -F '#{pane_pid}' 2>&1 < /dev/null)"; then`;
    `:680` `if kill -0 "${pid}" 2>/dev/null; then alive+=("${pid}"); fi`, against
    [Spawned processes: verified dead](../../PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/spawned-processes-verified-dead.md)
    rule 3, "Never silence cleanup stderr."
  - Bodies: `stage-tmux-up NAME:` `justfile:596`-`:644`, `stage-tmux-down NAME:` `:649`-`:686`;
    `:785` `shellcheck tools/test/*.sh`; `:578`
    `STAGE_ROOT := parent_directory(justfile_directory()) / "mempro-test"`.
  - `tools/test/stage-integration-test.sh:58` `[[ "${MEMPRO_STAGE_ROOT:-}" == /* ]] || die ...`;
    `:13` `REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"`.
    `git rev-parse --path-format=absolute --git-common-dir` → `/Users/benn/projects/mempro/.git`.
  - Incumbent kill-and-verify: `git grep -n 'stop_pid' -- tools/test` →
    `stage-integration-test.sh:231`, which reaps with `wait`, so serves only the script's children.
    Its liveness checks, `kill -0 "${pid}" 2> /dev/null` at `:236`, `:239` and `:245`, break the
    same rule 3 and count an EPERM pid as dead. `await_ready`'s `:279` is a readiness poll, not
    cleanup.
  - `stage-tmux-up`'s body checks `uname` (`:601`) and `tmux-up.command` (`:605`), not `tmux` on
    `PATH`; `tools/test/recall-session.md:13`-`:14` says it stops when `tmux` is missing.
  - Comments above the recipes: `justfile:592`-`:594` (Terminal and Local Network) and
    `:645`-`:646` (pane processes are tmux's children).
  - Fixtures: `tools/test/test_stage_integration.py:52` `class ScratchTest` (temp dir under
    `.devpro-temp/`, inside the repository), `:78` `class CheckInputsTest`.
- **Scope:** new `tools/test/stage-tmux-down.sh NAME` and `tools/test/stage-tmux-up.sh STAGE NAME`,
  each holding its recipe's body, the comment above each recipe moved to its script's header; the
  two recipes, each reduced to one line calling its script with `{{ quote(NAME) }}`
  (`stage-tmux-up` passes `{{ quote(STAGE_ROOT / NAME) }}` first), keeping their `[doc]` lines;
  `STAGE_ROOT`; `check_inputs` and `stop_pid` in `tools/test/stage-integration-test.sh`;
  `tools/test/test_stage_integration.py`; the leaf and `AGENTS.md` text below, verbatim.
- **Test entry:**

  **CODE:** `stage-tmux-down.sh` collects pids as the recipe does, keeping tmux's stderr out of
  the pid list (a non-numeric entry fails the script, naming it); the no-server case (exit 0) is
  still recognised, from tmux's stderr. After `kill-server` it sends TERM to every collected pid: a
  pid already gone is not an error; any other `kill` failure shows its stderr. Liveness is
  `ps -p <pid>`, stderr not silenced; the 10-second wait and the failure naming survivors stay.
  `stage-tmux-up.sh` is its recipe's body, shellcheck findings fixed, with one check added before
  the others: where `command -v tmux` fails, it exits 1 with `stage-tmux-up: tmux not found on PATH`
  on stderr. `STAGE_ROOT := env("MEMPRO_STAGE_ROOT", parent_directory(justfile_directory()) /
  "mempro-test")`, its comment naming the override. `check_inputs`, after the absolute-path check,
  dies with
  `MEMPRO_STAGE_ROOT '<root>' lies inside the repository; set MEMPRO_STAGE_ROOT to an absolute directory outside it`
  when `git -C <nearest existing ancestor of the root> rev-parse --path-format=absolute
  --git-common-dir` succeeds and equals the same query on `${REPO}`; where it fails, the check
  passes. git's stderr on the passing path is discarded; the query is not cleanup. `stop_pid`'s
  three liveness checks become `ps -p "${pid}" > /dev/null`, stderr shown, as in
  `stage-tmux-down.sh`; `await_ready`'s `:279` stays.

  **TEST:**
  - New, `StageTmuxDownTest.test_pane_process_ignoring_hup_is_ended` in
    `test_stage_integration.py`, on `ScratchTest`. Shows: `stage-tmux-down` ends every process its
    panes started (leaf "Live-session stage"). Integration tier, nothing faked: a real tmux server,
    `TMUX_TMPDIR` set to the fixture's temp dir and `TMUX` removed from the environment, its pane
    running `trap '' HUP; sleep 600`; then `stage-tmux-down.sh` on that socket. Skips where `tmux`
    is not on `PATH`. Before teardown the test collects the pane's pids itself
    (`tmux list-panes -a -F '#{pane_pid}'` and `pgrep -P`); its cleanup KILLs those, runs
    `kill-server` and checks with `ps -p` that every pid is gone. Oracle: exit 0, and `ps -p` finds
    none of the pane's pids. Fails on: SIGHUP-only teardown (the body at `4a64b46` exits 1 after
    10 s, `sleep` alive).
  - New, `StageTmuxUpTest.test_missing_tmux_is_named`, on `ScratchTest`: `stage-tmux-up.sh` on a
    stage path under the fixture's temp dir that does not exist, `NAME` `t`, with `PATH=/usr/bin:/bin`.
    Skips where `tmux` is found on that `PATH`. Oracle: exit 1, stderr holds
    `stage-tmux-up: tmux not found on PATH`. Fails on: no check (stderr names the missing
    `tmux-up.command`).
  - `stop_pid`: none; its pids are the script's own children, so no EPERM case exists to fail on.
    `just lint-shell` covers the edit.
  - New, `CheckInputsTest.test_stage_root_inside_the_repository_is_refused`, two subtests, with
    `MEMPRO_LIVE_URL` removed from the environment. Root `<fixture temp dir>/stages`: non-zero exit,
    stderr holds `lies inside the repository`. Root `<the repository's parent>/mempro-test-check`:
    stderr does not hold it (it names `MEMPRO_LIVE_URL`, the next check). Oracle: the paths'
    relation to the repository. Fails on: no check; a check refusing every root. Existing tests
    are unchanged.
- **Leaf** `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/live-session-stage.md`:
  its sentence from "The justfile names that directory once" to "take it from there." becomes:
  "The justfile names that directory once, as `STAGE_ROOT`, which `MEMPRO_STAGE_ROOT` overrides;
  the staging script, `stage-tmux-up` and the `session-*` recipes take it from there. The staging
  script refuses a stage root inside the repository, which a worktree nested in it would get by
  default; worktrees beside the repository share the stage root, and stage names keep their stages
  apart." Its last sentence becomes: "`stage-tmux-down` ends a stage's tmux server, sends TERM to
  every process its panes started, and fails while any of them is still alive."
- **`AGENTS.md`** "Live-session stages": after "lies above a stage." insert "From a worktree inside
  the repository, set `MEMPRO_STAGE_ROOT` to an absolute directory outside it; staging refuses a
  root inside the repository."
- **Failure before the change completes:** `just py-test` fails the teardown test while
  `stage-tmux-down.sh` holds the recipe's body unchanged (exit 1 after 10 s,
  `stage-tmux-down: still alive 10s after killing tmux server ...`); the missing-tmux test while
  `stage-tmux-up.sh` holds its recipe's body unchanged (stderr names `tmux-up.command`); and the
  inside case while `check_inputs` is unchanged (stderr names `MEMPRO_LIVE_URL`).
- **Done-line:** `just py-test`, `just lint-shell` and `just docs-check-links` pass.
- **Retires:** ROADMAP ticket "`stage-tmux-down` relies on SIGHUP alone."

