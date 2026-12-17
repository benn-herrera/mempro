# ACTIVE PLAN – First runnable demo: mempro composes every request under unmodified opencode

Built from the active design, [`ACTIVE_DESIGN/entry-point.md`](ACTIVE_DESIGN/entry-point.md). The
plan lands the phase split, the memory service, the plugin with the install it needs, recall at
every request composition, and the README steps to run the demo. Packages cite design entries by
their leaves. A package that implements an entry under SPEC delta or ARCHITECTURE delta applies
it to its target verbatim, rebasing only its relative links, as the development skill's *Design*
section states.

## Kickoff decisions

- **Order.** P1 → P3 → P4 → P5 → P6 → P7, one at a time: they share one build. P2 needs the user
  and may run at any point before P3. Nothing runs concurrently with a package that builds.
- **Lifetimes.** Every package that changes code, the harness or the README ships, so the plan ends
  with the post-plan review (P7) and its burndown. P2 is transient: its capture stays in
  `.devpro-temp/`, and P3 commits the fixtures with the test that reads them.
- **Version.** The semver PATCH goes up once for this plan, in the plan's closing package
  (CONVENTIONS "Versioning and acceptance"): the last package of the plan that lands work. When P8
  drafts burndown items, it names the last of them as the one that carries the bump. When P8
  drafts none, the bump goes in a commit of P8's own, before the plan lands. The bump is
  `internal/version/version.go:29` `const Substrate = "0.2.8"` → `"0.2.9"`.
- **Baselines.** P1 must pass `just DURATION=1d sim-fidelity` against the committed baselines
  unchanged; that run is the evidence ARCHITECTURE "Invariant for the production phase split" asks
  for. P5 changes in-process recall on purpose and re-records both committed baselines,
  `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json`. The 1w baseline is kept:
  a stale one would fail the next 1w fidelity check for a reason unrelated to the change being
  checked.
- **Retire after replacement.** P1 re-expresses `RunWithInfo` on the phases in place and keeps no
  old body. The evidence is P1's done-line `sim-fidelity` run against the unchanged baselines. No
  other package retires a mechanism: turn-close recall stays, and P5 adds per-request recall beside
  it.
- **ROADMAP.** P1 removes ticket A3 (its work lands there). P4 removes A5 and trims A12 to what is
  left: the `config.toml` template, the `search`, `deps` and `log` verbs, and editing an opencode
  config that holds comments. B16, B17 and B18 are already in `ROADMAP.md`.
- **The status table.** No dispatched agent edits `ACTIVE_PLAN_STATUS.md`, whatever its dispatch;
  every brief says so.
- **Scratch.** Every throwaway file goes in `.devpro-temp/`.

## Gate costs

- **`just test`** (the checkpoint gate: fmt-check, go vet, and go test over every package except
  `internal/scenarios/sim`): measured at 257 s at `7fbf502`, with the test cache partly warm. A
  change to `internal/turn` reruns every package that imports it, so expect about that figure.
- **`just DURATION=1d sim-fidelity`**: 58.90 s, measured at `a3e614c`. A 1d `sim-baseline` runs
  the same test line.
- **`just DURATION=1w sim-baseline`**: 635.73 s, measured at `d46ea67`; 1w `sim-fidelity` took
  631.0 s there. Run it in the background; the shell tool's foreground limit is 10 minutes.
- **`just devpro-check-design-deltas-applied`**, **`just devpro-check-roadmap`**,
  **`just roadmap-check`**, **`just docs-check-links`**: under 1 s each
  (`devpro.sh check-design` measured at 0.06 s).

Verification is proportionate to the edit. The default check is reading the file. A test runs
only where the edit's correctness is genuinely in doubt, and then it is the smallest test that
could fail. The done-line battery runs once, at the package's end.

## P1 — Phase split of the in-process turn

**Lifetime:** shipped. **Rating:** expert.

**Implements:** [Code delta: Invariant for the production phase split](ACTIVE_DESIGN/code-delta/invariant-for-the-production-phase-split.md).
The phase table it builds is described by
[Hook-driven turn phases](ACTIVE_DESIGN/architecture-delta/hook-driven-turn-phases.md), which P5
applies once recall makes all of it true. Read that leaf for the phase boundaries, but do not apply
it here.

