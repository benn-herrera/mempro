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
  - **Embedding on its own provider.** Chat stays on `MEMPRO_LIVE_PROVIDER` (reaper); embedding
    moves to a second provider, so query embeds no longer queue behind chat generation on one
    host.
    - The justfile gains `LIVE_EMBEDDING_PROVIDER := env("MEMPRO_LIVE_EMBEDDING_PROVIDER", "imp")`
      and `LIVE_EMBEDDING_URL := env("MEMPRO_LIVE_EMBEDDING_URL", "http://imp.local:4000/v1")`.
      Only the `stage-integration-test` recipe line (not `LIVE_ENV`, which every live recipe
      uses, `justfile:450`) passes them as `MEMPRO_LIVE_EMBEDDING_PROVIDER`,
      `MEMPRO_LIVE_EMBEDDING_URL`, and `MEMPRO_LIVE_EMBEDDING_API_KEY` read at run time from the
      file named by the provider:
      `'MEMPRO_LIVE_EMBEDDING_API_KEY="$(cat "$HOME/.api_keys/"' + quote(LIVE_EMBEDDING_PROVIDER + ".key") + ')"'`,
      so the echoed line shows the file, not the key (`command ls ~/.api_keys/` → `imp.key`,
      `reaper.key` among others).
    - The copied `opencode.jsonc` carries the embedding provider's block commented out
      (`~/.config/opencode/opencode.jsonc:65-89`: `/*` at 65, `"imp": {` at 66, `*/` at 89; the
      file's only `/* */` pair; its `apiKey` is a `{file:…}` reference opencode resolves). In the
      copy, the script finds the one line that is `/*` alone (whitespace aside) directly followed
      by a line `"<embedding provider>": {`, and the first line after it that is `*/` alone, and
      deletes those two lines. If the provider is already declared uncommented, the copy is left
      as it is. Otherwise it dies naming the file. The user's own file is never edited.
    - The overlay moves today's embedding-model entry (its `type` and `package` unchanged,
      `stage-integration-test.sh:113-116`) from the chat provider to the embedding provider. The
      chat provider's `baseURL` is the capture relay's URL; the embedding provider's
      `settings.baseURL` is `MEMPRO_LIVE_EMBEDDING_URL`, set directly with no relay (the relay's
      grading reads only `/chat/completions` captures, `staged_session.py:157`). The staged
      `config.toml`'s `[embedding] model` names `<embedding provider>/<embedding model>`.
    - Preflight checks each model against its own provider: the chat endpoint lists the chat
      model, the embedding endpoint (`MEMPRO_LIVE_EMBEDDING_URL`, its key on stdin) lists the
      embedding model, and the staged opencode server lists `<chat provider>/<chat model>` as
      chat and `<embedding provider>/<embedding model>` as embedding.
    - `check_inputs` requires `MEMPRO_LIVE_EMBEDDING_PROVIDER`, `MEMPRO_LIVE_EMBEDDING_URL` and
      `MEMPRO_LIVE_EMBEDDING_API_KEY` non-empty, holds the provider to `check_identifier`, and
      holds the URL to the plain-http(s) pattern `MEMPRO_LIVE_URL` meets.
    - Observed in P27 step 2: the staged `config.toml`'s `[embedding] model` reads
      `<embedding provider>/<embedding model>`, and the session log's `recall.embed-ready` line
      reads `model=<embedding provider>/<embedding model>` (`hostchannel.go:164`).
  - The `store_backend` label comes from the backend's name. Labels are not compared (F9).
  - A named set of backend-specific keys goes in `metric_keys.go`: `pressure_gc_runs`,
    `daily_loose_object_count`, `daily_index_entries`, the `git_*` keys and
    `final_git_loose_objects`.
    - The harness-local `metricGitLooseObjectsPre`, `metricGitLooseObjectsPost` and
      `metricGitLooseObjectsFinal` (`internal/scenarios/harness_run.go:366-368`, keys
      `git_loose_objects_pre_gc`, `git_loose_objects_post_gc`, `final_git_loose_objects`) move into
      `metric_keys.go` so the set references them.
    - A key in the set is compared only when the two labels match.
    - An unlabeled baseline counts as the default backend's.
- **Done-line:** `just build`, `just test`,
  `just test-run ./internal/scenarios/sim TestDiffBaselineKeys`, `just DURATION=1d sim-fidelity`
  pass.

