# P3 The query instruction lives in a data file; query-embed latency is readable from a stage

- **Lifetime:** shipped. **Rating:** expert (the latency verb's classing).
- **Implements:** [Code delta: Model access and inference telemetry](../ACTIVE_DESIGN.md#model-access-and-inference-telemetry-1)
  and ARCHITECTURE delta [Model access and inference telemetry](../ACTIVE_DESIGN.md#model-access-and-inference-telemetry).
  Test entry: the `**TEST:**` part of the first.
- **Facts:**
  - `qwen3EmbeddingQueryTask`: `git grep -n qwen3EmbeddingQueryTask` → `internal/prompt/embedquery.go:5`,
    `:6`, `:17` (and `ACTIVE_DESIGN.md`). The present match:
    `embedquery.go:14` `if !strings.Contains(strings.ToLower(modelRef), "qwen3-embedding") {`.
  - `EmbeddingQuery`'s signature does not change; its one caller is
    `internal/memservice/hostchannel.go:336`.
  - The embed pattern to follow: `internal/prompt/template.go:9` `//go:embed topic-tag-marker.txt`.
  - The script's own instruction, which goes: `tools/test/embed_corpus.py:49` `QUERY_INSTRUCTION = (`,
    used at `:146`; `--no-prefix` help at `:133` names Qwen3-Embedding.
  - Neither new test file exists yet:
    `command ls internal/prompt/embedquery_test.go tools/test/test_embed_corpus.py` → `No such
    file or directory` for each.
- **Scope, by part:**
  - `devpro:go-coder`: `internal/prompt/embedquery.go`, new
    `internal/prompt/embedding-query-instructions.json`, new `internal/prompt/embedquery_test.go`,
    and the ARCHITECTURE delta, applied verbatim to
    `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`.
  - `devpro:python-coder`, after the Go part (it reads the new file): `tools/test/embed_corpus.py`,
    new `tools/test/test_embed_corpus.py`, the `query-embed-latency` verb in
    `tools/test/staged_session.py` with its test in `tools/test/test_staged_session.py`, and the
    one-line `session-query-embed-latency NAME` recipe in `justfile` beside the other `session-*`
    recipes, in the `[positional-arguments]` form of `session-grade-recall` (`justfile:721`-`:723`:
    `[positional-arguments]`, `session-grade-recall NAME:`, `@{{ RECALL_SESSION }} grade "$@"`),
    calling `{{ STAGED_SESSION }} query-embed-latency "$@"`.
  - Each part runs only its own failure observation below; a failure in the other part's test file
    while the parts run is not a finding.
- **Failure before the change completes:**
  - Go part: with `embedquery_test.go` written and `EmbeddingQuery` unchanged,
    `just test-run ./internal/prompt TestEmbeddingQuery` fails: `lab/Qwen3-VL-Embedding-8B` returns
    the query unchanged.
  - Python part: with `test_embed_corpus.py` written and `QUERY_INSTRUCTION` still in use,
    `just py-test` fails it: the script's query text carries its own instruction, not the file's
    prefix.
  - Python part: with the verb's argument parsing and output writing in place and its classing not
    yet written (every line in one class), `just py-test` fails the latency test on the per-class
    counts.
- **Done-line** (the session runs it once, after both parts return): `just test` and
  `just docs-check-links` pass.

