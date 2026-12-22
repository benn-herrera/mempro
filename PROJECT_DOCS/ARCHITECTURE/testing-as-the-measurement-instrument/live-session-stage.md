### Live-session stage

`just stage-integration-test NAME` stages a contained opencode and mempro for a model-in-the-loop
session (`tools/test/stage-integration-test.sh`). The recall session
(`tools/test/recall-session.md`) runs on such a stage.
Stages sit in `mempro-test/` beside the repository, never inside it, so no instruction or opencode
configuration file of the repository's lies above a stage. The justfile names that directory once,
as `STAGE_ROOT`, which `MEMPRO_STAGE_ROOT` overrides; the staging script, `stage-tmux-up` and the
`session-*` recipes take it from there. The staging script refuses a stage root inside the
repository, which a worktree nested in it would get by default; worktrees beside the repository
share the stage root, and stage names keep their stages apart. The stage's preflight fails when
opencode loads configuration from outside the stage's `user-home/`. `stage-tmux-down` ends a
stage's tmux server, sends TERM to every process its panes started, and fails while any of them is
still alive.
