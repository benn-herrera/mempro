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
- **Live hosts.** P1, P4 and P5 need the inference hosts: `reaper.local` (chat; and the embedder for
  `just recall-embed-data`, `just integration-test`, `just recall-returns-evicted-thread` and
  `just sim-completeness-rung`, through `LIVE_URL`, `justfile:446`) and `imp.local` (the stage's
  embedder, `LIVE_EMBEDDING_URL`, `justfile:453`). Every live run after P1 stages under
  `../mempro-test/`.
- **Sim fidelity run.** The plan changes files under `internal/`, so it runs
  `just DURATION=1d sim-fidelity` once, in P6 before the reviewers start
  ([Sim harness gates](PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)); the
  design's test entry [Recall candidates](ACTIVE_DESIGN.md#recall-candidates) makes a non-zero exit
  a stop.
- **Delta check.** The package that lands last — the last burndown item, or P7 where it drafts
  none — runs `just devpro-check-design-deltas-applied` in its closing step. Pass: `pairs: 4,
  landed: 4`. The new leaf [Live-session stage](ACTIVE_DESIGN.md#live-session-stage) is not a
  pair; P1 applies it and `just docs-check-links` confirms its index links.
- **Landing.** The commit that lands the plan bumps the semver PATCH once in `internal/version`
  ([Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md)),
  and deletes `ACTIVE_DESIGN.md`, `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and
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
  directly. Each live run's output goes to `.devpro-temp/embed-switch-<recipe>.log`.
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

### P7 Post-plan burndown: draft the items

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
