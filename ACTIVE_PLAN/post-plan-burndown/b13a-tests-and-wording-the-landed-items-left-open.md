# B13a Tests and wording the landed items left open

- **Fixes:** this item adds what B7 (`872d0f2`) and B8 (`30c9566`) left unpinned, and wording that a
  term from the [vocabulary inventory](vocabulary-inventory.md), or B12 (`da15c2a`), made stale:
  - PR-03 (B7's `ScopeWorkingSet` change);
  - PR-05 and PR-08 (B8's life events);
  - PR-50 (S4, "compressed");
  - PR-35 (the opaque embedding reference).
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** mechanical.
- **Scope:**
  - `internal/turn/session_test.go`;
  - `internal/memops/memopstest/contract.go`;
  - `internal/memops/memops_types.go` (one comment);
  - `internal/prompt/embedquery.go` (one doc comment);
  - SPEC `3-core-algorithms/3.4-recall-matching/index.md` (one phrase);
  - SPEC `8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md`
    (two lines, outside its `[store]` part, which B21 edits).
- **Work.** No production behavior changes. Two tests and two contract cases are added, and five
  stale phrases are replaced:
  - `memops_types.go:234`: `// LayerA2 is other projects' compressed digests.` becomes
    `// LayerA2 is other projects' digests.` (S4: a lossy summary is not "compressed").
  - `embedquery.go:8-9`: "the embedding model modelRef (\"provider/model\")" becomes "the embedding
    model modelRef, a reference opaque to the service" (B12).
  - SPEC §3.4, `index.md:43-44`: "pins an `[embedding]` provider/model" becomes "pins an
    `[embedding]` model" (B12 removed the grammar from SPEC §8.2.2).
  - SPEC §8.2.2, line 4: "it names providers and models, never keys" becomes "it names models,
    never keys" (B12).
  - SPEC §8.2.2, the TOML sample: `model        = "provider/model"` becomes
    `model        = "<the host's embedding model reference>"` (B12).
- **Facts.** These were read at `3ac6549`, before B13 landed. At dispatch, after B13 lands, the
  executor re-runs them, and the session re-runs the port-method one.
  - `sed -n 316,340p internal/turn/turn.go`: `ScopeWorkingSet`'s doc comment (`:316-323`) states
    its contract, that the loaded working set keeps only threads whose registry record is in the
    active project. An id with no registry record looks up as `""`, so it is dropped. No
    ARCHITECTURE leaf states this rule; it is the code's own.
  - `grep -n 'ScopeWorkingSet\|LoadSession' internal/turn/*_test.go` returns:
    - `archival_test.go:181,233,235`;
    - `session_test.go:12,14,16,49,51,67,70,73,75`;
    - `tagrecovery_test.go:261,264,290,302,304`.

    None of them saves a working set that names an id with no registry record.
  - `grep -n 'SaveWorkingSet\|LoadWorkingSet\|ArchiveThreads(ctx' internal/memops/memops.go`
    returns the port's methods: `SaveWorkingSet(ctx, active, dormant)` (`:261`),
    `LoadWorkingSet(ctx)` (`:270`) and `ArchiveThreads(ctx, ids) (ArchiveResult, error)` (`:183`).
    These are the ones the tests call, not `opstate.SaveWorkingSet`, which B13 changes.
  - `sed -n 213,262p internal/memops/sqliteadapter/seal.go`: `recordLifeEvents` reads
    `threads_history`, `projects_history` and `archive_entries_history` rows since the last seal
    (`sinceLastSeal`, `day > max(days.day)`).
  - `grep -n 't.Run("' internal/memops/memopstest/contract.go` lists three life-event cases:
    `SealedDaysAndDump`, `LifeEventsOnlyForCommittedState` and `LifeEventsOnFoldedGapDays`. None
    of them seals a project's creation, or a thread archived after an unsealed creation.
  - `grep -n 'ResolveActiveProject' internal/memops/memopstest/contract.go` returns `:288` and
    `:628`. The port creates a project for a new `BootstrapHints{Dir}`.
- **Test entry.**
  - New `TestLoadSessionDropsUnregisteredIDs` (`internal/turn/session_test.go`):
    - **Shows:** `ScopeWorkingSet`'s contract (`internal/turn/turn.go:316-323`), that a loaded
      working set holds only threads with a registry record in the active project.
    - **Tier:** unit.
    - **Oracle:** the registry.
    - **Setup:**
      1. `home, meta := newTestHome(t)`.
      2. `seeded := memopstest.SeedThread(t, home.ops, meta.ID, "excerpt").Spine.ID`.
      3. `home.ops.SaveWorkingSet(ctx, []string{seeded, "thr_999"}, []string{"thr_998"})`.
    - **Precondition:** `home.ops.LoadWorkingSet(ctx)` names `thr_999` and `thr_998`.
    - **Expected:** after `LoadSession`, the active set is `[seeded]` and the dormant set is empty.
    - **Fails on:** a scoping that drops other-project ids but keeps ids with no record.
  - New contract case `LifeEventsProjectCreated`:
    - **Setup:** `ops.ResolveActiveProject(ctx, memops.BootstrapHints{Dir: t.TempDir()})`, then
      one `sealOnce`.
    - **Precondition:** before the seal, `ops.ListSealedDays(ctx)` holds no event for the resolved
      id.
    - **Expected:** the seal holds a `project`/`created` event for that id, at its record's
      `Created`.
    - **Fails on:** a seal that records thread events only.
  - New contract case `LifeEventsCreatedAndArchivedBetweenSeals`:
    - **Setup:** `SeedThread` on day 1; `ops.ArchiveThreads(ctx, []string{id})` on day 2, with no
      seal between; then one `sealOnce` on day 3.
    - **Precondition:** after archival, the `ArchiveResult` names the thread, and
      `ops.ListThreads(ctx, memops.ThreadFilter{})` no longer returns it.
    - **Expected:** the seal holds the thread's `created` event, at the record's `Created`, and its
      `archived` event.
    - **Fails on:** a reader of the thread's current rows, which archival deleted.
    - `LifeEventsOnFoldedGapDays` already fails a reader that keeps only rows dated the seal's
      target day.
  - Common to both contract cases:
    - **Tier:** integration over the port.
    - **Oracle:** SPEC §2.1 and §4.5.8 (5).
    - **Setup helpers:** the suite's `Open`, `pinClock` and `sealOnce`.
  - No existing test changes.
- **Check:** these tests pin behavior the code already has, so they pass from the start. Each test's
  precondition assertions show its case was set up, so a pass cannot come from a setup that never
  created the case. Run:
  - `just test-run ./internal/turn TestLoadSessionDropsUnregisteredIDs`;
  - `just test-run ./internal/memops/sqliteadapter 'TestPortContract/(LifeEventsProjectCreated|LifeEventsCreatedAndArchivedBetweenSeals)'`.
- **Done-line:** `just test` and `just docs-check-links` pass.
