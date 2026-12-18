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

Drafted from [`ACTIVE_PLAN_REVIEW.md`](ACTIVE_PLAN_REVIEW.md), its "Implementation defects
(burndown)" groups I1–I13. Its "Decisions for the user", D1–D7, are held for the next design: no
package below presumes how one comes out, and P17 files each as a ROADMAP ticket. A package that
meets a decision says what it leaves to it, by the decision's heading in the review document.

- **Order** (the user's priority: never lose what the user said, then make recall fire, then the
  rest): P9 → P10 → P11 (capture) → P12 → P13 → P14 (recall) → P15 → P16 → P17 → P18. Every
  package but P17 builds Go or changes the embedded plugin source, so they run one at a time.
  P17 builds nothing and edits `ROADMAP.md` and project-document leaves that no package after
  P15 edits, so it may run concurrently with P16. P18 runs last, after both.
- **Seats.** Each package names the agents that execute it and which files each owns. A coder
  agent dispatches no other agent: where a package has several seats, the session dispatches
  them in the order the package gives, and the package commits once, after the last.
- **Line numbers** in Facts are at `5e27796`. An earlier package moves them: find the line by the
  symbol or quoted text the fact gives, not by its number.
- **Version.** P18 is the plan's closing package and carries the PATCH bump
  (Kickoff decisions, Version).
- **Plugin checks.** P9 adds the runner target `plugin-test`; every later package that edits
  `opencode-plugin/` names it in its done-line. Its cost is measured in P9. No target type-checks
  the plugin against `../opencode` sources.
- **Event log lines.** A package that adds or changes a log line updates the row of
  ARCHITECTURE "Event log format"
  (`PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md`) in the
  same commit.

### P8 — Post-plan burndown drafting

**Lifetime:** persistent. **Rating:** expert.

### P9 — Image prompts keep their media, and the plugin gets tests

**Lifetime:** shipped. **Rating:** expert. **Covers:** I4, I6, and the plugin comment of I11's
Lows (TypeScript N5).

**Seats**, in this order: `devpro:shell-dsl-coder` for the `justfile` recipe; then
`devpro:typescript-coder` for everything else in Scope, the capture in Work included.

**Precondition:** P8 has landed.

**Scope:**
- `opencode-plugin/index.ts`:
  - On the `context` call, each message part with `type: "media"` goes to the service with its
    `media` replaced by a handle, `{ "mempro.media": <n> }`, recorded in a table for that call.
    The answer's media parts get their original `media` object back from that table. An answer
    part naming a handle the call did not issue, or a media part with no handle, fails the call
    open, as a malformed answer does now.
  - Export, as named exports, the pure functions the test reads. The host reads only the
    module's `default` (`../opencode/packages/core/src/plugin/module.ts:98-104`, `:261-269`).
  - The comment above `WITHHELD_TOOLS` (line 24): drop "(SPEC §1.1)".
- New `opencode-plugin/index.test.ts`, run by `bun test`.
- New fixture `opencode-plugin/testdata/opencode-v2.6.3/session.context-media.json`: a captured
  `session.context` input holding an image, never hand-authored (see Work).
