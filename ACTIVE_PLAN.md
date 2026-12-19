# Plan: the host boundary — an opencode-neutral memory service

Written from the accepted design [ACTIVE_DESIGN/entry-point.md](ACTIVE_DESIGN/entry-point.md).
Plan base: commit `315545b`.

## Kickoff decisions

- **Run order.** P1 → P2 → P3 → P4 → P5 → P6 → P7 → P8 → P9. Each package starts only after
  the one before it lands, so no two packages run at once. The reasons: every code package
  shares the Go build, P6 applies deltas that describe the state after P5, and both P4 and P6
  edit `ROADMAP.md`.
- **Before P1.** Commit the plan, the status table, the design and any uncommitted change to
  `ROADMAP.md` before P1 is dispatched. No package's commit carries a hunk outside its Scope.
- **Retiring the hook-input wire.** The memory service and the plugin ship in one binary, so the
  wire changes on both sides in one commit (P3). P2 adds the new calls beside the old routes.
  The old routes stay served until P3 shows the new path working. P5 removes the old
  service-side decoding and names P3's done-line run as its precondition. P4 retires the
  `compaction.auto: false` config write, so it also names P3's run as its precondition.
- **Doc deltas land together in P6, after the code they describe.** Several entries describe
  the state after more than one code package. For example, the `internal/memservice/` row of
  [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md) covers P1's rename, P2–P3's calls
  and P5's removal. Until P6 lands, the contract documents lag the code. Each code package's
  commit body says that P6 updates them.
- **Delta links.** The fenced passages are written relative to their targets. The proof is that
  each `**As it stands:**` passage quotes its target's own links: for example,
  [§1.6 Resume](ACTIVE_DESIGN/spec-delta/1-6-resume.md) quotes `../4-user-surface/…`. P6 applies
  each passage verbatim and does not rebase it. `just docs-check-links` confirms the links, and
  `just devpro-check-design-deltas-applied` matches the passages as written.
- **Research reports keep their paths.** `OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md` and
  `OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` name `internal/opencodehook`. They are dated
  evidence and are not edited.
- **Version.** P7, the last shipped package before the review, bumps the Substrate PATCH from
  `0.2.9` to `0.2.10`, as CONVENTIONS
  [Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md)
  requires once per plan.
- **Risks no runner target checks.** P3's limit computation and plugin-answered compaction carry
  two risks. Both depend on live opencode behavior, so P8's manual demo step checks them:
  - opencode's background compaction can start up to 60000 tokens below the trigger. Source:
    `../opencode/packages/core/src/session/compaction.ts:190`, `PRECOMPUTE_LEAD = 60_000`.
  - a user's `compaction.buffer` setting moves opencode's trigger, and the plugin's 15% / 16000
    reserve does not read it. Sources: `context-usage.ts:799` reads `compaction.buffer`, and
    `compaction.ts:156` and `:162` hold `RESERVE_MIN = 16_000` and `RESERVE_SHARE = 0.15`.
  - These citations were read from the `../opencode` clone, which `git describe --tags` reports
    at `v2.6.4`.

## Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is in doubt, and run the smallest test that could fail
  (`just test-run <pkg> <regexp>`). The done-line battery runs once, at the package's end.
  Measured costs: `just build` takes a few seconds; `just test`, the checkpoint gate, about 35 s;
  `just plugin-test` a few seconds; `just test-race` about 52 s;
  `just DURATION=1d sim-fidelity` about 65 s. `just docs-check-links`, `just roadmap-check`,
  `just devpro-check-roadmap` and `just devpro-check-design-deltas-applied` take seconds each.
- No package edits `ACTIVE_PLAN_STATUS.md`, `ACTIVE_DESIGN/` or `../opencode`.
- Use the runner targets. No package adds a plugin type-check target.
- A test that fails on behavior its package does not say it changes is reported as a finding.
  It is never edited to pass.
- `index.ts` imports only the modules the host supplies (`effect`, `@opencode/plugin`).

## Facts

Each fact below was re-run at plan time. Each package re-runs the ones it acts on.

- `git grep -l 'opencodehook'` →
  `OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md`, `OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md`,
  `PROJECT_DOCS/ARCHITECTURE/module-map.md`, `PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md`,
  `ROADMAP.md`, `cmd/init_test.go`, `cmd/serve.go`, `internal/opencodehook/hookinput.go`,
  `internal/opencodehook/hostchannel.go`, `internal/opencodehook/hostchannel_test.go`,
  `internal/opencodehook/service.go`, `internal/opencodehook/service_test.go`, `justfile`.
- `git grep -l 'SupportedOpencode'` → `internal/opencodehook/service.go`,
  `internal/opencodehook/service_test.go`.
- `git grep -l 'opencodeplugin'` → `cmd/init.go`, `cmd/init_test.go`, `opencode-plugin/embed.go`.
- `git grep -l 'opencode-v2.6.3'` → `internal/opencodehook/service_test.go`,
  `opencode-plugin/index.test.ts`.
- `git grep -l 'hook-refused'` → the event-log-format leaf, `internal/opencodehook/hostchannel.go`,
  `internal/opencodehook/service.go`, `internal/opencodehook/service_test.go`.
- `git grep -l 'hook-slow'` → the event-log-format leaf, `ROADMAP.md`,
  `internal/opencodehook/service.go`.
- `git grep -l 'compaction.auto'` → three `OPENCODE_RESEARCH/` reports, the integration-shape,
  opencode-in-loop-harness and §8.1 opencode-settings leaves, `README.md`, `cmd/init.go`.
- `git grep -n 'Handler()' -- '*.go'` → `internal/opencodehook/service.go:249` (definition),
  `internal/opencodehook/service_test.go:91` (`harness.h`, which every service and host-channel
  test posts through, `newChannelHarness` included), `cmd/serve.go:55`.
- justfile, lines 15 and 24: `GOPKGS := "./cmd/... ./internal/..."` and
  `GOSRCDIRS := "cmd internal"`. `opencode-plugin/` is outside both, so `go vet`, `fmt-check`
  and `go test` in `just test` do not cover Go code there. `cmd/` compiles it as an import.
- `just devpro-check-design-deltas-applied` →
  `pairs: 60, landed: 0, pending: 60, drifted: 0, conflicting: 0, problems: 0`.
- `git tag` → no output. The repository is pre-release, so mechanisms are replaced outright, with
  no shim and no flag.

## P1 Rename the memory service package to `internal/memservice`

- **Lifetime:** shipped. **Rating:** mechanical.
- **Design:** [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md) and
  [Tense](ACTIVE_DESIGN/architecture-delta/tense.md) name the package `internal/memservice/`.
  Their doc pairs land in P6.
- **Scope:**
  - `git mv internal/opencodehook internal/memservice`, the files moved as they stand.
  - In `hookinput.go`, `hostchannel.go`, `hostchannel_test.go`, `service.go` and
    `service_test.go`, change the package clause to `package memservice`. Change the package
    doc comment to "Package memservice" and the error prefix `"opencodehook: clean-stop
    checkpoint"` in `service.go` to `"memservice: …"`.
  - In `cmd/serve.go`, change the import and every `opencodehook.` qualifier.
  - In `cmd/init_test.go`, change the import and the two `opencodehook.DefaultAddr` uses.
  - In `justfile`, change the `RACEPKGS` entry `./internal/opencodehook` and its comment line
    `internal/opencodehook     prepareRecall goroutine; per-request handlers`.
  - In `ROADMAP.md`, line 115 (U14) `internal/opencodehook/service.go` becomes
    `internal/memservice/service.go`. Line 439 (B21) `internal/opencodehook/hostchannel.go`
    becomes `internal/memservice/hostchannel.go`.
  - Do not edit the `OPENCODE_RESEARCH/` reports or the ARCHITECTURE leaves; P6 updates the
    leaves.
- **Check:** after the edit,
  `git grep -l 'opencodehook' -- cmd internal justfile ROADMAP.md` returns nothing.
- **Done-line:** `just build`, `just test`, `just test-race`, `just roadmap-check`,
  `just devpro-check-roadmap` pass.

