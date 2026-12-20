## Module map

| Path | Responsibility |
|---|---|
| `cmd/` | Standard pattern: THESIS "The building blocks", row "The CLI". cobra subcommands: `init`, `index`, `verify`, `archive`, `serve`, `thread`, `version`; persistent flags `--home`, `--allow-newer-home`. Every verb that reads or rebuilds the store opens it through `reconciledOps` (`openHome`'s format check, then Reconcile). `init`, `version` and `thread show` open through `openStore`, which runs no Reconcile; `version` also skips the format check. `serve` runs the memory service (`internal/memservice/`) until stopped; `init` also installs the plugin in opencode's `plugins/` directory through `opencode-plugin/` (see "Integration shape"); `cmd/` holds no opencode knowledge. |
| `internal/memops/` | the `MemoryOps` port: interface plus the domain types it trades in (`SpineRecord`, `Thread`, `ProjectMeta`, the symbol enums, `Normalize`, `DominantSource`). The application layer depends only on this; it imports only `internal/version`. |
| `internal/memops/fileadapter/` | the git backend's adapter: JSONL + markdown + YAML + TOML + go-git on the store directory. Its storage packages are under its `internal/`, importable only from inside it: `store` (paths, JSONL helpers, init, thread registry and project ops, thread I/O, excerpt bundles, tracked-file storage, project resolution), `autogit` (go-git-backed automatic git with bitflag systemic-validation policy), `recovery` (startup reconcile over the on-disk observables), `derived` (reading and writing `symbols.jsonl` and `digest.json`) and `structcheck` (file-structure checks). `fileadaptertest` is its test support: footprint probes, and fault injection and storage hooks for the contract suite and the tests outside the adapter. |
| `internal/memops/sqliteadapter/` | the SQLite backend's adapter (see "SQLite backend"); its storage code is under its `internal/`; `sqliteadaptertest` is its test support |
| `internal/memops/backend/` | the `[store] backend` key, values and default, defined once; resolves the store directory (`--home`, `MEMPRO_HOME`, `~/.mempro`), detects the backend it holds, checks it against the setting, and opens that adapter (for an empty directory, the one the setting names, whose `MemoryOps.Init` then creates the store, as `mempro init` does). Outside the adapters, their test-support packages and `internal/memops/backend`, no package imports an adapter or spells a backend name |
| `internal/memops/memopstest/` | the port's contract suite and port-level test fixtures (open a fresh store of a backend, seed it through the port) |
| `internal/compose/` | loads composition inputs through the `MemoryOps` port and the active project's conventions files, and calls `workset.Compose` |
| `internal/opstate/` | the operational files both backends keep beside the store: the turn journal, recovered-journal artifacts, the working-set record |
| `internal/atomicfile/` | write-temp-fsync-rename and directory sync, for files no backend's own atomic writer covers |
| `internal/directive/` | the one directive reader both backends call: directive file names and a project's directive sections, frontmatter stripped |
| `internal/frontmatter/` | the YAML-frontmatter delimiter and splitter, shared by the git backend's thread files and the directive reader |
| `internal/crashpoint/` | named kill-point hooks, test-armed and a no-op in production |
| `internal/eventlog/` | plain-text event log, one file per day |
| `internal/dedup/` | content identifiers, write-time diffs, excerpt identifier lines, the composition plan, the tracked-file update rule and tracked-file retention (`Retain`); pure; depends only on go-git `plumbing` and `memops` (the tracked-file types) |
| `internal/turn/` | the per-delta pipeline, the turn phases the memory service drives (see "Hook-driven turn phases"), the in-process turn (`RunWithInfo`) composed from them, per-turn coalescing (the turn buffer), the staging buffer, recall candidates and the decay-triggered flow for closing a thread |
| `internal/recall/scoring/` | pure Jaccard and cosine recall primitives, store-independent; fine level (per-excerpt chunk vectors), beam descent, and the summary-tree build (a per-thread index for long threads, searched by beam descent) |
| `internal/recall/measure/` | application-side recall stack: `Service`, `Recaller`, the single async indexer and its index snapshot, `.recall-cache` sidecars, the consolidation tree builder |
| `internal/recall/exact/` | the exact lexical (flat-scan) recall level |
| `internal/curator/` | the summarizer's closing-summary drafting (SPEC §3.5, §5.2) |
| `internal/workset/` | context composition into slots (directives, registry, other-projects, active-threads, dormant-threads); a pure renderer |
| `internal/prompt/` | system-prompt template, topic-tag parser, stream filter |
| `internal/model/` | model client surface for the in-process runtime and the live tests: `Client`, `MockClient`, the OpenAI-compatible `HTTPClient`; the memory service constructs no `Client` (SPEC §8.2.1) |
| `internal/memservice/` | the memory service: the loopback HTTP + JSON handlers for the plugin's calls (see "Service protocol"), which drive `internal/turn` phases under one lock; per-session correlation state (registered prompts, held tool results, the turn's response text, the count of turns closed since the session's last mark); the host-request channel and the embedder over it (see "Model access and inference telemetry"). It decodes no opencode format and imports nothing of `opencode-plugin/`. |
| `opencode-plugin/` | the host side (SPEC §1.9). The plugin (TypeScript, `index.ts`): translates opencode's hooks and events into the service's calls and builds opencode's request from the answers, answers the title and compaction hooks, schedules checkpoint compactions, runs the service's host requests through opencode, per-RPC timeout and fail-open count. A Go package for `mempro init`: embeds the plugin's source and installs it in opencode's `plugins/` directory; the opencode database cleanup (not built, ROADMAP B3). |
| `internal/scenarios/` | scenario harness, invariants, metrics; `sim/` the acceptance simulation (the prototype's `opencode/` driver and executor is on `probe-path`) |
| `internal/{metrics,clock,index,verify,version,log,testsupport}/` | supporting subsystems: metrics emission, the single clock, symbol and project-digest derivation from records (pure), record-level structural checks (pure), version identity, logging, live-endpoint test helpers |
| `justfile` | build, test and dependency-vetting recipes; the target inventory lives there |

**Open:** SPEC §4.1 keeps the `search`, `deps` and `log` verbs; `cmd/` has none of them.

---

