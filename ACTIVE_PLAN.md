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

The items below are drafted from `ACTIVE_PLAN_REVIEW.md`, one package per root-cause group; each
names the findings (R1–R15) it closes. Line numbers are at `5466211`. A package that runs after
another package has edited the same file finds its sites by the quoted text, not by the numbers.

Order: P4, P6, P5, P7, P8, one at a time in the shared working tree.
- P4 before P6: both edit `justfile`.
- P6 before P5 and P7: P6 adds `docs-check-links`, which their done-lines run.
- P5 before P7: P7's done-line expects no broken link, and P5 fixes the 13 that are broken now.
- P7 before P8: P8's A4 text cites the SPEC `Open:` line that P7 adds.

Each package's closing commit names its scope paths (`git commit -- <paths>`). Run any done-line
step longer than a few minutes in the background: the shell tool's foreground limit is 10 minutes.
`just test` costs at least 1509 s whenever `internal/scenarios/sim` misses the test cache
(`justfile:45`: "internal/scenarios/sim measured 1508.8s"). It misses whenever a package edits
`sim_test.go` or code the sim runs.

### P3 — Post-plan burndown drafting

**Lifetime:** persistent. **Rating:** expert.

### P4 — Comparator correctness

**Lifetime:** shipped (CONVENTIONS "Sim harness gates"). **Rating:** expert.
**Findings:** R2, R3, R4, R5.

**Scope:**
- `internal/scenarios/sim/sim_test.go`: `TestSim`'s baseline calls, `baselineSkipsKey`,
  `diffBaselineKeys`, `checkMetricsBaseline`, `TestDiffBaselineKeys`
- `internal/scenarios/metric_keys.go`: five key constants move in, one is added
- `internal/scenarios/harness_run.go`: the five constants move out; `foldEventLines` counts
  pressure gcs
- `internal/scenarios/harness_setup.go`: `newHarness` (the new counter starts at 0)
- `internal/scenarios/testdata/baselines/sim-1d.json`, `sim-1w.json`: re-recorded
- `justfile`: the `sim-fidelity` comment only (lines 465-470)

**Facts:**
- `TestSim` writes the baseline after `runSimRung` without checking for failure
  (`sim_test.go:326-327`: `if *simBaselineWrite != "" {` /
  `writeMetricsBaseline(t, h.MetricsPath, *simBaselineWrite)`). `runSimRung` reports gate failures
  with `t.Errorf`, so the test continues and the write runs.
- The skip rule is a name pattern (`sim_test.go:1249`:
  `return strings.HasSuffix(k, "_ms") || strings.Contains(k, "latency") || k == "day_commit_bytes" ||`).
- The keys the rule skips in the recorded baselines
  (read from `internal/scenarios/testdata/baselines/sim-{1d,1w}.json`):
  - 1d: gauges `recall_query_latency_p50/p95/p99`; histograms `turn_commit_ms`, `turn_duration_ms`,
    `turn_gc_ms`, `turn_journal_ms`.
  - 1w adds: counter `git_dir_bytes_reclaimed`; histograms `barrier_duration_ms`,
    `day_commit_bytes`, `day_commit_duration_ms`, `morning_init_duration_ms`, `gc_repack_ms`,
    `git_dir_bytes_pre_gc`, `git_dir_bytes_post_gc`, `git_packed_bytes_pre_gc`,
    `git_packed_bytes_post_gc`.
- Where those 17 keys are defined:
  `git grep -n -E '= "[a-z0-9_]*(_ms|latency[a-z0-9_]*|_bytes[a-z0-9_]*)"' -- 'internal/*.go'` →
  - `metric_keys.go:40-43,48,60-62,120`: `MetricBarrierDurationMs`, `MetricDayCommitDurationMs`,
    `MetricMorningInitDurationMs`, `MetricDayCommitBytes`, `MetricTurnCommitMs`,
    `MetricGitDirBytesPreGC`, `MetricGitDirBytesPostGC`, `MetricGitDirBytesReclaimed`,
    `MetricTurnDurationMs`.
  - `harness_run.go:365-366,373-375`, unexported in package `scenarios`: `metricTurnJournalMs`,
    `metricTurnGCMs`, `metricGitPackedBytesPre`, `metricGitPackedBytesPost`, `metricGitGCRepackMs`.
  - `sim/workload.go:1652-1654`, package `sim` (the package of `sim_test.go`):
    `metricRecallQueryLatencyP50/P95/P99`.