## P2 Service: the seven protocol calls beside the old routes

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [Service protocol](ACTIVE_DESIGN/architecture-delta/service-protocol-new-leaf-project-docs-architecture-plugin-route-service-protocol-md.md)
  - [Event observation](ACTIVE_DESIGN/architecture-delta/event-observation.md), the service's
    half: a `tool` call's source and path become a delta
  - [Ordering and correlation](ACTIVE_DESIGN/architecture-delta/ordering-and-correlation.md)
  - [Hook-driven turn phases](ACTIVE_DESIGN/architecture-delta/hook-driven-turn-phases.md)
  - [Close ordering](ACTIVE_DESIGN/architecture-delta/close-ordering.md)
  - [Token ceiling](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md),
    the service's half
  - [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md): `plugin-connected`,
    `call-refused`, `call-slow`
  - Code delta [Failure handling](ACTIVE_DESIGN/code-delta/failure-handling.md), the service's
    checks
  - Code delta
    [Invariant for the production phase split](ACTIVE_DESIGN/code-delta/invariant-for-the-production-phase-split.md):
    no file under `internal/turn/` changes.
- **Scope:** `internal/memservice/service.go`, `internal/memservice/hookinput.go`, a new
  `internal/memservice/` file for the call bodies and their checks (the executor names it),
  `internal/memservice/service_test.go`, `internal/memservice/hostchannel_test.go`.
- **What lands:**
  - The seven calls `connect`, `prompt`, `compose`, `tool`, `event`, `session-status` and
    `session-mark` are handled by the methods `connectCall`, `promptCall`, `composeCall`,
    `toolCall`, `eventCall`, `sessionStatusCall` and `sessionMarkCall`. The unexported
    `callHandler()` serves them, with `/host/poll` and `/host/result` alongside. The old methods
    keep their names. The `context` route's method stays `compose`. `Handler()` keeps serving the old routes unchanged, and `cmd/serve.go` does not
    change. Both handlers share one `Service`, its lock, its session state and its turn core.
  - The compose core reads a host-neutral transcript: id, role, text and tool-call ids, the
    protocol's `transcript` entry. Opening, closing, held-result order and the response text
    come from that transcript. The old `context` route turns its decoded opencode messages into
    that transcript and keeps building its old answer. The new `compose` route answers
    `workingSet`, `history`, `from`, `bounded` and `maxTokens`, or `composed: false`.
  - `tool` builds its delta from `source`, `path` and `text`. A file source whose path names a
    missing or non-text file becomes a `tool.result` delta carrying `text`.
  - `event` handles three kinds:
    - `response-text` and `usage` correlate by `messageID`. `usage` logs `model.request-usage`
      and keeps the turn's largest prompt count.
    - `ended` with outcome `completed` closes the turn, and `failed` or `interrupted` aborts it.
    - The existing per-`load` `seq` deduplication applies to `event` calls.
  - `session-status` answers `turnsSinceMark`: the session's turns closed since its last
    `session-mark`. `session-mark` resets that count. The cadence of 8 moves to the plugin in P3.
  - `connect` logs `session.plugin-connected host_version=…` and answers the embedding model.
    Nothing compares the version.
  - Refusals:
    - HTTP 409 for any call other than `connect` whose `load` has no answered `connect` in this
      service run.
    - HTTP 422 for a body that lacks a required field, carries a `source`, `kind` or `outcome`
      the protocol does not name, or has a file source with no `path`. Every field is required
      except `limit.context`, `limit.output`, and `path` outside a file source.
    - Each refusal logs `session.call-refused call= seq= error=`. A call slower than 5 s logs
      `session.call-slow call= ms=`. The old routes keep `hook-refused` and `hook-slow` until P5.
- **Tests moved to the new calls (behavior unchanged):**
  - The harness gets two handler fields: `h` serves `callHandler()`, and `old` serves
    `Handler()`. `newChannelHarness` serves `h`.
  - The harness draws a `load` and posts `connect` for it before its first call.
    `TestStalePromptRetiresAcrossPluginLoads` uses a second load, which it connects too.
  - `post`, `serve` and `postEnvelope` send new-call bodies, which `prompt`, `compose`, `event`
    and `step` build.
  - `userMsg`, `assistantMsg`, `toolMsg` and `toolCall` give way to builders of `transcript`
    entries.
  - The direct posts in `TestToolResultsApplyInToolCallOrder`, `TestRetriedEventAppliedOnce`,
    `TestRestartAdvisedOnceAfterCommitFailure`, `TestStalePromptRetiresAcrossPluginLoads` and
    `TestCeilingFromModelLimits` move to new-call bodies.
  - The five old-path tests named below post through `old`, using the old envelope as they do
    today.

  The tests that use these helpers keep their assertions:
  - `TestTurnBoundaryAtNextPrompt`, `TestComposeRecallsFromModelText`,
    `TestLateTextOfClosedTurnDropped`, `TestToolResultsApplyInToolCallOrder`,
    `TestFileDeltaCarriesDiskBytes`, `TestRetriedEventAppliedOnce`, `TestRefusedTurnLogsCause`;
  - `TestRestartAdvisedOnceAfterCommitFailure`, `TestStalePromptRetiresWhenNewerOpens`,
    `TestStalePromptRetiresAcrossPluginLoads`, `TestCeilingCheckReadsLargestStep`,
    `TestStepUsageLoggedPerRequest`, `TestCeilingFromModelLimits`;
  - every test in `hostchannel_test.go`.

  `TestDecodeCapturedHookInputs`, `TestUnsupportedVersionWarnedOncePerVersion`,
  `TestAnswerWithholdsSubagent`, `TestComposedAnswerKeepsEmptyTools` and
  `TestRefusalCarriesEnvelope` stay on `Handler()`. They guard the old path while it is served.
- **Tests added, each with the defect it fails on:**
  - A call from a `load` with no answered `connect` gets 409 and a `call-refused` line. Defect:
    after a service restart, the service applies calls from a plugin load that never reconnected.
  - A body missing a required field, a `tool` call with an unknown `source`, a file source with
    no `path`, and an `event` with an unknown `kind` or `outcome` each get 422 and a
    `call-refused` line. Defect: a malformed call is applied silently. Examples are a tool result
    held under an empty call id, or a turn that never closes because the outcome was misspelled.
  - `connect` with two different `hostVersion` values logs `plugin-connected` with each version
    and logs no warning. Defect: service behavior depends on the opencode version (SPEC §1.9).
  - `session-status` counts turns closed since the last `session-mark`, and a mark resets it.
    Defect: the plugin's checkpoint compactions never come due, or come due on every idle.
  - A `tool` call with source `fs.read` whose path names a non-text file becomes a `tool.result`
    delta carrying the call's `text`. Defect: an image read is stored as a file delta with no
    usable content.
  - A `compose` answer's `from` is the index of the open turn's user message in the transcript.
    An uncaptured request's `from` is the index of the transcript's last user message. Defect:
    the request carries an earlier turn's messages, or drops the current turn's own.
- **Done-line:** `just build`, `just test`, `just test-race` pass. P2's report lists by name
  every symbol in `internal/memservice/` that, after P2, only the old routes reach. P5's brief
  carries that list.
- **Gap to surface:** the runner has no dead-code target, such as `deadcode` or
  `staticcheck -checks U1000` over `GOPKGS`, so an orphaned unexported symbol goes unflagged.
  Report this to the Go coder as a gap; this plan does not add the target.

## P3 Plugin: translate opencode into the calls; serve the new calls

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md): every pair
    except the Config pair and the ROADMAP A12 pair, which are P4's
  - [Event observation](ACTIVE_DESIGN/architecture-delta/event-observation.md), the plugin's half
  - [Injection handling](ACTIVE_DESIGN/architecture-delta/injection-handling.md): the plugin
    drops checkpoint-compaction messages. Sending slot content is not built (ROADMAP A6).
  - [Token ceiling](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md),
    the plugin's `limit`
  - [Model access and inference telemetry](ACTIVE_DESIGN/architecture-delta/model-access-and-inference-telemetry.md)
  - Code delta [Failure handling](ACTIVE_DESIGN/code-delta/failure-handling.md), the plugin's
    answer checks
  - [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md): `call-refused`
    for the host poll
