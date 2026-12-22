# B12 The embedding model reference is opaque to the memory service

- **Fixes:** PR-35.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `cmd/serve.go` (`settings.embedding()`), its test, `internal/memservice/hostchannel.go`
  (the `Embedding.Model` comment); SPEC `8.2.2-mempro-settings-config-mempro-config-toml.md`;
  ARCHITECTURE `mechanisms/model-access-and-inference-telemetry.md`.
- **Work.** The `provider/model` check goes; `vectorLength`'s stays. SPEC §8.2.2: the reference is
  passed to the plugin unchanged, its form is the host's, and one the host cannot serve is reported
  as `unknown-model`. ARCHITECTURE states opencode's grammar (split on the first `/`).
- **Facts.** `sed -n 85,110p cmd/serve.go` → refuses a value without `/`. The plugin reports
  `unknown-model` where `slash <= 0` (`opencode-plugin/index.ts`, `hostChannel`).
- **Test entry.** No test pins the refusal (`git grep -n 'provider/model' -- 'cmd/*_test.go'` → no
  output). New `TestEmbeddingModelPassesThroughUnchanged` (`cmd/serve_test.go`): a `[embedding]
  model` with no `/` reaches `Embedding.Model` unchanged. Unit. Oracle: SPEC §8.2.2's new text.
  Fails on the check kept.
- **Check:** `just test-run ./cmd TestEmbeddingModelPassesThroughUnchanged` fails before the check
  goes (the value is refused).
- **Done-line:** `just test` and `just docs-check-links` pass.

