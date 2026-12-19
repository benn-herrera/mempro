# P16 Backend selection for the sim and the staged session; backend-specific metric keys

- **Lifetime:** shipped (harness code). **Rating:** expert.
- **Design:** [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md):
  CODE (the flag, `STORE_BACKEND`, the staging script, the label, the key set) and TEST (the
  three `TestDiffBaselineKeys` cases).
- **Facts:**
  - The sim flags are at `internal/scenarios/sim/sim_test.go:188-194`, and
    `TestDiffBaselineKeys` is in the same file.
  - The recipes: `justfile:481` (`sim`), `:486` (`_sim-baseline-run`), `:516` (`sim-profile`).
  - `just --show stage-integration-test` → `{{ LIVE_ENV }} tools/test/stage-integration-test.sh {{ quote(NAME) }}`.
  - `tools/test/stage-integration-test.sh:288-289` writes the staged `config.toml`'s
    `[embedding]` table.
- **Scope:**
  - `-sim.store-backend`: empty means the default. Any other value is parsed against `backend`'s
    names.
  - `STORE_BACKEND`, empty by default, is passed by `sim`, `_sim-baseline-run`, `sim-profile` and
    `stage-integration-test`.
  - The staging script writes `[store] backend` from `STORE_BACKEND` when it is non-empty and
    omits the setting when it is empty.
  - Neither the justfile nor the script spells a backend name. The script change is observed in
    P27 step 2 (config and store check). Until then, it is unexercised.
  - The `store_backend` label comes from the backend's name. Labels are not compared (F9).
  - A named set of backend-specific keys goes in `metric_keys.go`: `pressure_gc_runs`,
    `daily_loose_object_count`, `daily_index_entries`, the `git_*` keys and
    `final_git_loose_objects`.
    - A key in the set is compared only when the two labels match.
    - An unlabeled baseline counts as the default backend's.
- **Done-line:** `just build`, `just test`,
  `just test-run ./internal/scenarios/sim TestDiffBaselineKeys`, `just DURATION=1d sim-fidelity`
  pass.

