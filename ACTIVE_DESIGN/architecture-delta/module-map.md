# [Module map](../../PROJECT_DOCS/ARCHITECTURE/module-map.md)

**As it stands:**

```
| `internal/memops/fileadapter/` | the memory-store adapter: JSONL + markdown + YAML + TOML + go-git on the store directory |
| `internal/store/` | file storage for the memory store: paths, JSONL helpers, init, thread registry and project ops, thread I/O, excerpt bundles, project resolution. Depends on `memops` for the domain types. |
| `internal/autogit/` | go-git-backed automatic git wrapper with bitflag systemic-validation policy |
| `internal/recovery/` | startup reconcile orchestrator over the on-disk observables |
```

**Becomes:**

```
| `internal/memops/fileadapter/` | the git backend's adapter: JSONL + markdown + YAML + TOML + go-git on the store directory. Its storage packages are under its `internal/`, importable only from inside it: `store` (paths, JSONL helpers, init, thread registry and project ops, thread I/O, excerpt bundles, tracked-file storage, project resolution), `autogit` (go-git-backed automatic git with bitflag systemic-validation policy), `recovery` (startup reconcile over the on-disk observables), `derived` (reading and writing `symbols.jsonl` and `digest.json`) and `structcheck` (file-structure checks). `fileadaptertest` is its test support: footprint probes, and fault injection and storage hooks for the contract suite and the tests outside the adapter. |
| `internal/memops/sqliteadapter/` | the SQLite backend's adapter (see "SQLite backend"); its storage code is under its `internal/`; `sqliteadaptertest` is its test support |
| `internal/memops/backend/` | the `[store] backend` key, values and default, defined once; resolves the store directory (`--home`, `MEMPRO_HOME`, `~/.mempro`), detects the backend it holds, checks it against the setting, and opens that adapter (for an empty directory, the one the setting names, whose `MemoryOps.Init` then creates the store, as `mempro init` does). Outside the adapters, their test-support packages and `internal/memops/backend`, no package imports an adapter or spells a backend name |
| `internal/memops/memopstest/` | the port's contract suite and port-level test fixtures (open a fresh store of a backend, seed it through the port) |
| `internal/compose/` | loads composition inputs through the `MemoryOps` port and the active project's conventions files, and calls `workset.Compose` |
| `internal/opstate/` | the operational files both backends keep beside the store: the turn journal, recovered-journal artifacts, the working-set record |
| `internal/atomicfile/` | write-temp-fsync-rename for files outside the memory store (metrics blobs, the installed plugin) |
| `internal/directive/` | the one directive reader both backends call: directive file names and a project's directive sections, frontmatter stripped |
| `internal/frontmatter/` | the YAML-frontmatter delimiter and splitter, shared by the git backend's thread files and the directive reader |
```

**As it stands:**

```
| `internal/{metrics,clock,index,verify,version,log,testsupport}/` | supporting subsystems: metrics emission, the single clock, derived-file rebuild, structural validation, version identity, logging, live-endpoint test helpers |
```

**Becomes:**

```
| `internal/{metrics,clock,index,verify,version,log,testsupport}/` | supporting subsystems: metrics emission, the single clock, symbol and project-digest derivation from records (pure), record-level structural checks (pure), version identity, logging, live-endpoint test helpers |
```

**As it stands:**

```
The application layer depends only on this; it imports no internal package. |
```

**Becomes:**

```
The application layer depends only on this; it imports only `internal/version`. |
```

**As it stands:**

```
| `internal/dedup/` | content identifiers, write-time diffs, excerpt identifier lines and the composition plan; pure; depends only on go-git `plumbing` |
```

**Becomes:**

```
| `internal/dedup/` | content identifiers, write-time diffs, excerpt identifier lines, the composition plan, the tracked-file update rule and tracked-file retention (`Retain`); pure; depends only on go-git `plumbing` and `memops` (the tracked-file types) |
```

