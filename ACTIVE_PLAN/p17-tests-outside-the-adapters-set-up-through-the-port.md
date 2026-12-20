# P17 Tests outside the adapters set up through the port; `Reconcile` closes the turn scope

- **Lifetime:** shipped. It was persistent until it took on the `Reconcile` fix, which is shipped
  code. **Rating:** expert.
- **Design:** in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
  - CODE: "Tests outside the adapters" and "Recovery leaves no turn open";
  - TEST: "Changed — the tests listed under 'Tests outside the adapters'", and the contract-suite
    case "In-process recovery".
- **Facts:**
  - F3's command, restricted to `cmd`, `internal/eventlog`, `internal/memservice`,
    `internal/recall/exact`, `internal/recall/measure` and `internal/turn`, lists 48 files.
  - The `internal/index` and `internal/verify` tests change with their wrappers in P19.
  - Defect: the file adapter's `Reconcile` (`internal/memops/fileadapter/fileadapter_recovery.go`)
    leaves the in-memory turn scope set. After a failed commit and an in-process `Reconcile`, the
    next `CommitTurn` fails with `autogit.AddPaths: add "projects/prj_1/meta.json": entry not
    found`. `TestPipeline_CommitFailureLeavesMarkerThenRecovers` reaches it.
- **Scope:**
  - The 48 files set up and observe through the port with `memopstest` fixtures, and their
    assertions stay. A test that checks a file format moves, unchanged, into a `fileadapter` test
    package.
  - `Reconcile` clears the turn scope.
    - `newTestHome` takes no extra checkpoint after creating the project, so
      `TestPipeline_CommitFailureLeavesMarkerThenRecovers` runs the real path.
    - `TestCheckpoint_SessionCloseBackstopIsNoOp` keeps its original checkpoint steps.
  - The contract suite (`memopstest.Run`) gains the "In-process recovery" case.
  - Accepted as part of this package:
    - `memopstest.Open` runs `Reconcile`.
    - `memopstest.SpineWrite(rec, excerpt)`.
    - New `fileadaptertest` hooks: `TurnJournal`, `RecoveryDir`, `OpMarkerPresent`,
      `CorruptOpMarker`, `CorruptHomeFormat`, `RemoveHomeFormat`, `RepoPresent`,
      `RemoveThreadDir`, `DailyHead`, `DailyHeadTurn`, `DailyParent`, and the cell aliases
      `CellTurnCommitted` and `CellTurnNoWrites`.
    - `internal/recall/measure/export_test.go`, compiled only into tests.
    - `TestTreeCache_GitignoreLocation` moves to `fileadapter_test.go`, because it checks the
      git layout.
    - The `cmd` tests `reconcile_test`, `version_test` and `store_backend_test` inspect through
      `fileadaptertest` and stay git-only, since they test git behavior.
  - Test inputs that change with their assertions unchanged:
    - `TestRunActiveThreadsBTopKOverflow`: thr_1–3 get disjoint anchors. As real threads, recall
      now auto-fetches them.
    - `TestVecCache_Sweep`: ids and anchors pass registry integrity under a real `ArchiveThreads`.
      Its "archived thread is gone" check stays only as a precondition (`t.Fatalf` before the
      sweep assertions); the contract suite owns archive removal.
    - `TestChainLogsContextModified` counts `*.log` files, because `Init` creates
      `logs/archive/`.
    - `TestRunRePromptSkippedWhenFetchFails` uses `fileadaptertest.RemoveThreadDir`.
    - The cross-session crash test journals through `JournalTurn`.
- **Check:** F3's command over the same six directories → empty.
- **Done-line:** `just build`, `just test` pass.
