# P42 The README and the recall-session guide cover the SQLite backend

- **Lifetime:** shipped. **Rating:** expert. **Agent:** `devpro:tech-writer`.
- **Review:** R16; the review note on the pinned sqlite version; and the process observation on the
  tmux server.
- **Precondition:** P31, P40 and P41 landed. This text describes the behavior of `backend.Open`
  after P31, the tmux socket from P40, and the recipes from P41.
- **Facts:**
  - `README.md`:
    - `:156` (Quick Start) shows only `[embedding]`.
    - `:219-221`: the "each recorded turn is a commit" check runs
      `git --git-dir="$MEMPRO_HOME/.git-daily" log --oneline`, which works under the git backend
      only.
    - `:255` "Other Commands" lists no `thread show`.
    - `:273`: the `config.toml` row says "mempro's own settings, such as `[embedding]`".
    - `:283` "Build Targets" and `:334` "Sim Knobs" name neither `STORE_BACKEND` nor
      `stage-integration-test`.
    - `:388`: "Memory is plain text in git under `~/.mempro/`".
    - `:421`: the `modernc.org/sqlite` row pins "(v1.64.0)" in prose.
  - [§8.2.2](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)
    `:21-26` states `[store] backend`. [§4.1](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)
    states `mempro thread show`.
  - The database file is `mempro.db`: `internal/memops/sqliteadapter/sqliteadapter.go:36`,
    `const DBFile = "mempro.db"`.
  - The key-file convention: `justfile:455` reads `$HOME/.api_keys/reaper.key` for chat, and
    `:584` reads `$HOME/.api_keys/<MEMPRO_LIVE_EMBEDDING_PROVIDER>.key` for embedding.
    `declare_embedding_provider` (`tools/test/stage-integration-test.sh:103`) requires the
    embedding provider either declared in `~/.config/opencode/opencode.jsonc` or held in one
    `/* */` block there.
  - `tools/test/recall-session.md` step 1 (`:34-39`) stages with
    `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B just stage-integration-test recall-test …` and opens
    `tmux-up.command`. It names neither the embedding prerequisites, nor `STORE_BACKEND`, nor a
    tmux socket.
- **Scope:**
  - `README.md`:
    - The settings row at `:273` names `[store]`. A short "Backend" paragraph under Storage Layout
      covers `[store] backend`, as SPEC §8.2.2 states it: `"git"` is the default; the setting takes
      effect when the store is created; a store keeps its backend, also when the setting is
      absent; a setting naming the other backend makes `serve` and every verb refuse, naming both
      backends; nothing converts a store between backends.
    - `:388` says "plain text in git" holds for the git backend, and that a `sqlite` store is one
      database file, `mempro.db`, in the same directory.
    - The check at `:219-221` is marked git-only. `bin/mempro thread show <thr_id>` is given as the
      check that works under either backend.
    - "Other Commands" gains `thread show`, with the outcomes SPEC §4.1 gives it: one JSONL line;
      exit 2 naming an unknown id; reads only, and is safe while the service runs. The example is
      run against a built binary before the commit.
    - "Sim Knobs" gains `STORE_BACKEND` and the recipes that honor it, confirmed against the
      justfile with `grep -n 'STORE_BACKEND' justfile` after P41. They are `sim`, `sim-profile`,
      `sim-baseline` and `sim-fidelity` (through `_sim-baseline-run`), `sim-completeness-rung`,
      `sim-tokenceiling-rung` and `stage-integration-test`. "Build Targets" gains
      `just stage-integration-test NAME`, pointing to `tools/test/recall-session.md` for its
      variables and key files.
    - `:421` drops "(v1.64.0)".
  - `tools/test/recall-session.md`, step 1:
    - Before the stage command, the prerequisites: the embedding endpoint is reachable; its key is
      at `~/.api_keys/<embedding provider>.key`; and the provider's block is in
      `~/.config/opencode/opencode.jsonc`, declared or in one `/* */` block.
    - `STORE_BACKEND=sqlite` before `just` stages a SQLite store.
    - The tmux tools take the stage's socket name (`recall-test`), and `tmux-up.command` starts
      that server.
  - `recall-session.md` is read by the agent that drives the session. Its changed text gets a
    `devpro:prompt-engineer` review before this package closes, and the review's findings are
    applied in the same commit.
- **TEST:** none.
- **Done-line:** `just docs-check-links` passes.
- **Close:** one commit.