- **Scope:**
  - `opencode-plugin/index.ts`
  - `opencode-plugin/index.test.ts`
  - `opencode-plugin/testdata/opencode-v2.6.3/`: copy into it, as they stand, the captured
    `0002`, `0004` and `0006` `session.context` files, the `0003` and `0005`
    `tool.execute.after` files and `0001-session.prompt.json` from
    `internal/memservice/testdata/opencode-v2.6.3/`. The originals stay until P5.
  - `internal/memservice/service.go`: `Handler()` returns what `callHandler()` returned. The old
    routes move to the unexported `oldHandler()`.
    - Referencing files: `service_test.go`, for the harness's `h` and `old` and the five
      old-path tests, and `hostchannel_test.go`, for `newChannelHarness`.
    - Search: `git grep -n 'callHandler\|Handler()' -- internal cmd`.
  - `internal/memservice/service_test.go`: also gains the wire-fixture test below.
  - `opencode-plugin/testdata/wire/`: the wire fixtures below.
  - `internal/memservice/hostchannel.go`: the poll-encode failure logs
    `call-refused call=host/poll` instead of `hook-refused hook=host/poll`.
  - `ROADMAP.md` line 450 (B22): "`session.hook-slow` lines (`hook=`," becomes
    "`session.call-slow` lines (`call=`,".
- **What lands in the plugin:**
  - **`connect`.** The setup loop becomes the connect loop. It retries an unanswered `connect`,
    waiting 1 s and doubling to 30 s. It calls `connect` again when the host channel ends, or
    when any call is refused with 409. Until a `connect` of this `load` is answered, every hook
    fails open. `hostVersion` is `ctx.app.version`.
  - **`prompt` hook.** Sends a `prompt` call. Once the service accepts it, the hook answers
    `delivery: queue`.
  - **`context` hook.** Sends `compose` with a transcript built from `input.messages`. Each
    entry carries the id, the role mapped to `user`, `assistant` or `other`, the assistant
    message's text parts joined, and its tool-call ids.
    - The `limit` comes from the model's limits. `output` is `limit.output`. `context` is the
      model's input window, the smaller of `limit.input` and `limit.context` where both are
      set, less the larger of 15% of that window and 16000.
    - From a `composed: true` answer the plugin assembles:
      - `system`: opencode's parts joined unchanged, then `workingSet`, as one part;
      - `messages`: the `history` entries that have text, as text messages, then
        `input.messages` from `from` on, less system-role messages and compaction parts; a tool
        result named in `bounded` gets that output;
      - `tools`: the input's, less `subagent`;
      - `options.maxTokens`: the answer's `maxTokens`.
    - An answer fails open, leaving the input as opencode built it, where `from` is not an
      integer from 0 to the transcript's length, a `history` entry lacks a string `role` and
      `text`, a `bounded` value is not a string, or `maxTokens` is not a positive integer.
      `composed: false` leaves the input unchanged.
  - **`tool.execute.after`.**
    - Source: `fs.read` for a successful `read`, `fs.write` for a successful `write` or
      `edit`, and `tool.result` otherwise.
    - `path`: the one the tool input names, sent for a file source.
    - `text`: the error's message, or the result's content as a string, or its text items
      joined by newlines.
  - **Events.**
    - `session.text.ended` → `response-text`; `session.step.ended` with tokens → `usage`.
    - `session.execution.succeeded`, `.failed` and `.interrupted` → `ended` with outcome
      `completed`, `failed` and `interrupted`.
    - `session.compaction.ended` → `session-mark`.
  - **`title` and `compaction` hooks.** The plugin answers both itself, with no service call:
    the title is the first line of the session's first user message, and the compaction result
    is the fixed placeholder summary.
  - **`experimental.idle`.** Calls `session-status`, and enqueues `session.compact` once
    `turnsSinceMark` reaches 8.
  - The media-handle code goes: `encodeMessageMedia`, `restoreMessageMedia` and
    `MEDIA_HANDLE_KEY`. No message crosses to the service, so the plugin assembles the request
    from the objects opencode built.
- **Tests changed (stated behavior moves):**
  - In `index.test.ts` "context call media", the test "each media part comes back holding the
    very object opencode built" becomes an assembly test, still read from
    `session.context-media.json`. Delete "a media part naming a handle the call did not issue
    fails the call open": the handle it pins is removed.
  - "setup and host channel recovery" becomes the connect loop's tests: the same waits, plus
    reconnect after 409.
  - "event forwarding retry" is unchanged.
- **Tests added, each with the defect it fails on:**
  - **Wire fixtures, shared by both suites.** `opencode-plugin/testdata/wire/` holds the
    `connect`, `prompt`, `compose`, `tool` and `event` bodies that the captured opencode inputs
    translate to, in capture order and under one `load`.
    - The plugin test fails when its translation of a captured input differs from that input's
      wire fixture.
    - A Go test in `internal/memservice/service_test.go` posts the same fixtures, in capture
      order, to `Handler()`. It fails when one is refused, or when the turn does not open on the
      prompt's message, apply both tool results, and close.
    - Defect: the plugin builds a body that the Go service refuses, or decodes differently from
      what the plugin meant. For example, a field name or shape (`messageID`, `toolCalls`,
      `limit`, `from`) disagrees, so every call is refused or misapplied in production while
      each side's own tests pass.
  - Translating the captured `session.context` and `tool.execute.after` files. Defects: the
    transcript misreads opencode's message ids, roles or tool-call ids, so no turn opens or a
    held result never applies; the tool body's source, path or text is wrong (the guard
    `TestDecodeCapturedHookInputs` gave on the service side).
  - Assembly against a captured input and a composed answer. Defects: the request's turn
    messages are not the very objects opencode built (media lost); a `bounded` output is not
    substituted; a system-role message or a compaction part leaks; `subagent` is offered.
  - Each malformed answer field above fails open. Defect: a malformed answer replaces the
    request.
  - The `limit` for a model with `limit.input` below `limit.context`, and for a small window
    where the 16000 floor wins. Defect: the composed ceiling reaches opencode's automatic
    compaction trigger.
  - `experimental.idle` enqueues `session.compact` at a `turnsSinceMark` of 8 and not at 7.
    Defect: the cadence drifts from the design's 8.
  - The `compaction` hook answers with the placeholder summary, and the `title` hook with the
    first line of the first user message, each without a service call. Defect: a compaction or a
    title makes a model request, or waits on the service.
  - `session.execution.succeeded`, `.failed` and `.interrupted` send `ended` with outcome
    `completed`, `failed` and `interrupted`, and `session.compaction.ended` sends
    `session-mark`. Defect: a turn never closes or aborts, or the checkpoint count never resets.
  - A hook that fires before this `load`'s `connect` is answered fails open and sends nothing.
    Defect: calls reach a service that refuses them, or a hook blocks on connect.
- **Done-line:** `just build`, `just plugin-test`, `just test`, `just test-race` pass. This run
  shows the new protocol path doing the job, and P4 and P5 name it as their precondition. Its
  evidence across the plugin–service seam is the wire-fixture tests in both suites. The two kickoff risks
  are not checked by this run. P8's manual demo step checks them.

## P4 `mempro init` installs the plugin in opencode's `plugins/`; mempro writes no opencode config

- **Lifetime:** shipped. **Rating:** expert.
- **Precondition:** P3's done-line run passed. P3 replaced what `compaction.auto: false` did:
  composed requests stay below opencode's trigger, and the plugin answers every compaction.
- **Design:**
  - [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md): the Config pair,
    the "Not built (ROADMAP A12)" pair, and its "For the plan" note
  - [§8.1 opencode settings](ACTIVE_DESIGN/spec-delta/8-1-opencode-settings.md)
  - [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md), the `cmd/` row
- **Scope:**
  - `opencode-plugin/embed.go`, or a new Go file beside it, gains the install. It resolves
    opencode's global config directory: `$OPENCODE_CONFIG_DIR`, else `opencode/` under
    `$XDG_CONFIG_HOME`, else `~/.config/opencode`. It writes the embedded source to
    `plugins/mempro/index.ts` there, rewriting it every run, and returns the path.
  - `cmd/init.go`: delete `installOpencodePlugin`, `opencodeConfigDir`,
    `writeOpencodeSettings`, `mergeOpencodeSettings` and `encodeOpencodeJSON`. `init` calls the
    install and logs the path. Rewrite `Short` and `Long` to say that init installs the plugin
    and writes no opencode setting.
  - `cmd/init_test.go`: update the `TestMain` comment.
  - `justfile`: `GOPKGS` gains `./opencode-plugin` and `GOSRCDIRS` gains `opencode-plugin`, so
    vet, `fmt-check` and `go test` cover the moved Go code. `test-changed`'s
    `cmd/*|internal/*` case gains `opencode-plugin/*`. Update the comments above `GOPKGS` and
    `GOSRCDIRS` that say every Go package is under `cmd/` and `internal/`.
  - `ROADMAP.md` A12: strike the sentence "`mempro init` edits an opencode config that holds
    comments, keeping them, where today it leaves the file as it is and fails (SPEC §8.1)."