- ARCHITECTURE `file-layout-internal-scenarios.md:28` (State-ownership map, "Cross-seam metric
  keys"): "`metric_keys.go` — the single const block. Harness writes them; sim reads them. … Keys
  owned entirely inside `sim/` are NOT mirrored here."
- Reference search for the five:
  `git grep -n -w -E 'metricTurnJournalMs|metricTurnGCMs|metricGitPackedBytesPre|metricGitPackedBytesPost|metricGitGCRepackMs'`
  → `harness_run.go:331,336,365,366,373,374,375,866,875,907`, no other file.
- `turn_gc_ms` cannot show which turns ran a pressure gc. The 1d baseline has non-zero samples of
  0.001–0.004 ms at turns where no check ran (52, 551, 558, 584, 603, 612, 830, 845, 861, 865, 876,
  880, 924, 948). Those samples are the timed cost of `MaybeGC`'s early return.
- A pressure gc is fixed by commit count and loose-object count, both deterministic
  (`internal/memops/fileadapter/fileadapter_recovery.go`):
  - `:272` `a.commitsSinceGCCheck++`, with `gcCheckEveryCommits = 64` at `:261`;
  - `:280` `if err != nil || n < gcLooseObjectThreshold {`, where `n` is the daily repository's
    loose-object count;
  - `:286` `_ = a.Consolidate(ctx, fmt.Sprintf("loose-objects=%d>=%d", n, gcLooseObjectThreshold))`.
  The comparator already compares the loose-object keys exactly (`final_git_loose_objects`,
  `daily_loose_object_count`), and P1's fidelity runs passed with them.
- Each consolidation writes one event-log line. `fileadapter_archive.go:182`:
  `fmt.Sprintf("reason=%s gc=%s", reason, gcStatus)` under category `consolidate`, action
  `sleep-cycle` (`:66`). The line form is `<time> consolidate.sleep-cycle reason=… gc=…`
  (`internal/eventlog/eventlog.go:48`: `line := fmt.Sprintf("%s %s.%s %s\n",`).
  - The day-off consolidation's reason is `sleep-cycle: day-off` (`harness_run.go:868`), so the
    pressure gc's lines are exactly those containing `consolidate.sleep-cycle reason=loose-objects=`.
  - The harness already folds every tailed line through `foldEventLines` (`harness_run.go:781`).
- Why the event log is the source:
  - The runtime's only per-turn gc field is `GCDuration` (`internal/turn/turn.go:499`), a
    wall-clock duration.
  - A per-turn "gc ran" flag would mean editing `internal/turn`, production code.
  - The event line already exists, carries no timing, and is folded by the harness already.
- The wall-clock content in committed git objects is the turn id
  (`internal/turn/turn.go:394`:
  `return "t" + strconv.Itoa(turnNumber) + "-" + strconv.FormatInt(clock.Profiling().UnixNano(), 10)`),
  carried in the `Mempro-Turn` trailer (`internal/autogit/reset.go:27`).
- `justfile:465-466` restates the skip rule: "Fails on any memory-state metric that differs from the
  recorded baseline;" / "only wall-clock keys and git storage byte sizes are skipped."
- `TestDiffBaselineKeys`:
  - `:1313` `"recall key differs"` takes the same path as `:1312` `"compared key differs"`.
  - `:1316-1330` use names outside the real key set: `"turn_ms"`, `"recall_latency_p50"`,
    `"git_pack_bytes"`.
- The incumbent search for an existing set of noise keys found none:
  `git grep -n -i -E 'wall-?clock (keys|metrics)|noise keys|timingKeys|wallClockKeys' -- internal` →
  only `sim_test.go:1286`, the comparator's own doc comment.

**Work:**
- R2: `TestSim` writes the baseline only when `t.Failed()` is false. When the run has failed, it
  logs that the write was skipped. No test is added, because only a failing `TestSim` run reaches
  the guard.
- R3, the key set. Replace `baselineSkipsKey`'s pattern with `baselineNoiseKeys`, a set of the 17
  keys above built from their constants.
  - Move the five `harness_run.go` constants into `metric_keys.go`'s const block, exported as
    `MetricTurnJournalMs`, `MetricTurnGCMs`, `MetricGitPackedBytesPreGC`,
    `MetricGitPackedBytesPostGC` and `MetricGCRepackMs`.
  - Update the five use sites in `harness_run.go` (:331, :336, :866, :875, :907). The key strings
    do not change.
  - `metricGitLooseObjects*` and `metricGitLooseObjectsFinal` stay where they are.
  - Reword the comments at `harness_run.go:356-363` and `:370-372` so that none calls the moved keys
    harness-local.
  - The three `metricRecallQueryLatency*` constants stay in `sim/workload.go`: they are sim-owned.
- R3, the comparison. A key in `baselineNoiseKeys` is left out of the comparison entirely: not its
  value, not its presence, not a histogram's sample count: `diffBaselineKeys` drops it while building
  its key list, before reading presence or value. Every other key is compared exactly, as now.
- R3, the pressure-gc count.
  - Add `MetricPressureGCRuns = "pressure_gc_runs"` to `metric_keys.go`.
  - `foldEventLines` adds 1 to that counter (`h.Metrics.Counter`) for each line containing
    `consolidate.sleep-cycle reason=loose-objects=`.
  - `newHarness` records it at 0, so the key is present in a run with no pressure gc.
  - The key is not in `baselineNoiseKeys`, so it is compared exactly.
- R4, comments.
  - The comment on `baselineNoiseKeys` gives two reasons its keys vary between runs. The `*_ms` and
    `recall_query_latency_*` keys are wall-clock timings. The git byte sizes vary because each turn
    id carries a wall-clock timestamp and is committed in the `Mempro-Turn` trailer. It does not use
    "run repository".
  - `checkMetricsBaseline`'s doc refers to `baselineNoiseKeys` instead of naming one kind of
    skipped key.
  - `justfile:465-470` becomes exactly:
    ```
    # Fails on any metric that differs from the recorded baseline, compared as
    # checkMetricsBaseline in internal/scenarios/sim/sim_test.go compares them.
    # Overrides go before the recipe name:
    #   just DURATION=1d sim-fidelity
    #
    # Re-run the mock sim and compare it against the committed baseline for DURATION.
    ```
- R5 and `TestDiffBaselineKeys`:
  - Delete `"recall key differs"` (`:1313`); `"compared key differs"` covers that path.
  - Rewrite every case that uses `turn_ms`, `recall_latency_p50`, `day_commit_bytes` or
    `git_pack_bytes` (`:1316-1330`) to use members of `baselineNoiseKeys`, through their constants.
  - `"skipped key present on one side only"` (`:1324`): its expected count stays 0.
  - `"each differing key counts once"` (`:1325-1330`): as written, its `turn_ms` is no longer
    skipped, so it would count 4. With `turn_ms` replaced by a set member present on both sides, it
    keeps its expected 3.
  - Add a case with a key that matches the old pattern, is not in the set
    (`recall_latency_turns`), and differs. It must count 1. The defect it fails on is a skip rule
    that drops an unlisted key because of its name.
- Re-record both baselines: the new counter changes what they hold.

**Stop and report, not fix:**
- A re-recorded baseline that differs from the committed one in anything other than the new
  `pressure_gc_runs` counter. This package changes no memory behavior, so any other differing key is
  a finding. Check by comparing a run against a copy of the committed baseline:
  `git show d46ea67:internal/scenarios/testdata/baselines/sim-<D>.json > .devpro-temp/sim-<D>-head.json`,
  then `just DURATION=<D> SIM_BASELINE="$PWD/.devpro-temp/sim-<D>-head.json" sim-fidelity`. It must
  fail with exactly one `baseline differs:` log line, for `counter "pressure_gc_runs"` present in the
  run only, and `baseline-check: 1 key(s) differ from` the copy's path. No other test failure
  appears in the output.
- A `sim-fidelity` run that reports any difference against the freshly recorded baselines. That is a
  finding about the harness's determinism.

**Done-line** (once, at the end, in this order; background any step over a few minutes):
1. `just DURATION=1d sim-baseline` (~62 s).
2. `just DURATION=1w sim-baseline` (~645 s).
3. The committed-baseline comparison in "Stop and report", run for `<D>` = `1d` (~62 s) and `1w`
   (~645 s), fails exactly as that bullet requires.
4. `just DURATION=1d sim-fidelity` (~62 s).
5. `just DURATION=1w sim-fidelity` (~645 s).
6. `just test` (at least 1509 s: the sim package misses the cache).

### P5 — Rename damage: a vacuous test case and three stale leaf paths

**Lifetime:** persistent. **Rating:** mechanical. **Findings:** R6, R7.

**Precondition:** P6 has landed (`just --list | grep docs-check-links` prints the recipe).

**Scope:**
- `internal/autogit/reset_test.go:162`
- File moves under `PROJECT_DOCS/` (listed below); no link text changes.

**Facts:**
- `reset_test.go:162`: `{"prefix-not-line", "notmempro-Turn: t9\n", ""},`. Before the rename it read
  `"notPersonant-Turn: t9\n"`
  (`git show 2d7abde~1:internal/autogit/reset_test.go | grep -n prefix-not-line` → `162:`).
  `TurnTrailerKey = "Mempro-Turn"` (`internal/autogit/reset.go:27`).
- The file names are the stale side; every link already uses the `mempro` form.
  `git ls-files | grep -i personant` →
  - `PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/thread-registry-record-spine-jsonl/constraints-enforced-by-personant-verify.md`
  - `PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-personant-init/index.md`
  - `PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-personant-init/opencode-settings.md`
  - `PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-personant-settings-config-personant-config-toml.md`
- Reference search:
  `git grep -n -o -E '[a-z0-9./-]*(personant|mempro)-(verify|init|settings-config-(personant|mempro)-config-toml)[a-z0-9./-]*' -- . ':!ACTIVE_PLAN*'`
  → 13 links, all in the `mempro` form: `ARCHITECTURE/entry-point.md:41`,
  `thread-registry-record-spine-jsonl/index.md:33`, `SPEC/entry-point.md:126,127,130`,
  `outside-the-store-directory.md:3`, `3.4-recall-matching/index.md:47`,
  `4.1-cli-command-surface.md:5`, `8-bootstrap-and-lifecycle/index.md:5`,
  `8.1-first-run-scaffolding-personant-init/index.md:5`,
  `8.2-configuration-sources-and-precedence/index.md:3,5,10`.
  No code or non-document file references either name.
- `.claude/skills/devpro/tools/devpro.sh check-links PROJECT_DOCS` → "links checked: 787, broken: 13",
  exit 1. The 13 broken links are exactly the links above.

**Work:**
- `reset_test.go:162`: `"notmempro-Turn: t9\n"` → `"notMempro-Turn: t9\n"`. With that string the
  case fails on a `ParseTurnTrailer` that matches the key anywhere in a line (substring or suffix)
  instead of only at the start of the line.
- Move with `git mv`:
  - `…/constraints-enforced-by-personant-verify.md` → `…/constraints-enforced-by-mempro-verify.md`
  - directory `…/8.1-first-run-scaffolding-personant-init/` → `…/8.1-first-run-scaffolding-mempro-init/`
  - `…/8.2.2-personant-settings-config-personant-config-toml.md` →
    `…/8.2.2-mempro-settings-config-mempro-config-toml.md`
- Commit by path: `git commit -- internal/autogit/reset_test.go` plus the four old and four new
  paths.

**Done-line** (once, at the end):
- `just docs-check-links` passes (exit 0, "broken: 0"; seconds).
- `just test` passes. Its cost depends on the test cache. It takes at least 1509 s
  (`justfile:45`) if `internal/scenarios/sim` misses the cache; that package's sources do not
  change here.

### P6 — Sim baseline recipes share one body; roadmap-check guard; docs link check

**Lifetime:** persistent. **Rating:** mechanical. **Findings:** R8, R9 (the guard only).

**Precondition:** P4 has landed (both edit `justfile`).

**Scope:** `justfile`: `sim-baseline`, `sim-fidelity` and their comments (lines 453-474 at
`5466211`; P4 has since edited the `sim-fidelity` comment); `roadmap-check` (line 539); a new
recipe `docs-check-links`.

**Facts:**
- The two recipes repeat one `go test` line and differ only in the last flag (`justfile:461-463`,
  `:472-474`: `-sim.baseline-write={{ SIM_BASELINE }}` vs `-sim.baseline-check={{ SIM_BASELINE }}`).
  `SIM_BASELINE` is an absolute path, interpolated unquoted (`justfile:426`:
  `SIM_BASELINE := justfile_directory() + "/internal/scenarios/testdata/baselines/sim-" + DURATION + ".json"`).
- The existing pattern for a shared private body: `justfile:192` `_test-body count=GOTESTCOUNT: …`,
  `:202` `test: _test-body`, `:207` `test-nocache: (_test-body "--count=1")`.
- `justfile:455` gives a path relative to nothing:
  "SIM_BASELINE (testdata/baselines/sim-<DURATION>.json)".
- `justfile:539`:
  ``@[[ -f '{{ ROADMAP_FILE }}' ]] || { echo "roadmap-check: no such file: {{ ROADMAP_FILE }}" >&2; exit 1; }``.
  The justfile sets no shell (`grep -n '^set ' justfile` → nothing), so the line runs under `sh`.
  The next line, `:540`, calls the wrapper with the file:
  `{{ quote(justfile_directory() / ".opencode/plugins/devpro/tools/devpro.sh") }} check-roadmap '{{ ROADMAP_FILE }}'`.
  The wrapper refuses a missing file itself:
  `.opencode/plugins/devpro/tools/devpro.sh check-roadmap .devpro-temp/no-such-roadmap.md` →
  "devpro: error: no such roadmap file: .devpro-temp/no-such-roadmap.md (name a roadmap's markdown file)",
  exit 2. The wrapper path stays: it is the only call that carries the `ROADMAP_FILE` override.
- No recipe checks `PROJECT_DOCS/` links (`grep -n -i link justfile` → comment lines 63, 243, 259).
  The wrapper has the verb: `.claude/skills/devpro/tools/devpro.sh check-links PROJECT_DOCS` →
  "links checked: 787, broken: 13", exit 1. The installed snippet `runner-snippets/devpro.just` is
  generated by devpro ("do not edit here"), so the recipe goes in the project justfile.

**Work:**
- Insert, between the end of `sim`'s body and the blank line before `sim-baseline`'s comment block
  (`justfile:451-453` at `5466211`), exactly:
  ```
  # Shared body for sim-baseline and sim-fidelity: one test line, so the two cannot drift.
  _sim-baseline-run mode: build recall-madlibs
      {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run '^TestSim$' -count=1 -v -timeout 0 \
        -sim.duration={{ DURATION }} -sim.live-embedding=false -sim.live-inference=false \
        -sim.baseline-{{ mode }}={{ quote(SIM_BASELINE) }}
  ```
  with one blank line before and after it.
- Replace `sim-baseline`'s recipe line and body with `sim-baseline: (_sim-baseline-run "write")`.
  Its comment block becomes exactly:
  ```
  # Runs TestSim alone, live toggles off, and writes its metrics blob to
  # SIM_BASELINE (internal/scenarios/testdata/baselines/sim-<DURATION>.json).
  # Overrides go before the recipe name:
  #   just DURATION=1d sim-baseline
  #
  # Record the mock-sim metrics blob as the committed baseline for DURATION.
  ```
- Replace `sim-fidelity`'s recipe line and body with `sim-fidelity: (_sim-baseline-run "check")`.
  Its comment block stays exactly as P4 left it.
- Delete the `[[ -f … ]]` line of `roadmap-check` (`justfile:539`). Nothing else in that recipe
  changes.
- Insert, between the end of `roadmap-check`'s `awk` body and the `import?` line, with one blank line
  on each side, exactly:
  ```
  # Check that every relative link in PROJECT_DOCS/ resolves.
  docs-check-links:
      {{ quote(justfile_directory() / ".opencode/plugins/devpro/tools/devpro.sh") }} check-links PROJECT_DOCS
  ```

**Done-line** (once, at the end):
- `just DURATION=1d sim-fidelity` passes (~62 s).
- `just --dry-run DURATION=1d sim-baseline` prints the `go test` line ending in
  `-sim.baseline-write=` and the quoted path to `sim-1d.json`. A real run would rewrite the committed
  baseline's timestamp lines, so the check is a dry run.
- `just roadmap-check` passes (seconds).
- `just ROADMAP_FILE=.devpro-temp/no-such-roadmap.md roadmap-check` exits non-zero and prints the
  wrapper's "no such roadmap file" error (seconds).
- `just docs-check-links` exits non-zero and its output ends "links checked: 787, broken: 13"
  (seconds). These are the 13 links P5 fixes; this is the package's one named breakage.

### P7 — Project documents: the prototype leaf, one statement of the comparator, the SPEC Open; the turn_gc_ms comments

**Lifetime:** persistent. **Rating:** expert. **Findings:** R10, R11, R12, R13.

**Precondition:** P5 has landed (`just docs-check-links` passes).

**Scope:**
- `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/opencode-in-loop-harness.md`
- `PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md`
- `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md`
- `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/file-layout-internal-scenarios.md`
- `PROJECT_DOCS/SPEC/9-measurement-and-validation-regime/9.1-the-four-month-simulation-the-v0-5-0-acceptance-criterion/the-acceptance-ladder.md`
- `internal/scenarios/harness_run.go` (one comment)
- `internal/scenarios/metric_keys.go` (one comment)
- `internal/turn/turn.go` (one comment)

**Facts:**
- `git grep -n 'build branch' -- PROJECT_DOCS` → `tense.md:6,10`, `opencode-in-loop-harness.md:21,44`,
  `acceptance-run-mechanics.md:7`. No document defines the term.
- Four places state that the comparator exists: `tense.md:10`, `opencode-in-loop-harness.md:21-22`
  and `:43-44`, and `acceptance-run-mechanics.md:7-10`.
- `opencode-in-loop-harness.md` marks the prototype's content only in places: line 3 ("The
  prototype extends the existing harness"), line 16 ("In the prototype") and lines 42-44. Its `oc_*`
  keys (lines 35-38: "among the `oc_*` keys in `metric_keys.go`") are not in this repository's code:
  `git grep -n 'oc_missed_deltas' -- internal` → nothing.
- `acceptance-run-mechanics.md:8`: "committed baselines under `testdata/baselines/sim-<DURATION>.json`".
  The files are `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json`. Line 10 ends
  "; it takes no executor)".
- `file-layout-internal-scenarios.md:15`: "| `sim/sim_test.go`, `sim/sim_rung_test.go` | `TestSim` (entry
  point of the acceptance ladder, SPEC §9.1) and span-by-span regression guards. |"
