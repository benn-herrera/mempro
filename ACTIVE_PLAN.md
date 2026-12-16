# ACTIVE PLAN – Carry the baseline comparator to the build branch

The in-process simulation gains a recorded baseline and a comparator on the build branch
(`plugin-route`). A3, which
re-expresses `RunWithInfo` on hook-driven phases, can then prove it changed no behavior: its
done-line is "the in-process sim reproduces its baselines unchanged" (ROADMAP A3; ARCHITECTURE
"Invariant for the production phase split"). `model.MockServer` is not carried.

No design precedes this plan. The work changes no outcome SPEC states. It resolves two **Open:**
lines that this plan's decision settles, and corrects the ARCHITECTURE text that names the
comparator as the prototype's.

## Kickoff decisions

- **Baselines are recorded on the build branch, not copied.** The baseline files on `probe-path` were
  recorded at its P0 commit from the merge-base code (`git show -s --format=%B 402c415`: "1d/1w
  baselines recorded from unmodified code"; `git merge-base probe-path plugin-route` → `f8adedc`).
  A3 must be compared against the code it splits, so P1 records `sim-1d.json` and `sim-1w.json`
  from the build branch's HEAD. No file is taken from `probe-path`'s
  `internal/scenarios/testdata/baselines/`.
- **No turn-executor switch.** On `probe-path` the comparator came with `-sim.turn-executor` and
  the justfile's `EXECUTOR` variable, which select the prototype's `phases` and `opencode`
  executors. Neither executor is ported (ROADMAP A3: "`internal/turn/probe_phases.go` on
  `probe-path` is reference only, not ported"; A5 says the same of `internal/scenarios/opencode/*`).
  ARCHITECTURE "Invariant for the production phase split" states that "`RunWithInfo` is
  re-expressed on the phases". The sim's existing turn path therefore exercises the phases once A3
  lands, and a switch with only one value would be a dead flag.
- **`model.MockServer` is not carried.** It stays retrievable as
  `probe-path:internal/model/mockserver.go`; P1 records in ROADMAP A4 that a yes there brings it
  back.
- **Version.** The work is confined to the harness, recipes and documents, so the semver PATCH is
  unchanged (CONVENTIONS "Versioning and acceptance").
- **Lifetime.** CONVENTIONS "Sim harness gates" makes the simulation harness (`internal/scenarios/`)
  shipped code: "it passes the checkpoint gate, the dispatchability review and the post-plan
  review". P1 edits `internal/scenarios/sim/sim_test.go`, so P1 is shipped and this plan ends with
  the post-plan review and its burndown.
- **ROADMAP.** The session commits this plan together with `ROADMAP.md` before P1 is dispatched.
  That commit carries the pending A12/A12a edits and removes ticket A2, which leaves the roadmap
  when this plan becomes the active tasking (`devpro:development` *Roadmap tickets*). It is the
  session's commit, not a package. P1's commit then carries only P1's A4 hunk.

Package order: P1, then P2, then P3.

## Gate costs

- **`just test`.** The full run is unmeasured. Its sim package is measured at 1508.8 s on a quiet
  machine (`justfile:45`: "internal/scenarios/sim measured 1508.8s"). Because P1 edits
  `sim_test.go`, that package misses the test cache, so P1's `just test` costs at least those
  25 minutes.
- **The sim recipes.** A mock `TestSim` run takes about 62 s at `1d` and about 645 s at `1w`
  (measured at 2d7abde and 0b652b0, both ancestors of `plugin-route`).

## P1 — Baseline comparator, recorded baselines, and the documents they settle

**Lifetime:** shipped (CONVENTIONS "Sim harness gates"). **Rating:** expert.

**Precondition:** `ROADMAP.md` has no uncommitted changes when P1 starts
(`git status --porcelain ROADMAP.md` prints nothing). If it prints anything, stop and report.

**Scope:**
- `internal/scenarios/sim/sim_test.go`
- `justfile`
- new: `internal/scenarios/testdata/baselines/sim-1d.json`, `sim-1w.json`
- `PROJECT_DOCS/SPEC/9-measurement-and-validation-regime/9.2-mock-llm-client.md`
- `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/opencode-in-loop-harness.md`
- `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md`
- `PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md`
- `ROADMAP.md`: ticket A4 only

**Source to carry** (read it with `git show`; never check out `probe-path`):
- From `probe-path:internal/scenarios/sim/sim_test.go`:
  - `simBaselineWrite` (:193) and `simBaselineCheck` (:196).
  - `writeMetricsBaseline` (:1251), `baselineSkipsKey` (:1268), `diffBaselineKeys` (:1276) and
    `checkMetricsBaseline` (:1307).
  - The two calls inside `TestSim` that follow `runSimRung`
    (`git diff f8adedc probe-path -- internal/scenarios/sim/sim_test.go`, the hunk at `TestSim`).
- From `probe-path:justfile`: `SIM_BASELINE` (:458), `sim-baseline` (:487), `sim-fidelity` (:495).

**Facts on the build branch:**
- The document sites come from two reference searches:
  - `git grep -n -E 'sim-fidelity|sim-baseline|MockServer|turn-executor|EXECUTOR|baselines/' -- . ':!ACTIVE_PLAN*'`
    → `tense.md:10`, `opencode-in-loop-harness.md:16,18,21,40,42`,
    `acceptance-run-mechanics.md:8,9`, `invariant-for-the-production-phase-split.md:5`,
    `ROADMAP.md:70,71`, `OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md:34,137,247`.
  - `git grep -n 'OpenAI-compatible' -- PROJECT_DOCS` → `9.2-mock-llm-client.md:13`,
    `opencode-in-loop-harness.md:10,41`, `module-map.md:21`,
    `model-access-and-inference-telemetry.md:13`.
  - Not edited: the `OPENCODE_RESEARCH/` reports record the probe as it ran.
    `invariant-for-the-production-phase-split.md:5` cites `internal/scenarios/testdata/baselines/`,
    which P1 makes resolve. `module-map.md:21` and `model-access-and-inference-telemetry.md:13`
    name the live client and oMLX, not the mock. `ROADMAP.md:70-71` is ticket A2, which the session
    removes.
- `grep -n -E 'var simDuration|func TestSim\(|h := runSimRung\(t, label|func readMetrics' internal/scenarios/sim/sim_test.go`
  → `187:var simDuration`, `298:func TestSim(`, `317:	h := runSimRung(t, label, …`,
  `1206:func readMetrics`. `readMetrics` and `metricsBlob` (:1200) are the incumbents the
  comparator reads through; no second reader is written.
- The incumbent search for an existing blob comparator returned nothing:
  `git grep -n -E 'baseline-(write|check)|func .*(Compare|Diff)' -- internal/scenarios internal/metrics`
  → only `sim_test.go:1607:func absDiff` and the `TestFileExpansionCheck_*` tests, which do other
  jobs.
- `sim_test.go` does not import `sort` (`grep -n '"sort"' internal/scenarios/sim/sim_test.go` → no
  output). Imports are `mempro/...`; `probe-path` imports `personant/...`.
- `grep -n -E '^(DURATION|SIM_WRAP) ' justfile` → `422:SIM_WRAP`, `423:DURATION` (default `1w`).
  `just sim` at `justfile:449` runs `-run TestSim`. That pattern also matches `TestSimBarrier2Day`,
  `TestSimJaccardMatchesScorer` and the other `TestSim*` tests
  (`grep -rn '^func TestSim' internal/scenarios/sim/`).

**Work:**
- Carry the two flags, the four functions and the two `TestSim` calls.
  - Take none of `simTurnExecutor`, `simCheckpointCadence`, `simTraceCheck`,
    `logOpencodeCriteria`, the `oc*` constants, `readOCTrace`, or any import of
    `internal/scenarios/opencode`.
  - Make no change to `internal/scenarios/harness*.go` or `metric_keys.go`: the `TurnExecutor`
    seam and the `oc_*` keys stay on `probe-path`.
- Carry `baselineSkipsKey` as it stands on `probe-path`. It skips keys ending `_ms`, keys containing
  `latency`, `day_commit_bytes`, and `git_*` keys containing `_bytes`. The rule it holds: only
  wall-clock keys and git storage byte sizes are skipped, and every memory-state key is compared.
- Add `TestDiffBaselineKeys` to the sim package: one table-driven unit test over
  `diffBaselineKeys`. The defect it fails on is a comparator that counts no difference when a
  compared key differs, when a key is present in only one blob, or when the skip rule swallows a
  memory-state key such as `turns` or a `recall_*` key. Any of these would let A3's phase split
  pass its done-line with changed behavior.
- Recipes `sim-baseline` and `sim-fidelity` go next to `sim`.
  - Both run `-run '^TestSim$'`, so the other `TestSim*` tests are not run.
  - Both pass `-sim.live-embedding=false -sim.live-inference=false` literally.
  - `sim-baseline` writes, and `sim-fidelity` checks, `SIM_BASELINE`.
  - Neither takes `EXECUTOR`. The recipe comments show the override form
    `just DURATION=1d sim-fidelity`.
- Record the baselines: `just DURATION=1d sim-baseline`, then `just DURATION=1w sim-baseline`.
- `roadmap-check` in `justfile`: its shape-check line calls `just docdicer check-roadmap`, a recipe
  no imported snippet defines. Replace that call with a call to the imported snippet's wrapper,
  `.opencode/plugins/devpro/tools/devpro.sh check-roadmap '{{ ROADMAP_FILE }}'`, so the
  `ROADMAP_FILE` override still reaches it.
- Documents. Each item names what the edited text must leave true; the wording is the leaf's own
  voice. Write "the build branch", never "this branch", in a document.
  - `9.2-mock-llm-client.md:12-13`: the **Open:** line is deleted. SPEC gains no text about the
    OpenAI-compatible mock. The links on the lines around it still resolve.
  - `opencode-in-loop-harness.md:40-43`: in place of the first **Open:** line, the leaf states that
    `model.MockServer`, the driver and the executor are the prototype's, on `probe-path`, and that
    the baseline comparator is on the build branch. The second **Open:** line (the A4 rung) stays.
  - `opencode-in-loop-harness.md:16-20` (the **Turn executor** bullet): `-sim.turn-executor` and
    `sim-fidelity EXECUTOR=phases` are described as the prototype's. The bullet states that on the
    build branch `sim-fidelity` compares the in-process sim's run against `sim-<DURATION>.json` and
    takes no executor.
  - `acceptance-run-mechanics.md:7-10`: the comparator is on the build branch and compares the mock
    `TestSim` run against the committed baseline; it takes no executor. The baseline files are
    `testdata/baselines/sim-<DURATION>.json`. The pointer `(ROADMAP A2)` goes.
  - `tense.md:10`: the sentence states that the baseline comparator is on the build branch, and
    that rebuilding the prototype's turn phases, service and plugin is A3 and A5.
  - `tense.md:12`: the example ids name tickets still in `ROADMAP.md` (`A3` in place of `A2`).
  - `ROADMAP.md` ticket A4: add that a yes brings `model.MockServer`
    (`probe-path:internal/model/mockserver.go`) to the build branch and describes it in SPEC §9.2.

**Stop and report, not fix:**
- A `sim-fidelity` self-check that reports a differing key. The skip list is not widened to make it
  pass: a key that differs between two runs of unchanged code is a finding about the harness's
  determinism.
- A `sim-baseline` run whose `TestSim` fails. That baseline was written from a failing run.

**Done-line** (once, at the end):
- `just DURATION=1d sim-fidelity` and `just DURATION=1w sim-fidelity` pass, against the baselines
  this package recorded.
- `just roadmap-check` passes.
- `just test` passes.
- No runner target checks `PROJECT_DOCS/` links, so the four edited leaves have no document check
  here.
- Measured cost of the whole sequence ("Gate costs"): recording about 62 s + 645 s, fidelity about
  62 s + 645 s, `just test` at least 1509 s — about 50 minutes in all.

## P2 — Post-plan review

**Lifetime:** persistent. **Rating:** expert.

The post-plan reviewers review P1's change, following `devpro:development`
`references/post-plan-review.md`:
- `devpro:go-coder`, for `sim_test.go`;
- `devpro:shell-dsl-coder`, for the `justfile` recipes;
- `devpro:architect`, for the project documents' claims about the code;
- `devpro:prompt-engineer`, for the project documents and `ROADMAP.md`.

The session synthesizes their reviews into `ACTIVE_PLAN_REVIEW.md`.

**Done-line:** `ACTIVE_PLAN_REVIEW.md` is committed, and `just devpro-check-plan` passes.

## Post-plan burndown

### P3 — Post-plan burndown drafting

**Lifetime:** persistent. **Rating:** expert.

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