- **Reference search:** `git grep -l 'opencodeplugin'` → `cmd/init.go`, `cmd/init_test.go`,
  `opencode-plugin/embed.go`. Each file that uses the changed package is in scope.
- **Tests (stated behavior changes):**
  - Delete `TestInitKeepsOpencodeConfigKeys` and `TestInitLeavesCommentedOpencodeConfigUnchanged`.
    The behavior they pin is removed: mempro writes nothing into opencode's configuration files.
  - Delete `readOpencodeConfig` (`cmd/init_test.go:54`), which is left with no caller. Keep
    `isolateUserConfig` if the replacement test uses it; otherwise delete it too.
  - Replace `TestInitWritesOpencodeSettingsAndPluginDirectory` with a test that runs `init`
    twice under `$XDG_CONFIG_HOME` and once under `$OPENCODE_CONFIG_DIR`. It fails when the
    config directory holds anything but `plugins/mempro/index.ts`, when that file is not the
    embedded source, or when the file lands outside the directory opencode resolves. Defect:
    init edits opencode's configuration, or installs the plugin where opencode does not load it.
  - `TestEmbeddedPluginDefaultAddrMatchesService` stays.
- **Done-line:** `just build`, `just test`, `just roadmap-check`, `just devpro-check-roadmap`
  pass.

## P5 Remove the old service-side opencode decoding

- **Lifetime:** shipped. **Rating:** mechanical.
- **Precondition:** P3's done-line run (`just build`, `just plugin-test`, `just test`) passed.
  That run showed the new protocol path doing the job.
- **Design:** the module-map row's "It decodes no opencode format"
  ([Module map](ACTIVE_DESIGN/architecture-delta/module-map.md)), and
  [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md), which drops
  `reason=unsupported-opencode`.
- **Scope:**
  - Delete from `internal/memservice/`:
    - `oldHandler` and the methods it routes to: `setup`, `compose` (the `context` route),
      `idle`, `compaction`, `title`, `prompt`, `tool`, `event`, and `endpoint`;
    - `envelope`, `promptInput`, `contextInput`, `toolInput`, `eventInput`, `sessionInput`,
      `message`, `part`, `decodeMessages`, `systemPart`, `textPart`, `historyMessages`,
      `turnMessages`, `needsRewrite`, `rewriteMessage`, `toolText`, `firstUserLine`;
    - the old message-to-transcript conversion P2 added;
    - `SupportedOpencode`, `versionWarned`, `checkpointCadence` and `checkpointSummary`;
    - the `hook-refused` and `hook-slow` log sites;
    - `testdata/opencode-v2.6.3/`;
    - the tests that post through the old handler: `TestDecodeCapturedHookInputs`,
      `TestUnsupportedVersionWarnedOncePerVersion`, `TestAnswerWithholdsSubagent`,
      `TestComposedAnswerKeepsEmptyTools`, `TestRefusalCarriesEnvelope`, and `readFixture`.
  - Also delete each symbol on the list P2's report gave, which this package's brief carries.
    A listed symbol that `just build` shows the new calls still use stays, and the report names
    it.
  - Delete `hookinput.go` if it is left empty.
- **Check:** after the edit, `git grep -n -E 'SupportedOpencode|unsupported-opencode|hook-refused|hook-slow|opencode-v2\.6\.3|decodeMessages' -- internal cmd`
  returns nothing.
- **Done-line:** `just build`, `just test`, `just test-race`, `just DURATION=1d sim-fidelity`
  pass. This is the plan's last behavior change under `internal/`; P7's version constant does
  not move the sim's metrics. The sim-fidelity run is the one CONVENTIONS
  [Sim harness gates](PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)
  requires before the post-plan review.

## P6 Apply the SPEC and ARCHITECTURE deltas, the CONVENTIONS replacement and ROADMAP A12a

- **Lifetime:** persistent. **Rating:** mechanical.
- **Scope:** apply every entry below to its target, verbatim, with no link rebasing (see Kickoff
  decisions). Each entry's heading links its target.
  - SPEC: [§1.9 new leaf](ACTIVE_DESIGN/spec-delta/1-9-the-host-boundary-new-leaf-project-docs-spec-1-operating-model-1-9-the-host-boundary-md.md)
    (create `PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md` holding the fenced
    text), [§1](ACTIVE_DESIGN/spec-delta/1-operating-model.md),
    [entry point](ACTIVE_DESIGN/spec-delta/spec-entry-point.md),
    [§1.1](ACTIVE_DESIGN/spec-delta/1-1-sessions-and-service-runs.md),
    [§1.6](ACTIVE_DESIGN/spec-delta/1-6-resume.md),
    [§4.5.8](ACTIVE_DESIGN/spec-delta/4-5-8-startup-recovery-after-unclean-shutdown.md),
    [§5.1.1](ACTIVE_DESIGN/spec-delta/5-1-1-format.md),
    [§3.1](ACTIVE_DESIGN/spec-delta/3-1-slots-for-opencode-content.md),
    [§8.1](ACTIVE_DESIGN/spec-delta/8-1-opencode-settings.md),
    [§8.2.2](ACTIVE_DESIGN/spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md),
    [§8.2.1](ACTIVE_DESIGN/spec-delta/8-2-1-model-access-through-the-host.md).
  - ARCHITECTURE: [entry point](ACTIVE_DESIGN/architecture-delta/architecture-entry-point.md),
    [Plugin route](ACTIVE_DESIGN/architecture-delta/plugin-route.md),
    [Tense](ACTIVE_DESIGN/architecture-delta/tense.md),
    [Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md) (delete
    `PROJECT_DOCS/ARCHITECTURE/plugin-route/pinned-release.md`),
    [Service protocol new leaf](ACTIVE_DESIGN/architecture-delta/service-protocol-new-leaf-project-docs-architecture-plugin-route-service-protocol-md.md)
    (create `PROJECT_DOCS/ARCHITECTURE/plugin-route/service-protocol.md`),
    [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md),
    [Event observation](ACTIVE_DESIGN/architecture-delta/event-observation.md),
    [Ordering and correlation](ACTIVE_DESIGN/architecture-delta/ordering-and-correlation.md),
    [Injection handling](ACTIVE_DESIGN/architecture-delta/injection-handling.md),
    [Hook-driven turn phases](ACTIVE_DESIGN/architecture-delta/hook-driven-turn-phases.md),
    [Close ordering](ACTIVE_DESIGN/architecture-delta/close-ordering.md),
    [Start order and resume](ACTIVE_DESIGN/architecture-delta/start-order-and-resume.md),
    [opencode database cleanup](ACTIVE_DESIGN/architecture-delta/opencode-database-cleanup.md),
    [Module map](ACTIVE_DESIGN/architecture-delta/module-map.md),
    [Model access and inference telemetry](ACTIVE_DESIGN/architecture-delta/model-access-and-inference-telemetry.md),
    [Token ceiling](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md),
    [The composed request and its slots](ACTIVE_DESIGN/architecture-delta/the-composed-request-and-its-slots.md),
    [One inspection location](ACTIVE_DESIGN/architecture-delta/one-inspection-location.md),
    [opencode-in-loop harness](ACTIVE_DESIGN/architecture-delta/opencode-in-loop-harness.md),
    [Event log format](ACTIVE_DESIGN/architecture-delta/event-log-format.md).
  - CONVENTIONS `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/opencode-clone-referent-only.md`,
    from the [Pinned release](ACTIVE_DESIGN/architecture-delta/pinned-release.md) note.
    - The paragraph "The opencode source clone at `../opencode` is read-only. Never edit it and
      never move it off the installed release's tag; it moves only in the change that states the
      supported release (ARCHITECTURE "Pinned release")."
    - becomes "The opencode source clone at `../opencode` is read-only. Never edit it. It stays
      on the tag of the opencode release the host side follows, and moves only in the change
      that moves the host side to another release (SPEC §1.9)."
  - `ROADMAP.md` A12a, from the same note.
    - "move embedding recall onto it and pin that release as the supported one. (ARCHITECTURE
      "Pinned release", "Model access and inference telemetry".)"
    - becomes "move embedding recall onto it and move the host side onto it (SPEC §1.9).
      (ARCHITECTURE "Model access and inference telemetry".)"