- `opencode-in-loop-harness.md:46`: "**Open:** whether the §9.1 acceptance criterion needs an
  opencode-in-loop run configuration." SPEC has no copy:
  `git grep -n -i -E 'opencode-in-loop|opencode in the loop' -- PROJECT_DOCS/SPEC` → nothing.
- An existing `Open:` line that cites a ROADMAP item:
  `8.2.1-model-access-through-the-host.md:7`: "**Open:** A12a — how embeddings are requested through
  opencode."
- `the-acceptance-ladder.md` ends with the paragraph that opens "**Long-span symbolic precision is a
  corpus-saturation floor, not a regression.**" (lines 10-13).

**Work:** each item states what the edited text must leave true. The wording is the leaf's own
voice; the `turn_gc_ms` comments item alone gives exact wording. "Tree" means a diced document tree in this project, so do not use it for the code.
- R11, the comparator is stated once, in `acceptance-run-mechanics.md`.
  - That leaf states the comparator in present tense, as part of this repository's code. It names
    no branch and drops "it takes no executor".
  - Its baseline path is `internal/scenarios/testdata/baselines/sim-<DURATION>.json`.
  - `tense.md:10` drops the comparator sentence and keeps "rebuilding the prototype's turn phases,
    service and plugin is ROADMAP A3 and A5".
  - `tense.md:6` states that the prototype is on `probe-path` and not in the code these documents
    describe. It does not use the term "build branch".
