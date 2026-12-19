# Post-plan review: the host boundary (P1–P7)

Reviewed: `git diff 315545b..HEAD` and a live demo run. Five seat reviews, each written
independently: Go (`G`), TypeScript (`T`), architect (`A`), tech-writer (`R`), prompt-engineer
(`D`). The seat files, which hold each finding's evidence in full, are under `.devpro-temp/`
(`P8-review-{go,ts,architect,readme,docs}.md`). This document reconciles them. A finding's ids
name every seat that raised it.

The host boundary holds. The service decodes no opencode format; the plugin keeps no memory state
and writes no memory (A, Go seat `gopls check` clean, no orphaned symbols).

## Demo-step evidence (the two kickoff risks)

Run on 2026-12-18 with mempro 0.2.10 (362de21), the opencode fork `0.0.0-embed-v2.6.4` and
Ornith-1.5-122B (window 262144). The plugin was installed by `mempro init` into
`plugins/mempro/index.ts`, and opencode's config held no `compaction.auto`. The full record is in
`.devpro-temp/P8-demo-evidence.md`; the compaction rows are in the demo's opencode database
(`session_message`, `type='compaction'`).

- **Risk 1 — background or automatic compaction under default settings.** In session 1, 18 turns,
  there were two compactions, both `reason: manual`: the plugin's checkpoint every 8 turns. Both
  carried the hook's placeholder summary, so no model request was made. There was no automatic
  compaction. The largest composed prompt was 27532 tokens, against opencode's trigger of 222823.
  Continuity held across both compactions (turns 17–18 answered correctly). Not exercised: a single
  turn whose own messages cross the trigger (A3).
- **Risk 2 — a user `compaction.buffer`.** In session 2 the buffer was 240000, which puts the
  trigger at 22144. There were six automatic compactions in 13 s, every one answered with the
  placeholder, so no model request was made. But they looped: each composed request (~24.5k) stayed
  above the trigger. After each one the service logged `uncaptured-request reason=no-prompt`, so the
  turn never closed and memory recorded nothing for it. **Confirmed, with two defects** (groups 1
  and 2 below).

## Decisions for the owner

Each of these needs an outcome that nothing written settles. Burndown items that depend on one wait
for it.

1. **The host's compaction trigger below what a composed request needs** (A2, D3, D9). A user
   `compaction.buffer` can put opencode's trigger below the smallest request composition can build.
   The options are: report the setting at connect, compose at a smaller ceiling, or refuse the turn.
   Refusing fails open, so opencode's own request reaches the model, which SPEC §1 counts as a
   failure. SPEC §8.1 now says mempro "needs no opencode setting", and the demo falsifies that.
   SPEC must state the outcome.
2. **Topic tag missing its closing frame `*`** (G2, A4, D7). Ornith ends the new-topic tag at the
   anchor list's `]` (`*topic: *new-topic* [a, b]`). SPEC §5.1.2 rejects that, so on this model no
   thread is ever created and all work defaults into one thread. The parser and the template both
   match SPEC. The question is whether §5.1.2 accepts a missing closing frame `*`, as it already
   accepts a missing inner one ("Unclosed inner literal"), or whether the template's form changes.
   The behavior predates this plan.

## Findings by root cause

### 1. Any compaction other than the plugin's checkpoint loses the turn — blocker (G1, T2, A1, D2; T4, A3, D12)
A turn opens only when the compose transcript carries a registered prompt's message id
(`internal/memservice/service.go:325-361`). opencode replays a summary compaction as one user text
message, `<conversation-checkpoint>`, with the compaction's id, and the turn's own messages survive
only as text inside it (`../opencode` `to-llm-message.ts:401-436`). The plugin forwards that message
as an unregistered user message (`opencode-plugin/index.ts` `transcriptOf`). No turn opens, and the
request carries no user prompt. The `ended` event is then dropped, the pending prompt is retired
later with no log line, and `uncaptured-request` names the wrong cause. The placeholder checkpoint
text also reaches the model, because the plugin's "drop compaction parts" removes only
provider-native `CompactionPart`s (T4). The test that pins it uses a hand-made shape that matches
neither, and ARCHITECTURE `integration-shape.md` repeats the false claim. On default settings this is
reachable whenever a turn's own messages, or opencode's raw-output estimate, cross the trigger (A3).
Integration shape claims SPEC §1.1 holds with no "Not built" marker (D2), and B3 limits its bound to
checkpoint compactions (D12). Introduced by this change: the turn-open rule predates it, but this
change made the plugin answer every compaction with a placeholder. The compose answer has no field
that could carry the pending prompt (G1). Host-side, `ctx.session.context` offers a route back to the
turn's identity (T2).