**Scope:**
- `internal/turn/turn.go`. New phase code may live in a new file in `internal/turn/`.
- New test in `internal/turn/`.
- `ROADMAP.md`: remove ticket A3. In ticket A4, delete "Decide when A3 lands."
  (`grep -n 'Decide when A3 lands' ROADMAP.md` → `78`).
- Not edited: `PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md:10` still cites "ROADMAP A3 and A5"
  from P1 until P4. P4's Tense entry replaces that sentence, and that entry's "As it stands"
  passage quotes the citation verbatim. Editing it in P1 would make P4's pair drift.

**Facts:**
- `git grep -n -E 'func (BeginTurn|ComposeRequest|IngestToolResult|IngestModelResponse|CloseTurn|AbortTurn)\b' -- '*.go'`
  → no output. No phase exists on this branch. The prototype's phases are reference only:
  `git show probe-path:internal/turn/probe_phases.go`. Never check out `probe-path`.
- `git grep -l 'RunWithInfo(' -- '*.go'` → `internal/scenarios/crash_matrix_test.go`,
  `internal/scenarios/harness_run.go`, `internal/turn/budget_acceptance_test.go`,
  `ceiling_test.go`, `pipeline_test.go`, `rollback_test.go`, `runinfo_test.go`,
  `telemetry_event_test.go`, `turn.go`. `Run`, `RunWithDeltas` and `RunWithInfo` keep their
  signatures, so none of these files changes.
- `git grep -n 'state\.Client' -- 'internal/turn/*.go' ':!*_test.go'` → `turn.go:580` (the nil
  check) and `turn.go:802` (`ConsultStream`). Both stay in `RunWithInfo`; no phase reads
  `State.Client`.
- The step order of an in-process turn is `turn.go:576-1133`. Every write and event-log line keeps
  its order. In particular, the `model.inference-telemetry` line (`turn.go:996-999`) stays between
  the ceiling check (`:975-986`) and the `system.empty-response` line (`:1007-1014`).

**Tests:**
- Pinning the behaviour that must not change: the `internal/turn` tests and
  `just DURATION=1d sim-fidelity` against `internal/scenarios/testdata/baselines/sim-1d.json`. A
  test that fails is a finding; do not edit it to pass.
- Add one test that drives `BeginTurn`, `ComposeRequest`, `IngestModelResponse` and `CloseTurn` on
  a `State` whose `Client` is nil. The defect it fails on: a phase that reads `State.Client`, which
  would panic in the memory service, where no client exists.

**Done-line:** `just test`, then `just DURATION=1d sim-fidelity` (must pass against the unchanged
baselines), then `just devpro-check-roadmap` and `just roadmap-check`. Cost about 316 s
(257 + 59).

## P2 — Hook-input capture from opencode v2.5.1

**Lifetime:** transient. **Rating:** expert.

**Purpose:** P3's decoding test reads hook inputs captured from opencode v2.5.1 and never
hand-authored ([Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md),
composition bullet).

**Scope:** `.devpro-temp/oc-capture/` only, never committed. It holds the capture plugin, a
throwaway project directory with its `opencode.json`, and the captured JSON files, one per hook
call. P3 copies the files into `internal/opencodehook/testdata/opencode-v2.5.1/` and commits them
with its decoding test.

**Facts:**
- opencode's CLI runs headless: `opencode run [message]` with `--model provider/model`
  (`../opencode/packages/cli/src/commands/commands.ts:420-470`, v2.5.1).
- A config entry may name a plugin by absolute path
  (`../opencode/packages/core/src/plugin/module.ts:79`).
