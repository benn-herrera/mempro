# [Port-and-adapter at the memory store boundary](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md)

**CODE:**
- **Port surface** (`internal/memops`):
  - Add `Close(ctx)`; the git backend's is a no-op.
  - Add the reads composition needs, each returning `memops` types: a thread's excerpts newest
    first with early stop (today `store.ExcerptsNewestFirst`); a thread's tracked-file index
    (`memops.TrackedFileEntry` and `TrackedFileChange`, which replace `dedup.FileEntry` and
    `FileChange` everywhere; `dedup` imports them); a tracked content blob and a tracked diff by
    id; one project's digest; the directive sections for a project (`memops.DirectiveSection`,
    moved from `workset`).
  - `ThreadExcerpt.Text` is the excerpt's bytes as written. The git backend stops appending a
    newline on write (`store.AppendThreadTurn`) and stops trimming on read (`readExcerptText`), so
    an existing file reads back with the bytes it holds. The trailing-newline trim moves to the
    consumers that render, embed or hash excerpt text, through one `memops` helper, so composed
    requests, recall and vectors stay as they were.
  - Remove `ComposeWorkingSet`.
  - `ArchiveEntry` keeps `ThrID`, `ArchivedAt`, `RecoveredAt`, `Project`, `SpineSummary` and
    `Anchors`. `CommitHash`, `ParentCommitHash`, `TreeHash` and `OriginalPath` move to the git
    backend's own archive-index record, so `archive/index.jsonl` keeps its form.
  - `PendingCompletion` moves into the git backend's `recovery`, and `RecoveryReport.Pending`
    (`internal/memops/memops_recovery.go:75`) leaves the port.
  - The git-only `DayBarrierResult` fields carry the concession comment.
  - `ThreadTurnWindow` moves from `store` to `memops`.
  - The package doc is brought current.
- **Shared logic moves out of the adapter:**
  - `internal/compose` takes over `fileadapter/workset_compose.go`. It builds `workset.Inputs`
    from port reads, reads the active project's conventions files itself, and calls
    `workset.Compose`. `internal/turn` (`phases.go`) and the harness invariant that composes call
    it.
  - The tracked-file entry update in `store.ApplyFileEvents` (content id, diff against the
    previous content, change window) becomes a pure `dedup` function over entries and events. It
    returns the new entries and the blobs and diffs to store, and takes the previous content
    through a read callback.
  - The adapter's `checkFileEvents` becomes a pure `memops` function.
  - `index.BuildSymbols` and `BuildDigests` take records and project metas, not paths;
    `SymbolRecord` moves to `index`.
  - `verify`'s record checks (`checkSpine`, `checkProjectMeta`) take records; its file-structure
    checks move into the git backend.
  - The directive reader (`loadDirectiveSections`, `readDirectiveBody`) becomes `internal/directive`,
    with the frontmatter splitter moved out of `store` to `internal/frontmatter` so the reader
    needs no `store` import. It is one shared reader
    both adapters call.
  - The operational files move from `store` and `recovery` to `internal/opstate` (ARCHITECTURE
    "Module map" lists them).
    - What moves for recovered-journal artifacts is the artifact itself: rendering, naming,
      directory creation and the write (`opstate.WriteRecoveredJournal`).
    - Each backend's recovery keeps the steps that stamp its `RecoveryReport`, emit its event and
      quarantine.
    - `opstate`'s writes take the backend's file writer. The git backend passes its crash-point
      writer, whose `tmp-` names its gitignore seed and debris sweep cover.
- **Bypasses routed:**
  - `cmd/` opens through `backend.Open` and holds `memops.MemoryOps`, never
    `*fileadapter.FileAdapter`; `version` reads the home format through it.
  - `eventlog` takes the logs directory instead of `store.MemproPaths`.
  - `internal/metrics` and `opencode-plugin/install.go` write through `internal/atomicfile`.
  - `internal/turn` and `internal/scenarios/sim` read `memops.ThreadTurnWindow`.
- **Harness through the port** (`internal/scenarios`, `internal/scenarios/sim`):
  - `ReadSpine` becomes `ListThreads`. `LoadThreadFrontmatter` and `LoadAllThreadFrontmatter`
    become `LoadThreadMeta`, the latter over `ListThreads`.
  - `LoadArchiveIndex` becomes `ListArchivedThreads`; `ListProjects` and `LoadProjectMeta`
    become `ListProjects`; `ReadTrackedIndex` becomes the tracked-file read.
  - `verify.Verify` becomes `Verify`. `VerifyArchiveResolvable` is deleted, because `Verify`
    checks every archive entry (see the §4.1 entry).
  - `index.Rebuild` and `index.Check` become `RegenerateDerivedState` and `CheckDerivedState`.
  - Setup opens the store through `memopstest` and creates its project with
    `ResolveActiveProject`, the clock pinned to 2026-05-01T12:00:00Z (the instant today's setup
    writes, `harness_setup.go`) and `hints.Dir` the directory `harness-default` under the run home
    (`test/rundata/<scenario name>`), so the project is named `harness-default` and rooted there.
    Before the harness switches over, a git-backend test creates the project in two fresh stores,
    one each way: today's setup (`store.Init`, then `store.SaveProjectMeta` of the `newHarness`
    literal, its `CurrentRootPath` set to that same `harness-default` directory) and
    `ResolveActiveProject`. It reopens each store and compares every field of the
    `memops.ProjectMeta` that `ListProjects` returns for the project, none excluded. A difference
    is a finding reported to the user: neither reconciled in setup code nor absorbed by
    re-recording the `sim-fidelity` baselines. The switch lands only on equality, and
    `sim-fidelity` runs after it; a moved baseline is likewise a finding.
  - `RestartWithCrash` and `AssertPostRecovery` take a backend opener and assert the neutral
    report fields; recovery-case names stay in the git backend's own crash tests.
  - Backend-specific footprint measures (the git gauges) come from that backend's test support,
    `fileadaptertest`; the backend-neutral `store_bytes_final` walks the store directory.
  - `h.Paths` gives way to the store directory's path alone, which `store_bytes_final` needs.
