# ACTIVE PLAN – First runnable demo: mempro composes every request under unmodified opencode

Built from the active design, [`ACTIVE_DESIGN/entry-point.md`](ACTIVE_DESIGN/entry-point.md). The
plan lands the phase split, the memory service, the plugin with the install it needs, recall at
every request composition, and the README steps to run the demo. Packages cite design entries by
their leaves. A package that implements an entry under SPEC delta or ARCHITECTURE delta applies
it to its target verbatim, rebasing only its relative links, as the development skill's *Design*
section states.

## Kickoff decisions

- **Order.** P1 → P3 → P4 → P4b → P5 → P6 → P7, one at a time: they share one build. P2 needs the
  user and may run at any point before P3. Nothing runs concurrently with a package that builds.
- **opencode builds.** The supported release is v2.6.3. Embedding recall needs
  `experimental.generate.embed`, which no release offers yet (opencode issue #62794), so the demo
  (P6) runs on the local v2.6.3 build that adds it: branch `embed-v2.6.3`, commit `54e16fedfa`, in
  `.devpro-temp/opencode-embed`. That build changes no hook input:
  `git -C .devpro-temp/opencode-embed diff --stat v2.6.3 HEAD -- packages/plugin/src/effect packages/core/src/session packages/core/src/tool`
  → no output. So P2 captures from released v2.6.3, and its fixtures hold for both. The local
  build stays in `.devpro-temp/opencode-embed` by the user's direction: `../opencode` is kept as
  the clean reference clone, so this plan cites the build's scratch path.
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
  config that holds comments. P4b replaces ticket A12a's text with what is left of it: moving
  embedding off the local build once opencode ships an embed route (issue #62794). B16, B17, B18
  and B19 are already in `ROADMAP.md`.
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

## P2 — Hook-input capture from opencode v2.6.3

**Lifetime:** transient. **Rating:** expert.

**Purpose:** P3's decoding test reads hook inputs captured from opencode v2.6.3 and never
hand-authored ([Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md),
composition bullet).

**Scope:** `.devpro-temp/oc-capture/` only, never committed. It holds the capture plugin, a
throwaway project directory with its `opencode.json`, and the captured JSON files, one per hook
call. P3 copies the files into `internal/opencodehook/testdata/opencode-v2.6.3/` and commits them
with its decoding test.

**Facts** (the clone at `../opencode` is on the installed release's tag:
`opencode --version` → `v2.6.3`, `git -C ../opencode describe --tags` → `v2.6.3`):
- opencode's CLI runs headless: `opencode run [message]` with `--model provider/model#variant`
  (`../opencode/packages/cli/src/commands/commands.ts:420-471`).
- A config entry may name a local plugin by absolute path
  (`../opencode/packages/core/src/plugin/module.ts:79`), and that path must be a directory: a
  configured path that names a file is dropped with the warning "configured plugin path must be a
  directory" (`../opencode/packages/core/src/config/plugin/source.ts:158-160`). A directory with
  no `package.json` loads `server` or else `index` at its root
  (`../opencode/packages/plugin/src/host.ts:48-74`).
- A project's `opencode.json` is one config source among the global and project ones opencode
  layers (`../opencode/packages/core/src/config/discovery.ts:15`: "Eligible sources in priority
  order"; the `Sources` interface lists `global` and `project`), so the user's provider settings
  still apply.
- `command -v opencode` → `/opt/homebrew/bin/opencode`; `id -un` → the operator's login (not
  `agent-user`). The
  agent can run opencode; the user still runs the one capture command, because it uses a real
  model on the user's account.

**Work:**
- Write a capture plugin, as a plugin directory holding `index.ts`, that registers
  `session.prompt`, `session.context` and `tool.execute.after`, and writes each hook input whole,
  unmodified, as one JSON file in a directory under `.devpro-temp/oc-capture/`. It changes no hook
  input.
- Write a throwaway project with a small `notes.txt`, a trivial `AGENTS.md`, and an
  `opencode.json` that names the plugin directory by absolute path.
- Stop after preparing. Return the throwaway project's absolute path and the exact command to run
  from it:
  `opencode run --model <provider/model> "Read notes.txt, then use the edit tool to append the line done to it."`
  The session relays both to the user.
- After the user reports the run, the session resumes this same agent, which checks the capture.
  **Success:** the capture directory holds at least one `session.prompt` file, at least two
  `session.context` files, and a `tool.execute.after` file for a `read` and one for an `edit`;
  `notes.txt` ends with the line `done`.
- Check the captured files for secrets and personal data. The `<env>` block carries paths under
  the throwaway directory; a key or token must not reach P3's commit.

**Needs from the user:** one run of the command above from the throwaway project directory,
choosing `<provider/model>`, granting the edit if opencode asks.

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
- [§8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md), its "Not built"
  paragraph (no curator); the embedding paragraph is P4b's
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
    v2.6.3 supported, a warning logged for any other)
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
- `internal/turn/phases.go` and `internal/turn/phases_test.go`, two additive changes the service
  needs, neither changing in-process behaviour:
  - `IngestToolResult` returns the bounded deltas it applied: `([]Delta, error)`. Its one caller is
    `BeginTurn` (`git grep -n 'IngestToolResult(' -- '*.go'` → `internal/turn/phases.go:124`,
    plus the definition at `:174`), which ignores the slice.
  - `ComposeContext(ctx context.Context, state *State) (string, []model.Message, error)`: reads
    only `*State` and returns the working-set system prompt and the bounded history tail, so the
    service composes a request no open turn accounts for without a `*Turn` and without budget
    arithmetic of its own. `ComposeRequest` wraps it and appends the turn's user input, so
    `RunWithInfo`'s write and log order is unchanged.
- Tests in `internal/opencodehook/` and `cmd/`.
- New `internal/opencodehook/testdata/opencode-v2.6.3/`: P2's captured files, copied unchanged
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
- `boundTaskResultDeltas` (`internal/turn/livebudget.go:128`) and `boundHistoryTail` (`:153`)
  bound tool-result deltas and the history tail; both are unexported. P1 landed
  `func IngestToolResult(ctx context.Context, t *Turn, deltas []Delta) error` (`phases.go:174`)
  and `func ComposeRequest(ctx context.Context, t *Turn) ([]model.Message, error)` (`phases.go:137`)
  (`git grep -n '^func IngestToolResult\|^func ComposeRequest' -- internal/turn`). The service
  substitutes the deltas `IngestToolResult` returns into the composed request's tool results.
- opencode v2.6.3 hook shapes: `SessionPrompt{sessionID, messageID, prompt, metadata, delivery}`
  (`../opencode/packages/plugin/src/effect/session.ts:15-21`) and
  `SessionContext{sessionID, model, system, messages, options, agent, tools}` (`SessionRequest`,
  `:29-39`, `sessionID` at `:30`; extended at `:41-44`, `agent` at `:42`). The `tool.execute.after` input carries `id: Tool.CallID` and `messageID`
  (`effect/tool.ts:36-44`).

**Tests** (each named by the defect it fails on):
- `ComposeContext`, given the `State` of an open turn, returns the system prompt and history tail
  that `ComposeRequest` puts before the user message, message for message. Fails when a request
  with no open turn is composed differently from one with a turn.
- `IngestToolResult`, given a `tool.result` delta longer than the live-turn share, returns it cut
  down with the truncation marker, and the returned content equals what went through the hook
  chain. Fails when the service puts unbounded or different content into the request's tool
  results.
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

**Done-line:** `just test`, then `just DURATION=1d sim-fidelity` against the unchanged baselines
(the `internal/turn` changes must not move them). Cost about 316 s (257 + 59).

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
  - [§1.6](ACTIVE_DESIGN/spec-delta/1-6-resume.md)
  - [§1.1](ACTIVE_DESIGN/spec-delta/1-1-sessions-and-service-runs.md)
  - [§1](ACTIVE_DESIGN/spec-delta/1-operating-model.md)
  - [§1.3](ACTIVE_DESIGN/spec-delta/1-3-opencode-content-in-composed-requests.md)
  - [§3.1 Slots for opencode content](ACTIVE_DESIGN/spec-delta/3-1-slots-for-opencode-content.md)
  - [§1.4](ACTIVE_DESIGN/spec-delta/1-4-evicted-content.md)
- ARCHITECTURE:
  - [Plugin route](ACTIVE_DESIGN/architecture-delta/plugin-route.md)
  - [Tense](ACTIVE_DESIGN/architecture-delta/tense.md)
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

[§8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md),
[Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md) and
[Module map](ACTIVE_DESIGN/architecture-delta/module-map.md) state the embedding path too, so
P4b applies them once it is built.

**Scope:**
- New `opencode-plugin/index.ts`, the plugin. TypeScript, importing only what the host supplies
  (CONVENTIONS "TypeScript usage limited to plugin"). At setup it removes
  `opencode_session_create` and `opencode_session_prompt` from opencode's tool registry
  ([Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md), tools bullet), then
  logs to opencode's log whether either id remains in `tool.list()` ("Currently registered tools,
  after every transform", `../opencode/packages/plugin/src/promise/tool.ts:86-87`), which Code
  Mode's catalog is built from.
- New `opencode-plugin/embed.go`, which embeds that file's source.
- `cmd/init.go`: it writes the embedded source as `index.ts` in the plugin directory
  `~/.config/mempro/opencode-plugin/`, and puts that directory's path, never the file's, in
  opencode's `plugins`.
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
- A local entry in `plugins` must name a directory: opencode drops a file path with the warning
  "configured plugin path must be a directory"
  (`../opencode/packages/core/src/config/plugin/source.ts:158-160`). A directory with no
  `package.json` loads `server` or else `index` at its root
  (`../opencode/packages/plugin/src/host.ts:48-74`), so `index.ts` in the plugin directory needs no
  manifest.
- The cross-session tools never appear as keys of the `session.context` hook's `tools`:
  - Both register with a `codemode` option
    (`../opencode/packages/core/src/tool/plugin/cross-session.ts:96,136`), so they go inside Code
    Mode's `execute` tool whenever Code Mode is available
    (`../opencode/packages/core/src/tool.ts:638-641`), which is whenever no permission rule denies
    `execute` (`../opencode/packages/core/src/tool.ts:928-929`). The hook's `tools` are the
    snapshot's direct tools plus `execute` (`../opencode/packages/core/src/tool.ts:696-701`;
    `../opencode/packages/core/src/session/model-request.ts:511`).
  - Their registry ids are `opencode_session_create` and `opencode_session_prompt`: namespace
    `opencode.session` with `.` as `_`, then the name
    (`../opencode/packages/core/src/tool/runtime.ts:406-408`;
    `../opencode/packages/core/src/tool/plugin/cross-session.ts:91,131`).
  - A plugin removes a tool from the registry through the `tool` domain's `transform` editor,
    `remove(id)` (`../opencode/packages/plugin/src/promise/tool.ts:48,84`;
    `../opencode/packages/core/src/tool.ts:589-592`). Transforms apply in registration order
    (`../opencode/packages/core/src/state.ts:197-199`), and a configured plugin sets up after
    opencode's internal `pre` plugins, which include the cross-session tools
    (`../opencode/packages/core/src/plugin/supervisor.ts:94-98`;
    `../opencode/packages/core/src/plugin/internal.ts:266`). So the removal runs after they are
    added.
  - `subagent` registers with `codemode: false`
    (`../opencode/packages/core/src/tool/plugin/subagent.ts:88`), so it stays a direct key, and the service drops
    it from the answer's `tools`.
