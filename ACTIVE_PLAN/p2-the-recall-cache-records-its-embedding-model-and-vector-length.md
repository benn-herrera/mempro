# P2 The recall cache records its embedding model and vector length

- **Lifetime:** shipped. **Rating:** expert. **Agent:** `devpro:go-coder`.
- **Implements:** [Code delta: Store directory layout](../ACTIVE_DESIGN.md#store-directory-layout-1)
  and ARCHITECTURE delta [Store directory layout](../ACTIVE_DESIGN.md#store-directory-layout). Test
  entry: the `**TEST:**` part of the first.
- **Facts:**
  - The signature: `internal/recall/measure/measure.go:448`
    `func NewService(ops memops.MemoryOps, embedder model.Embedder) *Service`.
  - Its callers: `git grep -l 'NewService(' -- '*.go'` → `internal/memservice/service.go`,
    `internal/recall/measure/{indexer_internal_test,intra_recall_test,lifecycle_internal_test,measure,measure_test,query_embed_internal_test,treecache_service_test,veccache_test}.go`,
    `internal/scenarios/harness.go`, `internal/scenarios/sim/{sim_embed_test,sim_live_test,sim_rung_test,slowembed_test}.go`,
    `internal/turn/{embed_recall_integration_test,embed_recall_test,turn}.go`. The matches in
    `harness.go:566` and `sim_rung_test.go:140` are comments, quoting
    `measure.NewService(ops, embedder)`; both follow the new signature.
  - The production caller: `internal/memservice/service.go:210`
    `r = measure.NewService(s.ops, hostEmbedder{s.host})`; the configured pair is on
    `internal/memservice/hostchannel.go:44` `type Embedding struct {`.
  - Live tests passing a model to `model.NewHTTPEmbedder`: `sim_live_test.go:85`,
    `embed_recall_integration_test.go:55`; each passes its `embeddingModel` and 0.
  - Nil-embedder calls: `git grep -n -E 'NewService\([^)]*nil\)' -- '*.go'` →
    `internal/recall/measure/indexer_internal_test.go:104`, `intra_recall_test.go:50`,
    `measure_test.go:62`, `:123`, `internal/turn/turn.go:281`. Each passes `""`, 0. `turn.go:281`
    is a production call the design does not name; with a nil embedder no cache is created
    (`measure.go:449`-`:453`: the cache is built only `if embedder != nil`).
  - Every other test call passes one fixed pair, `"test/mock"`, 0, the same at every start within
    a test; only the new and changed tests the test entry designs vary the pair.
  - Fixtures: `measure_test.go:15` `newRecallHome`, `:33` `seedThread`; `veccache_test.go:25`
    `countingEmbedder`, `:86` `TestVecCache_RoundTrip`; `treecache_service_test.go:54`
    `TestTreeCache_Service_LoadNotRebuild`; `internal/memservice/hostchannel_test.go:41`
    `attachPlugin`, `:128` `newChannelHarness`; `service_test.go:89` `newEmbeddingHarness`;
    `internal/memops/memopstest/memopstest.go:36` `OpenInClosable`, `:44` `Reopen`
    (`memopstest.go` is read, not changed).
- **Scope:** the files above except `memopstest.go`; `internal/recall/measure/veccache.go`;
  `PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/store-directory-layout.md` (the delta).
  Name the new tests `TestVecCache_EmbeddingKey` (`veccache_test.go`) and
  `TestEmbeddingModelChange_Reembeds` (`hostchannel_test.go`).
- **Failure before the change completes:** with `NewService` taking the pair and the tests written,
  but `Reconcile` not yet comparing it:
  - `just test-run ./internal/recall/measure TestVecCache_EmbeddingKey` fails: the model-change
    and length-change starts re-embed 0 texts.
  - `just test-run ./internal/recall/measure TestTreeCache_Service_LoadNotRebuild` fails its
    other-model case: `RebuildTrees` returns 0.
  - `just test-run ./internal/memservice TestEmbeddingModelChange_Reembeds` fails: the second
    service's plugin receives no purpose-`document` request.
- **Retires:** ROADMAP ticket "The recall cache does not record its embedding model."
- **Done-line:** `just test` and `just docs-check-links` pass.

