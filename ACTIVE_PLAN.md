# Plan: live-session stages beside the repository, a model-keyed recall cache, Qwen3-VL-Embedding-8B

Plan base: commit `8c10974`. Design: [ACTIVE_DESIGN.md](ACTIVE_DESIGN.md), cited by entry; each
package implements the entries it links, and the entry is the requirement. Line numbers are at
`8c10974`; where an earlier package has edited a file, find the site by its quoted text.

## Kickoff decisions

- **Lifetimes.** P2, P3 and P4 are shipped: they change the memory service (`internal/`) and the
  calibration constants. P1 and P5 are persistent: recipes, test scripts, the session guide,
  documents and ROADMAP.md. The plan holds shipped packages, so it ends with P6 (post-plan review)
  and the `## Post-plan burndown` section.
- **Stops.** Every stop below ends the plan's run at that point: the package reports what the stop
  names and commits nothing further. None is a planning blocker.
- **Delta check.** The package that lands last — the last burndown item, or P7 where it drafts
  none — runs `just devpro-check-design-deltas-applied` in its closing step. Pass: `pairs: 4,
  landed: 4`. The new leaf [Live-session stage](ACTIVE_DESIGN.md#live-session-stage) is not a
  pair; P1 applies it and `just docs-check-links` confirms its index links.
- **Landing.** The semver PATCH bump in `internal/version`
  ([Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md))
  has landed (`Substrate = "0.2.13"`, commit `4a64b46`) and is not repeated. The commit that lands
  the last burndown item deletes `ACTIVE_DESIGN.md`, `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and
  `ACTIVE_PLAN_REVIEW.md`.
- **P7, the drafting ticket.** Lifetime persistent, rating expert. Its work is the development
  skill's drafting-ticket work (`devpro:architect` drafts the items from `ACTIVE_PLAN_REVIEW.md`;
  one `devpro:prompt-engineer` usability review over them; the revision). Done-line:
  `just devpro-check-plan` reports no problems. Its body below holds only the line the skill gives
  it until the review lands.

## Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is genuinely in doubt, the smallest that could fail
  (`just test-run <pkg> <regexp>`; for Python, `just py-test`). The done-line runs once, at the
  package's end. Costs: `just test` about 74 s and `just DURATION=1d sim-fidelity` about 22 s (the
  plan at `7b524a0^` measured both); `just py-test`, `just lint-shell`, `just docs-check-links`
  and `just roadmap-check` seconds each. The live runs are unmeasured and take minutes; the recall
  session takes tens of minutes.
- Use the runner targets; never invoke the Go toolchain, `python3 -m unittest` or `shellcheck`
  directly.
- A delta entry is applied to its target verbatim. The entries' relative links are already written
  relative to their targets, so applying them verbatim keeps them resolving.
- A test failing on behaviour its package does not state it changes is reported as a finding,
  never edited to pass.
- Shell utilities run through `command`. Scratch goes in `.devpro-temp/`, the stages in
  `../mempro-test/`. No git command that rewrites the working tree. Files change only through the
  edit and write tools. Never read `~/.api_keys/*`. Ignore `.opencode/`. Write no memory store.
- A package whose scope includes `ROADMAP.md` or `README.md` starts that edit only once
  `git diff --quiet -- <that file>` exits 0.
- **Commits.** A dispatched agent does not commit and does not edit `ACTIVE_PLAN.md` or
  `ACTIVE_PLAN_STATUS.md`. Its report lists every path it changed, the output of its done-line run
  and the failure each new check gave before the change completed. After acceptance the session
  makes the package's one closing commit, with a body, ending with the attribution paragraph the
  development skill's *Commits and pull requests* gives. A ROADMAP ticket a package retires is
  removed — heading and text — by the session in that commit, then `just roadmap-check` runs.

## Sequence

Serial, in order: P1, P2, P3, P4, P5, P6, P7, then the burndown items. Each starts after the one
before it has landed.

## P1 Stages move to `../mempro-test/`

- **Lifetime:** persistent. **Rating:** expert (the `stage-tmux-down` recipe; the live check).
- **Implements:** [Code delta: Live-session stage](ACTIVE_DESIGN.md#live-session-stage-1);
  ARCHITECTURE deltas [Live-session stage](ACTIVE_DESIGN.md#live-session-stage),
  [Testing as the measurement instrument](ACTIVE_DESIGN.md#testing-as-the-measurement-instrument),
  [ARCHITECTURE entry point](ACTIVE_DESIGN.md#architecture-entry-point). Test entry: the
  `**TEST:**` part of the first.
- **Facts:**
  - The old stage location:
    `git grep -n -F '.devpro-temp' -- justfile tools/test/stage-integration-test.sh tools/test/staged_session.py tools/test/recall-session.md README.md`
    → `justfile:575`, `:579`, `:593`, `:741`; `stage-integration-test.sh:2`, `:14`, `:400`;
    `staged_session.py:3`, `:109`, `:718`; `recall-session.md:22`, `:37`, `:53`, `:59`, `:122`,
    `:128`; `README.md:330`, `:357`. Of these, `justfile:741` (a roadmap-check example),
    `stage-integration-test.sh:14` and `recall-session.md:22` (the opencode build), and
    `recall-session.md:59`, `:122` (the driver's own logs) stay.
  - The recipe prefixes: `justfile:643` `STAGED_SESSION := "PYTHONPATH=. python3 tools/test/staged_session.py"`,
    `:644` `RECALL_SESSION := "PYTHONPATH=. python3 tools/test/recall_session.py"`.
  - `stage_for` callers: `git grep -l 'stage_for' -- tools` → `tools/test/recall_session.py`
    (`:488`), `tools/test/staged_session.py` (`:108`, the definition). Its signature does not
    change.
  - Fixtures: `tools/test/test_staged_session.py:38` `class TempStage`;
    `tools/test/test_stage_integration.py:52` `class ScratchTest`, `:61` `class StageTreeTest`.
  - Incumbent search for `stage-tmux-down`'s kill-and-verify:
    `git grep -n -E 'kill-server|pgrep -P|pane_pid|kill -0' -- justfile tools/test` → only
    `stage-integration-test.sh:233`-`:242`, `stop_pid`, which reaps one pid with `wait` and so
    serves only the script's own children, and `:276`, a liveness check on a preflight process.
    Neither serves tmux's pane processes, which are not the script's children. The new recipe follows
    [Spawned processes: verified dead](PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/spawned-processes-verified-dead.md).
  - `parent_directory` is available: `just --version` → `just 1.60.0`.
- **Scope, by part:**
  - `devpro:shell-dsl-coder`: `justfile` (`STAGE_ROOT`, `stage-integration-test`, `stage-tmux-up`,
    the two prefixes, new `stage-tmux-down`, recipe comments and `[doc]` lines),
    `tools/test/stage-integration-test.sh`, the new test in `tools/test/test_stage_integration.py`,
    and the three ARCHITECTURE deltas, applied verbatim (new leaf
    `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/live-session-stage.md`; its
    `index.md`; `PROJECT_DOCS/ARCHITECTURE/entry-point.md`).
  - `devpro:python-coder`: `tools/test/staged_session.py` (`stage_for`, module docstring, `name`
    help) and the new test in `tools/test/test_staged_session.py`.
  - `devpro:prompt-engineer`: `AGENTS.md` "Scratch space" names `../mempro-test/` as the one
    exception to keeping scratch in `.devpro-temp/`; `tools/test/recall-session.md` as the code
    delta directs (stage, `evidence/` and `report.md` under `../mempro-test/recall-test/`; the run
    ends with `just stage-tmux-down recall-test`).
  - `devpro:tech-writer`: `README.md:330` and `:357` name the stage under `../mempro-test/NAME/`.
  - The four parts' files are disjoint; they may run concurrently. Each part runs only its own
    failure observation below; a failure in another part's test file while the parts run is not a
    finding.
- **Failure before the change completes:**
  - Python part: with the new `test_staged_session.py` test written and `stage_for` unchanged,
    `just py-test` fails it: the set case's root is under `.devpro-temp/`, and the unset and empty
    cases raise a `StageError` that does not name `MEMPRO_STAGE_ROOT`.
  - Shell part: with the new `test_stage_integration.py` test written and `check_inputs`
    unchanged, `just py-test` fails it: the exit is non-zero but stderr names `MEMPRO_LIVE_URL`,
    not `MEMPRO_STAGE_ROOT`.
  - `stage-tmux-down` has no prior failure short of a missing recipe; the live check's step 4 is
    its evidence.
- **Done-line** (the session runs it once, after every part returns and before the live check):
  `just py-test`, `just lint-shell` and `just docs-check-links` pass. A non-zero exit is a stop.
- **Live check** (the session runs it, after the done-line): the four steps of the test entry's
  integration item, in order. A step that does not hold is a stop; the report quotes the step's
  failing log line.
- **Retires:** ROADMAP ticket "Live-session stages sit inside the repository."

## P2 The recall cache records its embedding model and vector length

- **Lifetime:** shipped. **Rating:** expert. **Agent:** `devpro:go-coder`.
- **Implements:** [Code delta: Store directory layout](ACTIVE_DESIGN.md#store-directory-layout-1)
  and ARCHITECTURE delta [Store directory layout](ACTIVE_DESIGN.md#store-directory-layout). Test
  entry: the `**TEST:**` part of the first.
- **Facts:**
  - The signature: `internal/recall/measure/measure.go:448`
    `func NewService(ops memops.MemoryOps, embedder model.Embedder) *Service`.
  - Its callers: `git grep -l 'NewService(' -- '*.go'` → `internal/memservice/service.go`,
    `internal/recall/measure/{indexer_internal_test,intra_recall_test,lifecycle_internal_test,measure,measure_test,query_embed_internal_test,treecache_service_test,veccache_test}.go`,
    `internal/scenarios/harness.go`, `internal/scenarios/sim/{sim_embed_test,sim_live_test,sim_rung_test,slowembed_test}.go`,
    `internal/turn/{embed_recall_integration_test,embed_recall_test,turn}.go`. The matches in
    `harness.go:566` and `sim_rung_test.go:140` are comments, quoting
    `measure.NewService(ops, embedder)`; both follow the new signature.
  - The production caller: `internal/memservice/service.go:210`
    `r = measure.NewService(s.ops, hostEmbedder{s.host})`; the configured pair is on
    `internal/memservice/hostchannel.go:44` `type Embedding struct {`.
  - Live tests passing a model to `model.NewHTTPEmbedder`: `sim_live_test.go:85`,
    `embed_recall_integration_test.go:55`; each passes its `embeddingModel` and 0.
  - Nil-embedder calls: `git grep -n -E 'NewService\([^)]*nil\)' -- '*.go'` →
    `internal/recall/measure/indexer_internal_test.go:104`, `intra_recall_test.go:50`,
    `measure_test.go:62`, `:123`, `internal/turn/turn.go:281`. Each passes `""`, 0. `turn.go:281`
    is a production call the design does not name; with a nil embedder no cache is created
    (`measure.go:449`-`:453`: the cache is built only `if embedder != nil`).
  - Every other test call passes one fixed pair, `"test/mock"`, 0, the same at every start within
    a test; only the new and changed tests the test entry designs vary the pair.
  - Fixtures: `measure_test.go:15` `newRecallHome`, `:33` `seedThread`; `veccache_test.go:25`
    `countingEmbedder`, `:86` `TestVecCache_RoundTrip`; `treecache_service_test.go:54`
    `TestTreeCache_Service_LoadNotRebuild`; `internal/memservice/hostchannel_test.go:41`
    `attachPlugin`, `:128` `newChannelHarness`; `service_test.go:89` `newEmbeddingHarness`;
    `internal/memops/memopstest/memopstest.go:36` `OpenInClosable`, `:44` `Reopen`
    (`memopstest.go` is read, not changed).
- **Scope:** the files above except `memopstest.go`; `internal/recall/measure/veccache.go`;
  `PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/store-directory-layout.md` (the delta).
  Name the new tests `TestVecCache_EmbeddingKey` (`veccache_test.go`) and
  `TestEmbeddingModelChange_Reembeds` (`hostchannel_test.go`).
- **Failure before the change completes:** with `NewService` taking the pair and the tests written,
  but `Reconcile` not yet comparing it:
  - `just test-run ./internal/recall/measure TestVecCache_EmbeddingKey` fails: the model-change
    and length-change starts re-embed 0 texts.
  - `just test-run ./internal/recall/measure TestTreeCache_Service_LoadNotRebuild` fails its
    other-model case: `RebuildTrees` returns 0.
  - `just test-run ./internal/memservice TestEmbeddingModelChange_Reembeds` fails: the second
    service's plugin receives no purpose-`document` request.
- **Retires:** ROADMAP ticket "The recall cache does not record its embedding model."
- **Done-line:** `just test` and `just docs-check-links` pass.

## P3 The query instruction lives in a data file; query-embed latency is readable from a stage

- **Lifetime:** shipped. **Rating:** expert (the latency verb's classing).
- **Implements:** [Code delta: Model access and inference telemetry](ACTIVE_DESIGN.md#model-access-and-inference-telemetry-1)
  and ARCHITECTURE delta [Model access and inference telemetry](ACTIVE_DESIGN.md#model-access-and-inference-telemetry).
  Test entry: the `**TEST:**` part of the first.
- **Facts:**
  - `qwen3EmbeddingQueryTask`: `git grep -n qwen3EmbeddingQueryTask` → `internal/prompt/embedquery.go:5`,
    `:6`, `:17` (and `ACTIVE_DESIGN.md`). The present match:
    `embedquery.go:14` `if !strings.Contains(strings.ToLower(modelRef), "qwen3-embedding") {`.
  - `EmbeddingQuery`'s signature does not change; its one caller is
    `internal/memservice/hostchannel.go:336`.
  - The embed pattern to follow: `internal/prompt/template.go:9` `//go:embed topic-tag-marker.txt`.
  - The script's own instruction, which goes: `tools/test/embed_corpus.py:49` `QUERY_INSTRUCTION = (`,
    used at `:146`; `--no-prefix` help at `:133` names Qwen3-Embedding.
  - Neither new test file exists yet:
    `command ls internal/prompt/embedquery_test.go tools/test/test_embed_corpus.py` → `No such
    file or directory` for each.
- **Scope, by part:**
  - `devpro:go-coder`: `internal/prompt/embedquery.go`, new
    `internal/prompt/embedding-query-instructions.json`, new `internal/prompt/embedquery_test.go`,
    and the ARCHITECTURE delta, applied verbatim to
    `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`.
  - `devpro:python-coder`, after the Go part (it reads the new file): `tools/test/embed_corpus.py`,
    new `tools/test/test_embed_corpus.py`, the `query-embed-latency` verb in
    `tools/test/staged_session.py` with its test in `tools/test/test_staged_session.py`, and the
    one-line `session-query-embed-latency NAME` recipe in `justfile` beside the other `session-*`
    recipes, in the `[positional-arguments]` form of `session-grade-recall` (`justfile:721`-`:723`:
    `[positional-arguments]`, `session-grade-recall NAME:`, `@{{ RECALL_SESSION }} grade "$@"`),
    calling `{{ STAGED_SESSION }} query-embed-latency "$@"`.
  - Each part runs only its own failure observation below; a failure in the other part's test file
    while the parts run is not a finding.
- **Failure before the change completes:**
  - Go part: with `embedquery_test.go` written and `EmbeddingQuery` unchanged,
    `just test-run ./internal/prompt TestEmbeddingQuery` fails: `lab/Qwen3-VL-Embedding-8B` returns
    the query unchanged.
  - Python part: with `test_embed_corpus.py` written and `QUERY_INSTRUCTION` still in use,
    `just py-test` fails it: the script's query text carries its own instruction, not the file's
    prefix.
  - Python part: with the verb's argument parsing and output writing in place and its classing not
    yet written (every line in one class), `just py-test` fails the latency test on the per-class
    counts.
- **Done-line** (the session runs it once, after both parts return): `just test` and
  `just docs-check-links` pass.

## P4 The embedding model becomes Qwen3-VL-Embedding-8B; the cosine bars are recalibrated

- **Lifetime:** shipped. **Rating:** expert (measurement, stop rules, constants set from it).
  **Agent:** `devpro:go-coder`.
- **Implements:** [Code delta: Recall candidates](ACTIVE_DESIGN.md#recall-candidates), all but its
  recall-session and `sim-fidelity` items (P5, P6). Test entry: its `**TEST:**` part.
- **Facts:**
  - The model names: `justfile:448` `LIVE_EMBEDDING_MODEL := env("MEMPRO_LIVE_EMBEDDING_MODEL", "Qwen3-Embedding-8B")`;
    `tools/test/embed_corpus.py:46` `DEFAULT_MODEL = "Qwen3-Embedding-8B"`; docstrings
    `embed_corpus.py:12`, `internal/scenarios/sim/sim_embed_test.go:12`.
  - The sweep: `internal/scenarios/recall_embed_corpus_test.go:35`
    `var embedThresholds = []float64{0.45, 0.50, 0.55, 0.60, 0.65}`; `justfile:181`
    `MEMPRO_CORPUS_TESTS=1 go test -run Corpus ./internal/scenarios/... --count=1`; the metrics file
    is written at `recall_embed_corpus_test.go:158` through `measurementBlobPath`.
  - The bars: `internal/recall/scoring/embedding.go:14` `const DefaultCosineThreshold = 0.55`;
    `internal/recall/scoring/descend.go:66` `ClearlyRelated = 0.75`;
    `internal/turn/recall.go:78` `recallAutoCosine = 0.75`.
  - The constants' comments, which state the old measurement and are rewritten: `embedding.go:8`-`:13`;
    `descend.go:52`-`:65`; `internal/turn/recall.go:38`-`:71` (the calibration block above the
    `const (` that holds `recallAutoCosine`).
  - SPEC states the auto-fetch bar, the floor nowhere:
    `git grep -n '0\.55\|0\.75' -- PROJECT_DOCS README.md` →
    `SPEC/2-data-model/2.6-directive-file-format-directives-md/2.6.1-recognized-parameters.md:14`,
    `SPEC/3-core-algorithms/3.4-recall-matching/recall-candidates.md:9`.
  - The values in the code and tests this package edits:
    `git grep -n -E '0\.55|0\.75' -- internal/recall/scoring/embedding.go internal/recall/scoring/descend.go internal/turn/recall.go internal/recall/scoring/descend_test.go internal/recall/scoring/scanchunks_test.go internal/recall/measure/exhaustive_internal_test.go`
    → `exhaustive_internal_test.go:24`, `:181`; `descend.go:55`, `:57`, `:60`, `:61`, `:66`;
    `descend_test.go:466`, `:471`; `embedding.go:11`, `:14`; `scanchunks_test.go:32`;
    `recall.go:55`, `:58`, `:78`.
  - Literal band magnitudes in tests: `internal/recall/scoring/scanchunks_test.go:32`
    `const off = 1.2`; `descend_test.go:466`-`:471`; `internal/recall/measure/exhaustive_internal_test.go:24`
    names 0.75.
- **Scope** (all `devpro:go-coder`'s, the two one-line default changes and their docstrings
  included): `justfile` (`LIVE_EMBEDDING_MODEL`, `recall-corpus-test`); `tools/test/embed_corpus.py`
  (`DEFAULT_MODEL`, docstring); `internal/scenarios/sim/sim_embed_test.go` (docstring);
  `internal/scenarios/recall_embed_corpus_test.go` (`embedThresholds`); the three constants and
  their comments; `internal/recall/scoring/descend_test.go`, `scanchunks_test.go`,
  `internal/recall/measure/exhaustive_internal_test.go`; new
  `internal/scenarios/testdata/recall_calibration/qwen3-vl-embedding-8b.metrics.json`.
- **Steps:**
  1. **Host check, first.** Two runs:
     - imp.local:
       `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B MEMPRO_LIVE_EMBEDDING_MODEL=Qwen3-VL-Embedding-8B just stage-integration-test embed-host-check`,
       into `.devpro-temp/embed-switch-host-check-imp.log`;
     - reaper.local: the same with `MEMPRO_LIVE_EMBEDDING_PROVIDER=reaper
       MEMPRO_LIVE_EMBEDDING_URL=http://reaper.local:4000/v1` added, into
       `.devpro-temp/embed-switch-host-check-reaper.log`.

     **Stop** if a run's log lacks the line
     `endpoint <url> reachable; lists Qwen3-VL-Embedding-8B` for its embedding URL; the report
     quotes the failing preflight line. Where the line is present, a later failure of the staging
     run is reported, not a stop.
  2. Switch the two defaults and the docstrings; widen `embedThresholds` and the recipe's `-run`
     as the entry directs.
  3. Run `just recall-embed-data`, then `just recall-corpus-test`. Apply the entry's three rules
     to the matrix. **Stop**, before any constant changes, where no cutoff meets the precision
     rule, where the auto-fetch bar is not above the floor, or where the auto-fetch bar is other
     than 0.75. The report gives the matrix and the measured values.
  4. Keep the evidence as the entry directs (commit the metrics file; copy `embeddings.json` to
     `.devpro-temp/calibration/qwen3-vl-embedding-8b/`). Set the three constants and their
     comments. Change `descend_test.go`, `scanchunks_test.go` and
     `exhaustive_internal_test.go` as the entry directs.
- **Failure before the change completes:** P4 adds no test; its new checks are the measurement and
  the existing live suites.
- **Done-line:** `just test` passes; then `just recall-returns-evicted-thread`,
  `just integration-test` and `just sim-completeness-rung`, each into its log. A non-zero exit from
  any is a stop.

## P5 The recall session passes on the new bars; query-embed latency is measured

- **Lifetime:** persistent. **Rating:** expert (driving a live session).
- **Implements:** the recall-session item of [Recall candidates](ACTIVE_DESIGN.md#recall-candidates)
  and the measurement item of [Model access and inference telemetry](ACTIVE_DESIGN.md#model-access-and-inference-telemetry-1).
- **Facts:** the B21 sentence to replace, in ROADMAP ticket "B21. The embedding query runs on the
  composition's critical path.": "Re-measure the 2-second bound from the `recall.query-embed` lines
  (`ms=`, `outcome=`) first." `git grep -n -F 'Re-measure the' -- ROADMAP.md` → one line,
  ending `wording. Re-measure the` (`ROADMAP.md:479` while this plan was drafted; the file is
  being edited, so find it by the search); the sentence runs onto the next line.
- **Scope:** `ROADMAP.md` (the B21 sentence; the retired ticket). The stage `../mempro-test/recall-test/`
  is outside the repository and is not committed.
- **User direction:** step 1's recall session ran and graded FAIL (rollover): the chat model
  emitted no topic tag, so `thr_1` never left the active set. Topic tagging is replaced by ROADMAP
  A13, so the run is not repeated and does not gate P5. Step 2 reads that run's stage as it stands.
- **Parts, in order:**
  1. The session runs `tools/test/recall-session.md` itself, end to end on stage `recall-test`.
     Its grade step, `just session-grade-recall recall-test`, must exit 0. **Stop** on a FAIL or a
     setup failure; the report gives the report's first failing check and its class. The guide's
     run ends with `just stage-tmux-down recall-test`, which must exit 0.
  2. The session runs `just session-query-embed-latency recall-test`, into its log; it must exit 0.
  3. `devpro:prompt-engineer`, after step 2 exits 0, given
     `../mempro-test/recall-test/evidence/query-embed-latency.json`: replace the B21 sentence with
     the measurement's finding alone — whether queries embedded while a chat exchange was in flight
     exceed the 2-second bound. It runs only its own edit; the runs above are not repeated.
- **Failure before the change completes:** none new; the checks are the grader and the latency
  verb, which P1 and P3 tested.
- **Retires:** ROADMAP ticket "Embedding model: Qwen3-VL-Embedding-8B."
- **Done-line** (the session, after step 3 returns): `just roadmap-check` passes. The exits of
  steps 1 and 2, recorded in their logs, stand for the grader and the latency verb; neither is run
  a second time. The commit body carries `evidence/query-embed-latency.json`'s figures against the
  2-second bound.

## P6 Post-plan review

- **Lifetime:** persistent. **Rating:** expert.
- **User direction:** no `sim-fidelity` run. A finding about topic tagging, thread lifecycle or
  thread switching, or how the model makes memory choices, is out of scope: ROADMAP A13 replaces
  that system. The review document lists such findings under their own heading and drafts no item
  from them.
- **Scope:** the post-plan reviewers review the diff `c43caa0..HEAD` (`c43caa0` is the ROADMAP
  commit just before this plan's commits), given the project documents
  and the design, not this plan:
  - `devpro:go-coder`: `internal/`;
  - `devpro:python-coder`: `tools/test/*.py`;
  - `devpro:shell-dsl-coder`: `justfile` and `tools/test/stage-integration-test.sh`;
  - `devpro:architect`: structure, and the project documents' claims about the code;
  - `devpro:tech-writer`: `README.md`;
  - `devpro:prompt-engineer`: `AGENTS.md`, `tools/test/recall-session.md`,
    `internal/prompt/embedding-query-instructions.json`, the project documents and `ROADMAP.md`.

  Each reviewer writes its review to `.devpro-temp/post-plan-review-<seat>.md`. The session merges them into
  `ACTIVE_PLAN_REVIEW.md`.
- **Done-line:** `ACTIVE_PLAN_REVIEW.md` exists, and `just docs-check-links` passes.

## Post-plan burndown

Items P8-P16 are drafted from `ACTIVE_PLAN_REVIEW.md`, one per "Open findings" heading, in its order.

Serial, in ID order, since they share the build. Line numbers are at `4a64b46`; after an earlier
item's edit, find a site by its quoted text. No item runs a live model, live recipe or sim. Each
**Test entry** is stated in the design's form.

### P7 Post-plan burndown: draft the items

### P8 Stage teardown signals what it collected; staging refuses a root inside the repository

- **Lifetime:** persistent. **Rating:** expert (signalling and verifying tmux's pane processes).
  **Agent:** `devpro:shell-dsl-coder`.
- **Facts:**
  - `justfile:676` `tmux -L "${name}" kill-server < /dev/null` (the one signal); `:653`
    `if ! panes="$(tmux -L "${name}" list-panes -a -F '#{pane_pid}' 2>&1 < /dev/null)"; then`;
    `:680` `if kill -0 "${pid}" 2>/dev/null; then alive+=("${pid}"); fi`, against
    [Spawned processes: verified dead](PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/spawned-processes-verified-dead.md)
    rule 3, "Never silence cleanup stderr."
  - Bodies: `stage-tmux-up NAME:` `justfile:596`-`:644`, `stage-tmux-down NAME:` `:649`-`:686`;
    `:785` `shellcheck tools/test/*.sh`; `:578`
    `STAGE_ROOT := parent_directory(justfile_directory()) / "mempro-test"`.
  - `tools/test/stage-integration-test.sh:58` `[[ "${MEMPRO_STAGE_ROOT:-}" == /* ]] || die ...`;
    `:13` `REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"`.
    `git rev-parse --path-format=absolute --git-common-dir` → `/Users/benn/projects/mempro/.git`.
  - Incumbent kill-and-verify: `git grep -n 'stop_pid' -- tools/test` →
    `stage-integration-test.sh:231`, which reaps with `wait`, so serves only the script's children.
    Its liveness checks, `kill -0 "${pid}" 2> /dev/null` at `:236`, `:239` and `:245`, break the
    same rule 3 and count an EPERM pid as dead. `await_ready`'s `:279` is a readiness poll, not
    cleanup.
  - `stage-tmux-up`'s body checks `uname` (`:601`) and `tmux-up.command` (`:605`), not `tmux` on
    `PATH`; `tools/test/recall-session.md:13`-`:14` says it stops when `tmux` is missing.
  - Comments above the recipes: `justfile:592`-`:594` (Terminal and Local Network) and
    `:645`-`:646` (pane processes are tmux's children).
  - Fixtures: `tools/test/test_stage_integration.py:52` `class ScratchTest` (temp dir under
    `.devpro-temp/`, inside the repository), `:78` `class CheckInputsTest`.
- **Scope:** new `tools/test/stage-tmux-down.sh NAME` and `tools/test/stage-tmux-up.sh STAGE NAME`,
  each holding its recipe's body, the comment above each recipe moved to its script's header; the
  two recipes, each reduced to one line calling its script with `{{ quote(NAME) }}`
  (`stage-tmux-up` passes `{{ quote(STAGE_ROOT / NAME) }}` first), keeping their `[doc]` lines;
  `STAGE_ROOT`; `check_inputs` and `stop_pid` in `tools/test/stage-integration-test.sh`;
  `tools/test/test_stage_integration.py`; the leaf and `AGENTS.md` text below, verbatim.
- **Test entry:**

  **CODE:** `stage-tmux-down.sh` collects pids as the recipe does, keeping tmux's stderr out of
  the pid list (a non-numeric entry fails the script, naming it); the no-server case (exit 0) is
  still recognised, from tmux's stderr. After `kill-server` it sends TERM to every collected pid: a
  pid already gone is not an error; any other `kill` failure shows its stderr. Liveness is
  `ps -p <pid>`, stderr not silenced; the 10-second wait and the failure naming survivors stay.
  `stage-tmux-up.sh` is its recipe's body, shellcheck findings fixed, with one check added before
  the others: where `command -v tmux` fails, it exits 1 with `stage-tmux-up: tmux not found on PATH`
  on stderr. `STAGE_ROOT := env("MEMPRO_STAGE_ROOT", parent_directory(justfile_directory()) /
  "mempro-test")`, its comment naming the override. `check_inputs`, after the absolute-path check,
  dies with
  `MEMPRO_STAGE_ROOT '<root>' lies inside the repository; set MEMPRO_STAGE_ROOT to an absolute directory outside it`
  when `git -C <nearest existing ancestor of the root> rev-parse --path-format=absolute
  --git-common-dir` succeeds and equals the same query on `${REPO}`; where it fails, the check
  passes. git's stderr on the passing path is discarded; the query is not cleanup. `stop_pid`'s
  three liveness checks become `ps -p "${pid}" > /dev/null`, stderr shown, as in
  `stage-tmux-down.sh`; `await_ready`'s `:279` stays.

  **TEST:**
  - New, `StageTmuxDownTest.test_pane_process_ignoring_hup_is_ended` in
    `test_stage_integration.py`, on `ScratchTest`. Shows: `stage-tmux-down` ends every process its
    panes started (leaf "Live-session stage"). Integration tier, nothing faked: a real tmux server,
    `TMUX_TMPDIR` set to the fixture's temp dir and `TMUX` removed from the environment, its pane
    running `trap '' HUP; sleep 600`; then `stage-tmux-down.sh` on that socket. Skips where `tmux`
    is not on `PATH`. Before teardown the test collects the pane's pids itself
    (`tmux list-panes -a -F '#{pane_pid}'` and `pgrep -P`); its cleanup KILLs those, runs
    `kill-server` and checks with `ps -p` that every pid is gone. Oracle: exit 0, and `ps -p` finds
    none of the pane's pids. Fails on: SIGHUP-only teardown (the body at `4a64b46` exits 1 after
    10 s, `sleep` alive).
  - New, `StageTmuxUpTest.test_missing_tmux_is_named`, on `ScratchTest`: `stage-tmux-up.sh` on a
    stage path under the fixture's temp dir that does not exist, `NAME` `t`, with `PATH=/usr/bin:/bin`.
    Skips where `tmux` is found on that `PATH`. Oracle: exit 1, stderr holds
    `stage-tmux-up: tmux not found on PATH`. Fails on: no check (stderr names the missing
    `tmux-up.command`).
  - `stop_pid`: none; its pids are the script's own children, so no EPERM case exists to fail on.
    `just lint-shell` covers the edit.
  - New, `CheckInputsTest.test_stage_root_inside_the_repository_is_refused`, two subtests, with
    `MEMPRO_LIVE_URL` removed from the environment. Root `<fixture temp dir>/stages`: non-zero exit,
    stderr holds `lies inside the repository`. Root `<the repository's parent>/mempro-test-check`:
    stderr does not hold it (it names `MEMPRO_LIVE_URL`, the next check). Oracle: the paths'
    relation to the repository. Fails on: no check; a check refusing every root. Existing tests
    are unchanged.
- **Leaf** `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/live-session-stage.md`:
  its sentence from "The justfile names that directory once" to "take it from there." becomes:
  "The justfile names that directory once, as `STAGE_ROOT`, which `MEMPRO_STAGE_ROOT` overrides;
  the staging script, `stage-tmux-up` and the `session-*` recipes take it from there. The staging
  script refuses a stage root inside the repository, which a worktree nested in it would get by
  default; worktrees beside the repository share the stage root, and stage names keep their stages
  apart." Its last sentence becomes: "`stage-tmux-down` ends a stage's tmux server, sends TERM to
  every process its panes started, and fails while any of them is still alive."
- **`AGENTS.md`** "Live-session stages": after "lies above a stage." insert "From a worktree inside
  the repository, set `MEMPRO_STAGE_ROOT` to an absolute directory outside it; staging refuses a
  root inside the repository."
- **Failure before the change completes:** `just py-test` fails the teardown test while
  `stage-tmux-down.sh` holds the recipe's body unchanged (exit 1 after 10 s,
  `stage-tmux-down: still alive 10s after killing tmux server ...`); the missing-tmux test while
  `stage-tmux-up.sh` holds its recipe's body unchanged (stderr names `tmux-up.command`); and the
  inside case while `check_inputs` is unchanged (stderr names `MEMPRO_LIVE_URL`).
- **Done-line:** `just py-test`, `just lint-shell` and `just docs-check-links` pass.
- **Retires:** ROADMAP ticket "`stage-tmux-down` relies on SIGHUP alone."

### P9 The embedding query-instruction file is validated and read the same way in Go and Python

- **Lifetime:** shipped. **Rating:** mechanical.
- **Facts:**
  - `internal/prompt/embedquery.go:17` `` Match  string `json:"match"` ``; `:28`
    `if err := json.Unmarshal(data, &entries); err != nil {`; `:41`
    `if strings.Contains(ref, e.Match) {`. `git grep -n 'embeddingQueryInstruction' -- ':!ACTIVE_*'`
    → `embedquery.go` only. `EmbeddingQuery`'s signature does not change.
  - `internal/prompt/embedding-query-instructions.json`: entries `"match": "qwen3-embedding"` and
    `"match": "qwen3-vl-embedding"`, with byte-identical `"prefix"` strings.
    `internal/prompt/embedquery_test.go:8` `func TestEmbeddingQuery(t *testing.T) {`.
  - `tools/test/embed_corpus.py:62` `if entry["match"] in ref:`; `:176`
    `"task_prefixes": not args.no_prefix,` (`git grep -n task_prefixes` → that line only).
    `tools/test/test_embed_corpus.py:13` `test_each_entry_prefixes_the_query`, `:19`
    `test_unmatched_model_leaves_the_query_unchanged`.
  - Incumbent for cases both languages run: `internal/prompt/testdata/topic-tag-cases.jsonl`, read
    by `internal/prompt/parser_test.go:49` and `tools/test/test_staged_session.py:129`. Followed.
- **Scope, by part, in order** (the Python part reads the file's new form):
  - `devpro:go-coder`: `embedquery.go`, `embedding-query-instructions.json`, `embedquery_test.go`,
    new `internal/prompt/testdata/embedding-query-cases.jsonl`, the leaf and module-map row below.
  - `devpro:python-coder`: `embed_corpus.py`, `test_embed_corpus.py`.
- **Test entry:**

  **CODE:** The file holds one entry, `{"match": ["qwen3-embedding", "qwen3-vl-embedding"],
  "prefix": <the present prefix>}`. `Match` becomes `[]string`; `EmbeddingQuery` applies the first
  entry for which the lowercased reference contains any of its texts. The parser decodes with
  `DisallowUnknownFields` and panics, naming the entry's index, on no `match` text, an empty text,
  a text not equal to its lowercase, or an empty `prefix`. Python `query_text` applies the same
  rule. Python does not validate the file; the Go parse, run by `just test`, is its one check.
  `main` writes `"query_prefix"` (the prefix the queries carried, `""` under `--no-prefix` or
  with no match) in place of `"task_prefixes"`.

  **TEST:**
  - New, `embedding-query-cases.jsonl`, one `{"name", "model", "match"}` per line; `match` is the
    text that must select the entry, or `null` for the query unchanged. `TestEmbeddingQuery`'s four
    rows move into it: `Lab/QWEN3-Embedding-8B` → `qwen3-embedding`; `lab/Qwen3-VL-Embedding-8B` →
    `qwen3-vl-embedding`; `nomic-embed-text`, `text-embedding-3-small` → `null`.
  - Changed, `TestEmbeddingQuery`: for each case, the query unchanged, or the prefix of the entry
    whose list holds `match` followed by the query. It also fails, naming the text, when a `match`
    text in the instruction file is no case's `match`. Unit tier. Oracle: the case file, the prefix
    read from the instruction file. Fails on: a case-sensitive rule; a matcher ignoring the list.
  - New, `TestParseEmbeddingQueryInstructions_RejectsMalformed`: each of five inputs must panic: an
    unknown field (`"mach"`), a missing `match`, `[""]`, `["Qwen3"]`, an empty `prefix`. Unit tier.
    Fails on: the parser at `4a64b46`.
  - Changed, `test_embed_corpus.py`: new `test_shared_cases` runs the case file through
    `query_text`, same expectation; `test_each_entry_prefixes_the_query` and
    `test_unmatched_model_leaves_the_query_unchanged` are deleted, covered by it. Fails on: a Python
    matcher testing the list as one string.
  - `"query_prefix"`: none; no program reads the field.
- **Leaf** `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`: at
  `:38` delete `(Qwen3-Embedding, Qwen3-VL-Embedding) `;
  replace "each entry names a text that a model reference, lowercased, contains, and the prefix a
  query to that model takes." with "each entry lists lowercase texts and the prefix a query takes
  when the model reference, lowercased, contains any of them; parsing the file panics on an unknown
  field, an entry with no text, an empty or uppercase text, or an empty prefix." Rewrap.
- **Module map** (`PROJECT_DOCS/ARCHITECTURE/module-map.md:24`): the `internal/prompt/` row's
  "system-prompt template, topic-tag parser, stream filter" gains ", embedding query instructions".
- **Failure before the change completes:** Go part: write
  `TestParseEmbeddingQueryInstructions_RejectsMalformed` alone first (it calls
  `parseEmbeddingQueryInstructions` on bytes and compiles against the old type); with the parser
  and JSON file unchanged, `just test-run ./internal/prompt TestParseEmbeddingQueryInstructions`
  fails (unknown-field and missing-`match` inputs do not panic). Then write the case file, the
  `TestEmbeddingQuery` change and the code. Python part, with
  `test_shared_cases` written over the Go part's file and `query_text` unchanged: `just py-test`
  fails it (`entry["match"] in ref` raises `TypeError` on the list).
- **Done-line** (once, after both parts): `just test` and `just docs-check-links` pass.
- **Retires:** ROADMAP ticket "The embedding query-instruction file is not validated."

### P10 The cosine bars' comments state their rule, not their figures

- **Lifetime:** shipped. **Rating:** mechanical. **Agent:** `devpro:go-coder`. ROADMAP ticket
  "Recall's cosine bars are not per-model calibration data." stays.
- **Facts:**
  - `internal/recall/scoring/embedding.go:8`-`:13` (`DefaultCosineThreshold`) quotes
    `mean F1 0.729 at 0.65` and the path of `qwen3-vl-embedding-8b.metrics.json`.
  - `internal/recall/scoring/descend.go:52`-`:62` (`ClearlyRelated`) says
    `It takes the auto-fetch bar's value:`, then quotes figures and the metrics path.
  - `internal/turn/recall.go:42`-`:62`, `// The two bars are per TIER` up to
    `// Embedding and intra-thread share ONE bar`, quotes `re-measured 2026-08-05`, precision
    figures and the metrics path, and says `scoring.ClearlyRelated has the same value`.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/isolating-the-model-family-surface.md:5`
    lists "recall scoring" as model-agnostic.
- **Scope:** the three comment blocks and the leaf; no constant's value changes.
- **Edits:**
  - `embedding.go`: the comment becomes:

    ```
    // DefaultCosineThreshold is the minimum cosine similarity for an
    // embedding-recall candidate to be surfaced (recall layer 2). It is
    // calibrated for one embedding model: the cutoff with the highest F1
    // averaged over synonym depths 1-4 in `just recall-corpus-test`'s sweep.
    ```
  - `descend.go`: from `It takes the auto-fetch bar's value:` to the metrics path becomes
    `It is calibrated for one embedding model by the auto-fetch bar's rule (recallAutoCosine in
    internal/turn), and set independently of that bar.`, wrapped as the block is.
  - `recall.go`: the span becomes:

    ```
    // The two bars are per TIER because the scales differ: layer 1 is a
    // Jaccard set overlap, layers 2/3 (embedding + intra-thread) are cosine
    // similarities. Both come from `just recall-corpus-test`'s sweep over
    // synonym depths 1-4:
    //
    //   - SYMBOLIC. An auto-accept needs the precision plateau, so the bar
    //     sits inside it, one step above the sweep's highest threshold rather
    //     than on it: an unasked promotion should not be calibrated at the
    //     edge of the measured range.
    //   - COSINE. The lowest cutoff whose precision is at least 0.95 at each
    //     synonym depth, for one embedding model. scoring.ClearlyRelated is
    //     deliberately not aliased to it: a within-thread relevance-net knob
    //     and the auto-fetch bar must be free to move apart.
    //
    ```
  - The leaf's paragraph becomes: "Keep the model-family surface narrow and isolated: the memory
    prompts (`internal/prompt`, `internal/curator`), output-stream interpretation and embedding
    model assumptions, among them recall's cosine bars, which are calibrated for one embedding
    model (`internal/recall/scoring`, `internal/turn`). Everything else (the memory store, port
    boundaries, the rest of recall scoring, dedup, automatic commits) is model-agnostic and survives
    a move to another storage backend cleanly."
- **Test entry:**
  **CODE:** comments and a leaf; behavior unchanged.
  **TEST:** none; no test is expected to break. No check is new, so no failure is observed first.
- **Done-line:** `just test` and `just docs-check-links` pass.

### P11 The recall cache refuses another model's manifest before Reconcile; its tests fail cleanly

- **Lifetime:** shipped. **Rating:** expert (ordering `Write`'s check before its first file
  write). **Agent:** `devpro:go-coder`.
- **Facts:**
  - `internal/recall/measure/veccache.go:72`-`:73` `It does no I/O — directories are created lazily
    on first` / `Write, so a read-only run that never indexes leaves no cache dir.`; `:164`-`:165`
    `saveManifest` stamps `key := c.key` / `m.Embedding = &key`. `Write` (`:373`) writes the `.vec`
    at `:398` before loading the manifest at `:406`; `Sweep` (`:423`) loads it at `:433`.
  - `git grep -n 'newVecCache' -- internal` → `manifest_race_internal_test.go:26`,
    `treecache_internal_test.go:51`, `:94`, `:119`, `measure.go:457`: each test calls Write or
    Sweep without Reconcile, on a `t.TempDir()` whose manifest records its own key or none.
  - `internal/memservice/service_test.go:52`
    `return r.MemoryOps.(interface{ RecallCacheDir() string }).RecallCacheDir()`;
    `git grep -n 'newEmbeddingHarnessOn\|recordingOps{' -- internal/memservice` →
    `service_test.go:98`, `:103`, `:105`; `hostchannel_test.go:146`.
  - `measure.go:506` `built, n, err := s.buildCoarse(ctx)` runs when ops has no `RecallCacheDir`;
    `git grep -n 'func (.*) RecallCacheDir' -- internal` → `memops/sqliteadapter/threads.go:445`,
    `memservice/service_test.go:51`. No test reaches `buildCoarse`.
  - `internal/memservice/hostchannel_test.go:404` `TestEmbeddingModelChange_Reembeds` stops `h1`
    (`:409`) at `:418`, on the passing path only; the store opened at `:408` closes at test end, and
    a second `Stop` after that fails its checkpoint (`internal/memservice/service.go:255`).
  - `grep -n -E '\bW[A]?[0-9]+\b' internal/recall/measure/treecache_service_test.go` → `:100`
    `by W1`, `:108` `is W5/WA4:`, `:152` `the W1 divergence-from-flat`, `:162` `(W1)`.
  - Fixtures: `veccache_test.go:31` `newCountingEmbedder`, `:374` `embeddingHit`;
    `measure_test.go:15` `newRecallHome`, `:22` `recallCacheDir`, `:33` `seedThread`.
- **Scope:** `veccache.go`; new `internal/recall/measure/veccache_internal_test.go`;
  `veccache_test.go`; `service_test.go`; `hostchannel_test.go`; `treecache_service_test.go`.
- **Test entry:**

  **CODE:** `Write` and `Sweep` refuse a manifest recording another embedding key, or none while
  holding entries: an error naming the cache dir and both keys, nothing changed on disk (`Write`
  checks before writing the `.vec`). A fresh dir, no key and no entries, passes. `newVecCache`'s
  comment ends `It does no I/O; the first Reconcile creates the directory and its manifest.`
  `newEmbeddingHarnessOn` calls `t.Fatalf`, naming the ops type, when ops has no
  `RecallCacheDir() string`. `TestEmbeddingModelChange_Reembeds` registers, right after creating
  `h1`, a cleanup stopping `h1` unless the test did. The four labels go; each sentence keeps its
  claim (`divergence from the flat scan is 0`).

  **TEST:**
  - New, `TestVecCache_RefusesAnotherModelsManifest` in `veccache_internal_test.go`, two subtests:
    a manifest saved by a cache keyed `embeddingKey{Model: "a/one", VectorLength: 2}` with one
    entry; a `manifest.json` with one entry and no `embedding`. In each, a cache keyed
    `embeddingKey{Model: "a/two", VectorLength: 2}` on that dir gets an error from `Write` (an entry
    with no chunks) and from `Sweep(ctx, nil)`; the manifest's bytes are unchanged and no `.vec` is
    written. Unit tier: the cache's boundary contract. Oracle: the bytes saved before the calls.
    Setup: `newVecCache` over `t.TempDir()`, as `manifest_race_internal_test.go:26`, without its
    concurrency. Fails on: the code at `4a64b46`, whose `Write` stamps `a/two` over the entries.
  - New, `TestPrepare_NoCacheDirRecallsWithoutCache` in `veccache_test.go`. Shows: a port with no
    cache directory runs without a cache (`NewService`'s contract). Setup: `newRecallHome`,
    `seedThread`, `newCountingEmbedder`, and the store wrapped in a struct embedding only
    `memops.MemoryOps`. After `Prepare`, `embeddingHit` finds the thread and the bare store's
    `recallCacheDir` does not exist. Fails on: a `buildCoarse` returning an empty snapshot; a cache
    wired in anyway. It passes before and after.
  - Changed, `TestEmbeddingModelChange_Reembeds`: the cleanup above; expectation unchanged. The
    race test and `treecache_internal_test.go` pass unchanged.
- **Failure before the change completes:** with the refusal test written and `veccache.go`
  unchanged, `just test-run ./internal/recall/measure TestVecCache_RefusesAnotherModelsManifest`
  fails: `Write` returns nil, and the manifest records `a/two`.
- **Done-line:** `just test` passes.

### P12 The live tests' HTTP embedder carries the query instruction itself

- **Lifetime:** shipped. **Rating:** mechanical. **Agent:** `devpro:go-coder`.
- **Facts:**
  - `git grep -n 'instructedQueryEmbedder' -- internal` →
    `internal/turn/embed_recall_integration_test.go:26`, `:28`, `:33`, `:71`;
    `internal/scenarios/sim/sim_live_test.go:86`, `:108`, `:110`, `:115`: two identical definitions,
    `prompt.EmbeddingQuery(e.modelRef, t)` per query, then `e.Embed`.
  - `internal/model/embed.go:26`
    `func NewHTTPEmbedder(baseURL, apiKey, model string, dimensions int) Embedder`; the value it
    returns is an `*HTTPClient`, which has no `EmbedQuery`. `go list -f '{{join .Imports "\n"}}' ./internal/model | grep mempro` →
    `mempro/internal/clock`, `mempro/internal/prompt`. `internal/testsupport/env.go:9`: "This
    package imports only stdlib", so it cannot hold the shared code.
  - `git grep -n 'QueryEmbedder' -- internal ':!*_test.go'` → `internal/model/client.go:50` (the
    interface), `internal/recall/measure/measure.go:1239` (its one consumer). The other
    `NewHTTPEmbedder` callers call `Embed` alone, so they are unaffected:
    `memservice/recall_return_live_test.go:96`, `model/embed_integration_test.go:20`,
    `scenarios/sim/sim_live_test.go:349`.
  - Incumbent: `internal/memservice/hostchannel.go:330` `hostEmbedder.EmbedQuery` applies the
    instruction on the plugin route through the host channel; it has no HTTP route.
  - `internal/scenarios/recall_embed_corpus_test.go:7` names `` `nomicai-embed` vectors ``.
    `internal/model/http_client_test.go` (package `model`) uses `httptest.NewServer` (`:23`).
- **Scope:** `internal/model/embed.go`, `internal/model/http_client_test.go`, the two test files
  above, and `recall_embed_corpus_test.go`'s header.
- **Test entry:**

  **CODE:** `*HTTPClient` gains `EmbedQuery(ctx, texts)`: each text becomes
  `prompt.EmbeddingQuery(c.embeddingModel, text)`, then `Embed`. Both `instructedQueryEmbedder`
  types are deleted; their call sites pass `model.NewHTTPEmbedder(url, key, embeddingModel, 0)`.
  The header's `` `nomicai-embed` vectors `` becomes "the live embedding model's vectors
  (`embeddings.json` records which)".

  **TEST:**
  - New, `TestHTTPEmbedder_EmbedQueryCarriesTheInstruction` in `http_client_test.go`: an
    `httptest` server records each request's `input` and answers one vector per text;
    for `emb := NewHTTPEmbedder(srv.URL, "", "lab/Qwen3-VL-Embedding-8B", 0)` it asserts
    `emb.(QueryEmbedder)` (the test is in package `model`; the return type is unchanged);
    `EmbedQuery` sends `prompt.EmbeddingQuery(<that model>, q)`, which differs from `q`; `Embed`
    sends `d` unchanged. Unit tier. Oracle: `prompt.EmbeddingQuery`, the rule's one home. Fails on:
    no `EmbedQuery`, or one sending the query bare.
  - No existing expectation changes; the two live tests keep their behavior and are not run.
- **Failure before the change completes:** with the test written and `EmbedQuery` calling `Embed`
  on the texts unchanged, `just test-run ./internal/model TestHTTPEmbedder_EmbedQuery` fails: the
  recorded input is the bare query.
- **Done-line:** `just test` passes.

### P13 The query-embed latency verb classes by span and refuses an empty stage

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:python-coder`.
- **Facts:**
  - `tools/test/staged_session.py:624` `chat_windows`, skipping at `:631` an exchange with
    `not meta.is_file()`; `:639` `chat_in_flight`; `:661` `at = datetime.fromisoformat(...)`; `:765`
    `cmd_query_embed_latency` writes and returns 0; `:818` maps `StageError` to exit 2. Their
    references (`git grep -n 'chat_windows\|query_embed_latency\|chat_in_flight' -- tools`): this file.
  - `internal/eventlog/eventlog.go:56` `now.Format(time.RFC3339),` (whole seconds), written when the
    embed returns: the embed spans `[finish - ms, finish]`, finish in `[at, at + 1 s)`.
  - `tools/test/test_staged_session.py:244` `class QueryEmbedLatencyTest(TempStage):`, `:250`
    `write_capture`, `:256` `test_classes_lines_by_chat_exchange_in_flight`, asserting the whole
    written dict from `:271`.
- **Scope:** `staged_session.py` (`chat_windows`, `chat_in_flight`, `query_embed_latency`,
  `cmd_query_embed_latency`, the module docstring's `query-embed-latency` sentence, the verb's help);
  `test_staged_session.py`.
- **Test entry:**

  **CODE:** A line is `during_chat` when any chat window overlaps `at - ms` to `at + 1 s` (the 1 s
  covers the timestamp's truncation). `chat_windows` counts the chat exchanges it skips for having
  no `.response.meta.json`; the result gains `"chat_exchanges_without_response": <count>`. Before
  writing anything, the verb raises `StageError` (exit 2) when no chat window was found
  (`no chat exchange with a recorded response under <capture dir>`) or the log holds no
  `recall.query-embed` line (`no recall.query-embed line in <logs dir>`). Docstring and help say
  "overlapped" for "in flight at".

  **TEST:**
  - Changed, `test_classes_lines_by_chat_exchange_in_flight`: adds
    `2026-12-19T10:00:08-08:00 recall.query-embed ms=2100 outcome=ok`, started inside the
    18:00:04Z-18:00:07Z window and finished after it, and a chat capture `0002` at
    `2026-12-19T18:01:00.000000Z` with no meta (`write_capture` gains `meta=True`). Expected:
    `during_chat` `{"count": 2, "median_ms": 1500, "max_ms": 2100, "failed": 0}`, `outside_chat`
    unchanged, `"chat_exchanges_without_response": 1`. Oracle: spans worked by hand. Fails on:
    classing by the instant; a skipped exchange left unreported.
  - New, `test_refuses_a_stage_with_nothing_to_measure`, two subtests: query-embed lines and no
    chat capture; a chat capture with meta and no query-embed line. Each: `main` returns 2, stderr
    names what is missing, no `evidence/query-embed-latency.json`. Fails on: the verb at `4a64b46`.
- **Failure before the change completes:** with both tests written and classing still by instant,
  `just py-test` fails them: `during_chat` count 1, want 2; the refusal cases return 0.
- **Done-line:** `just py-test` passes.
- **Retires:** ROADMAP ticket "The query-embed latency verb misclasses and never refuses."

### P14 `stage_for` refuses a relative stage root

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:python-coder`.
- **Scope:** `stage_for` in `staged_session.py`; `test_staged_session.py`.
- **Facts:** `tools/test/staged_session.py:114` `if not root:` in `stage_for` (signature
  unchanged); the shell's refusal, `tools/test/stage-integration-test.sh:58`, "must be an absolute
  path"; `tools/test/test_staged_session.py:51` `class StageForTest(TempStage):`.
- **Test entry:**

  **CODE:** After the unset-or-empty check, `stage_for` raises `StageError` for a root that is not
  absolute:
  `MEMPRO_STAGE_ROOT '<root>' must be an absolute path; run through the justfile's recipes, which set it`.

  **TEST:** New, `StageForTest.test_relative_root_raises_naming_variable`: with
  `MEMPRO_STAGE_ROOT=mempro-test`, `stage_for("stage")` raises `StageError` matching
  `MEMPRO_STAGE_ROOT.*absolute`. Unit tier. Oracle: the shell's rule. Fails on: `4a64b46`'s
  `no stage at mempro-test/stage`.
- **Failure before the change completes:** with the test written and `stage_for` unchanged,
  `just py-test` fails it: the message does not match.
- **Done-line:** `just py-test` passes.

### P15 Live-run recipes pass the model, select only corpus tests, and require a chat model up front

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:shell-dsl-coder`, the Python
  and Go one-line edits included.
- **Facts:**
  - `justfile:172` `python3 tools/test/embed_corpus.py`; `tools/test/embed_corpus.py:47`
    `DEFAULT_MODEL = "Qwen3-VL-Embedding-8B"`, used at `:141`; `:12` names the model.
    `git grep -n -i 'Qwen3-VL-Embedding-8B' -- ':!ACTIVE_*' ':!*.metrics.json' ':!ROADMAP.md'` also
    finds `internal/scenarios/sim/sim_embed_test.go:12`, P10's comments and a test input.
  - `justfile:181` `MEMPRO_CORPUS_TESTS=1 go test -run 'Corpus|Embed' ./internal/scenarios/... --count=1`;
    `git grep -n -E 'func Test[A-Za-z0-9_]*(Corpus|Embed)' -- internal/scenarios` → four
    `TestRecallMadlibs_*` in `internal/scenarios`, three `TestSim*` in `internal/scenarios/sim`.
  - `justfile:449` `LIVE_CHAT_MODEL := env("MEMPRO_LIVE_CHAT_MODEL", "")`, comment `:435`-`:438`.
    Needing it: `integration-test` (`:562`), `sim-tokenceiling-rung` (`:551`), `sim` (`:489`) with
    `LIVE_INFERENCE=true`; `stage-integration-test.sh:60` already checks it.
- **Scope and edits:**
  - `recall-embed-data` runs `python3 tools/test/embed_corpus.py --model {{ quote(LIVE_EMBEDDING_MODEL) }}`;
    `embed_corpus.py` drops `DEFAULT_MODEL`, `--model` becomes `required=True` (help
    `embedding model; just recall-embed-data passes LIVE_EMBEDDING_MODEL`), and `:12`'s
    `` `Qwen3-VL-Embedding-8B` vectors `` becomes "the live embedding model's vectors".
  - `sim_embed_test.go:12`: `Qwen3-VL-Embedding-8B embedder on reaper` becomes "embedding model
    (the justfile's LIVE_EMBEDDING_MODEL)", rewrapped.
  - `recall-corpus-test`'s package becomes `./internal/scenarios`; `-run` unchanged.
  - New private recipe `_require-chat-model needed="true":`, one line exiting 1 with
    `MEMPRO_LIVE_CHAT_MODEL is unset; this recipe needs a chat model` on stderr when `needed` is
    `true` and `LIVE_CHAT_MODEL` is empty. It is the first dependency of three recipes:
    `integration-test` and `sim-tokenceiling-rung` take `_require-chat-model`; `sim` takes
    `(_require-chat-model LIVE_INFERENCE)`. In the comment, `:436`-`:437`'s "a live test that needs
    one fails naming MEMPRO_LIVE_CHAT_MODEL until it is set" becomes "a recipe that needs one fails
    at its start, naming MEMPRO_LIVE_CHAT_MODEL".
- **Test entry:**
  **CODE:** the edits above.
  **TEST:** none: recipes have no test harness, nothing depends on the script's default, and no
  existing test is expected to break.
- **Failure before the change completes:** `just --dry-run recall-embed-data` prints the script
  without `--model` before the edit, with `--model 'Qwen3-VL-Embedding-8B'` after. The guard has
  no prior failure short of a missing recipe; after the edit,
  `MEMPRO_LIVE_CHAT_MODEL= just _require-chat-model` exits 1 naming the variable, and
  `MEMPRO_LIVE_CHAT_MODEL= just _require-chat-model false` exits 0. Neither runs a live recipe.
- **Done-line:** `just py-test` passes, and `just --dry-run recall-corpus-test` prints
  `./internal/scenarios ` with no `/...`.
- **Retires:** ROADMAP ticket "Live-run recipe defaults."

### P16 README states staging's prerequisites and the live model settings; the plan lands

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:tech-writer`; the landing
  steps are the session's.
- **Facts:**
  - `README.md:46`-`:49`, the bullet ``- Development only, by recipe: `bun` ``, names `tmux` for
    `stage-tmux-up` "(nothing checks for it)", and not macOS-only, the embed-route opencode build or
    the endpoints, which `tools/test/recall-session.md:13` `## Prerequisites` lists.
  - `README.md:386`-`:387` "Both live toggles use the `reaper` endpoint from `internal/testsupport`
    (override with `MEMPRO_REAPER_URL`)"; `git grep -n MEMPRO_REAPER_URL -- ':!ROADMAP_DESIGNS'` →
    `README.md:387` only; `internal/testsupport/env.go:56` reads `MEMPRO_LIVE_URL`.
  - `git status --short` → `?? ACTIVE_DESIGN.md`, `?? ACTIVE_PLAN.md`, `?? ACTIVE_PLAN_REVIEW.md`,
    `?? ACTIVE_PLAN_STATUS.md`: untracked at drafting.
- **Edits** (the README is reflowed to about 100 columns where an edit touches it):
  - The bullet at `:46`-`:49` becomes: "Development only, by recipe: `bun` for `just plugin-test`
    (so `just test`); `shellcheck` for `just lint-shell`. A live-session stage
    (`just stage-integration-test`, then `just stage-tmux-up` and the `session-*` recipes) runs on
    macOS only and needs, among others, `git`, `curl`, GNU `timeout`, `python3`, `tmux`, the
    embed-route opencode build at `OPENCODE_MEMPRO_BIN`, and reachable chat and embedding endpoints;
    staging or `stage-tmux-up` stops when one is missing. The full list:
    [`tools/test/recall-session.md`](tools/test/recall-session.md) "Prerequisites"."
  - `:357`-`:359`, from `` `just stage-integration-test NAME` wipes `` to the recall-session link,
    becomes: "`just stage-integration-test NAME` wipes and restages
    `../mempro-test/NAME/`, a directory beside the repository that the recipe creates and git does
    not track (`MEMPRO_STAGE_ROOT` overrides the location), for a live, tmux-driven opencode
    session; `just stage-tmux-down NAME` ends its tmux server and every process its panes started.
    Its variables, key files and tmux socket:
    [`tools/test/recall-session.md`](tools/test/recall-session.md)."
  - In `:386`-`:388`, the sentence from "Both live toggles use" to "not a skip." becomes: "Both
    live toggles use the endpoint the justfile's `LIVE_*` settings name (`MEMPRO_LIVE_URL`) and
    need it reachable; a missing or unreachable endpoint is a hard failure, not a skip. The
    embedding model is the justfile's `LIVE_EMBEDDING_MODEL` (override with
    `MEMPRO_LIVE_EMBEDDING_MODEL`); live inference needs `MEMPRO_LIVE_CHAT_MODEL`, which has no
    default."
- **Test entry:**
  **CODE:** none (a README).
  **TEST:** none. No check is new, so no failure is observed first.
- **Done-line:** `just docs-check-links` passes.
- **Landing** (the session, after the done-line, as *Kickoff decisions* "Delta check" and
  "Landing" state): `just devpro-check-design-deltas-applied` reports `pairs: 4, landed: 4`; a
  non-zero exit or other counts is a stop. Then the four `ACTIVE_*` files are deleted, the deletion
  carried by this item's closing commit for each one tracked by then. No version bump.
