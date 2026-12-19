# [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)

**CODE:**
- `internal/memops/backend` defines once, as named constants, the table and key (`[store]
  backend`), each backend's name (`git`, `sqlite`), the default, and the file that marks a SQLite
  store (`mempro.db`). Every use references them: config reading, detection, refusal messages,
  the sim flag, the metrics label and the `store.*` lines. No other string literal spells them.
- `cmd/` decodes `config.toml` once, extending `embeddingSettings` in `cmd/serve.go`, the one
  existing reader, into a shared settings reader. Every verb reads `[store]` through it; only
  `serve` validates `[embedding]`, as today, so a malformed `[embedding]` table never blocks
  `init`, `verify`, `index` or `archive`.
- `backend.Open` detects the store directory's backend:
  - the SQLite marker file means SQLite;
  - `.git/` or `spine.jsonl` means git;
  - a directory holding `mempro.db` and either git marker refuses;
  - a directory holding neither takes the setting.

  A detected backend that differs from the setting refuses with an error naming both. A setting
  value that is no backend's name refuses, naming the value.
- `mempro init` opens through `backend.Open` and creates the store with the selected adapter's
  `MemoryOps.Init`, as it calls `Init` on the file adapter today.

**TEST:**
- New — integration through the built `mempro` binary, with `HOME` set to a temp directory
  holding `config.toml` and with `--home`.
  - Oracle: the §8.2.2 statements.
  - Setup: the real binary; nothing faked.

  Cases:
  - `init` under `backend = "sqlite"` creates the SQLite store and no `.git/`, and `verify` exits
    0. Fails on a setting that is ignored.
  - A git store opened by `verify` under `"sqlite"` exits non-zero with both names on stderr and
    creates no database. Fails on scaffolding a fresh database beside an existing store.
  - No setting, `init`: a git store.
  - `backend = "postgres"`: `init` exits non-zero naming the value and creates nothing. Fails on
    a value that falls through to the default.