- **Check:** after the edit, `git grep -n 'Pinned release' -- PROJECT_DOCS ROADMAP.md` returns
  nothing. At plan time it returned the ARCHITECTURE entry point, the plugin-route index, the
  pinned-release leaf, the event-log-format leaf, the CONVENTIONS leaf and `ROADMAP.md`.
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap`
  pass. `just devpro-check-design-deltas-applied` passes and reports
  `pairs: 60, landed: 60, pending: 0, drifted: 0, conflicting: 0, problems: 0`.

## P7 README, the justfile's `effect` comment, version 0.2.10

- **Lifetime:** shipped. **Rating:** expert.
- **Executed by** `devpro:tech-writer`, which owns `README.md`. The same brief carries the
  justfile comment and the version constant as enumerated edits.
- **Scope:**
  - `README.md`:
    - Lines 31–36 call v2.6.3 "the supported release (ARCHITECTURE.md "Pinned release")" and
      say the service logs a version warning under the embed build. Rewrite them: the host side
      follows opencode v2.6.4; the embed build is branch `embed-v2.6.4`, commit `31655ce2d3`; and
      the service logs the version without comparing it.
    - Line 91 says init "sets `compaction.auto` to `false` and adds the plugin's directory to
      `plugins`". Lines 89–93 and the table rows at lines 229–230 describe that config writer
      and the plugin path `~/.config/mempro/opencode-plugin/index.ts`. Rewrite them: init
      installs `plugins/mempro/index.ts` under opencode's global config directory and writes
      nothing into opencode's configuration.
    - Lines 187 and 220 cite the plugin log lines `mempro: setup` and `mempro: embedding`
      (`grep -n 'mempro: setup\|mempro: embedding' README.md` → 187, 220). Match each to a line
      `index.ts` emits (`grep -n 'mempro: ' opencode-plugin/index.ts`), including the field that
      line 220 names (`withheldRemaining`).
  - `justfile`: the comment "PLUGIN_TOOLS holds the plugin tests' one package, effect, pinned to
    released v2.6.3's own version" becomes "pinned to the version the opencode release the host
    side follows supplies". The manifest's `"effect": "4.1.0"` is unchanged.
  - `internal/version/version.go:29`: `const Substrate = "0.2.9"` becomes `"0.2.10"`.
    `git grep -n -F '"0.2.9"' -- '*.go'` → that line only, and no test pins the literal.
- **Done-line:** `just build`, `just test`, `just docs-check-links` pass.

## P8 Post-plan review

- **Lifetime:** persistent. **Rating:** expert.
- **Precondition, a manual step (user):** after P7, a long demo session in the user's contained
  demo environment, with the variables README "Containing the demo" sets.
  - Beforehand, in the demo's global opencode config, `$OPENCODE_CONFIG_DIR/opencode.json`:
    - delete the `plugins` entry naming `$HOME/.config/mempro/opencode-plugin`; otherwise
      opencode loads the plugin twice;
    - delete the `compaction.auto: false` key that the old `init` wrote, so the demo runs with
      opencode's automatic compaction on, its default.

    Then delete the old `…/.config/mempro/opencode-plugin/` directory under the demo home and
    re-run `bin/mempro init`. After that, `compaction.auto` is the user's own setting again.
  - Keep the session running past several checkpoint compactions. Run it once with
    `compaction.buffer` set in opencode's config. Keep opencode's log and
    `$MEMPRO_HOME/logs/` for the reviewers.
  - The two kickoff risks are checked here. The session confirms that every compaction,
    background ones included, made no model request, and that composed requests stayed below
    opencode's trigger. It also records where compaction began relative to the trigger, with and
    without `compaction.buffer`. The measure: the prompt tokens of the last
    `model.request-usage` line in `$MEMPRO_HOME/logs/` before each compaction that opencode's
    log records, against the
    `limit.context` the plugin computed.
- **Scope:** the post-plan reviewers review the diff `315545b..HEAD` and the demo evidence,
  given the project documents and the design. The reviewers are:
  - `devpro:go-coder`: `internal/memservice/`, `cmd/`, the `opencode-plugin/` Go code;
  - `devpro:typescript-coder`: `opencode-plugin/index.ts` and its tests;
  - `devpro:architect`: structure and the project documents' claims about the code;
  - `devpro:tech-writer`: `README.md`;
  - `devpro:prompt-engineer`: the project documents and `ROADMAP.md`.

  Each writes a review in `.devpro-temp/`. The session merges them into `ACTIVE_PLAN_REVIEW.md`.
- **Done-line:** `ACTIVE_PLAN_REVIEW.md` exists and records the demo-step evidence for both
  risks. `just docs-check-links` passes.

## Post-plan burndown

Drafted from `ACTIVE_PLAN_REVIEW.md`. One item per root-cause group that needs work: P10 covers
groups 1 and 2, which share one root cause (composition read what opencode's compaction left of
the transcript); P11 group 4; P12 group 5; P13 group 6; P14 group 8; P15 group 7. Group 3 carries
no item.

- **Run order.** P10 → P11 → P12 → P13 → P14 → P15, each started after the one before it lands.
  P10, P11, P12 and P14 share the Go build and `opencode-plugin/index.test.ts`; P13 quotes text
  that P10 and P12 write; P15's precondition is a demo of the build P14 leaves.
- "Every package" above applies to each item.

### P9 Post-plan burndown: draft the items

The items P10–P15 below, and the active design's entries that P10 implements. Then one
`devpro:prompt-engineer` usability review over the items and those entries together, the
architect's revision, and each item's row set by its state.

### P10 Compaction leaves the turn in place; the ceiling is the model's window

- **Lifetime:** shipped. **Rating:** expert.
- **Design.** Apply each pair below to its target verbatim. The other pairs in the same entry files
  are already landed and stay as they are.
  - [§1.1 Sessions and service runs](ACTIVE_DESIGN/spec-delta/1-1-sessions-and-service-runs.md):
    its one pair.
  - [Integration shape](ACTIVE_DESIGN/architecture-delta/integration-shape.md): the pair whose
    passage opens "- **Compaction: requests composed below opencode's trigger".
  - [Token ceiling and model context window](ACTIVE_DESIGN/architecture-delta/token-ceiling-and-model-context-window.md):
    its one pair.
  - [Service protocol](ACTIVE_DESIGN/architecture-delta/service-protocol.md): its one pair (not
    the new-leaf entry beside it, which is landed).
  - [Failure handling](ACTIVE_DESIGN/architecture-delta/failure-handling.md): its one pair.
  - [Injection handling](ACTIVE_DESIGN/architecture-delta/injection-handling.md): the pair whose
    passage holds "The plugin drops checkpoint-compaction messages", and the pair whose passage
    ends "only inside the turn's own messages (see "Integration shape").".
  - Code delta: [Integration shape](ACTIVE_DESIGN/code-delta/integration-shape.md),
    [Service protocol](ACTIVE_DESIGN/code-delta/service-protocol.md),
    [Token ceiling and model context window](ACTIVE_DESIGN/code-delta/token-ceiling-and-model-context-window.md).
    Each entry's **TEST:** part is the test entry this package implements, the existing tests it
    changes included.
- **Scope:**
  - `opencode-plugin/index.ts`: the `session.compaction` hook, `parseTurnsSinceMark` (becomes the
    `session-status` answer parser), `composeLimit`, `COMPACTION_RESERVE_SHARE`,
    `COMPACTION_RESERVE_MIN`, and the `CHECKPOINT_SUMMARY` comment.
  - `opencode-plugin/index.test.ts`.
  - `opencode-plugin/testdata/wire/0002-compose.json`, `0004-compose.json`, `0006-compose.json`:
    `limit.context` 170000 becomes 200000.
  - `internal/memservice/calls.go` `sessionStatusCall`; `internal/memservice/service.go` only where
    the answer needs a helper over `session.prompts` or `Service.open`.
  - `internal/memservice/service_test.go`: `TestSessionStatusNamesUnclosedTurn`.
  - The six `PROJECT_DOCS/` leaves the pairs above target.
  - `ROADMAP.md` B3, its first sentence: "Checkpoint compactions must not grow opencode's database
    without bound" becomes "Compactions the plugin answers (checkpoint, automatic, overflow and
    `/compact`, each storing the session's unclosed turn's messages as its window) must not grow
    opencode's database without bound". The rest of B3 stays.
- **Reference search.** `git grep -n 'parseTurnsSinceMark\|COMPACTION_RESERVE\|composeLimit\|CHECKPOINT_SUMMARY' -- opencode-plugin`
  → `index.ts` and `index.test.ts` only. `git grep -n 'turnsSinceMark' -- '*.go' '*.ts'` →
  `internal/memservice/calls.go:321`, `internal/memservice/service_test.go:568-586`,
  `opencode-plugin/index.ts:197`, `opencode-plugin/index.test.ts:441`.
- **opencode facts the mechanism rests on.** Read from the `../opencode` clone, which
  `git -C ../opencode describe --tags` reports at `v2.6.4`. Re-read each before acting on it.
  - A compaction hook's `result` may carry a replacement window:
    `packages/plugin/src/effect/session.ts:48`, "`native.messages`, when set, must be a provider
    replacement window; it replays instead of `summary`."
  - A window a hook supplies is stamped with the session's model: `packages/core/src/session/compaction.ts:417`,
    "A window replays only on the model it is stamped with. One a hook supplied for a summary was
    not written by the compaction agent's model, so it belongs to the session's model."
  - The window replays as its messages: `packages/core/src/session/runner/to-llm-message.ts:411`,
    `if (message.native?.messages !== undefined)`, returning the decoded window. Request messages
    carry their stored ids (`to-llm-message.ts:330` and `:384`, `Message.make({ id: message.id, … })`).
  - The compaction hook sees the conversation in hook shape: `packages/core/src/session/model-request.ts:495-503`.
  - A background summary covers the messages before the latest measured response:
    `compaction.ts:533`, `messages: context.messages.slice(0, anchorIndex)`.
  - A held summary whose fiber failed is unused, and compaction runs as if none were held:
    `compaction.ts:590`, `if (Exit.isFailure(exit)) return undefined`, read by `:409-414`.
  - opencode does not fall back to a model-written summary when the hook refuses a background
    summary: every compaction path takes a hook's `result` before any model call. Both the summary
    path (`compaction.ts:694`) and the native path (`:764`) go through `deliver`, whose
    `compaction.ts:797` is `if (prepared.event.result) return yield* fromHook(...)`. So the
    foreground compaction that comes due asks the hook again first.
  - Each refusal logs `background compaction failed` (`compaction.ts:540`). After
    `PRECOMPUTE_MAX_FAILURES` (2, `:203`) failures for the same response, no new background
    summary starts (`:508`).
  - Session hooks have no failure channel: `packages/core/src/plugin/hooks.ts:24` and `:29`,
    `readonly session: NoFailures<SessionHooks>`.
  - `ctx.session.context` returns the stored messages from the latest compaction on, as the hook
    input does (`packages/core/src/session/store.ts:235`, `SessionHistory.load(db, sessionID,
    "latest")`), so it does not give back a turn's messages that a compaction folded away. Apart
    from `ctx.session.context` (`packages/plugin/src/effect/session.ts:258`), the plugin's context
    offers no message list (`packages/plugin/src/effect/plugin.ts:28-67`). The window is what keeps
    the turn's messages.
- **Not checked by a runner target:** opencode replaying the window as the turn's own messages
  under their ids in a live session. P15's precondition demo checks it.
- **Not carried:** G1's logging changes (`logUncaptured` naming a pending registered prompt; a log
  line for the prompts retired by the prompt sweep in `service.go` `begin`). They are not needed
  once compaction leaves the turn in place: the registered prompt stays in the `compose`
  transcript, and P15's demo detects a lost turn by its count of
  `context.modified source=user.prompt` lines.
- **Done-line:** `just build`, `just plugin-test`, `just test`, `just test-race`,
  `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap` pass, and
  `just devpro-check-design-deltas-applied` reports
  `pairs: 63, landed: 60, pending: 3, drifted: 0, conflicting: 0, problems: 0`. The three pending
  pairs are P13's (§5.1.1, opencode database cleanup, §1 Operating model).

### P11 Test seams that pass on wrong implementations

- **Lifetime:** shipped. **Rating:** expert.
- **Scope:**
  - `internal/memservice/service.go`: `applyHeld` no longer reads a nil order as "apply every held
    result". The `compose` path (`service.go:373`, `applyHeld(ctx, toolCallIDs(own))`) applies only
    the results its order names, none for an empty order; the close path (`service.go:611`,
    `applyHeld(ctx, nil)`) applies every held result in plugin `seq` order through its own
    explicit call. `git grep -n 'applyHeld' -- '*.go'` → `service.go:373`, `:553-556`
    (definition), `:611`.
  - `internal/memservice/service_test.go`: `TestPluginWireFixtures`, `TestToolResultsApplyInToolCallOrder`.
  - `opencode-plugin/testdata/opencode-v2.6.4/`, new, from the precondition's capture, in place of
    `opencode-plugin/testdata/opencode-v2.6.3/`, which is deleted.
    `git grep -l 'opencode-v2.6.3' -- ':!ACTIVE_PLAN*' ':!ROADMAP.md'` → `opencode-plugin/index.test.ts`
    only.
  - `opencode-plugin/testdata/wire/`: every fixture rewritten to the translation of the new
    captures, each matched byte for byte by the "captured opencode inputs translate to their wire
    fixtures" test; and `compose-answer.fields.json`, new (below).
  - `opencode-plugin/index.test.ts`: `CAPTURE_DIRECTORY`, `CAPTURE_VERSION` (`"2.6.4"`) and
    `CAPTURE_LIMITS` (the capture model's limits, from the capture's `limits.json`) set from the
    capture, every `opencode-v2.6.3` path moved to `opencode-v2.6.4`, and P10's compaction hook
    tests given the captured `session.compaction` input in place of `0006-session.context.json`.
- **Precondition, a live step (the session), before the dispatch:** recapture the opencode inputs
  on v2.6.4, one of them a compaction hook input. No runner target or recorded procedure does
  this; the steps are:
  1. A capture plugin, transient (scratch directory only, never committed), written by a
     `devpro:typescript-coder` dispatch under this package's target. It registers the
     `session.prompt`, `session.context`, `tool.execute.after` and `session.compaction` hooks,
     writes each hook input unchanged as JSON to `$DEMO/capture/`, numbered in arrival order
     (`NNNN-<hook>.json`, the names `opencode-plugin/testdata/opencode-v2.6.3/` uses), writes the
     session model's limits from `ctx.model.list` once as `limits.json`, and changes no input.
  2. In a shell with every variable README "Containing the demo" sets (`DEMO`, `HOME`,
     `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`,
     `OPENCODE_CONFIG_DIR`, `MEMPRO_HOME`, `MEMPRO_SERVICE_ADDR`): run `opencode service stop`;
     move `$OPENCODE_CONFIG_DIR/plugins/mempro/` out of `plugins/`, so the inputs are opencode's
     own; install the capture plugin as `$OPENCODE_CONFIG_DIR/plugins/capture/index.ts`.
  3. Start opencode on release v2.6.4 (the release, or a build of it with only the embed route
     added) in an empty project directory under `$DEMO`. Send one prompt whose turn reads a file
     and runs one other tool in a later step, then `/compact`, then one more prompt.
  4. Copy the captured files into `opencode-plugin/testdata/opencode-v2.6.4/`. Then remove the
     capture plugin, put `plugins/mempro/` back, and run `bin/mempro init` and
     `opencode service stop`.

  The capture is done when it holds a `session.prompt`, at least two `session.context`, two
  `tool.execute.after`, one `session.compaction` input and `limits.json`.
- **Tests**, each in the design's test-entry form:
  - **Changed, `TestToolResultsApplyInToolCallOrder`:** add a case where a `compose` whose
    transcript names no tool call leaves every held result held, applied at the turn's close in
    `seq` order. Shows Hook-driven turn phases, `IngestToolResult`: "held and applied in call
    order". Tier: integration, through `Handler()`, real service and harness store. Oracle: the
    tool-call ids the test posts. Fails on: the nil-order sentinel, under which an empty order
    applies everything mid-turn.
  - **Changed, `TestPluginWireFixtures`:** after each `compose` fixture, every held result whose id
    that fixture's `toolCalls` names is applied, and no result stays held for it. Shows the same
    `IngestToolResult` statement across the plugin–service seam. Tier: integration, posting the
    wire fixtures in capture order to `Handler()` with a real service. Oracle: the fixtures' own
    `toolCalls` lists. Fails on: a service that decodes `toolCalls` as empty, which today passes
    because both results apply at close in the same order.
  - **New, the compose answer's fields cross the seam:** `compose-answer.fields.json` names each
    field of a `composed: true` answer and its JSON kind (`composed` boolean, `workingSet` string,
    `history` array, `from` number, `bounded` object, `maxTokens` number), the contract Service
    protocol's `compose` row states; it is the contract, so it is written by hand. Shows Service
    protocol, the `compose` answer. In `TestPluginWireFixtures` (integration, real service): the
    answer to the last `compose` fixture has exactly those fields, of those kinds; values are not
    compared. In `index.test.ts` (unit, the plugin's answer check): an answer built with every
    listed field decodes with `parseComposeAnswer`, and one missing any listed field fails open.
    Oracle: the field list. Fails on: a field of Go's `composeAnswer` (`calls.go`) renamed or
    nulled, or a plugin that reads a field under another name, which today no test sees.
  - **New, the `context` hook end to end:** shows Integration shape, Composition: the plugin
    "sets `system`, `messages`, `tools` and `options.maxTokens` from the answer", with `limit` from
    the named model's limits (Token ceiling and model context window). Tier: unit, the plugin's
    interface to opencode's `context` hook. Setup: `loadPlugin`, with `model.list` faked at the
    host's interface to list one model whose `id` and `providerID` match the input's `model` ref,
    with stated limits, and the service faked at HTTP to answer `compose` with an answer built from
    the field list. Oracle: the faked model's limits and that answer. Fails on: a hook that leaves
    any of the four unassigned, or a model lookup matching on the wrong field (for example
    `m.id === model.providerID`).
  - **New, events through the subscription:** shows Event observation: each forwarded event is
    posted to its call with the plugin's `seq`. Tier: unit, the plugin's interface to opencode's
    event stream. Setup: `loadPlugin`, `event.subscribe` faked at the host's interface to return a
    finite stream of one event of each forwarded type, the service faked at HTTP. Oracle: the
    shapes `../opencode/packages/schema/src/session-event.ts` declares and the `eventCall`
    translation table. Fails on: a body sent without `seq`, or to the wrong call.
- **Done-line:** `just build`, `just plugin-test`, `just test`, `just test-race` pass.

### P12 Host-neutral service wording; the boundary's statements

- **Lifetime:** shipped. **Rating:** mechanical.
- **Scope**, every edit enumerated. Line numbers are at plan time; P10 and P11 move them. Locate
  each edit by its quoted text.
  - `internal/memservice/service.go:2`: "handlers the opencode plugin calls" becomes "handlers the
    host's plugin calls".
  - `service.go:86`: "of one opencode session." becomes "of one host session."
  - `service.go:93`: the field `sinceCkpt` becomes `sinceMark`, its comment "turns closed since the
    last session-mark". Its other uses: `service.go:620`, `calls.go:322`, `calls.go:330`
    (`git grep -n 'sinceCkpt'` → those four lines).
  - `service.go:108`: "session.text.ended texts in event order" becomes "response-text event
    texts in event order".
  - `internal/memservice/calls.go:22`: "from opencode's model" becomes "from the host's model".
  - `internal/memservice/hostchannel.go:27`: "inside a hook call" becomes "inside a plugin call".
  - `hostchannel.go:56`: "runs through opencode." becomes "runs through the host."
  - `hostchannel.go:268`: "embedding through opencode (%s)" becomes "embedding through the host
    (%s)".
  - `hostchannel.go:307`: "opencode serves no embedding model %s" becomes "the host serves no
    embedding model %s".
  - `hostchannel.go:309`: "opencode has no embed route" becomes "the host has no embed route".
    No test pins these three strings: `git grep -n 'serves no embedding\|has no embed route\|embedding through opencode'`
    → `hostchannel.go:268, 307, 309`, and `hostchannel_test.go:359`, a faked plugin message that
    stays as it is.
  - `internal/memops/memops_types.go:453`: "Dir is opencode's project directory" becomes "Dir is
    the host's project directory".
  - SPEC `PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md`, the list under "What
    crosses the boundary": after the bullet "turn boundaries ([§3.0.4](…))", add the bullet
    "- a session's count of turns closed since the host last marked it".
  - ARCHITECTURE `plugin-route/tense.md`, the Plugin bullet: "It keeps only transport counters,
    none of them memory: the sequence number it stamps on each forwarded event, because RPCs can
    reach the service out of order (see "Ordering and correlation"), and a fail-open count," becomes
    "It keeps only transport state, none of it memory: the `load` it draws once per plugin load and
    the `seq` it takes for each call (see "Service protocol"), because RPCs can reach the service
    out of order (see "Ordering and correlation"); whether a `connect` of this load is answered;
    and a fail-open count,". The rest of the sentence stays.
  - ARCHITECTURE `plugin-route/start-order-and-resume.md`, Restart persistence: "and the turn
    counter, which drives checkpoint-compaction cadence and turn-based decay, reset on every
    relaunch" becomes "and the turn counter, which drives turn-based decay, and each session's
    count of turns closed since its last `session-mark`, which paces checkpoint compactions, reset
    on every relaunch".
- **Check:** after the edit, `git grep -n -i 'opencode' -- internal/memservice ':!*_test.go'`
  returns nothing.
- **Tests:** none. No test pins the changed comments or strings; the done-line run confirms.
- **Done-line:** `just build`, `just test`, `just docs-check-links` pass.

### P13 ARCHITECTURE, CONVENTIONS, SPEC and ROADMAP accuracy

- **Lifetime:** persistent. **Rating:** mechanical.
- **Scope**, every edit enumerated:
  - ARCHITECTURE `plugin-route/tense.md`, the Plugin bullet: after "this plugin and the Go package
    that installs it (SPEC §1.9).", add "The host side follows opencode v2.6.4: the plugin is
    written and tested against it, and `../opencode` is on its tag."
  - CONVENTIONS `house-rules-for-agents/opencode-clone-referent-only.md`: "It stays on the tag of
    the opencode release the host side follows, and moves only" becomes "It stays on the tag of the
    release the host side follows (ARCHITECTURE "Tense"), and moves only".
  - `ROADMAP.md`:
    - Delete the ticket `### U18 \`mempro init\` and an opencode config with comments`, heading and
      body. `mempro init` no longer reads or writes opencode's configuration (SPEC §8.1).
    - A8: "Then: a recovery turn on a context call with no preceding prompt; reconcile against
      opencode's stored messages at service start;" becomes "Then: a recovery turn on a `compose`
      call with no preceding prompt; reconcile at the plugin's first `connect` of a service run,
      against the stored turns the plugin reports in it (SPEC §1.6, §1.9; ARCHITECTURE "Service
      protocol" defines no field for them yet);".
    - The far-horizon heading `### Configuration migration on system upgrade, covering
      opencode-held settings that \`mempro init\` writes as well as \`~/.config/mempro/\`.` becomes
      `### Configuration migration on system upgrade, covering \`~/.config/mempro/\` and the installed plugin.`
    - B21: "the service lock that every hook call takes" becomes "the service lock that every
      plugin call takes".
    - B23: "A8's recovery turn on a context call with no preceding prompt" becomes "A8's recovery
      turn on a `compose` call with no preceding prompt".
    - U1's recall ticket: "symbolic-only mode (released opencode v2.6.3)" becomes "symbolic-only
      mode (released opencode v2.6.4, which offers no embed route)". Fact:
      `../opencode/packages/client/src/effect/api/api.ts:1652-1662`, `ExperimentalGenerateApi`, has
      no `embed`.
    - U14: "opencode v2.6.3's execution events carry only `sessionID`" becomes "opencode v2.6.4's
      execution events carry only `sessionID`". Fact: `../opencode/packages/schema/src/session-event.ts:29-31`
      (`Base` is `sessionID` alone) and `:244-262`.
    - B16: "(released v2.6.3 offers `generate.text`,
      `../opencode/packages/client/src/effect/api/api.ts`)" becomes "(the plugin context of the
      release the host side follows offers `experimental.generate.text`,
      `../opencode/packages/plugin/src/effect/plugin.ts`; its top-level `generate` is
      deprecated)". Fact: `grep -n 'deprecated' ../opencode/packages/plugin/src/effect/plugin.ts`
      → "/** @deprecated Use `experimental.generate.text`. */".
  - Apply each pair to its target verbatim:
    [§5.1.1 Format](ACTIVE_DESIGN/spec-delta/5-1-1-format.md),
    [opencode database cleanup](ACTIVE_DESIGN/architecture-delta/opencode-database-cleanup.md),
    and the first pair of [§1 Operating model](ACTIVE_DESIGN/spec-delta/1-operating-model.md),
    which deletes the sentence the SPEC entry point's Must-see line and §1.9 already state.
  - SPEC `1-operating-model/1.9-the-host-boundary.md`: the two bullets "The opencode version
    reaches the memory service as an opaque value that it only logs: …" and "The event log records
    the opencode version as the plugin reports it, each time a plugin connects to the memory
    service." become one bullet: "The opencode version reaches the memory service as an opaque
    value, which it logs each time a plugin connects and otherwise neither stores, compares nor
    tests; no behavior of the memory service depends on it."