- A project's `opencode.json` is one config source among the global and project ones opencode
  layers (`../opencode/packages/core/src/config/discovery.ts:15`: "Eligible sources in priority
  order"; the `Sources` interface lists `global` and `project`), so the user's provider settings
  still apply.
- `command -v opencode` for `agent-user` → only an alias that prints "use au and then opencode."
  The agent cannot run opencode; the user runs the one capture command.

**Work:**
- Write a capture plugin that registers `session.prompt`, `session.context` and
  `tool.execute.after`, and writes each hook input whole, unmodified, as one JSON file in a
  directory under `.devpro-temp/oc-capture/`. It changes no hook input.
- Write a throwaway project with a small `notes.txt`, a trivial `AGENTS.md`, and an
  `opencode.json` that names the plugin by absolute path.
- Stop after preparing. Return the capture directory's absolute path and the exact command to run
  from it:
  `opencode run --model <provider/model> "Read notes.txt, then use the edit tool to append the line done to it."`
  The session relays both to the user.
- After the user reports the run, the session resumes this same agent, which checks the capture.
  **Success:** the capture directory holds at least one `session.prompt` file, at least two
  `session.context` files, and a `tool.execute.after` file for a `read` and one for an `edit`;
  `notes.txt` ends with the line `done`.
- Check the captured files for secrets and personal data. The `<env>` block carries paths under
  the throwaway directory; a key or token must not reach P3's commit.

**Needs from the user:**
1. Readability check. With their own credentials (`au`), create any file in the capture
   directory. The agent then confirms it can read it (`command ls -l <file>`) before the real run.
   If it cannot, stop and report: the capture written under the user's credentials would be
   unreadable to the agent.
2. One run of the command above with their own opencode credentials (`au`), granting the edit if
   opencode asks.

**Done-line:** none. The package is transient, commits nothing, and is checked by its success
observation; P3's decoding test checks the files' fitness.

## P3 — The memory service and `mempro serve`

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P1 has landed (`git grep -n 'func BeginTurn' -- internal/turn` shows the
function), and P2's success observation holds: the capture files are in
`.devpro-temp/oc-capture/`.

**Builds the behaviour of** these entries (P4 applies their text; do not edit their targets):
- [SPEC §3.0.4](ACTIVE_DESIGN/spec-delta/3-0-4-turn-boundaries-and-per-turn-engagement-coalescing.md)
- [§4.1](ACTIVE_DESIGN/spec-delta/4-1-cli-command-surface.md)
- [§8.2.3](ACTIVE_DESIGN/spec-delta/8-2-3-environment-variables.md)
- [§3.3 missing tag](ACTIVE_DESIGN/spec-delta/3-3-a-response-without-a-topic-tag-never-aborts-the-turn.md)
- [§3.3 empty response](ACTIVE_DESIGN/spec-delta/3-3-empty-response-fallback.md)
- [§8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md)
- [§1.6](ACTIVE_DESIGN/spec-delta/1-6-resume.md)
- [§1.1](ACTIVE_DESIGN/spec-delta/1-1-sessions-and-service-runs.md)
- [§1](ACTIVE_DESIGN/spec-delta/1-operating-model.md)
- ARCHITECTURE:
  - [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md)
  - [Event observation](ACTIVE_DESIGN/architecture-delta/event-observation.md)
  - [Ordering and correlation](ACTIVE_DESIGN/architecture-delta/ordering-and-correlation.md)
  - [Start order and resume](ACTIVE_DESIGN/architecture-delta/start-order-and-resume.md)
  - [Close ordering](ACTIVE_DESIGN/architecture-delta/close-ordering.md)
  - [Closing a thread](ACTIVE_DESIGN/architecture-delta/closing-a-thread.md)
  - [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md)
  - [Token ceiling](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md)
  - [Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md) (the version check:
    v2.5.1 supported, a warning logged for any other)
  - [Failure handling](ACTIVE_DESIGN/architecture-delta/failure-handling.md) (refuse input that
    fails a boundary check, and log the refusal)
  - [Hook-driven turn phases](ACTIVE_DESIGN/architecture-delta/hook-driven-turn-phases.md), except
    the recall step in `ComposeRequest`, which is P5's.

**Scope:**
- New package `internal/opencodehook/`: the loopback HTTP + JSON handlers; decoding of the hook
  input's message ids, roles, text parts, tool-call ids in order and compaction parts;
  per-session correlation state; the checkpoint cadence; the version check; the ceiling from the
  model's limits.
- New `cmd/serve.go`. `cmd/main.go` changes only if `serve` needs a shared helper.
- Tests in both.
- New `internal/opencodehook/testdata/opencode-v2.5.1/`: P2's captured files, copied unchanged
  from `.devpro-temp/oc-capture/`.

**Facts:**
- `git grep -ln '"net/http"' -- '*.go' ':!*_test.go'` → `internal/model/embed.go`,
  `internal/model/http_client.go`. No server exists, so P3 writes the first, on stdlib `net/http`.
  No dependency is added.
- `git grep -n 'signal.Notify' -- '*.go'` → no output.
- `cmd/main.go:75` `func openHome()` (the format check) and `cmd/main.go:151`
  `func reconciledOps()` (adds Reconcile). `serve` opens the store through `reconciledOps`, like
  the other verbs that open it.
- `internal/turn/turn.go:302`:
  `func LoadSession(ctx, ops, project, client model.Client, opts ...StateOption)`. The service
  passes a nil client and installs no `Curator`. `State.Curator` nil means no closing scan
  (`internal/turn/closure.go:196-199`).
- `MemoryOps.Checkpoint(ctx, reason)` (`internal/memops/memops.go:364`) is the clean-stop
  checkpoint.
- `memops.BudgetForCeiling` (`internal/memops/memops_types.go:392`) and `turn.WithTokenCeiling`
  (`turn.go:258`) are the one place the ceiling is turned into a budget. The service calls them
  and does no budget arithmetic of its own.
- `boundTaskResultDeltas` (`internal/turn/livebudget.go:128`) bounds tool-result deltas. P1's
  `IngestToolResult` returns its output, which the service substitutes into the composed request's
  tool results.
- opencode v2.5.1 hook shapes: `SessionPrompt{sessionID, messageID, prompt, delivery}` and
  `SessionContext{system, messages, tools, options, model}`
  (`../opencode/packages/plugin/src/effect/session.ts`). The `tool.execute.after` input carries
  `id: Tool.CallID` and `messageID` (`effect/tool.ts`).

**Tests** (each named by the defect it fails on):
- Decoding against P2's fixtures. Fails when the prompt hook's `messageID` does not locate the
  turn's user message in the `session.context` input, or a tool-call part's id does not match the
  `tool.execute.after` `id`.
- Turn boundary. A `session.context` input holding a second registered prompt while a turn is open
  closes the first turn with the assistant text between the two prompts. Fails when turn N's
  response is missing or merged into turn N+1.
- Tool order. Results that arrive in reverse are applied in the order of the tool-call parts. Fails
  when arrival order decides memory state.
- A late `session.text.ended` for an assistant message of a closed turn is dropped. Fails when it
  attaches to the next turn.
- Bytes on disk. An `fs.write` delta carries the file's bytes from disk, not the tool's output.
  Fails when the `write` confirmation line is stored as the file.
- The answer's `tools` lack `subagent`. Fails when a child session can start.
- The ceiling is the smaller of `context.token-budget` and `limit.context` minus the output
  reserve. Fails when a model with a smaller window gets the 200000 ceiling.
- `serve` refuses a non-loopback `MEMPRO_SERVICE_ADDR`. Fails when the service would listen off
  the loopback interface.

**Done-line:** `just test`. Cost about 257 s.

## P4 — The plugin, `mempro init`, and the documents the integration settles

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P3 has landed.

**Implements and applies verbatim:**
- SPEC:
  - [§3.0.4](ACTIVE_DESIGN/spec-delta/3-0-4-turn-boundaries-and-per-turn-engagement-coalescing.md)
  - [§4.1](ACTIVE_DESIGN/spec-delta/4-1-cli-command-surface.md)
  - [§8.2.3](ACTIVE_DESIGN/spec-delta/8-2-3-environment-variables.md)
  - [§8.1](ACTIVE_DESIGN/spec-delta/8-1-opencode-settings.md)
  - [§3.3 missing tag](ACTIVE_DESIGN/spec-delta/3-3-a-response-without-a-topic-tag-never-aborts-the-turn.md)
  - [§3.3 empty response](ACTIVE_DESIGN/spec-delta/3-3-empty-response-fallback.md)
  - [§8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md)
  - [§1.6](ACTIVE_DESIGN/spec-delta/1-6-resume.md)
  - [§1.1](ACTIVE_DESIGN/spec-delta/1-1-sessions-and-service-runs.md)
  - [§1](ACTIVE_DESIGN/spec-delta/1-operating-model.md)
  - [§1.3](ACTIVE_DESIGN/spec-delta/1-3-opencode-content-in-composed-requests.md)
  - [§3.1 Slots for opencode content](ACTIVE_DESIGN/spec-delta/3-1-slots-for-opencode-content.md)
  - [§1.4](ACTIVE_DESIGN/spec-delta/1-4-evicted-content.md)
- ARCHITECTURE:
  - [Plugin route](ACTIVE_DESIGN/architecture-delta/plugin-route.md)
  - [Tense](ACTIVE_DESIGN/architecture-delta/tense.md)
  - [Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md)
  - [Failure handling](ACTIVE_DESIGN/architecture-delta/failure-handling.md)
  - [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md)
  - [Event observation](ACTIVE_DESIGN/architecture-delta/event-observation.md)
  - [Ordering and correlation](ACTIVE_DESIGN/architecture-delta/ordering-and-correlation.md)
  - [Injection handling](ACTIVE_DESIGN/architecture-delta/injection-handling.md)
  - [Start order and resume](ACTIVE_DESIGN/architecture-delta/start-order-and-resume.md)
  - [Close ordering](ACTIVE_DESIGN/architecture-delta/close-ordering.md)
  - [Closing a thread](ACTIVE_DESIGN/architecture-delta/closing-a-thread.md)
  - [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md)
  - [Token ceiling and model context window](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md)
  - [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md): every pair.

**Scope:**
- New `opencode-plugin/index.ts`, the plugin. TypeScript, importing only what the host supplies
  (CONVENTIONS "TypeScript usage limited to plugin").
- New `opencode-plugin/embed.go`, which embeds that file's source.
- `cmd/init.go`.
- `internal/opencodehook/`, only where the plugin's wire shape needs a matching change.
- The `PROJECT_DOCS/` leaves the entries above target, listed by
  `just devpro-check-design-deltas-applied`.
- `ROADMAP.md`: remove ticket A5 and trim ticket A12 (Kickoff decisions, ROADMAP). Then fix the
  citations of A5 elsewhere, re-grepping (`grep -n 'A5' ROADMAP.md`) since the line numbers may
  have moved:
  - U7 (`:34`): "A5 ships fail-open as the interim" → "The plugin fails open as the interim
    (ARCHITECTURE "Failure handling")".
  - A9 (`:135`): "adjust A5's fail-open interim" → "adjust the plugin's fail-open interim".
  - A10 (`:143`): drop "(A5)" from "Needs session IDs from the plugin (A5)."
  - A12a (`:180`): "the plugin and service must meet (A5):" → "the plugin and service must meet:".

**Facts:**
- `git grep -n 'go:embed' -- '*.go'` → no output. P4 adds the first `//go:embed`.
- `cmd/init.go:47` `rootCmd.AddCommand(initCmd)`. Its `RunE` calls `ops.Init` after the format
  check. The opencode settings step follows the store init.
- opencode's global config directory is `$OPENCODE_CONFIG_DIR`, else `opencode/` under
  `$XDG_CONFIG_HOME`, else under `~/.config`
  (`../opencode/packages/util/src/global.ts:79`, `global-roots.ts:7,15`). The config file name is
  `opencode.json` or `opencode.jsonc` (`core/src/config/discovery.ts:13`). The keys are
  `compaction.auto` (`core/src/config/normalize.ts:402`) and `plugins`, a list of strings or
  `{package, options}` entries (`packages/schema/src/config/plugin.ts`).
- The plugin context gives `app.version` (`packages/plugin/src/app.ts`) and
  `model.get(providerID, modelID)` returning `limit.context` and `limit.output`
  (`packages/plugin/src/promise/model.ts:10`; `packages/schema/src/model.ts:167-171`).
- The prototype plugin is reference only:
  `git show probe-path:opencode-plugin/index.ts`. Not ported.

**Tests** (each named by the defect it fails on):
- `init` with no opencode config writes `compaction.auto: false` and the plugin path in `plugins`.
  With a plain-JSON config it keeps every other key. With a config holding comments it leaves the
  file byte-identical and fails. Fails when a user's opencode config is lost or rewritten.
- The embedded plugin source carries the service's default `MEMPRO_SERVICE_ADDR`. Fails when the
  plugin and the service disagree on the address.

**Not checked by a runner target:** the plugin's TypeScript and its wire contract with the
service. Nothing runs opencode in the loop (ROADMAP A4, B17). The P6 demo walkthrough and the
post-plan review's `devpro:typescript-coder` seat cover it.

**Done-line:** `just test`, `just docs-check-links`, `just devpro-check-roadmap`,
`just roadmap-check`. Cost about 257 s.

## P5 — Recall at every request composition

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P4 has landed.

**Implements and applies verbatim:**
- [SPEC §3.4 Recall matching](ACTIVE_DESIGN/spec-delta/3-4-recall-matching.md)
- [§3.4 Recall candidates](ACTIVE_DESIGN/spec-delta/3-4-recall-candidates.md)
- [§5.5](ACTIVE_DESIGN/spec-delta/5-5-mid-turn-thread-fetch-system-injected.md)
- [ARCHITECTURE Recall paths](ACTIVE_DESIGN/architecture-delta/recall-paths-four-ordered-by-cost.md)
- [Hook-driven turn phases](ACTIVE_DESIGN/architecture-delta/hook-driven-turn-phases.md)

**Scope:**
- `internal/turn/recall.go`, `internal/turn/engage.go`, `internal/turn/lru.go`.
- The `ComposeRequest` and `CloseTurn` functions
  (`git grep -n 'func ComposeRequest\|func CloseTurn' -- internal/turn`), for the recall step
  and the held `recall_fires` increments.
- `internal/turn/turn.go`: the `recallSurfaced` field comment only (`turn.go:162-195`), which
  states the recall-accept stack runs only at turn close.
- `internal/turn/rollback.go`, if the pre-turn snapshot needs the held increments.
- `internal/scenarios/testdata/baselines/sim-1d.json` and `sim-1w.json`.
- The tests and harness files named below.
- The `PROJECT_DOCS/` leaves the entries above target, listed by
  `just devpro-check-design-deltas-applied`.

**Facts:**
- `git grep -l surfaceRecallCandidates -- '*.go'` → `internal/turn/embed_recall_test.go`,
  `engage.go`, `recall.go`, `recall_test.go`, `turn.go`.
- `git grep -l acceptRecallCandidate -- '*.go'` → `internal/turn/lru.go`, `recall.go`, `turn.go`.
- `git grep -l fetchThroughChain -- '*.go'` → `internal/turn/lru.go`, `recall.go`.
- `git grep -l RecordRecallFire -- '*.go'` → `internal/memops/memops.go`,
  `internal/memops/fileadapter/fileadapter.go`, `internal/memops/fileadapter/fmcache.go`,
  `internal/turn/recall.go`. The port is
  unchanged; only when `turn` calls it moves.
- The one caller of turn-close recall is `internal/turn/engage.go:320`.
- `fetchThroughChain` engages nothing (`internal/turn/lru.go:158-162`).
- Tests and harness files that read recall accepts or `recall_fires`
  (`git grep -ln 'recall.accept\|RecallFires\|recall_fires' -- 'internal/turn/*_test.go' 'internal/scenarios/*.go'`)
  → `internal/scenarios/harness.go`, `invariants.go`, `invariants_test.go`, `recall_fidelity.go`,
  `recall_fidelity_test.go`, `internal/turn/derived_from_test.go`, `embed_recall_test.go`,
  `recall_test.go`. These pin when recall runs. Updating them for per-request recall is in scope.
  A failure in any other test is a finding.

**Tests** (each named by the defect it fails on):
- A thread whose symbols appear only in the turn's newest tool result is fetched into the active
  set before that request's working set is composed. Fails when recall lags a turn.
- An aborted turn whose request accepted a recall candidate leaves the thread's `recall_fires`
  unchanged and the active set as before the turn. Fails when a retracted turn's recall survives.

**Done-line**, in this order:
1. `just test`
2. `just DURATION=1d sim-baseline`
3. `just DURATION=1w sim-baseline` (in the background)
4. `just DURATION=1d sim-fidelity` (the CONVENTIONS "Sim harness gates" run before the review; it
   also confirms the new baseline repeats)
5. `just docs-check-links`
6. `just devpro-check-design-deltas-applied`, which must report every pair landed

Cost about 1011 s (257 + 59 + 636 + 59).

## P6 — README demo instructions

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P5 has landed.

**Scope:**
- `README.md`: the work-in-progress banner (`README.md:3`), "Requirements and Supported
  Platforms" (`:27`), "Quick Start Guide" (`:37`).
- `justfile`: the `docs-check-links` recipe (`justfile:551-552`) gains `README.md` as a second
  root, so it also checks the README's links. That is a one-line change, made by
  `devpro:shell-dsl-coder` as its own dispatch within this package. `devpro.sh check-links`
  accepts "a directory, walked for every .md, or one file" (`check-links --help`).

**Work:** the demo steps, in order:
1. `just build`.
2. `bin/mempro init`, which writes opencode's settings and the plugin.
3. Start `bin/mempro serve`, in its own terminal, before opencode.
4. Open opencode v2.5.1 in one project directory.

What the demo does not do, each with the ROADMAP item that holds it:
- one session at a time (B5);
- no subagents (B6);
- no thread closes (B16);
- `/goal` uncomposed (B18);
- injections between turns not carried (A6);
- recall uses the symbolic signal only, with no embeddings, because the service holds no embedder
  (A12a). The demo's recall step works without them: symbolic recall alone fetches a thread whose
  symbols the turn shares.

**Facts:**
- `grep -n '^## ' README.md` → `:13 Why`, `:24 Developer`,
  `:27 Requirements and Supported Platforms`, `:37 Quick Start Guide`, …
- `README.md:33` says the plugin and the production service are not built. After P4 that is false.
- The memory event log is `$MEMPRO_HOME/logs/YYYY-MM-DD.log`, default `~/.mempro/logs/`
  (SPEC §2.8). Each recorded turn opens with `context.modified source=user.prompt` (SPEC §2.8
  "Per-turn opening-line contract"). A recall fetch logs `recall.accept thr=<id> layers=<…>`
  (`internal/turn/recall.go:208`; category `recall`, `internal/memops/event_log.go:17`).
- At most 3 threads are active at once (`internal/memops/memops_types.go:369`, `DefaultBTopK = 3`).
  A thread recall can bring back must first have left the active set, which takes work on at least
  3 other threads after it.

**Demo run (the user's, in P2's form).** The agent prepares a throwaway project in
`.devpro-temp/demo/` holding a few small files, then stops. It returns the absolute paths and the
steps exactly as the new README states them, which the session relays. The user then:
1. runs `bin/mempro init` and starts `bin/mempro serve` with `MEMPRO_HOME` set to
   `.devpro-temp/demo/home`, using their own credentials (`au`);
2. opens opencode v2.5.1 in the project and works one line of tasking. The opening task names a
   distinctive identifier, the following tasks move on to at least three other topics, and a last
   task returns to that identifier;
3. reports back.

The session resumes the same agent, which reads the demo store's event log. **Success:** one
`context.modified source=user.prompt` line per prompt sent; at least one `recall.accept` line on
the last task's turn naming the opening task's thread; no `session.uncaptured-request` line. The
store's turn repository (`git --git-dir=.devpro-temp/demo/home/.git-daily log --oneline`; ARCHITECTURE
"Store directory layout") holds one commit per recorded turn of the day. A failure is a finding for P7, not a README edit.

**Done-line:** `just docs-check-links` (now covering `README.md`), then the demo run's success
observation. Cost under 1 s for the check; the demo run is the user's time.

## P7 — Post-plan review

**Lifetime:** persistent. **Rating:** expert.

The post-plan reviewers review P1–P6, following `devpro:development`
`references/post-plan-review.md`:
- `devpro:go-coder`, for `internal/turn`, `internal/opencodehook`, `internal/scenarios` (the
  harness files P5 edits; CONVENTIONS "Sim harness gates"), `internal/version` (wherever the PATCH
  bump lands), `cmd` and `opencode-plugin/embed.go`;
- `devpro:typescript-coder`, for `opencode-plugin/index.ts`;
- `devpro:architect`, for structure and the project documents' claims about the code;
- `devpro:prompt-engineer`, for the project documents and `ROADMAP.md`;
- `devpro:tech-writer`, for `README.md`.

The session synthesizes their reviews into `ACTIVE_PLAN_REVIEW.md`.

**Done-line:** `ACTIVE_PLAN_REVIEW.md` is committed, and `just devpro-check-plan` passes. Cost
under 1 s.

## Post-plan burndown

### P8 — Post-plan burndown drafting

**Lifetime:** persistent. **Rating:** expert.

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
