# Facts

Each fact was run at the plan base. Each package re-runs the ones it acts on.

- **F1** `git grep -l -E '"mempro/internal/(store|recovery|autogit)"' -- '*.go' | grep -v _test.go | grep -v -E '^internal/(store|recovery|autogit|memops/fileadapter)/'`
  → 18 files. Symbols each uses:

  | File | Symbols |
  |---|---|
  | `cmd/main.go` | `store.Init`, `MemproPaths`, `PathsForHome`, `ResolvePaths` |
  | `internal/eventlog/bootstrap.go`, `eventlog.go` | `store.MemproPaths` |
  | `internal/index/digests.go` | `store.ProjectMetaFileName`, `SymbolRecord`, `WriteFileAtomic`, `WriteJSONL` |
  | `internal/index/index.go` | `store.LoadAllThreadFrontmatter`, `MemproPaths`, `ReadSpine`, `SymbolRecord`, `WriteSymbols` |
  | `internal/index/symbols.go` | `store.SymbolRecord` |
  | `internal/metrics/metrics.go` | `store.WriteFileAtomic` |
  | `internal/scenarios/harness.go` | `store.LoadProjectMeta`, `MemproPaths` |
  | `internal/scenarios/harness_run.go` | `store.LoadArchiveIndex`, `LoadThreadFrontmatter`, `MemproPaths`, `ReadSpine` |
  | `internal/scenarios/harness_setup.go` | `store.Init`, `InitOptions`, `PathsForHome`, `SaveProjectMeta` |
  | `internal/scenarios/invariants.go` | `autogit.ParentCommitHash`, `Primary`, `TreeHashAt`; `store.DefaultProjectID`, `ListProjects`, `LoadArchiveIndex`, `LoadThreadFrontmatter`, `MemproPaths`, `ReadSpine`, `ReadTrackedIndex`, `SeedThread` |
  | `internal/scenarios/restart.go` | `recovery.Cell4TornTurn`, `Cell5TurnCommitted`, `Cell6TurnNoWrites`, `Cell8Archival`, `Cell9StampRepair`, `Cell11Reentry`, `Cell12LegacyAdopt`, `CellBarrier`; `store.MemproPaths`, `ReadSpine` |
  | `internal/scenarios/sim/intra.go` | `store.ThreadTurnWindow` |
  | `internal/scenarios/sim/tagfidelity.go` | `store.LoadAllThreadFrontmatter`, `MemproPaths`, `ReadSpine` |
  | `internal/scenarios/sim/telemetry.go` | `store.ReadSpine` |
  | `internal/turn/engage.go` | `store.ThreadTurnWindow` |
  | `internal/verify/verify.go` | `store.FolioLine`, `ListExcerptEntries`, `LoadThreadFrontmatter`, `MemproPaths`, `ProjectMetaFileName`, `ReadFolio`, `ReadSpine`, `ReadTrackedBlob`, `ReadTrackedIndex`, `ThreadFolioPath`, `ThreadFolioRel`, `ThreadTurnsDir`, `TrackedBlobRel`, `TrackedDiffPath`, `TrackedDiffRel`, `TrackedIndexRel` |
  | `opencode-plugin/install.go` | `store.WriteFileAtomic` |

- **F2** `git grep -l '"mempro/internal/memops/fileadapter"' -- '*.go' | grep -v _test.go` →
  `cmd/init.go`, `cmd/main.go`, `cmd/version.go`, `internal/scenarios/harness_setup.go`,
  `internal/scenarios/restart.go`.
- **F3** `git grep -l -E '"mempro/internal/(store|recovery|autogit|memops/fileadapter)"' -- '*_test.go' | grep -v -E '^internal/(store|recovery|autogit|memops/fileadapter)/'`
  returns these counts per directory: `cmd` 3, `internal/eventlog` 2, `internal/index` 3,
  `internal/memservice` 2, `internal/recall/exact` 1, `internal/recall/measure` 12,
  `internal/scenarios` 5, `internal/scenarios/sim` 5, `internal/turn` 28, `internal/verify` 1.
  Each package that converts a directory re-runs the command and works from its list.
- **F4** The port's embedders, fields and assertions:
  - `git grep -n -E '^[[:space:]]+memops\.MemoryOps$' -- '*.go'` → the test doubles that embed
    the port: `internal/memservice/service_test.go:30`, `internal/turn/chain_taskclass_test.go:23`,
    `internal/turn/pipeline_test.go:32`, `internal/turn/turn_test.go:1416`.
    `internal/turn/pipeline_test.go:70` overrides `MaybeDayBarrier`.
  - `git grep -n -E '[[:alnum:]_][[:space:]]+memops\.MemoryOps$' -- '*.go'` → the port fields:
    `internal/memservice/hostchannel.go:86`, `service.go:57`,
    `internal/recall/measure/measure.go:306`, `internal/scenarios/harness.go:695`,
    `internal/turn/turn.go:41`.
  - `git grep -n 'var _ memops.MemoryOps' -- '*.go'` →
    `internal/memops/fileadapter/fileadapter.go:156` and `fileadapter_test.go:94` (the second is
    `TestFileAdapter_ImplementsMemoryOps`, which P8 deletes).
- **F5** `just devpro-check-design-deltas-applied` →
  `pairs: 87, landed: 0, pending: 86, drifted: 0, conflicting: 1, problems: 1`. The one conflict
  is [§2.4](../ACTIVE_DESIGN/spec-delta/2-4-symbol-index.md): its replacement
  `### 2.4 Symbol index` is a prefix of the line it replaces. Applying the pair resolves it.
- **F6** `git tag` → no output.
- **F7** `git grep -n -E 'internal/(store|autogit|recovery)' -- ROADMAP.md README.md`, after the
  Before-P1 commit, returns `README.md:419` and `420` (the go-git and go-billy rows) and these
  ROADMAP lines, by ticket:
  - ticket "`digest.json` is tracked in both repositories.": the line naming
    `seedGitignoreBody`;
  - ticket "\"Six-month\" phrasings in Go comments.": the two lines that begin "Comments in" and
    end "still say six-month; the";
  - ticket "Event-log rotation.": the line naming `internal/store/init.go` and the line naming
    `internal/recovery/logs.go`.
- **F9** The sim baseline comparator compares counters, gauges and histograms only
  (`internal/scenarios/sim/sim_test.go:1322-1324`). It skips every key in `baselineNoiseKeys`
  (`:1256`), "value, presence and histogram sample count" (`:1252-1253`). Labels are never
  compared. So `store_backend` (a label), and `verify_ms` and `store_bytes_final` once they are in
  `baselineNoiseKeys` (P14, P15), pass `sim-fidelity` against the committed baselines that lack
  them. No baseline is re-recorded for them.
- **F8** `justfile:278`: `#   internal/turn, internal/store, internal/index, internal/crashpoint:`.
  `justfile:410`: `#   just bench-profile ./internal/autogit 'BenchmarkTurnCommit/addpaths/N=16000$' commit16k 10s`.

