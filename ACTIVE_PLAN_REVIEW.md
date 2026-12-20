# Post-plan review: retire the git memory-store backend

Reviewed: the committed diff `7793199..HEAD` (HEAD `dbe9c0c`), against the project documents and the
accepted design. Reviewers: `devpro:go-coder` (`cmd/`, `internal/`, `go.mod`), `devpro:shell-dsl-coder`
(`justfile`, `tools/test/stage-integration-test.sh`), `devpro:architect` (structure; the documents'
claims about the code), `devpro:tech-writer` (`README.md`, `tools/test/recall-session.md`),
`devpro:prompt-engineer` (THESIS, SPEC, ARCHITECTURE, CONVENTIONS, ROADMAP). Their reviews:
`.devpro-temp/review-{go,shell,architect,tech-writer,prompt-engineer}.md`.

Gates at HEAD: `just DURATION=1d sim-fidelity` PASS; `just docs-check-links`, `just devpro-check-roadmap`,
`just roadmap-check` pass; `just deadcode` pass; the live recall session on the SQLite-only build PASS
(P12).

Findings are grouped by root cause, most severe first. Reviewer tags: go, sh, arch, tw, pe.

## R1. `store dump` can mix two commit points (Critical)

`DumpRecords` (`internal/memops/sqliteadapter/history.go`) runs one query per record kind through
`Adapter.read`, which uses the bare connection when no turn transaction is open. `store dump` runs in
its own process beside `serve`, so a turn committed between two kinds yields a dump that is neither
the last commit point nor the next, against SPEC §4.1 ("the records as of the last commit point").
Fix: run the whole dump inside one read transaction. The callback also runs with the adapter mutex
held; its doc says `yield` must not call the port. (go C1, arch W1; confirmed: `Adapter.read`,
`sqliteadapter.go:117-131`.)

## R2. A deleted directive reappears in every later dated dump (Warning)

`directive_history` has no tombstone, so `store dump --day` prints a directive deleted before that day.
SPEC §4.1 says "as they stood after that UTC day's seal". Fix: record directive deletions in history at
the seal (tombstone rows) and skip them in the dated dump; the schema change bumps the store format
with no migration (CONVENTIONS "Pre-production"), and the contract case `SealedDaysAndDump` gains a
deleted directive. (go W1. The reviewer escalated it as a choice; SPEC §4.1 and the CONVENTIONS rule
settle it.)

## R3. Git-era residue in code, help text and output (Warning)

The removal left text and names that describe the git store:
- Help text: `archive recover` ("git deletion commit … tree hash", `cmd/archive.go`); `store days`,
  `store dump`, `thread show` ("stamps the format", `cmd/store.go`, `cmd/thread.go`). (go W2, W3; arch N2)
- `mempro verify` warns "missing meta.json" (`internal/verify/records.go`). (go W11, arch W3)
- Comments: `cmd/init.go` format-check copy, `turn/turn.go` HEADTURN/cell-5, `scenarios/harness.go`
  SleepCycle `.git` footprint, `measure.go` "The file adapter implements it", `veccache.go` /
  `treecache.go` "gitignored … never parses or writes git", `memops_types.go`, `eventlog.go`,
  `turn/chain.go`, `crashpoint` docs citing `store.WriteFileAtomic`, `turns/<n>.md`, `thread.md`,
  `symbols.jsonl`, `meta.json`, `digest.json`; `openHome` / `reconciledOps` docs listing wrong entry
  points; `Checkpoint` doc "nothing in production calls it" (`memservice/service.go` does; pre-existing).
  (go W4-W7, W12, N1; arch N1, N2, N8)
- Port surface only the git backend used: `ErrProjectNotFound` (unused), `ErrThreadFileNotFound`
  (named for a file), 22 yaml struct tags with no YAML dependency, port type docs describing files;
  port docs claiming Reconcile completes an interrupted day seal and repairs archival leftovers.
  (arch W2, W3)
- Event-log vocabulary: `store.reconciled completed=day-seal|archival|-` (code always writes `-`),
  `archive.recovered-record` and `dedup.prune-skip` (nothing emits them), "tags it `project/<id>/created`".
  (arch W2)
- Names: crash point `turn.betweenCanonicalRenames`; metric `gc_repack_ms` (times a WAL checkpoint);
  barrier step labels B0-B6 (`DayBarrierResult`, `metric_keys.go`); "marker"/"cell" wording for the turn
  journal (`ErrMarkerRetained`, `ErrConflictingMarker`, `opstate/journal.go`); `ClearedOp` string with
  one value; `DaysSealed []int` though at most one day seals per poll; "stamp" wording, including the
  `version` label "home stamp" (a test pins it). (go N2-N4, N8; arch N1)
- `eventlog.DayLogRel` is a production export only tests call, with a false doc. (go W8)
- Archive entries dump with Go field names (`ThrID`) while other records are snake_case; `store dump`
  shows it to users. (arch N9)

## R4. Tests that lost their oracle, and an untested verb (Warning)