- R10, the prototype leaf.
  - `opencode-in-loop-harness.md` opens with one sentence: the whole leaf, its `oc_*` metric keys
    included, describes the prototype's harness on `probe-path`.
  - The per-bullet prototype marks ("In the prototype", "the prototype's") go, and so does the
    closing paragraph (lines 42-44).
  - The Turn executor bullet's last sentence (lines 21-22) is replaced by a citation of
    "Acceptance-run mechanics".
- R13, the Open line moves to SPEC.
  - `the-acceptance-ladder.md` gains a new last paragraph, after the corpus-saturation paragraph:
    `**Open:** A4 — whether the ladder needs a rung with opencode in the loop.`
  - `opencode-in-loop-harness.md:46` is replaced by a link citing
    `the-acceptance-ladder.md` (SPEC §9.1 "The acceptance ladder") for that question.
  - SPEC gains no other text.
- R12, the file-layout row. The `sim/sim_test.go` row lists the file's baseline flags
  (`-sim.baseline-write`, `-sim.baseline-check`) among its contents and cites "Acceptance-run
  mechanics". It does not describe the comparator.
- The `turn_gc_ms` comments. `MaybeGC` runs every turn and is timed with the real clock
  (`internal/turn/turn.go`: `gcStart := clock.Profiling()` / `state.Ops.MaybeGC(ctx)` /
  `gcDur := clock.Since(gcStart)`), so `GCDuration` is never zero. The harness records
  `float64(info.GCDuration.Microseconds())/1000.0`, which truncates to whole microseconds: of the
  1015 `turn_gc_ms` samples in `internal/scenarios/testdata/baselines/sim-1d.json`, 979 are `0`,
  21 are 0.001–0.004 and 15 are repack spikes (5.277 and up). Replace exactly these sentences,
  leaving the rest of each comment unchanged (each quoted sentence crosses a comment line break):
  - `internal/turn/turn.go`, the comment above `type TurnInfo struct`: "It is zero on the common
    turn where the throttled check does not fire." becomes "On the common turn the throttled
    check returns early and it is a few microseconds or less."
  - `internal/scenarios/harness_run.go`, the comment above
    `h.Metrics.Record(MetricTurnGCMs, …)`: "Zero on turns where the throttled check does not fire;
    a spike marks a turn that carried a repack." becomes "Zero or a few microseconds on turns where
    the throttled check returns early, since the sample truncates to whole microseconds; a spike
    marks a turn that carried a repack."
  - `internal/scenarios/metric_keys.go`, the comment above `MetricTurnJournalMs`: "timed outside
    turn_commit_ms, non-zero even on turns where the check returns early." becomes "timed outside
    turn_commit_ms; a sample is zero or a few microseconds on turns where the check returns early."

