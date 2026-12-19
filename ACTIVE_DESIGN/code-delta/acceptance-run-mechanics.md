# [Acceptance-run mechanics](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md)

**CODE:**
- The sim takes `-sim.store-backend`. Empty means the default; any other value is parsed against
  `internal/memops/backend`'s names. The sim opens the store through `memopstest`.
- The justfile gains `STORE_BACKEND`, empty by default, passed by `sim`, `_sim-baseline-run` and
  `sim-profile`. The justfile spells no backend name.
  `just STORE_BACKEND=sqlite DURATION=1w sim-fidelity` is the parity run.
- The metrics blob gains a `store_backend` label, set from the backend's name, and a
  `store_bytes_final` gauge: the bytes under the store directory at run end, among the noise keys.
- A named set of backend-specific keys in `metric_keys.go` is compared only when the run's and the
  baseline's `store_backend` labels match: `pressure_gc_runs`, `daily_loose_object_count`,
  `daily_index_entries`, the `git_*` keys and `final_git_loose_objects`. A baseline without the
  label is the default backend's.
- `RestartWithCrash` closes the crashed adapter (`MemoryOps.Close`) before reopening, and the crash
  matrix runs each scenario against the backend whose crash point it walks.
- `stage-integration-test` passes `STORE_BACKEND` to `tools/test/stage-integration-test.sh`, which
  writes it as the staged `config.toml`'s backend setting when non-empty and omits the setting
  when empty; the script spells no backend name.
- The staged session embeds on its own provider (`MEMPRO_LIVE_EMBEDDING_PROVIDER`, default `imp`,
  with its URL and key) while chat stays on `MEMPRO_LIVE_PROVIDER`, so query embeds do not queue
  behind chat generation on one host. The staging script uncomments that provider's block in its
  copy of the user's opencode config, declares each model under its own provider in the overlay,
  routes only chat through the capture relay and points the embedding provider at its own URL, and
  preflights each model against its own
  provider.

**TEST:**
- Changed — `TestDiffBaselineKeys` gains three cases:
  - a differing backend-specific key is not counted when the labels differ;
  - it is counted when they match;
  - an unlabeled baseline compares as the default backend.

  Tier: unit. Oracle: the rule stated here. Fails on a comparator that skips those keys always or
  never.
- New — the live recall session (`tools/test/recall-session.md`) on the SQLite backend: staged
  by the procedure's step 1.1 command with `STORE_BACKEND=sqlite` added, the store confirmed SQLite
  (`mempro.db`, no `.git/`) before the session starts, driven end to end by the main session
  through tmux, and graded by `just session-grade-recall recall-test`. Passes when the grade
  passes; it is an acceptance gate for the SQLite backend, run after every other package of the
  work and before the post-plan review. A failing criterion is a finding reported to the user.
  - Tier: live integration, model in the loop.
  - Oracle: the session's grading criteria in `tools/test/recall_session.py`.
  - Setup: a stage under `.devpro-temp/`, the inference endpoint reachable, the tmux server started
    by the session with `open …/tmux-up.command`, which runs it under Terminal (`recall-session.md`
    step 1.2).
- None obsolete; the committed baselines stay valid.

