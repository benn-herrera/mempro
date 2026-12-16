# Post-plan review – Carry the baseline comparator to the build branch

Reviewed change: `git diff 361e823..d46ea67` (P1, `d46ea67`, and the test-data repair `d93a550`), plus
ROADMAP tickets A12 and A12a as they stand at `d46ea67`. Reviewers: `devpro:go-coder`,
`devpro:shell-dsl-coder`, `devpro:architect`, `devpro:prompt-engineer`. Findings are grouped by root
cause; each group names its sites.

## Needs the owner's decision

### R1. ROADMAP A12a contradicts the "unmodified opencode" rule
`ROADMAP.md:173-174` makes a local opencode build adding `experimental.generate.embed` the embedding
route. `PROJECT_DOCS/SPEC/1-operating-model/index.md:3` ("mempro runs under unmodified opencode as a
plugin plus the **memory service**") and `PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md:14` state
the opposite, and A12a does not say it departs from them. Two resolutions, which change different
documents:
- A12a states the departure: embedding runs on a modified opencode build until upstream offers a
  route; everything else runs on unmodified opencode.
- SPEC §1 gains an **Open:** line that embedding needs an opencode route released opencode lacks.

Severity: defect.

## Comparator correctness (`internal/scenarios/sim/sim_test.go`)

### R2. A failed run overwrites the committed baseline
`sim_test.go:326-328` calls `writeMetricsBaseline` after `runSimRung` regardless of whether the run's
gates reported `t.Errorf`. `just sim-baseline` on a regressed tree records the regressed numbers over
the committed file. Fix: skip the write when `t.Failed()`. Severity: risk.

### R3. The skip rule is a name pattern, and it drops whole histograms
`baselineSkipsKey` (`sim_test.go:1248-1251`) skips by suffix and substring (`_ms`, `latency`,
`git_*_bytes`) and spells `"day_commit_bytes"` as a literal instead of the `MetricDayCommitBytes`
constant (`internal/scenarios/metric_keys.go:43`), which the State-ownership map in
`file-layout-internal-scenarios.md:28` requires. Every key it skips today is timing or git-size
noise (go-coder and architect each enumerated them against both baselines), but:
- a future key that matches a pattern is skipped silently;
- a skipped histogram is dropped whole, sample count included; `turn_gc_ms` is the only record of
  which turns ran a pressure gc, so a change to when `MaybeGC` runs would pass.

Fix: an explicit key set built from the metric-key constants; for skipped histograms compare length,
and for `turn_gc_ms` the zero/non-zero pattern. Severity: risk.

### R4. Comments that misstate or restate
- `sim_test.go:1246-1247`: the wall-clock content in git objects is the turn id carried in the
  `Mempro-Turn` trailer (`internal/turn/turn.go:394`), not "timing telemetry" in a "run repository".
- The `checkMetricsBaseline` doc names only the wall-clock skip, not the git byte-size one.
- `justfile:465-466` restates the skip list and goes stale with R3's change.

Severity: nit.

### R5. Test case duplication
In `TestDiffBaselineKeys`, the `recall key differs` case duplicates `compared key differs`.
Severity: nit.

## Test data damaged by the personant→mempro rename

### R6. `TestParseTurnTrailer` `prefix-not-line` can no longer fail
`internal/autogit/reset_test.go:162` reads `"notmempro-Turn: t9\n"`. Before the rename commits
(`2d7abde`, `b5fa221`) it was `notPersonant-Turn`; with a lowercase `m` it cannot match
`TurnTrailerKey = "Mempro-Turn"` under any parser, so the case passes vacuously. `d93a550` repaired
the two cases that failed and missed this one, which passed. Fix: `notMempro-Turn`. Severity: defect.

### R7. SPEC contents link to §8.2.2 does not resolve
`PROJECT_DOCS/SPEC/entry-point.md:130` links
`8.2.2-mempro-settings-config-mempro-config-toml.md`; the file is
`8.2.2-personant-settings-config-personant-config-toml.md`. Outside the reviewed diff. Severity:
defect.

## Recipes (`justfile`)

### R8. `sim-baseline` and `sim-fidelity` duplicate their test line, unquoted
`justfile:460-474`: the two recipes repeat the same `go test` invocation, which must stay identical
for the comparison to mean anything; the justfile's `_test-body` is the existing pattern for a
shared private recipe. `SIM_BASELINE` (`justfile:426`) is an absolute path interpolated unquoted at
`:463` and `:473`; a checkout path with a space splits the argument. Fix: one private recipe taking
the baseline flag, and `quote(SIM_BASELINE)`. Severity: risk.

### R9. `roadmap-check` names the devpro wrapper path literally
`justfile:540` calls `.opencode/plugins/devpro/tools/devpro.sh`, a path the devpro installer moves
(it has moved once) and that is git-ignored (`.gitignore:23`). The optional import at `justfile:550`
already depends on the same directory, so this adds no new dependency; the snippet's
`devpro-check-roadmap` takes no file argument, so it cannot replace the call while the
`ROADMAP_FILE` override is kept. The `[[ -f ]]` guard at `justfile:539` repeats the wrapper's own
missing-file error and uses `[[` under `sh`. Severity: risk (path), nit (guard).

## Project documents

### R10. `opencode-in-loop-harness.md` reads as describing this branch
The leaf's bullets are in present tense, and only the Turn executor bullet (line 16) and the closing
paragraph (lines 42-44) mark content as the prototype's. Its `oc_*` metric keys (lines 35-38) are not
on this branch (`git grep` finds them only at `probe-path:internal/scenarios/metric_keys.go`), nor
is `model.MockServer` (Mock model endpoint, Isolation, Workload split, Determinism, lines 23-34).
Fix: one sentence at the leaf's top stating it describes the prototype on `probe-path`, then drop the
per-bullet marks. Severity: defect (`oc_*` keys), risk (other bullets).

### R11. "The comparator is on the build branch" is stated four times
`plugin-route/tense.md:10`, `opencode-in-loop-harness.md:21-22` and `:43-44`, and
`acceptance-run-mechanics.md:7-10`. Keep it in `acceptance-run-mechanics.md` and cite it elsewhere.
No document says which branch "the build branch" is. Severity: risk.

### R12. `acceptance-run-mechanics.md` details
- Line 8 gives `testdata/baselines/sim-<DURATION>.json`; the files are under
  `internal/scenarios/testdata/baselines/`.
- Line 10's "it takes no executor" means something only to a reader who knows the prototype had one.
- The file-layout table's `sim_test.go` row does not mention the comparator.

Severity: nit.

### R13. Acceptance question for opencode-in-loop has no SPEC home
With the SPEC §9.2 **Open:** line removed, the only **Open:** for whether an opencode-in-loop rung
joins acceptance is `opencode-in-loop-harness.md:46`, an ARCHITECTURE leaf; the question belongs in
SPEC §9.1's acceptance ladder. Severity: risk.

## ROADMAP

### R14. A4's "yes" branch is incomplete and puts a Go type into SPEC
`ROADMAP.md:78-79` brings over only `model.MockServer`, but an opencode-in-loop rung also needs the
driver and the `opencode` executor; "describes it in SPEC §9.2" invites a Go type name into a
language-neutral SPEC. Severity: risk.

### R15. A12a and the pending-decisions list
- `ROADMAP.md:171` and `:267` cite **U5**; no U5 ticket exists. Severity: defect.
- A12 and A12a both restate SPEC §8.2.2 on what `[embedding] model` names. Severity: nit.

## Noted, not findings against this change
- The mock baselines carry no main-path recall-fidelity samples (`recall_fidelity_measured_steps`,
  `recall_fidelity_precision`/`recall` absent), so drift on that path is invisible to the comparator.
- `recall_index_flush_calls` is 208 in both the 1d and 1w baselines.
- Float gauges compare exactly, so baselines match only on the architecture that recorded them
  (arm64 fuses multiply-add, amd64 does not).
- Each re-record rewrites the baseline files' timestamp lines.
- `justfile:440-443` documents `just sim LIVE_EMBEDDING=true`, a form just rejects.
- `1w` and `168h` key different baseline files for the same span; the miss fails loudly.
