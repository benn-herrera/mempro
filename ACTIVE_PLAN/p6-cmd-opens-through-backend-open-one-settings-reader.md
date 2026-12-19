# P6 `cmd/` opens through `backend.Open`; one settings reader

- **Lifetime:** shipped. **Rating:** expert.
- **Precondition:** P5 landed.
- **Design:**
  - [§8.2.2](../ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md): the
    shared settings reader, `init` through `backend.Open`, TEST cases 3 and 4.
  - "Bypasses routed" (`cmd/`) in
    [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:**
  - `openHome` and `reconciledOps` return `*fileadapter.FileAdapter` (`cmd/main.go:75,151`).
  - `git grep -n 'openHome\|reconciledOps' -- 'cmd/*.go'` → uses in `cmd/archive.go`,
    `index.go`, `main.go`, `serve.go`, `verify.go`, `version.go` and `reconcile_test.go`.
  - `cmd/init.go:31` and `cmd/version.go:40` call `fileadapter.NewFileAdapter`.
  - `embeddingSettings` is at `cmd/serve.go:84`.
- **Scope:** `cmd/*.go`, and the `cmd` tests the change breaks.
  - Every verb holds `memops.MemoryOps`. `version` reads the home format through the port.
  - `config.toml` is decoded once. Every verb reads `[store]` through the shared reader; only
    `serve` validates `[embedding]`.
  - `eventlog` calls pass the logs directory, derived from the resolved home.
- **Tests:** [§8.2.2](../ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  TEST, the cases "No setting, `init`: a git store" and "`backend = "postgres"`". Both run through
  the built `mempro` binary, with `HOME` set to a temp directory and `--home` passed. The executor
  chooses how the test gets the built binary. No test-only verb or switch is added. P21 adds the
  SQLite cases.
- **Check:** `git grep -l -E '"mempro/internal/(store|memops/fileadapter)"' -- 'cmd/*.go' | grep -v _test.go`
  → empty.
- **Done-line:** `just build`, `just test` pass.

