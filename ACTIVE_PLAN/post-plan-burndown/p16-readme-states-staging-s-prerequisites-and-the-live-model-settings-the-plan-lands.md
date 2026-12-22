# P16 README states staging's prerequisites and the live model settings; the plan lands

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:tech-writer`; the landing
  steps are the session's.
- **Facts:**
  - `README.md:46`-`:49`, the bullet ``- Development only, by recipe: `bun` ``, names `tmux` for
    `stage-tmux-up` "(nothing checks for it)", and not macOS-only, the embed-route opencode build or
    the endpoints, which `tools/test/recall-session.md:13` `## Prerequisites` lists.
  - `README.md:386`-`:387` "Both live toggles use the `reaper` endpoint from `internal/testsupport`
    (override with `MEMPRO_REAPER_URL`)"; `git grep -n MEMPRO_REAPER_URL -- ':!ROADMAP_DESIGNS'` →
    `README.md:387` only; `internal/testsupport/env.go:56` reads `MEMPRO_LIVE_URL`.
  - `git status --short` → `?? ACTIVE_DESIGN.md`, `?? ACTIVE_PLAN.md`, `?? ACTIVE_PLAN_REVIEW.md`,
    `?? ACTIVE_PLAN_STATUS.md`: untracked at drafting.
- **Edits** (the README is reflowed to about 100 columns where an edit touches it):
  - The bullet at `:46`-`:49` becomes: "Development only, by recipe: `bun` for `just plugin-test`
    (so `just test`); `shellcheck` for `just lint-shell`. A live-session stage
    (`just stage-integration-test`, then `just stage-tmux-up` and the `session-*` recipes) runs on
    macOS only and needs, among others, `git`, `curl`, GNU `timeout`, `python3`, `tmux`, the
    embed-route opencode build at `OPENCODE_MEMPRO_BIN`, and reachable chat and embedding endpoints;
    staging or `stage-tmux-up` stops when one is missing. The full list:
    [`tools/test/recall-session.md`](../../tools/test/recall-session.md) "Prerequisites"."
  - `:357`-`:359`, from `` `just stage-integration-test NAME` wipes `` to the recall-session link,
    becomes: "`just stage-integration-test NAME` wipes and restages
    `../mempro-test/NAME/`, a directory beside the repository that the recipe creates and git does
    not track (`MEMPRO_STAGE_ROOT` overrides the location), for a live, tmux-driven opencode
    session; `just stage-tmux-down NAME` ends its tmux server and every process its panes started.
    Its variables, key files and tmux socket:
    [`tools/test/recall-session.md`](../../tools/test/recall-session.md)."
  - In `:386`-`:388`, the sentence from "Both live toggles use" to "not a skip." becomes: "Both
    live toggles use the endpoint the justfile's `LIVE_*` settings name (`MEMPRO_LIVE_URL`) and
    need it reachable; a missing or unreachable endpoint is a hard failure, not a skip. The
    embedding model is the justfile's `LIVE_EMBEDDING_MODEL` (override with
    `MEMPRO_LIVE_EMBEDDING_MODEL`); live inference needs `MEMPRO_LIVE_CHAT_MODEL`, which has no
    default."
- **Test entry:**
  **CODE:** none (a README).
  **TEST:** none. No check is new, so no failure is observed first.
- **Done-line:** `just docs-check-links` passes.
- **Landing** (the session, after the done-line, as *Kickoff decisions* "Delta check" and
  "Landing" state): `just devpro-check-design-deltas-applied` reports `pairs: 4, landed: 4`; a
  non-zero exit or other counts is a stop. Then the four `ACTIVE_*` files are deleted, the deletion
  carried by this item's closing commit for each one tracked by then. No version bump.