- The plugin context gives `app.version` (`packages/plugin/src/app.ts`) and
  `model.list({location})`, whose entries carry `limit.context` and `limit.output`
  (`packages/client/src/effect/api/api.ts:1569-1572`; `packages/core/src/plugin/host.ts:266-274`;
  `packages/schema/src/model.ts:196-200`); `get` exists only on the `model.transform` editor
  (`packages/plugin/src/promise/model.ts:10`).
- The prototype plugin is reference only:
  `git show probe-path:opencode-plugin/index.ts`. Not ported.

**Tests** (each named by the defect it fails on):
- `init` with no opencode config writes `compaction.auto: false` and the plugin directory's path
  in `plugins`, and that directory holds `index.ts`. With a plain-JSON config it keeps every other
  key. With a config holding comments it leaves the file byte-identical and fails. Fails when a
  user's opencode config is lost or rewritten, or when `plugins` names a file, which opencode
  drops.
- The embedded plugin source carries the service's default `MEMPRO_SERVICE_ADDR`. Fails when the
  plugin and the service disagree on the address.

**Not checked by a runner target:** the plugin's TypeScript and its wire contract with the
service, the registry removal of the cross-session tools included. Nothing runs opencode in the loop (ROADMAP A4, B17). The P6 demo walkthrough and the
post-plan review's `devpro:typescript-coder` seat cover it.