**Done-line** (once, at the end; seconds):
- `just build` passes.
- `git grep -n -E 'does not fire|non-zero even on turns' -- internal/turn/turn.go internal/scenarios/harness_run.go internal/scenarios/metric_keys.go`
  prints nothing.
- `just docs-check-links` passes (exit 0, "broken: 0").
- `git grep -n 'build branch' -- PROJECT_DOCS` prints nothing.
- `git grep -n -i 'opencode in the loop' -- PROJECT_DOCS/SPEC` prints only the new line in
  `the-acceptance-ladder.md`.

### P8 — ROADMAP: A12a on unmodified opencode, A4's yes branch, the U5 citations

**Lifetime:** persistent. **Rating:** expert. **Findings:** R1, R14, R15.

**Precondition:** P7 has landed
(`git grep -n 'Open:\*\* A4' -- PROJECT_DOCS/SPEC` prints the line in `the-acceptance-ladder.md`).

**Scope:** `ROADMAP.md`: tickets A4, A12, A12a and B10 only.

**Facts:**
- `ROADMAP.md:173-174`: "A local opencode build adding `experimental.generate.embed` is the route until
  upstream adopts one (opencode issue #62794)." SPEC `1-operating-model/index.md:3`: "mempro runs
  under unmodified opencode as a plugin plus the **memory service**".
- `ROADMAP.md:78-79`: "a yes adds a rung to the ladder, brings `model.MockServer`
  (`probe-path:internal/model/mockserver.go`) to the build branch and describes it in SPEC §9.2."
- An opencode-in-loop rung uses three prototype pieces: `model.MockServer`, the opencode driver and the
  `opencode` executor. `git show 5466211:PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/opencode-in-loop-harness.md`,
  lines 42-43 (P7 removes them): "`model.MockServer` (the mock served as an OpenAI-compatible
  endpoint), the opencode driver and the `opencode` executor are the prototype's, on `probe-path`."
