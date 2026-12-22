# P11 The recall cache refuses another model's manifest before Reconcile; its tests fail cleanly

- **Lifetime:** shipped. **Rating:** expert (ordering `Write`'s check before its first file
  write). **Agent:** `devpro:go-coder`.
- **Facts:**
  - `internal/recall/measure/veccache.go:72`-`:73` `It does no I/O — directories are created lazily
    on first` / `Write, so a read-only run that never indexes leaves no cache dir.`; `:164`-`:165`
    `saveManifest` stamps `key := c.key` / `m.Embedding = &key`. `Write` (`:373`) writes the `.vec`
    at `:398` before loading the manifest at `:406`; `Sweep` (`:423`) loads it at `:433`.
  - `git grep -n 'newVecCache' -- internal` → `manifest_race_internal_test.go:26`,
    `treecache_internal_test.go:51`, `:94`, `:119`, `measure.go:457`: each test calls Write or
    Sweep without Reconcile, on a `t.TempDir()` whose manifest records its own key or none.
  - `internal/memservice/service_test.go:52`
    `return r.MemoryOps.(interface{ RecallCacheDir() string }).RecallCacheDir()`;
    `git grep -n 'newEmbeddingHarnessOn\|recordingOps{' -- internal/memservice` →
    `service_test.go:98`, `:103`, `:105`; `hostchannel_test.go:146`.
  - `measure.go:506` `built, n, err := s.buildCoarse(ctx)` runs when ops has no `RecallCacheDir`;
    `git grep -n 'func (.*) RecallCacheDir' -- internal` → `memops/sqliteadapter/threads.go:445`,
    `memservice/service_test.go:51`. No test reaches `buildCoarse`.
  - `internal/memservice/hostchannel_test.go:404` `TestEmbeddingModelChange_Reembeds` stops `h1`
    (`:409`) at `:418`, on the passing path only; the store opened at `:408` closes at test end, and
    a second `Stop` after that fails its checkpoint (`internal/memservice/service.go:255`).
  - `grep -n -E '\bW[A]?[0-9]+\b' internal/recall/measure/treecache_service_test.go` → `:100`
    `by W1`, `:108` `is W5/WA4:`, `:152` `the W1 divergence-from-flat`, `:162` `(W1)`.
  - Fixtures: `veccache_test.go:31` `newCountingEmbedder`, `:374` `embeddingHit`;
    `measure_test.go:15` `newRecallHome`, `:22` `recallCacheDir`, `:33` `seedThread`.
- **Scope:** `veccache.go`; new `internal/recall/measure/veccache_internal_test.go`;
  `veccache_test.go`; `service_test.go`; `hostchannel_test.go`; `treecache_service_test.go`.
- **Test entry:**

  **CODE:** `Write` and `Sweep` refuse a manifest recording another embedding key, or none while
  holding entries: an error naming the cache dir and both keys, nothing changed on disk (`Write`
  checks before writing the `.vec`). A fresh dir, no key and no entries, passes. `newVecCache`'s
  comment ends `It does no I/O; the first Reconcile creates the directory and its manifest.`
  `newEmbeddingHarnessOn` calls `t.Fatalf`, naming the ops type, when ops has no
  `RecallCacheDir() string`. `TestEmbeddingModelChange_Reembeds` registers, right after creating
  `h1`, a cleanup stopping `h1` unless the test did. The four labels go; each sentence keeps its
  claim (`divergence from the flat scan is 0`).

  **TEST:**
  - New, `TestVecCache_RefusesAnotherModelsManifest` in `veccache_internal_test.go`, two subtests:
    a manifest saved by a cache keyed `embeddingKey{Model: "a/one", VectorLength: 2}` with one
    entry; a `manifest.json` with one entry and no `embedding`. In each, a cache keyed
    `embeddingKey{Model: "a/two", VectorLength: 2}` on that dir gets an error from `Write` (an entry
    with no chunks) and from `Sweep(ctx, nil)`; the manifest's bytes are unchanged and no `.vec` is
    written. Unit tier: the cache's boundary contract. Oracle: the bytes saved before the calls.
    Setup: `newVecCache` over `t.TempDir()`, as `manifest_race_internal_test.go:26`, without its
    concurrency. Fails on: the code at `4a64b46`, whose `Write` stamps `a/two` over the entries.
  - New, `TestPrepare_NoCacheDirRecallsWithoutCache` in `veccache_test.go`. Shows: a port with no
    cache directory runs without a cache (`NewService`'s contract). Setup: `newRecallHome`,
    `seedThread`, `newCountingEmbedder`, and the store wrapped in a struct embedding only
    `memops.MemoryOps`. After `Prepare`, `embeddingHit` finds the thread and the bare store's
    `recallCacheDir` does not exist. Fails on: a `buildCoarse` returning an empty snapshot; a cache
    wired in anyway. It passes before and after.
  - Changed, `TestEmbeddingModelChange_Reembeds`: the cleanup above; expectation unchanged. The
    race test and `treecache_internal_test.go` pass unchanged.
- **Failure before the change completes:** with the refusal test written and `veccache.go`
  unchanged, `just test-run ./internal/recall/measure TestVecCache_RefusesAnotherModelsManifest`
  fails: `Write` returns nil, and the manifest records `a/two`.
- **Done-line:** `just test` passes.