**Done-line:** `just test`, `just docs-check-links`, `just devpro-check-roadmap`,
`just roadmap-check`. Cost about 257 s.

## P4b — Embeddings through the host

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P4 has landed.

**Implements and applies verbatim:**
- [SPEC §8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md)
- [§8.2.2](ACTIVE_DESIGN/spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
- [ARCHITECTURE Model access and inference telemetry](ACTIVE_DESIGN/architecture-delta/model-access-and-inference-telemetry.md)
- [Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md)
- [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md): every pair.

It builds the symbolic fallback the second pair of
[§3.4 Recall matching](ACTIVE_DESIGN/spec-delta/3-4-recall-matching.md) states; P5 applies that
leaf.

**Scope:**
- `internal/opencodehook/`: the host-request channel (the plugin's long-poll and its result
  post), a `model.Embedder` over it that also serves queries with purpose `query`, and installing
  `measure.NewService(ops, embedder)` as the session `State`'s `Recaller` when `[embedding] model`
  is set; `Prepare` starts when the plugin first attaches with the model listed. The service names
  the embedding reference and vector length in its answer to the plugin's setup call, tracks the
  availability state ("Unavailable" in the Model access entry) and logs each change of it once.
- `cmd/serve.go`: read the `[embedding]` table of `~/.config/mempro/config.toml` (`model`,
  `vectorLength`); no other key. A missing file or table means symbolic-only recall.
- `opencode-plugin/index.ts`: take the embedding reference from the service's setup answer;
  attach to the channel once `ctx.experimental.generate.embed` exists, wait up to 30 seconds for
  `model.list` to list the model, and report it unknown if not; run each embed request and post its
  vectors or its error, telling an unknown model from other failures.
- `internal/model/client.go`: an optional query-embedding interface beside `Embedder`, which an
  embedder that distinguishes queries implements, and an error value by which an embedder reports
  itself unavailable.
- `internal/recall/measure/measure.go`: `embedQuery` uses the query interface where the embedder
  offers it, and logs no `recall.embed-error` for the unavailable error. No other recall change.
- `internal/prompt/`: the Qwen3-Embedding query instruction. It is a durable model-facing text, so
  it gets `devpro:prompt-engineer` review before the package lands.
- `ROADMAP.md`: replace ticket A12a's text with what is left: move embedding off the local build
  once opencode ships an embed route (opencode issue #62794), and pin that release (ARCHITECTURE
  "Pinned release").
- The `PROJECT_DOCS/` leaves the entries above target, listed by
  `just devpro-check-design-deltas-applied`.

**Facts:**
- `internal/recall/measure/measure.go:434`
  `func NewService(ops memops.MemoryOps, embedder model.Embedder) *Service`: the incumbent recall
  service with its background indexer and `.recall-cache` sidecars. `Prepare` (`:456`) builds the
  index; before it runs, the snapshot is empty (`:441`), so recall works symbolic-only.
- `embedQuery` (`measure.go:1155-1168`) embeds the query through `Embed` and on failure logs
  `recall.embed-error` (`:1164`) and returns no vector, so the recall runs symbolic-only. That is
  the fallback SPEC §3.4 states; P4b adds no second one.
- `internal/model/client.go:43` `type Embedder interface { Embed(ctx, texts []string) ([][]float64, error) }`
  carries no purpose. Its users (`git grep -ln 'model.Embedder' -- '*.go'`) →
  `internal/recall/measure/measure.go`, `veccache.go`, `deadzone_inflight_internal_test.go`,
  `incremental_flush_internal_test.go`, `internal/scenarios/sim/slowembed_test.go`,
  `tagfidelity.go`. The interface is unchanged, so none of them changes. The query interface is
  optional, as the harness's optional `Recaller` interfaces are
  (`internal/scenarios/harness.go:47-108`), so `MockEmbedder` and the sim keep their behaviour and
  the baselines do not move.
- opencode sets plugins up as internal `pre`, then configured plugins, then internal `post`
  (`../opencode/packages/core/src/plugin/supervisor.ts:94-98`), and configured providers come
  from `ConfigProviderPlugin`, a `post` plugin (`../opencode/packages/core/src/plugin/internal.ts:298`).
  So the plugin's setup runs before the embedding model is listed, and it waits for `model.list` to list it.
- `internal/turn/turn.go:51` `Recaller measure.Recaller` is an exported `State` field;
  `NewState` defaults it to `measure.NewService(ops, nil)` (`turn.go:280`).
- `git grep -n 'config.toml' -- '*.go'` → no output: nothing reads it yet.
  `github.com/BurntSushi/toml` is already a dependency (`go.mod`, used by
  `internal/store/homeformat.go`); no dependency is added.
- The local build's plugin API (`.devpro-temp/opencode-embed`, commit `54e16fedfa`):
  `ctx.experimental.generate.embed({ model: { providerID, id, variant? }, input: string[], dimensions?, purpose?: "query" | "document" })`
  returns `{ embeddings: number[][], cost?, tokens?, native? }`
  (`packages/schema/src/generate.ts:370-394`; `packages/plugin/src/promise/adapter.ts:413`). It
  resolves the model with `resolveEmbedding` and fails when the reference names no enabled
  `type: "embedding"` model (`packages/core/src/generate.ts`, `Generate.embed`).

**Tests** (each named by the defect it fails on):
- A query embedding with no plugin attached fails without waiting for its timeout (well under
  2 s), and the composition completes with symbolic-only recall. Fails when composition waits on an
  absent plugin.
- A query to a Qwen3-Embedding model carries the instruction and purpose `query`; a document batch
  carries neither instruction nor purpose `query`. Fails when queries and documents embed alike.
- After the plugin reports the model unknown, the service sends no embed request until the plugin
  next attaches; across several compositions it logs one `recall.embed-error
  reason=unknown-model` line and no per-composition line. Fails when every recall re-requests or
  re-logs the same unavailability.

**Not checked by a runner target:** the plugin's channel loop and its `embed` call. P6's demo run
covers them on the local build.

**Done-line:** `just test`, `just docs-check-links`, `just devpro-check-roadmap`,
`just roadmap-check`. Cost about 257 s.

## P5 — Recall at every request composition

**Lifetime:** shipped. **Rating:** expert.

**Precondition:** P4b has landed.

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
  and the held `recall_fires` increments; the recall step runs in `ComposeRequest` before its call
  to `ComposeContext`, which stays recall-free.
- `internal/turn/turn.go`: the `recallSurfaced` field comment only (`turn.go:162-195`), which
  states the recall-accept stack runs only at turn close.
- `internal/turn/rollback.go`, if the pre-turn snapshot needs the held increments.
- The `Turn` type in `internal/turn/phases.go`: the turn's newest content since the last
  composition (tool results appended by `IngestToolResult`, and the model's newest text), and the
  held `recall_fires` ids. An exported way for the service to hand the turn the model's newest
  text before composing, since `ComposeRequest(ctx, t)` cannot read it from the hook input itself.
- `internal/opencodehook/service.go`: pass the newest assistant text in the `session.context`
  input to the open turn before its `turn.ComposeRequest` call.
- The `recall.accept` log line gains `at=compose` or `at=close`, so a reader of the log tells a
  composition fetch from a turn-close fetch without inferring it from line order; the ARCHITECTURE
  "Event log format" `recall` row states the field.
- Sim harness, so the Layer-B mirror follows the new fetch order:
  `internal/scenarios/recall_fidelity.go` (`recallFetchedIDs` returns the composition and the
  turn-close fetches separately, by `at=`; the `markerRecallAccept` comment),
  `internal/scenarios/harness_run.go` (its `recallFetchedIDs` call at `StepFeedback`
  construction), `internal/scenarios/harness.go` (`StepFeedback` carries both), and
  `internal/scenarios/sim/workload.go` (`advanceRuntimeMirror` lifts composition fetches before
  `rtEngage`, turn-close fetches after it, then `rtDecaySweep` as now; its comments that say
  recall fetches only at turn close).
- The ARCHITECTURE "Simulation-harness structure" leaves `file-layout-internal-scenarios.md` (the
  active-set oracle row) and `generator-harness-protocol.md` (the `StepFeedback` item), for the
  split fetch fields and the mirror's order.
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
- `git grep -n 'RecallFetchedIDs\|recallFetchedIDs' -- '*.go'` → `internal/scenarios/harness.go:374-379`
  (field), `harness_run.go:209` (producer), `recall_fidelity.go:185-188` (definition),
  `recall_fidelity_test.go:283-301` (`TestRecallFetchedIDs`), `sim/workload.go:829` (the one
  reader, into `advanceRuntimeMirror`), `sim/workload.go:1894,2348` (comments). Other
  `StepFeedback{…}` literals (`sim/clock_test.go`, `sim/sim_test.go`, `sim/tagfidelity.go`,
  `harness_run.go:96,177`) set fields by name and are unaffected unless `RecallFetchedIDs` is
  removed. The `recall.accept` line is written at `internal/turn/recall.go:259`; it is read by
  `recall_fidelity.go` (`markerRecallAccept`) and matched as a string in
  `internal/turn/recall_test.go:315,346,370,423` and `embed_recall_test.go:204` — `recall_test.go:315`
  matches the exact line, so adding `at=` changes it; both files are in scope above. SPEC §2.8 does
  not mention the line.

**Tests** (each named by the defect it fails on):
- A thread whose symbols appear only in the turn's newest tool result is fetched into the active
  set before that request's working set is composed. Fails when recall lags a turn.
- An aborted turn whose request accepted a recall candidate leaves the thread's `recall_fires`
  unchanged and the active set as before the turn. Fails when a retracted turn's recall survives.
- A thread whose symbols appear only in the model's newest text, passed to the open turn by the
  service from the `session.context` input, is fetched before that request is composed
  (`internal/opencodehook/service_test.go`). Fails when the service does not pass the model's text
  to the turn.
- A recall accept at a composition logs `at=compose` and one at turn close logs `at=close`
  (`internal/turn/recall_test.go`). Fails when the field is missing or carries the wrong value.
- `TestRecallFetchedIDs` (`recall_fidelity_test.go`) splits `at=compose` from `at=close` lines,
  keeping log order within each. Fails when a composition fetch is counted as a turn-close fetch.
- The mirror's fetch order has no unit test (nothing calls `advanceRuntimeMirror` directly): the
  done-line's `sim-baseline` run asserts Layer-B shadow divergence == 0, which observes it.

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
3. For embedding recall: name the embedding model in `~/.config/mempro/config.toml`
   (`[embedding] model = "<provider>/<model>"`), and give opencode that provider with the model
   marked `type: "embedding"`.
4. Start `bin/mempro serve`, in its own terminal, before opencode.
5. Open opencode in one project directory: released v2.6.3 runs the demo with symbolic-only
   recall; embedding recall needs an opencode with `experimental.generate.embed`, which today is a
   local v2.6.3 build adding it (opencode issue #62794). The README says so plainly.

What the demo does not do, each with the ROADMAP item that holds it:
- one session at a time, and no cross-session tools (B5);
- no subagents (B6);
- no thread closes (B16);
- `/goal` uncomposed (B18);
- injections between turns not carried (A6);
- embedding recall on released opencode (A12a: no released embed route yet).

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
steps exactly as the new README states them, which the session relays. The project's
`opencode.json` gives opencode the embedding provider, copied from the local build's probe
config (`.devpro-temp/opencode-embed-work/xdg/config/opencode/opencode.json`: provider `reaper`,
OpenAI-compatible at `http://reaper.local:4000/v1`, model `Qwen3-Embedding-8B` with
`type: "embedding"`). The demo touches none of the user's own configuration: `mempro init`,
`mempro serve` and the local opencode build all run with `HOME`, the `XDG_*` directories and
`OPENCODE_CONFIG_DIR` set under `.devpro-temp/demo/` (the agent reads `cmd/init.go`,
`cmd/serve.go` and opencode's config discovery to confirm which variables each reads, and the
steps it returns set all of them). The user's global `~/.config/opencode` holds comments, which
`init` refuses by design, and must not be rewritten by a demo. The user then:
1. runs `bin/mempro init`, sets `[embedding] model = "reaper/Qwen3-Embedding-8B"` in
   `~/.config/mempro/config.toml`, and starts `bin/mempro serve` with `MEMPRO_HOME` set to
   `.devpro-temp/demo/home`;
2. opens the local build
   (`.devpro-temp/opencode-embed-work/dist/cli-darwin-arm64/bin/opencode`, branch `embed-v2.6.3`,
   commit `54e16fedfa`) in the project and works one line of tasking. The opening task names a
   distinctive identifier, the following tasks move on to at least three other topics, and a last
   task returns to that identifier;
3. reports back.

The session resumes the same agent, which reads the demo store's event log. **Success:** one
`context.modified source=user.prompt` line per prompt sent; at least one `recall.accept` line on
the last task's turn naming the opening task's thread; no `session.uncaptured-request` line; no
`recall.embed-error` line, so every recall query had its embedding; opencode's log holds the
plugin's setup line showing neither `opencode_session_*` id in `tool.list()`, so Code Mode's
`execute` catalog cannot offer them. The
store's turn repository (`git --git-dir=.devpro-temp/demo/home/.git-daily log --oneline`; ARCHITECTURE
"Store directory layout") holds one commit per recorded turn of the day. A failure is a finding for P7, not a README edit.

**Done-line:** `just docs-check-links` (now covering `README.md`), then the demo run's success
observation. Cost under 1 s for the check; the demo run is the user's time.

## P7 — Post-plan review

**Lifetime:** persistent. **Rating:** expert.

The post-plan reviewers review P1–P6 and P4b, following `devpro:development`
`references/post-plan-review.md`:
- `devpro:go-coder`, for `internal/turn`, `internal/opencodehook`, `internal/scenarios` (the
  harness files P5 edits; CONVENTIONS "Sim harness gates"), `internal/recall/measure`,
  `internal/model`, `internal/prompt`, `internal/version` (wherever the PATCH bump lands), `cmd`
  and `opencode-plugin/embed.go`;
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