- **Tests:** none.
- **Done-line:** `just docs-check-links`, `just roadmap-check`, `just devpro-check-roadmap` pass,
  and `just devpro-check-design-deltas-applied` reports
  `pairs: 63, landed: 63, pending: 0, drifted: 0, conflicting: 0, problems: 0`.

### P14 Small code defects; a dead-code target

- **Lifetime:** shipped. **Rating:** expert.
- **Scope:**
  - `internal/memservice/calls.go` `modelLimit.Output` becomes `*int`: absent means not reported,
    and a present value at or below 0 is refused as a present `context` is. Its comment says so.
    `git grep -n 'limit.Output' -- internal` → `service.go:427-428`, which reads it.
  - `opencode-plugin/index.ts`:
    - `turnMessage`: a bounded tool result keeps its original result `type` where that is
      `error`, carrying the bounded text as its value; other types become `text` as today.
      `ToolResultValue` types: `../opencode/packages/ai/src/schema/tools.ts:7-24`.
    - `parseComposeAnswer`: a `history` entry whose `role` is not `user` or `assistant` fails the
      answer open; `assembleRequest`'s history messages are typed `"user" | "assistant"`.
    - `ForwardedEvent`: `session.step.ended`'s `tokens` is required, as
      `../opencode/packages/schema/src/session-event.ts:371-385` declares it.
    - The event subscription: when the stream ends with a failure, the plugin logs it and
      subscribes again after a wait that starts at 1 s and doubles to 30 s, for the life of the
      plugin load.
  - `opencode-plugin/index.test.ts`, `internal/memservice/service_test.go`.
  - `justfile`: a `deadcode` recipe, `go tool staticcheck -checks U1000 {{GOPKGS}}`, and an
    `add-tool mod` recipe beside `add-dependency` that runs `go get -tool {{mod}}` then
    `go mod tidy`. Pin the tool with `just add-tool honnef.co/go/tools/cmd/staticcheck@v0.8.2`.
    The CONVENTIONS vetting record goes in the commit message, written before the recipe runs. At
    plan time pkg.go.dev showed v0.8.2 published 2026-10-12, MIT, no deprecation notice, imported
    by 12 (a command, so the count measures library use only), and the module's `go.mod` 8 direct
    requires; pkg.go.dev also showed "This package is not in the latest version of its module",
    so the executor pins the newest `honnef.co/go/tools` version whose module contains
    `cmd/staticcheck`, records the five vetting fields for that version in the commit message, and
    reports the version pinned; if it is not v0.8.2, the report says why. `GOPKGS` is
    `./cmd/... ./internal/... ./opencode-plugin` (`justfile:16`).
  - `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/dependencies.md`: "pins the module with
    `just add-dependency`" becomes "pins the module with `just add-dependency`, or a tool with
    `just add-tool`".
  - `go.mod`, `go.sum`: the tool pin.
  - Each finding `just deadcode` reports is deleted where no test or build tag uses it. The report
    lists each deletion as file:symbol, and a finding outside `cmd/`, `internal/` and
    `opencode-plugin/` is reported, not deleted.