- **Tests outside the adapters** (`cmd`, `eventlog`, `memservice`, `recall/exact`,
  `recall/measure`, `scenarios`, `scenarios/sim`, `turn`) set up and observe through the port
  with `memopstest` fixtures. A test that checks a file format moves into the git backend's
  package. `memopstest.Open` runs `Reconcile`, as every production open does.
- **Recovery leaves no turn open.** The git backend's `Reconcile` clears the adapter's in-memory
  turn scope (the paths written this turn) as well as resetting the store. After `Reconcile`, the
  next `CommitTurn` stages only that turn's writes.
- **Order across this design's code entries** (for the plan):
  1. `internal/memops/backend`'s home resolution lands before `cmd/` is routed through it.
  2. Every bypass routing above lands before the package moves in the "Module map" entry. Today 18
     non-test files outside the adapter still import `store`, `recovery` or `autogit`, among them
     `internal/scenarios/restart.go`'s use of the `recovery.Cell*` names.
  3. `memopstest` and the contract suite land before `sqliteadapter`.

**TEST:**
- New — the port contract suite, `memopstest.Run(t, memopstest.Backend{Name, CorruptArchive})`,
  run by each adapter's test package. The suite opens the store by the backend's name;
  `CorruptArchive` is that backend's test-support hook.
  It checks the "Port-and-adapter" statement that the port carries each guarantee whatever the
  backend.
  - Tier: unit, at an interface.
  - Oracle: the values the test itself writes, never the adapter's output.
  - Setup: a real adapter on a fresh temp store, the clock pinned through `internal/clock`;
    nothing faked.

  Cases, each with the wrong implementation it fails on:
  - A thread created and engaged reads back with metadata equal and each excerpt's text
    byte-identical, including edge bytes: a trailing newline, CRLF, a blank-line separator inside
    an excerpt, non-ASCII. Fails on an adapter that trims or normalizes text.
  - Excerpts come back newest first under the early-stop read and oldest first under
    `LoadThreadExcerpts`. Fails on unordered storage reads.
  - `ListThreads` is sorted by id across projects, and `NextThreadID` never repeats an id from
    another project. Fails on map-ordered lists or per-project ids.
  - Tracked content and diffs read back byte-identical to what `RecordFileEvents` stored.
  - Directive files read back byte-identical through the directive read.
  - Archive, then restore: the entry is listed with `RecoveredAt`, the thread returns in state
    `wip` with byte-identical excerpts. After the backend's test support corrupts the archived
    bytes, the restore fails with `ErrArchiveIntegrity` and the registry does not change. Fails on
    an adapter that restores without the hash check.
  - Torn turn: journal prompt and response, write a thread, `Close` without `CommitTurn`, reopen,
    `Reconcile`. The write is absent, the report names the turn, and the artifact holds the
    journaled bytes. Fails on turn writes that commit on their own.
  - Committed turn: the same with `CommitTurn` keeps the write and reports clean. Fails on a
    journal truncate before the commit.
  - In-process recovery: journal a turn, write a new project and a thread, and do not call
    `CommitTurn`. Then `Reconcile` on the same open adapter. Then a fresh turn journals, writes a
    thread and calls `CommitTurn`. The commit succeeds, its write reads back, and the first turn's
    writes are absent. Fails on an adapter whose `Reconcile` leaves the rolled-back turn's
    write scope open, so the next commit stages paths the reset removed.
  - Day seal: two polls after midnight seal the day once (`DaysSealed` holds it, then is empty).
    Fails on a seal that is not idempotent.
  - Seal anchored on committed turns, not creation: create the store with the clock pinned to a
    later date, then pin it to an earlier day N. Commit a turn on day N and poll on day N+1:
    `DaysSealed` holds N. Fails on a seal anchored on the creation day, which never seals a day
    before it. Second store: create it with the clock pinned to a later date, make a standalone
    write (`ResolveActiveProject`) on day N−3, and poll on day N−2: `DaysSealed` is empty. Then
    commit the first turn on day N and poll on day N+1: `DaysSealed` holds N and no earlier day.
    Fails on an anchor that a standalone write moves (it seals N−3 at the N−2 poll).
- New — the harness project-creation comparison (see "Harness through the port"), deleted once
  the switch lands. Fails on a `ResolveActiveProject` path that builds a different project record
  than the harness has run against.
  - Tier: unit.
  - Oracle: the record today's setup writes.
  - Setup: two fresh git-backend stores, the clock pinned as in that bullet.
- Changed — `fileadapter/workset_compose_test.go` moves to `internal/compose`, runs against a
  port opened by `memopstest`, and keeps its expectations.
- Changed — `fileadapter/recordfileevents_test.go`: the entry-update cases become unit tests of
  the pure `dedup` rule with the same expectations; the storage cases stay.
- Changed — the tests listed under "Tests outside the adapters" keep their assertions and change
  their setup to the port.
- Changed — the git storage tests that expect a trimmed excerpt read (`internal/store` thread and
  folio tests) expect the bytes as written. Tests of composed output, recall and vectors keep their
  expectations, because the consumers trim through the helper.
- Obsolete — `TestFileAdapter_ImplementsMemoryOps` is deleted; the contract suite's compile-time
  use subsumes it.