### 2. The composed ceiling ignores the user's compaction trigger — blocker (T1, A2, D1; T3, D9, R2)
`composeLimit` (`index.ts:236-248`) subtracts opencode's default reserve, max(15%, 16000), but
opencode's trigger is `window − compaction.buffer` where the buffer is set (`compaction.ts:1359-1367`;
older name `compaction.reserved`, D1). The v2.6.4 Effect plugin `Context` has no config or
compaction-settings read, so the plugin cannot reach the buffer as built (T1). Reading the buffer
would not suffice on its own: composition cannot shrink below opencode's system text and tool
definitions, and a compaction cannot shrink a request composed from memory, so the trigger
re-fires every step (T3, A2). ARCHITECTURE's token-ceiling leaf and Integration shape ("automatic
compaction does not come due") state the trigger as the default reserve only (D1). The leaf presents
the `compose` refusal, which fails open, as the designed answer (D9). README invites a compaction
setting that stalls the demo (R2). Introduced by this change. The outcome waits on decision 1.

### 3. Topic-tag rejection — see decision 2 (G2, A4, D7)
The evidence file's "markdown emphasis" description was wrong and has been corrected. No ROADMAP
ticket records the problem (D7).

### 4. Test seams that pass on wrong implementations — medium (G3, A11, T7, T6)
- `applyHeld` reads a nil order as "apply all in seq order" (`service.go:553-563`). So a misdecoded
  `toolCalls` passes `TestPluginWireFixtures`, which checks only the final order (G3, A11, T7).
- The seam covers plugin → service only. No fixture carries a service `compose` answer to
  `parseComposeAnswer`, no capture contains a compaction, the captures predate the v2.6.4 host line,
  and the `ended` event and `CAPTURE_LIMITS` are hand-built (T7).
- No plugin test drives the `context` hook or the event subscription end to end. The stub returns no
  model and `Stream.never`, so a hook that never assigns `maxTokens`, `tools` or `system`, or events
  sent without `seq`, still pass (T6).

### 5. opencode named on the service side; boundary wording — low (G4, A5, A6, A7, A10, D15)
- Service comments and log-visible error strings still name opencode (`calls.go:22`,
  `hostchannel.go:56,268,307,309`, `service.go:2,86`) (G4, A5).
- SPEC §1.9's list of what crosses the boundary omits the checkpoint counter (A6).
- "Tense" understates the plugin's state (A7, D15).
- Start order says the turn counter drives the checkpoint cadence (A10).

### 6. ARCHITECTURE, CONVENTIONS and ROADMAP accuracy — medium/low (D4, D5, D6, D10, D11, D13, D14, D16, A8, A9, A13, G5)
- No project document records the release the host side follows, yet CONVENTIONS
  `opencode-clone-referent-only.md` points to it (D4).
- U18 is moot now that init writes no opencode config (D5, A13).
- A8 still says reconcile happens "at service start" and uses the removed `context` call name (D6).
- The far-horizon config-migration ticket names settings init no longer writes (D10). ROADMAP has
  stale call vocabulary (D11), dated v2.6.3 claims beside the v2.6.4 host line (D13), and U3 cited
  for a question that isn't U3's (D14).
- A new "Not built" marker is not in the CONVENTIONS form (D16).
- Injection handling marks a built step "not built" (A8), and Failure handling cites the Promise
  API where the plugin uses the Effect API (A9).
- `sinceCkpt`'s comment states a reset that does not happen (G5).

### 7. README — blocker/medium/low (R1–R14)
- **R1, blocker:** there is no upgrade path from an earlier install. The new `init` leaves the old
  `plugins` entry and `compaction.auto: false` in place, while the README says opencode's settings
  "stay yours".
- **Medium:**
  - the compaction setting that stalls the demo (R2);
  - the opencode log is cited but never located (R3);
  - the plugin-loaded check comes too late (R4);
  - macOS Local Network permission and process inheritance (R5);
  - `just build` under a contained HOME (R6);
  - no Troubleshooting section for a stale `opencode serve --service` (R7).
- **Low:** R8–R14 (recipe claims, missing targets, mixed audiences, headings, links, ticket codes in
  a user-facing list, step order).

### 8. Small code defects — low (G6/A12, T8–T11, G7/A14)
- A present `limit.output` of 0 reads as "not reported", while `context` is refused (G6, A12).
- In the plugin: `composeLimit` for small windows (T8), `turnMessage` (T9), `index.ts:263, 303-305`
  (T10), and the event subscription (T11).
- Hand-declared plugin types drift from opencode's: `ForwardedEvent.tokens` is optional where the
  schema requires it, and history `role` is typed `string` (T5).
- No dead-code runner target exists (G7, A14).

## Not carried

- **T5**, partly. Embedding needs the opencode fork: that is a SPEC shipping constraint that
  pre-release work departs from on purpose, so it is not reported (CONVENTIONS
  `repo-state/pre-production-no-transition-scaffolding.md`). No plugin type-check against
  opencode's types exists: type-checking against the opencode clone was ruled out. T5's two typing
  observations (`ForwardedEvent.tokens` optional, history `role` typed `string`) are kept under
  group 8.
- **D8.** The SQLite ticket's THESIS rows are to be dealt with when that ticket is taken up, per the
  owner's direction.