- `justfile` (the shell-dsl seat's, written before the TypeScript work starts): one recipe,
  `plugin-test`, runs `bun test` over `opencode-plugin/`, with `effect` resolvable for
  `index.ts`'s runtime import. Its package is test tooling, not a plugin dependency
  (CONVENTIONS "TypeScript usage limited to plugin" binds the plugin's imports): pin `effect`
  4.1.0, v2.6.3's own version, in a manifest the recipe writes under `bin/`. Whatever it installs
  goes under `bin/`. The recipe reads nothing from `../opencode`: no test verifies against it.
- `PROJECT_DOCS/ARCHITECTURE/plugin-route/integration-shape.md`: after the sentence ending "so no
  field of opencode's message model is lost in transit" (`:20`), state that the plugin sends a
  media part's `media` as a handle and restores the original object from the answer.
- `ROADMAP.md`: remove ticket B20 (`grep -n '^### B20' ROADMAP.md` → `329`).

**Facts:**
- In v2.6.3 a media part is `{ type: "media", media: Media.Asset, … }`
  (`../opencode/packages/ai/src/schema/messages.ts:91-97`). `Asset.mediaType` is an instance
  field set in the constructor, and `toJSON()` returns only `source`, `info` and `native`
  (`../opencode/packages/ai/src/media.ts:103-153`). `post` sends `JSON.stringify(payload)`
  (`opencode-plugin/index.ts:90`), so the part reaches the service without `mediaType`. The
  service returns the turn's messages as received (`internal/opencodehook/hookinput.go:229-248`),
  `isRequestMessage` checks only role and part type (`index.ts:142-149`), and opencode then reads
  `part.media.mediaType` (`../opencode/packages/core/src/session/model-request.ts:350`) into
  `Mime.essence`, which calls `.split` on it (`../opencode/packages/core/src/mime.ts:34`).
  Restoring `mediaType` alone is not enough: `Asset` also carries `inline()` and `kind`.
- `grep -l '"media"' internal/opencodehook/testdata/opencode-v2.6.3/*` → no output: no captured
  input holds a media part.
- The capture plugin and throwaway project from P2 are still in `.devpro-temp/oc-capture/`
  (`command ls .devpro-temp/oc-capture` → `captures plugin project`). It writes each hook input
  with `JSON.stringify`, which is the form `post` sends.
- `opencode run` attaches a file with `--file` / `-f`
  (`../opencode/packages/cli/src/commands/commands.ts:456-460`).
- `../opencode/package.json:78` pins `"effect": "4.1.0"`. `command -v bun` → `~/.bun/bin/bun`
  (1.4.5). Bun ignores `NODE_PATH` and its tsconfig `paths` resolver does not resolve a package
  directory, so `plugin-test` maps `effect` to its `dist/index` file through a tsconfig under
  `bin/` passed with `bun test --tsconfig-override` (tested by the shell-dsl seat; draft in
  `.devpro-temp/p9-draft/justfile`).
- `opencode-plugin/embed.go` embeds `index.ts` only (`//go:embed index.ts`), so the test file and
  fixture are not installed by `mempro init`. `cmd/init_test.go:94,191` read the embedded source,
  so `just test` covers the edit.
- `git grep -n 'SPEC §1.1' -- opencode-plugin/index.ts` → `24`.

**Work:** prepare the capture: a small PNG in `.devpro-temp/oc-capture/project/`, then stop and
return the project's absolute path and the command to run from it with released v2.6.3:
`opencode run --model <provider/model> --file <image> "Describe this image in one line."` The
session relays both to the user. Resumed after the user's run, check that a `session.context`
capture holds a part with `"type":"media"`, and check it for secrets. If one is present, stop and
report it. A home-directory path is accepted, as in P2's fixtures. Copy the capture unchanged to
the fixture path.

**Needs from the user:** one run of that command, choosing a model that accepts images.

**Tests** (each named by the defect it fails on):
- From the fixture, each media part's `media` is rebuilt as an instance of a test class that
  mirrors v2.6.3's `Asset`: an instance field `mediaType` and a `toJSON()` without it. The
  outbound encoding, then the inbound decoding of the encoded messages returned unchanged, gives
  back each media part with the very same object (`toBe`). Fails when a media part reaches
  opencode as its JSON form without `mediaType` (B20).
- An answer whose media part names a handle the call did not issue decodes to the fail-open
  result. Fails when the plugin applies a media part with no original object.

**Done-line:** `just plugin-test`, `just test`, `just docs-check-links`,
`just devpro-check-roadmap`, `just roadmap-check`. Cost about 257 s; `plugin-test` about 1 s.

### P10 — Composed answers and session events survive the wire

**Lifetime:** shipped. **Rating:** expert. **Covers:** I5 (TypeScript W1, W2).

**Seats**, in this order: `devpro:go-coder` for `internal/opencodehook/` and its tests; then
`devpro:typescript-coder` for `opencode-plugin/` and the ARCHITECTURE leaf.

**Precondition:** P9 has landed.

**Scope:**
- `internal/opencodehook/service.go`, `contextAnswer`: drop `omitempty` from `System`,
  `Messages` and `Tools`, so a composed answer always carries all three.
- `internal/opencodehook/hookinput.go`, `envelope`: add a field `Load`, JSON key `load`, the
  plugin load that stamped the envelope's `seq`.
- `internal/opencodehook/service.go`: for the `event` route, keep the highest `seq` applied per
  `load`, and drop an envelope whose `seq` is at or below it. Events are forwarded one at a time
  in `seq` order, so that rule drops only a retried duplicate.
- `opencode-plugin/index.ts`: one `crypto.randomUUID()` per plugin load, sent as `load` on every
  envelope. Event forwarding retries a call that got no HTTP answer (a transport error or
  timeout) up to 3 times, after 1, 2 and 4 seconds, before it forwards the next event. Each
  retry re-posts the same envelope, with the same `load` and `seq`, which the service's
  duplicate rule depends on. A call answered with any HTTP status is not retried. After the last
  attempt it fails open as now. One event can so hold the events behind it for at most about
  47 s (four 10-second RPC timeouts plus 7 s of waits). The retry is a named export the test
  reads.
- `PROJECT_DOCS/ARCHITECTURE/plugin-route/ordering-and-correlation.md`, the sequence-numbers
  bullet: state the `load` stamp, the retry, and the service dropping a duplicate.

**Facts:**
- `service.go:310-312`: `System`, `Messages`, `Tools` carry `omitempty`. `answer` sets all three
  non-nil (`service.go:494-505`; `systemPart`, `hookinput.go:193-204`; `historyMessages`,
  `hookinput.go:208-209`), so an empty one is dropped from the JSON. `parseContextAnswer`
  rejects an answer without arrays `system` and `messages` and an object `tools`
  (`index.ts:158-176`), so the request goes uncomposed.
- `index.ts:397-403` (`ctx.event.subscribe({ types: FORWARDED_EVENTS })`): each event goes
  through `call`, whose failure only counts and logs a fail-open (`failedOpen`,
  `index.ts:189-208`).
- `git grep -n 'envelope{' -- '*.go'` → `internal/opencodehook/service_test.go:70`, which sets
  fields by name and needs no change. `git grep -ln 'contextAnswer' -- '*.go'` →
  `service.go`, `service_test.go`.
- `git grep -n 'Seq' -- 'internal/opencodehook/*.go'` → `hookinput.go:15` (field),
  `service.go:520` (tool order), `service_test.go:70`. The service reads no `seq` for events yet.

**Tests** (each named by the defect it fails on):
- A `context` call whose tools are only `subagent` answers with `"tools": {}` present
  (`service_test.go`). Fails when an empty field is dropped and the plugin refuses the answer.
- The same `session.text.ended` envelope posted twice with one `load` and `seq` adds its text to
  the turn's response once. Fails when a retried event duplicates response text.
- The retry export, given a post function that fails once with no status and then answers,
  delivers once; given one that answers 422, calls it once (`index.test.ts`). Fails when a lost
  event RPC drops the event, or a refusal is retried.

**Done-line:** `just plugin-test`, `just test`, `just docs-check-links`.
Cost about 257 s plus the plugin recipes.

### P11 — A refused turn says why, and stale prompts retire

**Lifetime:** shipped. **Rating:** expert. **Covers:** I7 (Go C3, N5) and I10's diagnostic line
(Go N8).

**Seat:** `devpro:go-coder`.

**Precondition:** P10 has landed.

**Scope:** `internal/opencodehook/service.go`, `service_test.go`, and the `session` row of
ARCHITECTURE "Event log format".
- `begin`: a `turn.BeginTurn` error is kept as the refusal's cause on the registered prompt, so
  the `session.uncaptured-request reason=turn-not-opened` line gains `cause=` (sanitized), the
  line that `refusedIn` leads to (`compose`, `} else if refusedIn(sess, msgs) {`) included.
- When the error wraps `memops.ErrConflictingMarker` — every `JournalTurn` refuses with it once a
  `CommitTurn` failure has left the turn's marker (`turn.ErrMarkerRetained`,
  `internal/turn/phases.go:334`) — the service logs `session.warning reason=restart-required`
  once per service run.
- Every `session.uncaptured-request` line gains `messages=` (the input's message count),
  `last_user=` (the last user message's id) and `last_user_state=registered|refused|opened|unregistered`.
  `opened` needs the ids of user messages that opened a turn, kept per session.
- A registered prompt records its registration order, from a counter the service keeps (the
  envelope `seq` restarts with each plugin load). When a turn opens from a prompt, every other
  prompt of that session registered before it is dropped, refused ones included.
- Session ids in log lines go through `memops.SanitizeDetail` (`compose`, the `reason=other-session`
  line, `service.go:333`; `composeWithoutTurn`, `service.go:477`).

**Facts:**
- `begin` (`service.go:456-461`): `BeginTurn`'s error is discarded; `begin` returns `false, nil`.
- `internal/turn/turn.go:447-454`: `ErrMarkerRetained` — "every subsequent JournalTurn refuses
  the conflicting scope — so callers key on this to advise a restart". `phases.go:334` wraps it
  on a `CommitTurn` failure, which the service meets in `closeTurn`, not in `begin`.
  `git grep -n ErrMarkerRetained -- '*.go'` → `turn.go:454`, `phases.go:334` only.
- `git grep -n 'ErrConflictingMarker' -- 'internal/memops/*.go' 'internal/memops/fileadapter/*.go'`
  → `memops_recovery.go:23` (declared), `fileadapter_recovery.go:64,71,85,92` (wrapped). A test
  fails `CommitTurn` through `recordingOps` (`internal/opencodehook/service_test.go:22`), which
  embeds `memops.MemoryOps` and can override it.
- `prompt` (`service.go:302`) registers a prompt; `compose` (`:338-342`) opens the first
  registered, unrefused prompt found in the input; `begin` (`:462`, `delete(sess.prompts, msgID)`)
  deletes only the prompt that opened.
- `compose` (`service.go:350-365`): the `no-prompt` and `turn-not-opened` reasons;
  `composeWithoutTurn` (`:477`) writes the line.

**Tests** (each named by the defect it fails on):
- A prompt larger than the live-turn reserve (refused by `checkUserInput`, `internal/turn/phases.go:73`) logs
  `uncaptured-request` with a `cause=` naming the refusal. Fails when a refused turn logs no cause.
- After a `CommitTurn` failure that leaves the marker, several later prompts log one
  `warning reason=restart-required`. Fails when the restart advice is missing or repeated.
- A prompt refused earlier, whose message reappears in a later input after a newer prompt opened
  a turn, opens no turn. Fails when a stale prompt opens a turn from an old message ahead of the
  new one.
- Pinning: `TestTurnBoundaryAtNextPrompt`, `TestDecodeCapturedHookInputs`. Updating them is in
  scope only where the prompt retirement changes what they set up.

**Not checked by a runner target:** the `messages=`, `last_user=` and `last_user_state=` fields;
they are forensic and read by a person.

**Done-line:** `just test`, `just docs-check-links`. Cost about 257 s.

### P12 — The embedding index survives a failed build and a plugin detach

**Lifetime:** shipped. **Rating:** expert. **Covers:** I1, I7 (Go W5), and Go N2 (model ref),
N3, N4.

**Seats**, in this order: `devpro:shell-dsl-coder` for the `justfile` line; then
`devpro:go-coder` for everything else in Scope.

**Precondition:** P11 has landed.

**Scope:**
- `internal/opencodehook/hostchannel.go`:
  - `poll` decides at entry, before `polls++`, whether the poll is an attach: a new `instance`,
    or no poll held and the last one ended disconnected or more than `detachGrace` ago. An
    attach logs the detach it ends (`recall.embed-error reason=no-plugin`) if none was logged,
    and calls the channel's attach callback.
  - `observe` logs under the lock, or re-checks the state before logging, so the change lines
    keep the order of the states they record (N3).
  - A request whose response encode fails in `poll` fails its waiter at once (N4).
  - The model reference goes through `memops.SanitizeDetail` in log lines (N2).
- `internal/opencodehook/service.go`: the attach callback replaces `onReady` as the trigger;
  `onReady` and its `newHostChannel` parameter go (`git grep -n newHostChannel -- '*.go'` →
  `hostchannel.go:105`, `service.go:120`). If
  the index is not prepared, it starts `prepareRecall`; if prepared, it runs the recaller's
  catch-up. While embedding is available and the index is unprepared or has misses, the same
  runs again on a backoff from 30 s doubling to 10 min, stopped by `Stop`.
- `internal/recall/measure/` (`measure.go`, `veccache.go`):
  - `Prepare` no longer fails when one thread's embedding fails: the reconcile leaves that
    thread out of the snapshot, counts it as missed, and goes on. An
    `model.ErrEmbedderUnavailable` ends the pass, with the rest counted missed. `Prepare`
    still fails on a store error. A pass with misses logs `recall.index-degraded missed=<n>`.
  - A new method on `*Service`, `CatchUp(ctx) int`, enqueues `AddThread` for each thread absent
    from the live snapshot or whose last index job failed, and returns the count. It embeds and
    publishes nothing itself: the snapshot keeps its two publishers, the indexer's swap and
    `RebuildTrees` (`measure.go:302-315`).
  - `processJob` records the threads whose job failed, for `CatchUp`.
- `justfile` (the shell-dsl seat's, written before the Go work starts): add
  `./internal/opencodehook` to `RACEPKGS`, with a line in its comment ("`prepareRecall`
  goroutine; per-request handlers").
- `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`: the Readiness
  bullet states the attach rule, the degraded build, and catch-up at attach and on backoff. At
  `:38`, "An opencode without the route never attaches for embeddings" becomes: the plugin
  attaches and reports `no-route`.
- ARCHITECTURE "Event log format", `recall` row: `index-degraded`.
- `ROADMAP.md`: remove the ticket "### Flush-job re-enqueue on failure."
  (`grep -n '^### Flush-job' ROADMAP.md` → `441` at `5e27796`, higher after P9); catch-up
  re-indexes a thread whose job failed.

**Facts:**
- `hostchannel.go:174-183`: `poll` sets `c.polls++` (`:179`), then calls `observe` (`:183`), so
  `reasonLocked` (`:124-134`) never sees the plugin gone at a poll. `observe` calls `onReady` only
  when the reason changes to `""` (`:136-154`).
- `service.go:128-156`: `prepareRecall` sets `prepared` only on success; its doc comment says "a
  failed build runs again at the next" change into available, which a re-attach never produces.
- Until `prepareRecall` succeeds, the session `State`'s recaller is the default
  `measure.NewService(ops, nil)` (`internal/turn/turn.go:280`), which never embeds, so nothing
  calls `embed`, the other place `observe` runs (`hostchannel.go:240`).
- `measure.go:464-469`: a reconcile error fails `Prepare`. `veccache.go:290-293`: one thread's
  failed `Embed` fails the reconcile (`reembed <id>: …`).
- `measure.go:557` `AddThread` and `:595` `EnqueueFlush` (a no-op before `Prepare` starts the
  indexer, `:596-598`); `:708` `processJob` logs and drops a failed job.
- The `Recaller` interface's `Prepare(ctx context.Context) error` (`measure.go:203`) keeps its
  signature. `CatchUp` is on the concrete type only, which the service holds
  (`service.go:73`, `recaller *measure.Service`), so the doubles
  (`git grep -n 'Prepare(context.Context) error' -- '*.go'` → `internal/scenarios/sim/sim_test.go:1971`,
  `internal/turn/flush_hook_test.go:27,215`) do not change.
- `justfile:264-266`: `RACEPKGS` lacks `./internal/opencodehook`; its comment at `:242-244`
  admits a package that "launches a goroutine in non-test code".

**Tests** (each named by the defect it fails on):
- A reconcile where one thread's embedding fails installs the index with the other threads, and
  a later `CatchUp` indexes the failed one (`internal/recall/measure`); the build logs
  `recall.index-degraded missed=1`. Fails when one thread's failure leaves no embedding index, or
  the degraded build goes unlogged.
- A fake plugin fails the first build's document batch, then re-attaches with the same instance
  after a gap longer than `detachGrace`; and, separately, with a new instance. Each ends with the
  embedding recaller installed. Fails when a failed build is never retried (I1).
- Turns close while a slow fake plugin holds the build's document batch, run under
  `just test-race`. Fails on a data race between `Prepare` and the phases.
- Pinning: `TestUnknownModelStopsRequestsUntilNextAttach`,
  `TestQueryEmbeddingWithoutPluginFailsAtOnce` (`hostchannel_test.go`), and the `Prepare` tests
  in `internal/recall/measure` (`git grep -ln 'Prepare(' -- 'internal/recall/measure/*_test.go'`
  → `indexer_internal_test.go`, `intra_recall_test.go`, `lifecycle_internal_test.go`,
  `measure_test.go`, `treecache_service_test.go`, `veccache_test.go`). None states that one
  failed embedding fails `Prepare`. If one fails, stop and report the test and its failure; do
  not edit it.

**Not checked by a runner target:** failing the waiter when `poll`'s response encode fails (N4);
the write failure it answers cannot be produced through `httptest` without a custom writer, and
the change is a few lines read in review.

**Done-line:** `just test`, `just test-race`, `just DURATION=1d sim-fidelity` (against the
unchanged baselines), `just docs-check-links`, `just devpro-check-roadmap`, `just roadmap-check`.
Cost about 386 s (257 + 70 + 59).

### P13 — The query embedding keeps the newest text and reports its time

**Lifetime:** shipped. **Rating:** expert. **Covers:** I2.

**Seats**, in this order: `devpro:go-coder` for `internal/` and the ARCHITECTURE leaves; then
`devpro:typescript-coder` for `opencode-plugin/`.

**Precondition:** P12 has landed.

**Scope:**
- `internal/recall/measure/measure.go`, `embedQuery`: the query text is cut to a new
  `maxQueryEmbedChars = 8000` bytes by keeping its end, the newest content, at a UTF-8 rune
  boundary. `truncateForEmbed`, which documents use, is unchanged.
- `internal/opencodehook/hostchannel.go`, `hostEmbedder.EmbedQuery`: each query that is sent logs
  `recall.query-embed ms=<n> outcome=ok|failed`. An unavailable embedder sends nothing and logs
  nothing, as now.
- `opencode-plugin/index.ts`, `hostChannel`'s `run` (`const run = (req: HostRequest) =>`): the
  `embed` call times out after 120 s and posts a `failed` result.
- `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`, the Timeouts
  bullet: the query cap and its kept end, and the duration line. ARCHITECTURE "Event log format",
  `recall` row: `query-embed`.

Left to the next design: an embedding query off the critical path, such as a vector one step
behind, and the 2-second bound, which the `query-embed` lines re-measure. P17 files the ticket.

**Facts:**
- `internal/turn/recall.go:173-186`: the query text is the prompt, then each newest delta, then
  the model's text, joined in that order.
- `measure.go:39` `const maxEmbedChars = 28000`; `measure.go:1158-1178` `embedQuery` passes the
  text through `truncateForEmbed` (`:1777-1782`), which keeps the first 28000 bytes and may split
  a rune.
- `hostchannel.go:28` `queryTimeout = 2 * time.Second`; the plugin's forked `embed` has no bound
  (`index.ts:268-284`, the `embed({ model: { providerID: info.providerID, … } })` call).
- The in-process loop composes with no tool steps or model text between compositions
  (`internal/turn/turn.go:609-619`; `AddModelText` has one caller,
  `internal/opencodehook/service.go:386`), so sim queries stay under the cap, and the 1d fidelity
  run passes against the unchanged baselines. A difference fails the package: stop and report the
  metrics that moved.

**Tests** (each named by the defect it fails on):
- A query text longer than the cap reaches the embedder as its last `maxQueryEmbedChars` bytes or
  fewer, valid UTF-8, ending with the text's end (`internal/recall/measure`). Fails when the
  newest text is cut, or a rune is split.
- A query through `hostEmbedder` with a fake plugin that answers logs one `recall.query-embed`
  line with `outcome=ok` and an `ms=` value (`hostchannel_test.go`). Fails when a query's time
  and outcome go unlogged.

**Not checked by a runner target:** the plugin's 120-second bound.

**Done-line:** `just plugin-test`, `just test`,
`just DURATION=1d sim-fidelity` (against the unchanged baselines), `just docs-check-links`.
Cost about 316 s plus the plugin recipes.

### P14 — Plugin setup and the host channel recover from service restarts

**Lifetime:** shipped. **Rating:** expert. **Covers:** I5 (TypeScript W4, N2).

**Seats**, in this order: `devpro:go-coder` for `internal/opencodehook/`; then
`devpro:typescript-coder` for `opencode-plugin/` and the ARCHITECTURE leaf.

**Precondition:** P13 has landed.

**Scope:**
- `opencode-plugin/index.ts`:
  - Setup runs in a loop forked from the plugin's setup, so hook registration does not wait on
    it. It retries an unanswered setup after 1 s, doubling to 30 s. Once answered with an
    embedding model, it runs the host channel. When the channel ends (no HTTP answer, 404 or
    422), the loop runs setup again, after 60 s for a 404 or 422. Each run of the channel is a
    new `instance`.
  - The fallback in `run` (the `embed === undefined || info === undefined ? postResult(…)` branch)
    posts the error kind of the status it reports: `no-route` or `unknown-model`.
- `internal/opencodehook/hostchannel.go`: a result of kind `no-route` fails its request as
  unavailable and does not mark the attachment refused.
- `internal/opencodehook/service.go`, `setup`: the `warning reason=unsupported-opencode` line is
  logged once per service run for each reported version, since setup now runs again after each
  channel loss.
- `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`, Readiness:
  setup is retried until the service answers, and runs again after the channel loses the
  service, so a service started after opencode, or restarted with another embedding model, is
  picked up.

**Facts:**
- `index.ts:313-314` (`const setup = yield* call("setup", …)`): setup is called once; the channel
  starts only from that answer.
- `hostChannel`'s poll loop, `if (res.status === 404 || res.status === 422)` (`index.ts:303-306`):
  a 404 or 422 ends the channel for the life of the plugin.
- `run`'s fallback (`index.ts:261-267`): with `status` `no-route` it posts kind `unknown-model`;
  `result` (`hostchannel.go:223-226`, `refused := res.Error != nil && res.Error.Kind ==
  embedUnknownModel …`) then marks the attachment refused, and the service logs
  `reason=unknown-model`.
- `setup` (`service.go:267-269`) logs the version warning on every call.

**Tests** (each named by the defect it fails on):
- A posted result of kind `no-route` leaves no `recall.embed-error reason=unknown-model` line
  (`hostchannel_test.go`). Fails when a missing embed route is reported as an unknown model.
- Two setup calls reporting the same unsupported version log one `warning
  reason=unsupported-opencode` line. Fails when each re-setup repeats the warning.

**Not checked by a runner target:** the setup loop and the channel's restart; nothing runs
opencode in the loop (ROADMAP A4).

**Done-line:** `just plugin-test`, `just test`, `just docs-check-links`.
Cost about 257 s plus the plugin recipes.

### P15 — Token usage per request, the ceiling's lower bound, and hook timing

**Lifetime:** shipped. **Rating:** expert. **Covers:** I3, I7 (Go W4, W7's logging, N1, N10).

**Seat:** `devpro:go-coder`.

**Precondition:** P14 has landed.

**Scope:**
- `internal/opencodehook/service.go`:
  - Each `session.step.ended` with tokens logs
    `model.request-usage input=<n> cache_read=<n> cache_write=<n> output=<n> ceiling=<n> turn=<n>`.
  - The open turn keeps the usage of the step with the most prompt tokens, not the last one, and
    passes it to `turn.IngestModelResponse`, so the existing ceiling check covers the turn's
    largest request.
  - `ceilingFor`: a context limit at or below the output reserve is an error, and the `context`
    call is refused (ARCHITECTURE "Failure handling": refuse input that fails a boundary check).
    `ceilingFor` gains an error return; its one caller is `compose`
    (`git grep -n 'ceilingFor(' -- '*.go'` → `service.go:349`, plus the definition at `:408`).
  - `endpoint`: the `hook-refused` line gains `seq=` and `version=` (sanitized). A call whose
    handling, lock wait included, takes longer than 5 s, half the plugin's 10-second RPC timeout,
    logs `session.hook-slow hook=<route> ms=<n>`.
- `internal/opencodehook/hookinput.go`, `toolInput`: remove `Codemode` and `MessageID`, which
  nothing reads.
- ARCHITECTURE "Event log format": `model` row (`request-usage`), `session` row (`hook-slow`;
  the `hook-refused` fields).
- `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`: the "Open:"
  line's `internal/turn/turn.go` becomes `internal/turn/phases.go` (`IngestModelResponse`), and
  the leaf states the per-request usage line.
- `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/token-ceiling-and-model-context-window.md`:
  the check after the response reads the turn's largest request; a context window at or below
  the reserve is refused.

Left to [D3](ACTIVE_PLAN_REVIEW.md) ("What a turn is, and step-boundary delivery"): which steps
form a turn, and so what `turn=` names and which requests one ceiling check covers.

**Facts:**
- `event`, the `session.step.ended` branch (`service.go:666-669`, `o.usage = model.Usage{…}`):
  each step overwrites `o.usage`.
- `internal/turn/phases.go:248-266`: one ceiling check per turn, from `usage.PromptTokens`;
  `model.inference-telemetry` is logged only when `usage.HasTelemetry()` (`:263`), which the
  service's usage never sets (`internal/model/client.go:261`).
- `ceilingFor` (`service.go:408-418`) with `memops.BudgetForCeiling` (`internal/memops/memops_types.go:392-395`):
  a ceiling of 0 or less becomes `DefaultTokenCeiling` (200000).
- `endpoint` (`service.go:198-200`, `:208`): a refusal logs only `hook=` and `error=`.
- `git grep -n '\.Codemode\|\.MessageID' -- 'internal/opencodehook/*.go'` → `service.go:299,302`
  and `service_test.go:154,155`, all on `promptInput`; `toolInput`'s fields are unread.
- `git grep -n 'inference-telemetry' -- PROJECT_DOCS` → the Model access leaf `:6`, `:11`; Event
  log format `:44`; Hook-driven turn phases index `:21`. Hook-driven turn phases `:21` and Event
  log format `:44` stay as they are.
- `TestCeilingFromModelLimits` posts through `harness.post`, which fails the test on any
  non-200 answer (`service_test.go:76-78`), so a refused row needs its own request path.
- `internal/clock` offers no settable profiling clock (`grep -n '^func ' internal/clock/*.go` →
  `Timeline`, `SetTimeline`, `Profiling`, `Since`, …; only the timeline is settable).

**Tests** (each named by the defect it fails on):
- A turn with two steps, the first over the ceiling and the second under it, logs
  `system.context-ceiling-breach` at close. Fails when only the last step is checked.
- The same two steps log two `model.request-usage` lines, each with its four counts. Fails when
  per-request usage goes unlogged.
- `TestCeilingFromModelLimits` gains a context limit at or below the reserve, which the service
  refuses. Fails when the smallest window gets the 200000 ceiling. Updating its table is in scope.
- A call refused for having no input logs `hook-refused` with the envelope's `seq=` and
  `version=`. Fails when a refusal carries no envelope details.

**Not checked by a runner target:** `session.hook-slow`. Producing it takes a real 5-second
handler, and the profiling clock has no fake.

**Done-line:** `just test`, `just docs-check-links`. Cost about 257 s.

### P16 — Identifiers stop at markdown delimiters, and a SHA needs a hex letter

**Lifetime:** shipped. **Rating:** expert. **Covers:** I8.

**Seat:** `devpro:go-coder`.

**Precondition:** P15 has landed.

**Scope:**
- `internal/memops/memops_symbols.go`: `URLProseRE` and `FilePathProseRE` exclude `` ` `` and `*`
  from their characters, and `FilePathProseRE` also `(`, `)`, `[` and `]`. A hex-ID match needs
  at least one letter `a`–`f`, by one predicate in `memops` that both the extractor and
  `IsHighSpecificity` use.
- `internal/turn/extract.go`: `identifierMatches` uses that predicate.
- `PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/symbol-normalization.md`: state the
  boundary characters of identifier extraction and the hex-letter rule.
- Tests in `internal/turn/extract_test.go` and `internal/memops/memops_symbols_test.go`.

**Facts:**
- `memops_symbols.go:52` `https?://[^\s)\]]+` admits `*` and `` ` ``; `:60-67` the path classes
  `[^\s<>"']` admit both, and `(`; `:74` `\b[0-9a-f]{7,40}\b` accepts all-decimal runs.
  `extract.go:20` trims only ``.,;:!?'"`` from URLs.
- The patterns have two consumers: `internal/turn/extract.go:42-64` and
  `memops.IsHighSpecificity` (`memops_symbols.go:92-99`), read by `internal/turn/history.go:286`
  and `projection.go:160`.
- An abbreviated SHA of 7 characters is all decimal with probability (10/16)^7 ≈ 3.7%; those are
  no longer extracted.

**Tests** (each named by the defect it fails on):
- `` **`tophat/app.js`** ``, `` (`griddle/server.py`) `` and `http://127.0.0.1:8000**` yield
  `tophat/app.js`, `griddle/server.py` and `http://127.0.0.1:8000`; `12937731` yields no
  identifier. Fails when an anchor keeps a markdown delimiter, or a decimal number is read as a
  SHA.
- `TestIsHighSpecificity` gains an all-decimal 8-digit case, `false`. Fails when the classifier
  and the extractor disagree on hex IDs.
- Pinning: `TestDeterministicExtractURL`, `…FilePath`, `…HexID` (`extract_test.go:28,43,57`),
  `TestIsHighSpecificity` (`memops_symbols_test.go:155`).

**Done-line:** `just test`, `just DURATION=1d sim-fidelity`, `just docs-check-links`. If the
fidelity run reports a difference, stop and report the metrics that moved; the session decides
the re-record. Cost about 316 s.

### P17 — ROADMAP tickets and project-document corrections

**Lifetime:** persistent. **Rating:** expert. **Covers:** I9, I10's ticket, I11, I12; files
D1–D7.

**Seat:** `devpro:prompt-engineer`: every edit is ROADMAP or project-document text.

**Precondition:** P15 has landed. May run concurrently with P16, which edits none of these
files.

A ticket states its facts itself and does not cite `ACTIVE_PLAN_REVIEW.md`, which is deleted when
the plan lands. Each Pending-decision ticket's question, evidence and recommended option come
from its decision's section of `ACTIVE_PLAN_REVIEW.md` ("Decisions for the user"), and each new
Part B ticket's from the I-group named beside it; the ticket restates them. P9 and P12 have
edited `ROADMAP.md`, so every ROADMAP location below is given by heading or quoted text; the line
numbers are at `5e27796`.

**Scope, `ROADMAP.md`:**
- "Pending decisions": one ticket per held decision, each stating the question, the evidence,
  the recommended option as an option, and "Decide in the next design."
  - U13, from D1: the symbolic recall measure cannot reach its bars on a thread with history.
  - U14, from D2: a failed execution is retracted like a user interrupt, and execution events
    cannot be matched to a turn.
  - U15, from D3: what a turn is, and step-boundary delivery.
  - D4 goes into the ticket "### U9 Restart persistence": add the demo's evidence (after a
    restart, "please continue" was answered against the wrong thread), and add option (d),
    rebuild in-run history and the turn counter from memory's committed turn excerpts and state
    the owner-default thread to the model, as the recommended option. Options (a)–(c) stay.
  - U16, from D5: recognition by display line, with the display lines' thread state `ACTIVE`,
    which the model read as active-set membership (I11's Lows, Architect N5).
  - U17, from D6: finished threads holding active slots.
  - U18, from D7: `mempro init` and an opencode config with comments (SPEC §8.1 against A12).
- Remove the ticket "### Recall precision/recall tuning, deferred until data demands it."
  (`:415`): U13 supersedes it, and its "5 anchors" premise is false.
- New Part B tickets, after B19 (P9 removed B20), each with its id in the heading:
  - B21. The embedding query runs on the composition's critical path. (I2: a vector one step
    behind; the 2-second bound, re-measured from `recall.query-embed`.)
  - B22. Turn close and the day barrier run inside the next prompt's hook RPC. (I7 W7: moving
    post-commit gc and save off it; evidence from `session.hook-slow`.)
  - B23. Shell-tool commits and shell output are not observed. (I10: `fs.commit`,
    `user.shell-capture`, and a background `!` command's completion, which composes with no
    turn; A8.)
  - B24. The simulation does not drive tool steps or model text through the phases. (I9.)
  - B25. The service writes no `session.started` / `session.ended` line. (I11.)
  - B26. No checkpoint is taken after a project is created. (I11.)
  `git grep -n -w -E 'B2[1-6]' -- ROADMAP.md PROJECT_DOCS` → no output: the ids are free.
- A Maintenance ticket listing the "not built" markers in ARCHITECTURE that name no ticket, left
  as they are by this package:
  `git grep -n -i 'not built' -- PROJECT_DOCS/ARCHITECTURE` → among others `career-memory.md:5`,
  `memory-vetting.md:5,9`, `many-projects-one-career.md:5`,
  `recall-paths-four-ordered-by-cost/index.md:18`,
  `the-model-drafts-deterministic-code-writes.md:11,13,14`, `store-directory-layout.md:21`.
  Re-run the search after the SPEC item's edits below and list every hit that names no ticket.
  Any move of the §2.6.1 cross-project clause names ROADMAP "Cross-project recall". The ticket
  also lists hits that name a ticket in neither of the CONVENTIONS bullet's two forms, such as
  `integration-shape.md:12` ("not built: the instructions and tool-definition slots, ROADMAP
  A6, A7").
- "### B16. Judgments through the host.": the sentence "No such request path exists" is false;
  the host-request channel exists and carries embeddings. The ticket becomes: add a
  text-generation request kind to it (released v2.6.3 offers `generate.text`,
  `../opencode/packages/client/src/effect/api/api.ts:1652`) and route the judgments over it.
- "### U7 Plugin failure policy": delete the stranded lines beginning "never enters memory,
  whatever opencode's transcript shows" (`:35-36`), and "**decide before A9 finalises.**"
  becomes "**Decide in A9.**"
- "### A10.": delete "Needs session IDs from the plugin."; every hook input carries
  `sessionID`.

**Scope, project documents:**
- ARCHITECTURE "Event log format" `session` row (`event-log-format.md:42`): `checkpoint-error`
  loses "not built" (`internal/opencodehook/service.go:238` emits it); `started` and `ended` cite
  B25.
- ARCHITECTURE "Event observation" (`event-observation.md`): the `fs.commit` and
  `user.shell-capture` rows cite B23; the `user.prompt` row says the prompt hook registers it and
  cites "Hook-driven turn phases" for when its turn opens, instead of restating it
  (`hook-driven-turn-phases/index.md:11-13` states it).
- ARCHITECTURE "Testing as the measurement instrument" (`index.md`): state that the in-process
  loop composes once per attempt with no tool steps or model text between compositions, so the
  simulation does not measure the production composition query; cite B24.
- Token ceiling leaf (`token-ceiling-and-model-context-window.md`; P15 has edited it, so anchor
  on the quoted text):
  - Replace "The default `context.token-budget` (200000, SPEC §2.6.1) is the token ceiling
    composition enforces." with: "The token ceiling composition enforces is
    `memops.DefaultTokenCeiling` (200000). Not built (ROADMAP "Directive-file plumbing for the
    §2.6.1 parameters"): reading `context.token-budget` (SPEC §2.6.1) in its place."
  - In "enforces as the token ceiling the smaller of `context.token-budget` and `limit.context`",
    replace "`context.token-budget`" with "`memops.DefaultTokenCeiling`".
  - Delete ", and the transcript tail and the current turn's messages are bounded with the rest
    of the request against that ceiling (SPEC §3.1)", which the "What it does not" sentence
    contradicts; the sentence ends "…from that ceiling (SPEC §3.1), as follows."
  - Facts: `git grep -n 'token-budget' -- '*.go'` → comments only, `memops_types.go:322`,
    `turn.go:102`.
- `turn-transaction-and-journal.md:17`: "(not built; SPEC §3.11)" after the project-creation
  checkpoint cites B26.
- ARCHITECTURE "Tense" (`tense.md`): drop `internal/turn/probe_phases.go`, which no other leaf
  names (`grep -rln probe_phases PROJECT_DOCS` → `tense.md` only); the other prototype names are
  used by "opencode-in-loop harness". In `:5`, replace `A statement the code does not yet meet
  says "not built".` with `A statement the code does not yet meet carries the "Not built" marker
  (CONVENTIONS "Document conventions").`
- SPEC §3.4 (`3.4-recall-matching/index.md:47-49`): replace "(no embedding route, an unknown
  model, a failed or slow request; [§8.2.1](…8.2.1-model-access-through-the-host.md))" with:
  "(no embedding route or a failed or slow request,
  [§8.2.1](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.1-model-access-through-the-host.md);
  an unknown model,
  [§8.2.2](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md))".
- CONVENTIONS "Document conventions": add this bullet, verbatim. The plan's approval is the
  owner's approval of this text.

  `- **Not built** marks an ARCHITECTURE statement the code does not yet meet, in one of two
  forms: a sentence opening "Not built (ROADMAP X):", or "(not built, ROADMAP X)" inside a
  sentence. X names the ROADMAP ticket that holds the work: its id (A8, B17), or its heading in
  quotes where it has none. SPEC states the required outcome and may be ahead of the code; it
  needs no such marker.`
- SPEC: remove every "not built" statement except §1.4's (`git grep -n -i 'not built' --
  PROJECT_DOCS/SPEC` → 14 hits at `5e27796`; re-run the search). Each hit takes one of three
  forms; the outcome text around each removal stays as written.
  - (a) A marker sentence or paragraph: delete it, its "Until …" clause included. §1.3
    (`1.3-opencode-content-in-composed-requests.md:10-11`), §1.6 (`1.6-resume.md:8-9`), §1
    (`index.md:19-21`, the whole "Not built:" paragraph), §3.1 "Slots for opencode content"
    (`:11-12`), §8.2.1 (`:11-14`).
  - (b) A marker clause inside a sentence that states an outcome: delete only the parenthetical
    or clause, with the punctuation that joins it. §2.6.1 (`:11`, the YAML comment's
    "; cross-project recall is not built (§3.2)"), §4.1 (`:19-21`, each "(not built, ROADMAP
    A12)"), §8.1 (`index.md:5`, "(not built, ROADMAP A12)"), §4.5.8 (`:150-151`: the sentence
    ends at "is never re-ingested.").
  - (c) A sentence that states only current behavior: delete it. §3.4 (`index.md:40-41`, "Signal
    3 is not built … signals 1 and 2 alone."); in-context exclusion
    (`recall-skips-content-already-in-the-request-in-context-exclusion.md:5-7`, from "An
    intra-thread match" to the sentence's end, "nothing yet delivers" included).

  Where removed text states current behavior, find the ARCHITECTURE leaf for it: run
  `git grep -n -i 'not built' -- PROJECT_DOCS/ARCHITECTURE` and take a leaf whose marker names
  the same ticket; failing that, a leaf that cites the same SPEC §. If that leaf already states
  the current behavior, add nothing; check whether it carries the marker with the ticket, and
  report which. Otherwise add to it two sentences: `Not built (ROADMAP X): <the outcome the SPEC
  text required>, SPEC §n.`, then the current behavior in plain present tense; X is the ticket
  the SPEC text named, and the marker form is the CONVENTIONS "Document conventions" bullet's.
  Where no leaf names the ticket or cites the §, create no leaf: report the hit as unplaced,
  quoting the removed text. At `3b8d2a9` every hit's behavior is already stated (§4.1 removes
  no behavior statement):

  | SPEC hit | Already stated at (ARCHITECTURE) |
  |---|---|
  | §1.3, §3.1 slots (A6, A7) | `plugin-route/injection-handling.md:8-10`, `plugin-route/integration-shape.md:12` |
  | §1 `index.md` (B5, B18) | `plugin-route/integration-shape.md:39,47` |
  | §1.6, §4.5.8 (A8) | `plugin-route/start-order-and-resume.md:11-12,17-18` |
  | §2.6.1 | `mechanisms/recall-paths-four-ordered-by-cost/index.md:18` |
  | §3.4 `index.md` | `recurring-patterns/the-model-drafts-deterministic-code-writes.md:12` (names no ticket) |
  | In-context exclusion | `mechanisms/recall-paths-four-ordered-by-cost/index.md:50-52` |
  | §8.1 (A12) | `plugin-route/integration-shape.md:85` |
  | §8.2.1 (B16) | `mechanisms/closing-a-thread.md:9-10`, `mechanisms/model-access-and-inference-telemetry.md:73` |

  Report every hit with its outcome: moved to <leaf>, already stated at <leaf>:<line> (marker
  with ticket: yes or no), or unplaced. The search re-run after the edit answers only §1.4
  (`1.4-evicted-content.md:13`).

Left to [D1](ACTIVE_PLAN_REVIEW.md) ("The symbolic recall measure cannot reach its bars on a
thread with history") and [D5](ACTIVE_PLAN_REVIEW.md) ("Recognition by display line…"): SPEC
§1.4 and §5.5 stating recall as an unconditional outcome. They are not edited here, §1.4's "Not
built (ROADMAP A6)" sentence and its "for which no mechanism yet exists" clause included.

**Done-line:** `just docs-check-links`, `just devpro-check-roadmap`, `just roadmap-check`. Cost
under 1 s each.

### P18 — README after the demo run, and the version bump

**Lifetime:** shipped (Kickoff decisions, Lifetimes: the README ships). **Rating:** expert.
**Covers:** I13; the plan's PATCH bump.

**Seat:** `devpro:tech-writer` (the version constant rides with it).

**Precondition:** P16 and P17 have landed.

**Scope:** `README.md`; `internal/version/version.go:29`
`const Substrate = "0.2.8"` → `"0.2.9"` (`grep -n 'const Substrate' internal/version/version.go`
→ `29:const Substrate = "0.2.8"`).

**Work**, by README section (`grep -n '^## \|^### ' README.md`):
- "What to expect" (`:115`): no recall promise. Recall runs at every composition; the
  maintainer's run logged no `recall.accept`; a recall shows as `recall.accept thr=<id>`, and its
  absence is not a setup fault. Add: use a fresh, empty project directory outside the mempro
  checkout, and ask for what only earlier turns hold, since an answer on disk proves nothing
  about memory.
- Quick Start: the demo project lives outside the mempro checkout, or opencode also loads the
  repository's own `.opencode` plugins. State that `init` comes before `serve`, which opens the
  store `init` creates. opencode's background server survives the TUI: after `init` or a
  provider-config change, run `opencode service stop`
  (`../opencode/packages/cli/src/commands/commands.ts:522-528`). A chat provider for long
  thinking turns needs `"timeout": false, "chunkTimeout": 120000` under its `settings`
  (`../opencode/packages/core/src/model-resolver.ts:664`). A model on a local endpoint needs
  its `limit` (`context`, `output`) and `modalities` (`input` including `"image"` where the model
  takes images) set in `opencode.json`: opencode does not take a local endpoint's capabilities
  from its `/v1/models` listing, and otherwise caps the model at 200000 context, 32000 output and
  text-only input. mempro's token ceiling reads `limit.context`, so an unset limit budgets
  against the cap, not the model's window. "Containing the demo" (`:139`) moves
  before its first use and says that the contained `HOME` hides the user's usual providers and
  credentials.
- "What the demo does not do" (`:129`): add what is still true after P9–P16, each with its
  ROADMAP ticket: a failed or aborted turn loses its prompt (U14); a service restart loses the
  current thread (U9); the topic tag shows in opencode's output (U3); placeholder thread
  summaries (B16); dormant recall not seen firing (U13). Released v2.6.3's symbolic-only run is
  stated as expected, not observed.
- "Where Settings Live" (`:170`): which file holds what and who writes it — the store
  (`mempro init`), the plugin, opencode's settings (`mempro init`), `~/.config/mempro/config.toml`
  (the user; `init` does not write it yet, A12).
- "Storage Layout" (`:272`): use `MEMPRO_HOME`, not `--home`, so `init`, `serve` and the plugin
  use one store. "How an opencode Session Relates to Memory" (`:165`): the cross-session tools
  are withheld, shown as `withheldRemaining=none` in the plugin's `mempro: setup` line.
- "Status" (`:282`): `:284` "The plugin route is not built" is false; it runs as the demo, and
  the remaining plugin-route work is ROADMAP Part A.

**Done-line:** `just docs-check-links`, `just test` (the version constant is compiled). Cost
about 257 s.