- `TestPipeline_JournalFailureAbortsPreCanonical` no longer checks that an abort commits nothing;
  `TestDayBarrier_NoOpSameDay` no longer checks that a same-day poll seals nothing;
  `TestDayBarrier_PreTurnDrainsColdestRetired` lost its barrier evidence. Port each to `store.*`
  log lines (the package's `turnCommits` helper). (go W9)
- `store days` has no CLI test of its output; an off-by-one date or `null` events passes. (go W10)
- Tests outside the adapter use `backend.Default` and `backend.SQLite` for the same meaning. (arch N10)

## R5. Second homes (Note)

- Day index -> date is done by hand in `cmd/store.go` and `eventlog/lifecycle.go`; one inverse belongs
  beside `memops.DayIndexOf`. (go N5, arch N3)
- The life-event vocabulary is defined twice: `memops.LifecycleEvent` (values in prose) and
  `eventlog.Lifecycle` with its constants. (arch N4)
- `openStoreForRead`, shared with `thread show`, lives in `cmd/store.go`; it belongs in `cmd/main.go`.
  (go N6)

## R6. ARCHITECTURE claims that do not match the code (Warning)

- `internal/memops` imports no mempro package, not "only `internal/version`" (also `version.go`'s
  comment); `cmd/reconcile_test.go` imports `sqliteadapter`, against "no package imports an adapter";
  "both" in "Port-and-adapter at the memory store boundary" is stale; "the operational files both keep";
  `backend=` in "Event log format" justified by "runs on a replacement backend". (arch W4; pe 6)
- The crash-point list in "SQLite backend" omits the turn pipeline's two points. (arch N6)
- "Storage non-negotiables" repeats the "Tables" section of "SQLite backend". (pe 13)

## R7. SPEC outcomes the prototype does not meet, unmarked (Warning)

SPEC states the product; ARCHITECTURE marks what the prototype does not meet with "Not built (ROADMAP X)".
- SPEC §3.11 "gc cadence" requires compaction as the store grows; ARCHITECTURE says the file never
  shrinks, with no mark. The leaf's heading also names a git mechanism. (arch W5, pe 5)
- The "Not built (ROADMAP "Store format migration and adoption")" mark does not cover SPEC §9.1's
  "no revision -> treated as revision 1" or the `system.home-format-migrated` event. (pe 7)
- SPEC §8.2.2: `[store] backend = ""` opens the store, though "any value other than `"sqlite"`
  refuses". (arch N5)

## R8. Document wording left from two backends (Note)

- "frontmatter" (`anchors-and-symbol-history.md`), "thread file" (`closing-a-thread.md`, SPEC
  `mid-turn-fetch-budget.md`). (pe 4)
- One sequence, three names: SPEC "day rollover", ARCHITECTURE "day seal" (aliased), B22 "day barrier".
  (pe 3)
- SPEC §2.1 and §8.2.2 use "backend" undefined now that "one of two backends" is gone. (pe 11)
- THESIS's memory-store row names SQLite and "insert-only rows", implementation detail for
  ARCHITECTURE; its "database server" repeats the memory-service row. THESIS text is the user's to
  approve. (pe 12)
- SPEC and ARCHITECTURE leaf file names still carry git formats (`spine-jsonl`, `threads-thr-id`,
  `symbols-jsonl`, `archive-index-archive-index-jsonl`, `git-operations`); only titles changed; the
  ROADMAP slug ticket covers SPEC only. (arch N7, pe 10)

## R9. ROADMAP (Note)

- A8 cites U8 and ARCHITECTURE `model-family-as-platform/index.md` cites U10; neither is in "Pending
  decisions" (pre-existing). (pe 1)
- The parked-plans bullet for `code-mode-support.md` cites a server-replacement fallback "Plugin route"
  does not describe, and that design's companion is gone. (pe 2)
- Tickets still describing the removed backend: the `meta.json`/`digest.json` ticket; "each backend" /
  "per backend" in the storage-benchmark ticket. A11b and the `Verify` ticket keep git-era
  measurements, labelled. (pe 8)
- A "Not built markers" bullet quotes `logs/archive/` text this change removed. (pe 9)

## R10. Recipes and README (Note)

- The RACEPKGS notes do not name `internal/memops/sqliteadapter`, which has a mutex and is
  race-instrumented through the packages that link it. (sh W2)
- `bench` / `bench-profile`: `{{ pkg }}` bare, `'{{ bench_re }}'` hand-quoted; the rest of the justfile
  uses `quote()`. (sh N1)
- README: an over-wide line in "Storage Layout"; the "Backend" subsection reads as a choice; `store
  dump` could link SPEC §4.1. (tw 3-5)

## Settled, not burndown

- `bench` / `bench-profile` have nothing to run (sh W1): kept as general wrappers by the user's ruling;
  port benchmarks are the ROADMAP ticket "Storage cost has no benchmark or regression check.".
- README toml acknowledgment "`version.toml` parsing" (tw 1): resolved by the user's removal of the
  table's "Use" column (uncommitted at this review's writing).
- README silence about an old git-format `~/.mempro/` (tw 2): old stores get no handling.
- "the declaration restarts format numbering at 1" has no source (pe, unverified): it is the user's
  decision, carried through plan approval.
- `TestCheckpoint_SessionCloseBackstopIsNoOp` deleted though the design did not list it (go N7): the
  plan owner's ruling; under SQLite `Checkpoint` cannot commit.
- `time.Now` in four test files (go): predates this change; ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md
  item 5 covers it.

## Outside this plan

- No recipe lints `tools/test/*.sh` (sh, pre-existing). A ROADMAP candidate.
