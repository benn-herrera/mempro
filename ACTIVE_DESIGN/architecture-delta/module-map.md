# [Module map](../../PROJECT_DOCS/ARCHITECTURE/module-map.md)

**As it stands:**

```markdown
| `cmd/` | Standard pattern: THESIS "The building blocks", row "The CLI". cobra subcommands: `init`, `index`, `verify`, `archive`, `serve`, `thread`, `version`; persistent flags `--home`, `--allow-newer-home`. Every verb that reads or rebuilds the store opens it through `reconciledOps` (`openHome`'s format check, then Reconcile). `init`, `version` and `thread show` open through `openStore`, which runs no Reconcile; `version` also skips the format check.
```

**Becomes:**

```markdown
| `cmd/` | Standard pattern: THESIS "The building blocks", row "The CLI". cobra subcommands: `init`, `index`, `verify`, `archive`, `serve`, `thread`, `store`, `version`; persistent flags `--home`, `--allow-newer-home`. Every verb that reads or rebuilds the store opens it through `reconciledOps` (`openHome`'s format check, then Reconcile). `init`, `version`, `thread show`, `store days` and `store dump` open through `openStore`, which runs no Reconcile; `version` also skips the format check.
```

**As it stands:**

```markdown
| `internal/memops/fileadapter/` | the git backend's adapter: JSONL + markdown + YAML + TOML + go-git on the store directory. Its storage packages are under its `internal/`, importable only from inside it: `store` (paths, JSONL helpers, init, thread registry and project ops, thread I/O, excerpt bundles, tracked-file storage, project resolution), `autogit` (go-git-backed automatic git with bitflag systemic-validation policy), `recovery` (startup reconcile over the on-disk observables), `derived` (reading and writing `symbols.jsonl` and `digest.json`) and `structcheck` (file-structure checks). `fileadaptertest` is its test support: footprint probes, and fault injection and storage hooks for the contract suite and the tests outside the adapter. |
| `internal/memops/sqliteadapter/` | the SQLite backend's adapter (see "SQLite backend"); its storage code is under its `internal/`; `sqliteadaptertest` is its test support |
| `internal/memops/backend/` | the `[store] backend` key, values and default, defined once; resolves the store directory (`--home`, `MEMPRO_HOME`, `~/.mempro`), detects the backend it holds, checks it against the setting, and opens that adapter (for an empty directory, the one the setting names, whose `MemoryOps.Init` then creates the store, as `mempro init` does). Outside the adapters, their test-support packages and `internal/memops/backend`, no package imports an adapter or spells a backend name |
| `internal/memops/memopstest/` | the port's contract suite and port-level test fixtures (open a fresh store of a backend, seed it through the port) |
```

**Becomes:**

```markdown
| `internal/memops/sqliteadapter/` | the SQLite backend's adapter (see "SQLite backend"); its storage code is under its `internal/`; `sqliteadaptertest` is its test support: fault injection and storage hooks for the tests outside the adapter |
| `internal/memops/backend/` | the `[store] backend` key, its one value (`sqlite`) and the default, defined once; resolves the store directory (`--home`, `MEMPRO_HOME`, `~/.mempro`) and opens the adapter, refusing a setting that names any other backend. Outside the adapter, its test-support package and `internal/memops/backend`, no package imports an adapter or spells a backend name |
| `internal/memops/memopstest/` | the port's contract suite and port-level test fixtures (open a fresh store, seed it through the port) |
```

**As it stands:**

```markdown
| `internal/opstate/` | the operational files both backends keep beside the store: the turn journal, recovered-journal artifacts, the working-set record |
| `internal/atomicfile/` | write-temp-fsync-rename and directory sync, for files no backend's own atomic writer covers |
| `internal/directive/` | the one directive reader both backends call: directive file names and a project's directive sections, frontmatter stripped |
| `internal/frontmatter/` | the YAML-frontmatter delimiter and splitter, shared by the git backend's thread files and the directive reader |
```

**Becomes:**

```markdown
| `internal/opstate/` | the operational files kept beside the store: the turn journal, recovered-journal artifacts, the working-set record |
| `internal/atomicfile/` | write-temp-fsync-rename and directory sync, for the files kept beside the database |
| `internal/directive/` | the one directive reader: directive file names and a project's directive sections, frontmatter stripped |
| `internal/frontmatter/` | the YAML-frontmatter delimiter and splitter the directive reader uses |
```

**As it stands:**

```markdown
| `internal/dedup/` | content identifiers, write-time diffs, excerpt identifier lines, the composition plan, the tracked-file update rule and tracked-file retention (`Retain`); pure; depends only on go-git `plumbing` and `memops` (the tracked-file types) |
```

**Becomes:**

```markdown
| `internal/dedup/` | content identifiers, write-time diffs, excerpt identifier lines, the composition plan, the tracked-file update rule and tracked-file retention (`Retain`); pure; depends only on the standard library and `memops` (the tracked-file types) |
```