- **Tests**, each designed in the design's test-entry form:
  - **Changed, `TestCeilingFromModelLimits`:** a row with `output` reported as 0 expects the
    refusal the "zero window reported" row expects. Shows Service protocol: each `limit` field is
    "absent where the host reports none". Tier: integration, through `Handler()`. Oracle: the
    protocol's absent-or-reported rule. Fails on: a present 0 read as not reported.
  - **New, "a bounded error result stays an error":** request assembly with a captured input
    whose tool result is given `type: "error"` and an answer bounding it. Expect `type: "error"`
    with the bounded text. Tier: unit, the plugin's assembly. Oracle: opencode's `ToolResultValue`
    union. Fails on: a failed tool's result rewritten as `text`, losing its error marker.
  - **New, under "compose answer checks":** a `history` entry with role `system` fails the answer
    open. Fails on: a mid-conversation system message passed to opencode.
  - **New, "a failed event stream is subscribed again":** `event.subscribe` faked to fail its
    first stream and deliver one event on the second. Expect the event forwarded after the first
    wait. Fails on: a subscription that ends for the rest of the plugin load.
  - The typing changes have none; no type check exists, and `just plugin-test` confirms nothing
    broke.
- **Done-line:** `just build`, `just plugin-test`, `just test`, `just test-race`, `just deadcode`
  pass (`just deadcode` is new; report its measured time).

