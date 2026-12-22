# P15 Live-run recipes pass the model, select only corpus tests, and require a chat model up front

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:shell-dsl-coder`, the Python
  and Go one-line edits included.
- **Facts:**
  - `justfile:172` `python3 tools/test/embed_corpus.py`; `tools/test/embed_corpus.py:47`
    `DEFAULT_MODEL = "Qwen3-VL-Embedding-8B"`, used at `:141`; `:12` names the model.
    `git grep -n -i 'Qwen3-VL-Embedding-8B' -- ':!ACTIVE_*' ':!*.metrics.json' ':!ROADMAP.md'` also
    finds `internal/scenarios/sim/sim_embed_test.go:12`, P10's comments and a test input.
  - `justfile:181` `MEMPRO_CORPUS_TESTS=1 go test -run 'Corpus|Embed' ./internal/scenarios/... --count=1`;
    `git grep -n -E 'func Test[A-Za-z0-9_]*(Corpus|Embed)' -- internal/scenarios` → four
    `TestRecallMadlibs_*` in `internal/scenarios`, three `TestSim*` in `internal/scenarios/sim`.
  - `justfile:449` `LIVE_CHAT_MODEL := env("MEMPRO_LIVE_CHAT_MODEL", "")`, comment `:435`-`:438`.
    Needing it: `integration-test` (`:562`), `sim-tokenceiling-rung` (`:551`), `sim` (`:489`) with
    `LIVE_INFERENCE=true`; `stage-integration-test.sh:60` already checks it.
- **Scope and edits:**
  - `recall-embed-data` runs `python3 tools/test/embed_corpus.py --model {{ quote(LIVE_EMBEDDING_MODEL) }}`;
    `embed_corpus.py` drops `DEFAULT_MODEL`, `--model` becomes `required=True` (help
    `embedding model; just recall-embed-data passes LIVE_EMBEDDING_MODEL`), and `:12`'s
    `` `Qwen3-VL-Embedding-8B` vectors `` becomes "the live embedding model's vectors".
  - `sim_embed_test.go:12`: `Qwen3-VL-Embedding-8B embedder on reaper` becomes "embedding model
    (the justfile's LIVE_EMBEDDING_MODEL)", rewrapped.
  - `recall-corpus-test`'s package becomes `./internal/scenarios`; `-run` unchanged.
  - New private recipe `_require-chat-model needed="true":`, one line exiting 1 with
    `MEMPRO_LIVE_CHAT_MODEL is unset; this recipe needs a chat model` on stderr when `needed` is
    `true` and `LIVE_CHAT_MODEL` is empty. It is the first dependency of three recipes:
    `integration-test` and `sim-tokenceiling-rung` take `_require-chat-model`; `sim` takes
    `(_require-chat-model LIVE_INFERENCE)`. In the comment, `:436`-`:437`'s "a live test that needs
    one fails naming MEMPRO_LIVE_CHAT_MODEL until it is set" becomes "a recipe that needs one fails
    at its start, naming MEMPRO_LIVE_CHAT_MODEL".
- **Test entry:**
  **CODE:** the edits above.
  **TEST:** none: recipes have no test harness, nothing depends on the script's default, and no
  existing test is expected to break.
- **Failure before the change completes:** `just --dry-run recall-embed-data` prints the script
  without `--model` before the edit, with `--model 'Qwen3-VL-Embedding-8B'` after. The guard has
  no prior failure short of a missing recipe; after the edit,
  `MEMPRO_LIVE_CHAT_MODEL= just _require-chat-model` exits 1 naming the variable, and
  `MEMPRO_LIVE_CHAT_MODEL= just _require-chat-model false` exits 0. Neither runs a live recipe.
- **Done-line:** `just py-test` passes, and `just --dry-run recall-corpus-test` prints
  `./internal/scenarios ` with no `/...`.
- **Retires:** ROADMAP ticket "Live-run recipe defaults."