- The plan's Kickoff decision says that a yes on A4 brings `model.MockServer` back. A5
  (`ROADMAP.md:94-96`) says `internal/scenarios/opencode/*` on `probe-path` "is reference only, not
  ported".
- `grep -n 'U5' ROADMAP.md` → `:171`, `:267`. `grep -n '^### U[0-9]' ROADMAP.md` → U3, U7, U9, U10,
  U11; there is no U5. U5 was decided in `7e8ed46` ("U5 decided (Personant has no inference path or
  provider config of its own; everything goes through opencode)"). SPEC §8.2.1 states the decision:
  "The memory service never calls a model. … mempro holds no endpoint, provider configuration or API
  key."
- Two lines restate SPEC §8.2.2 ("The reference names one of opencode's providers and a model it
  serves."): `ROADMAP.md:164` ("whose `[embedding] model` is an opencode model ref (A12a)") and
  `:175` ("`[embedding] model` names an opencode model ref").

**Work:** each item states what the edited text must leave true. The wording is the ticket's own.
- R1; SPEC and ARCHITECTURE are not changed. A12a says that a local opencode build adding
  `experimental.generate.embed` is a prototyping environment for measuring embedding, not a route
  mempro runs on. Embedding in mempro waits on an upstream opencode route (opencode issue #62794).
- R14, A4's yes branch:
  - The yes adds the rung to the SPEC §9.1 ladder and settles the `Open:` A4 line there.
  - The mock model endpoint is brought back from `probe-path:internal/model/mockserver.go`.
  - The opencode driver and the `opencode` executor are rebuilt; `probe-path:internal/scenarios/opencode/`
    is reference only, not ported (A5's wording).
  - SPEC §9.2 gains the outcome, stated without a Go identifier: the mock is also reachable as a model
    endpoint the host calls.
  - The phrase "the build branch" goes.
- R15:
  - `:171` and `:267` cite SPEC §8.2.1 in place of **U5**.
  - A12 refers to the `config.toml` template as SPEC §8.2.2 states it, and no longer restates what
    `[embedding] model` names.
  - A12a drops its sentence on what `[embedding] model` names and keeps "no mempro-side endpoint
    configuration".

**Done-line** (once, at the end): `just roadmap-check` and `just devpro-check-roadmap` pass (seconds).