### P15 README

- **Lifetime:** shipped. **Rating:** expert.
- **Executed by** `devpro:tech-writer`, which owns `README.md`.
- **Precondition, a live step (the session), after P14 lands:** a demo run, recorded in the
  scratch directory; the P15 dispatch brief carries the record. Every command runs in a shell with
  every variable README "Containing the demo" sets (`DEMO`, `HOME`, `XDG_CONFIG_HOME`,
  `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`, `OPENCODE_CONFIG_DIR`, `MEMPRO_HOME`,
  `MEMPRO_SERVICE_ADDR`), with opencode v2.6.4 or a build of it with only the embed route added.
  - Setup: `just build`, `bin/mempro init`, `opencode service stop`; set `compaction.buffer:
    240000` in `$OPENCODE_CONFIG_DIR/opencode.json`; start `bin/mempro serve`, then opencode.
  - Run: at least three turns, at least one of which runs tools across several steps. P10 is shown
    doing its job when:
    1. the count of `context.modified source=user.prompt` lines in `$MEMPRO_HOME/logs/` equals
       the number of prompts typed;
    2. every turn closes, including one with a compaction during it: each
       `context.modified source=user.prompt` line is followed by its turn's
       `model.inference-telemetry` line;
    3. every compaction row in opencode's database under `$XDG_DATA_HOME/opencode/`
       (`session_message`, `type='compaction'`) carries the summary `mempro checkpoint compaction`,
       so none made a model request;
    4. opencode's log (`$XDG_DATA_HOME/opencode/log/`) shows whether any
       `background compaction failed` line appeared, and the compaction after one meets 3.

    A failure of any of these is a finding against P10: P15 stays `drafted`, and the session drafts
    a package under this section for it before README work starts.
  - An upgrade from an earlier install: start from an opencode config holding the `plugins` entry
    for `$HOME/.config/mempro/opencode-plugin` and `compaction.auto: false`, run `bin/mempro init`
    and `opencode service stop`, start opencode, and record what it does (R1's symptom).
  - Where opencode writes its log, in the contained case and, by its documented default, the
    uncontained one (R3).
- **Scope:** `README.md`, for R1–R14 in `ACTIVE_PLAN_REVIEW.md` group 7, each to the fix condition
  the README seat review states (the dispatch brief carries it), with these changes:
  - R2: opencode's compaction settings stay the user's, and compaction changes nothing a composed
    request carries (SPEC §1.1). State that checkpoint compactions with the placeholder summary are
    expected, and that under a large `compaction.buffer` a compaction at every step is expected and
    harmless; it grows opencode's database (ROADMAP B3).
  - R9: list `plugin-test`, `deadcode` and the document-check recipes.
  - The line that names the opencode release the host side follows cites ARCHITECTURE "Tense"
    rather than stating its own record.
  - R1, R3, R5 and R6 state only what the demo evidence or the code shows.
- **Done-line:** `just docs-check-links` passes.
