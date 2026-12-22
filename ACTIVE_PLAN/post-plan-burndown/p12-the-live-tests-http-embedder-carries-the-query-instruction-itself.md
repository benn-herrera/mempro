# P12 The live tests' HTTP embedder carries the query instruction itself

- **Lifetime:** shipped. **Rating:** mechanical. **Agent:** `devpro:go-coder`.
- **Facts:**
  - `git grep -n 'instructedQueryEmbedder' -- internal` →
    `internal/turn/embed_recall_integration_test.go:26`, `:28`, `:33`, `:71`;
    `internal/scenarios/sim/sim_live_test.go:86`, `:108`, `:110`, `:115`: two identical definitions,
    `prompt.EmbeddingQuery(e.modelRef, t)` per query, then `e.Embed`.
  - `internal/model/embed.go:26`
    `func NewHTTPEmbedder(baseURL, apiKey, model string, dimensions int) Embedder`; the value it
    returns is an `*HTTPClient`, which has no `EmbedQuery`. `go list -f '{{join .Imports "\n"}}' ./internal/model | grep mempro` →
    `mempro/internal/clock`, `mempro/internal/prompt`. `internal/testsupport/env.go:9`: "This
    package imports only stdlib", so it cannot hold the shared code.
  - `git grep -n 'QueryEmbedder' -- internal ':!*_test.go'` → `internal/model/client.go:50` (the
    interface), `internal/recall/measure/measure.go:1239` (its one consumer). The other
    `NewHTTPEmbedder` callers call `Embed` alone, so they are unaffected:
    `memservice/recall_return_live_test.go:96`, `model/embed_integration_test.go:20`,
    `scenarios/sim/sim_live_test.go:349`.
  - Incumbent: `internal/memservice/hostchannel.go:330` `hostEmbedder.EmbedQuery` applies the
    instruction on the plugin route through the host channel; it has no HTTP route.
  - `internal/scenarios/recall_embed_corpus_test.go:7` names `` `nomicai-embed` vectors ``.
    `internal/model/http_client_test.go` (package `model`) uses `httptest.NewServer` (`:23`).
- **Scope:** `internal/model/embed.go`, `internal/model/http_client_test.go`, the two test files
  above, and `recall_embed_corpus_test.go`'s header.
- **Test entry:**

  **CODE:** `*HTTPClient` gains `EmbedQuery(ctx, texts)`: each text becomes
  `prompt.EmbeddingQuery(c.embeddingModel, text)`, then `Embed`. Both `instructedQueryEmbedder`
  types are deleted; their call sites pass `model.NewHTTPEmbedder(url, key, embeddingModel, 0)`.
  The header's `` `nomicai-embed` vectors `` becomes "the live embedding model's vectors
  (`embeddings.json` records which)".

  **TEST:**
  - New, `TestHTTPEmbedder_EmbedQueryCarriesTheInstruction` in `http_client_test.go`: an
    `httptest` server records each request's `input` and answers one vector per text;
    for `emb := NewHTTPEmbedder(srv.URL, "", "lab/Qwen3-VL-Embedding-8B", 0)` it asserts
    `emb.(QueryEmbedder)` (the test is in package `model`; the return type is unchanged);
    `EmbedQuery` sends `prompt.EmbeddingQuery(<that model>, q)`, which differs from `q`; `Embed`
    sends `d` unchanged. Unit tier. Oracle: `prompt.EmbeddingQuery`, the rule's one home. Fails on:
    no `EmbedQuery`, or one sending the query bare.
  - No existing expectation changes; the two live tests keep their behavior and are not run.
- **Failure before the change completes:** with the test written and `EmbedQuery` calling `Embed`
  on the texts unchanged, `just test-run ./internal/model TestHTTPEmbedder_EmbedQuery` fails: the
  recorded input is the bare query.
- **Done-line:** `just test` passes.

