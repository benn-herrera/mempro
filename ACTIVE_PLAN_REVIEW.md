# Post-plan review — first runnable demo (`9ec4b0a..ecd22cb`)

Synthesized from five independent reviews (Go, TypeScript, architect, project documents, README)
and the user's demo run of 2026-12-17 (findings in `ecd22cb`'s body; demo store
`.devpro-temp/demo/home/`). Each item names the reviews that found it.

**Verdict.** The structure that shipped is sound: the phase split, the plugin as a stateless
adapter, the host channel, message pass-through, and a single-writer loopback service match THESIS
and the design. The demo's core claim held — three long implementation projects in one session, no
compaction, context bounded per turn, coherent work across project switches. What did not work is
**recall of dormant threads**, and the demo did not in fact exercise it with a live index: with
three active slots almost no thread was dormant before the service restart, and after it the
embedding index was dead. The recall findings below come from the code and arithmetic.

The user's priority for what follows: protect continuous work — never lose what the user said,
steer at step boundaries, then make recall fire.

---

## Decisions for the user

Each needs a SPEC (or THESIS) change; nothing written settles it.

### D1. The symbolic recall measure cannot reach its bars on a thread with history
- Score is |Q∩T| / |Q∪T| with T = anchors ∪ history symbols (up to 40)
  (`internal/recall/scoring/scoring.go:85-151`, `internal/turn/history.go:18`). With Q ⊂ T the
  ceiling is |Q|/|T|: the demo's threads (37–42 symbols) need ~16 shared symbols for the 0.4 floor
  and ~26–28 for the 0.65 auto-fetch bar. A natural-language prompt carries few or none; composition
  recall grows Q with unrelated identifiers, lowering the score further.
- The sim hides it: its recall steps are shaped to avoid dilution
  (`internal/scenarios/sim/campaign.go:246-262`).
- Consequence: in symbolic-only mode (released opencode v2.6.3) SPEC §3.4's findability does not
  hold for dormant threads. ROADMAP "Recall precision/recall tuning" rests on a false premise ("5
  anchors").
- Recommended: an asymmetric, specificity-weighted overlap (query-side containment weighted by
  symbol rarity; `symbols.jsonl` gives thread counts, `memops.IsHighSpecificity` exists),
  thresholds recalibrated on live-shaped queries. Changes THESIS "Recall" row ("Symbolic
  (Jaccard)"), SPEC §3.4 signal 1 and "Superseded symbols still match". *(Go C2, Architect C1, Docs M4)*

### D2. A failed execution is retracted like a user interrupt, and execution events cannot be matched to a turn
- `session.execution.failed` and every `interrupted` reason take the SPEC §4.3.3 retraction path
  (`internal/opencodehook/service.go:670-676`; `interrupted.reason` is never decoded). The prompt
  and the record of tool effects already on disk vanish: 11 `system.turn-aborted` in ~45 turns.
  `turn-aborted` carries no cause.
- opencode v2.6.3 execution events carry only `sessionID`, so the design's "events correlate by
  message ID" cannot be built; a late `succeeded` can close the next turn.
- Recommended: SPEC §4.3.3 distinguishes a user interrupt (retract) from a failure (keep the prompt
  and the landed effects — commit with a failure marker, or carry the prompt as pending); forward
  `session.execution.started` to give executions identity; decode `interrupted.reason`; add
  `cause=` to `turn-aborted`. *(Go C4, Architect W2, Docs M3.3; user)*

### D3. What a turn is, and step-boundary delivery
- SPEC §3.0.4 makes a turn the user's prompt through the model's final answer, every tool step
  inside. The user's meaning is the agent-loop meaning: each model step is a turn.
- Consequences seen: queued prompts (`delivery: queue`, the design's option (c)) wait for the whole
  multi-step task, so the user cannot redirect between steps; an aborted turn costs the whole task;
  the model emits a topic tag per step and SPEC §5.1 assumes one per response (17
  `topic.warning … ignored`; first tag wins though the last is the settled view; step texts are
  joined with no separator, `service.go:605,612,671`).
- To decide: the turn's definition (step-based, as the user proposes), or keep the turn and deliver
  messages at step boundaries (join the running turn, or split it); which step's tag binds and
  whether later steps tag. *(user; Go W3, Architect W9)*

### D4. After a service restart the current thread is lost (U9)
- The transcript tail and turn counter live only in memory; after the restart "please continue" was
  answered against `thr_1`, not the current `thr_4`.
- Recommended: decide U9 toward rebuilding the tail from memory's committed turn excerpts, and
  state the owner-default thread (head of active-set order) to the model explicitly. *(Architect W1;
  user)*

### D5. Recognition by display line is the recall path that worked; SPEC does not own it
- The demo's return to the fractal project came from `thr_1`'s dormant display line plus the
  model's tag, engaging it at close. SPEC §3.4 lists three signals; recognition is not one; nothing
  measures it. Its inputs are weak: placeholder summaries (B16), display lines render `summary` not
  `description` (`internal/workset/workset.go:208-215`), polluted anchors, a fixed 10% registry slot.
- Composition recall discards the thread ids the model's tag names (`internal/turn/recall.go:168-171`),
  so a dormant thread named in step 1 is not fetched for step 2.
- Recommended: SPEC states a recognition outcome (measured on the opencode-in-loop rung, A4); a
  tag-named dormant thread is fetched at the next composition (no threshold — the model is the
  matcher), resolving that part of U3; display lines use `description` until summaries exist.
  *(Architect W3, W4)*

### D6. Finished threads hold a third of the active slot
- Active threads ride along near-verbatim (~78 KB each of a 500 KB budget); a finished or one-turn
  thread holds its share by recency alone; non-owner engagement re-admits a thread merely mentioned.
- To decide: whether a thread tagged `satisfied`/retired leaves the active set early. Measure first
  (needs telemetry, I3). *(user; Architect N1)*

### D7. `mempro init` and an opencode config with comments
- SPEC §8.1 states "init leaves the file as it is … and fails" as the outcome; ARCHITECTURE
  "Integration shape" and ROADMAP A12 treat keeping comments as the intended, not-built behaviour.
  An A12 executor would violate SPEC as written.
- Recommended: SPEC §8.1 states the intended outcome (comments kept) with a "Not built (A12)" marker
  and the interim behaviour. *(Docs H5)*

---

## Implementation defects (burndown)

### I1. Embedding recall index: built once, never retried, never re-attached
- One thread's failed embed fails the whole `Prepare` (`internal/recall/measure/measure.go:468`);
  `prepareRecall` reruns only from `onReady`, which fires only when the logged reason changes
  (`hostchannel.go:136-154`); `poll` increments `polls` before `observe`, so a detach is never seen;
  with only the symbolic recaller installed nothing calls `embed`. A provider-side failure leaves the
  channel "available". Embedding recall was off for the last 80 minutes; `.recall-cache` holds only
  `thr_2` while `thr_3`/`thr_4` are dormant; dormancy flushes were dropped (SPEC §3.4 "indexed by
  the time it leaves the working set").
- Fix: `Prepare` comes up degraded (index what embedded, queue misses), retries on backoff; a poll
  from a new instance or after a gap > `detachGrace` is an attach that re-runs `prepareRecall` and
  the cache `Reconcile`; log the degraded count. Tests: Prepare failure then re-attach (same and new
  instance). ARCHITECTURE "Model access" Readiness states the retry. *(Go C1, Architect C2, Docs H1)*

### I2. The query embedding: oversized, head-truncated, on the critical path under the lock
- Query = prompt + every newest tool result + model text (`recall.go:173-179`), cut to the first
  28000 bytes (`measure.go:1777-1782`) — the newest text is what gets cut; byte truncation can split
  a rune; every composition blocks up to 2 s under `s.mu`; success leaves no line, so latency and hit
  rate are unknown. 10 timeouts, all reply-wait (the plugin took the request), clustered with chat
  generation on the same local server. Plugin-side, a forked `embed` has no bound (`index.ts:268-284`).
- Fix: build the query from the newest content and keep the tail; cap well below the document cap;
  log each query embed's duration and outcome; consider a one-step-lagged vector off the critical
  path (may need SPEC §3.4 wording); bound the plugin's `embed` at 120 s; re-measure the 2 s bound.
  *(Go W1, Architect W6, TypeScript N3)*

### I3. No token count reaches the service log
- `inference-telemetry` is gated on `usage.HasTelemetry()` (`phases.go:262-266`), which step usage
  never sets; each `session.step.ended` overwrites the last (`service.go:666-669`); the ceiling check
  runs once per turn. 0 `model.*` and 0 ceiling lines in the demo — "bounded context" rests on the
  user's observation. Two leaves disagree about where the line is written (Model access cites
  `turn.go`; it is `phases.go:264`).
- Fix: one line per step with input/cache/output tokens against the ceiling; breach check per step;
  settle per-request vs per-turn in the design; fix both leaves. *(Go W2, Architect W7, Docs H2, N2)*

### I4. Image prompts abort their turn (B20): the plugin's JSON round trip
- A media part holds a `Media.Asset` instance whose `toJSON()` drops `mediaType`; `post`'s
  `JSON.stringify` sends the stripped object, the service echoes it byte for byte, the plugin's guard
  checks only role and part type, and opencode's `prepare` calls `Mime.essence(undefined).split`
  (`../opencode/packages/core/src/session/model-request.ts:350`, `mime.ts:34`). Restoring the field
  alone is not enough (`Asset`'s methods). The service is not at fault (Go N9).
- Fix (plugin only): replace each media `Asset` with a handle on the way out and restore the
  original object from the answer, failing open on an unknown handle; this also stops shipping image
  bytes to the service every step. Pin with a captured `session.context` input holding an image.
  The ARCHITECTURE claim "no field … is lost in transit" is false for media until then.
  *(TypeScript C1, Go N9; ROADMAP B20)*

### I5. Plugin robustness on the wire
- `omitempty` on the answer's `system`, `messages`, `tools` (`service.go:310-313`) makes the plugin
  reject a whole composed answer when one is empty, and the request goes uncomposed. *(TS W1)*
- A failed event RPC is dropped, not failed open: a lost `execution.*` leaves a turn open, a lost
  `text.ended` loses response text. Retry transport failures in order; the service drops an envelope
  whose `seq` it already applied. *(TS W2)*
- Setup runs once: a service started after opencode never gets embeddings; a service restarted with
  another model keeps the plugin on the old one; a 404 stops the channel for good. Let each host
  request name its model and vector length; keep polling after 404 slowly. *(TS W4)*
- The fallback branch reports `no-route` as `unknown-model` (`index.ts:261-267`). *(TS N2)*

### I6. No runner target type-checks or tests the plugin
- The host loads the `.ts` unchecked; the only check is scratch and runs against the patched build;
  against released v2.6.3's types `generate.embed` does not type-check. Add a `just` target
  type-checking against the v2.6.3 clone's types (declare the optional embed route locally) and a
  `bun test` over the pure functions with captured inputs (I4's round trip included). *(TS W3)*

### I7. Service error handling and limits
- Every `BeginTurn` error is swallowed (`service.go:456-461`); after `ErrMarkerRetained` every later
  prompt runs uncaptured with no cause or restart advice. Log the cause; surface the restart once.
  *(Go C3)*
- A context window ≤ the reserve falls back to the 200000-token ceiling (`ceilingFor`,
  `BudgetForCeiling`). *(Go W4)*
- Turn close (commit, gc) and the day barrier run inside the next prompt's 10 s hook RPC under the
  lock; a slow one fails the plugin open. Log hook durations; move post-commit work off the RPC path
  where possible. *(Go W7)*
- `Prepare` now runs alongside the phases with no race coverage; `internal/opencodehook` is not in
  `RACEPKGS`. Add it and a test closing turns during `Prepare`. *(Go W5)*
- Notes: unsanitized session id and model ref in log lines (N2); `observe` logs after unlocking
  (N3); a request whose poll write fails strands its caller for the full timeout (N4); refused
  prompts never retire and `s.sessions` never shrinks (N5); `setup` refusal logs no envelope details
  (N10); dead decoded fields (N1); service tests read internals (N11). *(Go)*

### I8. Identifier extraction keeps markdown delimiters and reads decimals as SHAs
- Anchors include `http://127.0.0.1:8000**`, `` (`griddle/server.py ``, `` **`tophat/app.js `` and
  `12937731`; such an identifier never matches the clean path a later `fs.read` carries, breaking
  the one symbolic match that should work. Treat markdown emphasis/code delimiters as boundaries;
  require a hex letter in a SHA match; state the boundary set in ARCHITECTURE "Symbol
  normalization". *(Architect W5, Go N7)*

### I9. The sim cannot measure production's recall
- `AddModelText` has one caller (the service); the in-process loop composes once per attempt with no
  tool steps between; with D1's shaped queries the recall-fidelity series cannot detect the demo's
  failure. Drive tool steps through the phases in the sim, or record the gap in ARCHITECTURE
  "Testing as the measurement instrument". *(Go W6, C2)*

### I10. Background shell completions compose with no turn
- The 5 `uncaptured-request reason=no-prompt` (18:35:47–18:36:19) followed a background `!` shell
  command whose completion was admitted as a synthetic message without the prompt hook; the model's
  five steps entered no turn. Not at session start (the `ecd22cb` body is wrong on that). This is
  the unbuilt `user.shell-capture` path plus A8's no-turn composition. Add the last user-message id
  and its registration state to the log line. *(TypeScript N1, Go N8, Architect W8)*

### I11. Project documents
- Event log format marks `checkpoint-error` not built (it is emitted); `started`/`ended` "not
  built" name no ticket. *(Docs H3)*
- ROADMAP B16 says the host request path does not exist; it does and carries embeddings — B16
  becomes "add a text-generation request kind to the host-request channel". *(Docs H4)*
- SPEC §1.4 and §5.5 state recall as an unconditional outcome; recall fetches only an auto-fetch
  candidate. *(Docs M2)*
- Token-ceiling leaf says the current turn's messages are bounded, then that their sum is not; it
  also names `context.token-budget`, which no code reads. *(Docs M1, Architect N3)*
- "Not built" with no ticket in Event observation (`fs.commit`, `user.shell-capture`). *(Docs M5)*
- The "Not built (ROADMAP X)" marker is defined only for Plugin route leaves; CONVENTIONS "Document
  conventions" should define it (owner approves). *(Docs M6)*
- Model access contradicts itself on a route-less opencode (`:38` vs `:41`; the plugin attaches and
  reports `no-route`). *(TS N4)*
- Lows: Tense lists unused prototype names (L1); the prompt-registration rule is stated three times
  (L2); ROADMAP U7 has a stranded fragment and a circular dependency (L3); A10 names a satisfied
  dependency (L4); B20 carries surroundings (L5); SPEC §3.4 cites §8.2.1 for §8.2.2's case (L6); a
  plugin comment cites SPEC §1.1 (TS N5); `turn-transaction-and-journal.md` names an unbuilt
  checkpoint with no ticket; display lines render thread state `ACTIVE` for every open thread, which
  the model confused with active-set membership (Architect N5). *(Docs, TS, Architect)*

### I12. ROADMAP tickets for demo findings
- No ticket covers: recall never firing (I1, I2, D1), aborted turns losing the prompt (D2), no token
  telemetry (I3), anchor punctuation (I8), `fs.commit`/`user.shell-capture` not produced (I10),
  the turn definition and step-boundary delivery (D3). *(Docs M3)*

### I13. README
- "What to expect" promises a recall result that did not reproduce (F1); Status says the plugin
  route is not built (F2); the demo project must live outside the mempro checkout or opencode loads
  the repo's own `.opencode` plugins (F3); opencode's background server survives TUI restarts —
  `opencode service stop` (confirmed in the run) after `init` or a provider-config change (F4);
  use a fresh project so memory, not the disk, answers (F5); a chat provider needs
  `"timeout": false, "chunkTimeout": 120000` under its `settings` (confirmed in the run) for long
  thinking turns, and the contained `HOME` hides the user's usual providers (F6, F7); state `init`
  before `serve` (F8); "What the demo does not do" omits B20, lost prompts, A8, the visible topic
  tag, placeholder summaries, missing telemetry, the reaper connection loss (F9); released v2.6.3's
  symbolic-only claim is unexercised (F10); "Where Settings Live" is stale (F11); smaller additions
  to Storage Layout and the session section (F13, F14). *(README)*

---

## Not exercised by the demo
Dormant recall with a live index; embedding recall against an index of more than one thread; more
than one project (all threads were `prj_1`); concurrent sessions; day rollover, gc or a commit
failure inside a hook RPC; a small-window model; Code Mode results; a user interrupt as distinct
from a failure; thread closing (B16); released v2.6.3's `no-route` path (read, not run).

## Strengths to keep
The phase split with the in-process loop alone owning the model client, baselines reproduced
across it; the plugin as a stateless adapter that fails open and withholds tools at the registry;
the unbuffered host channel outside per-RPC timeouts, the service never calling a model; message
pass-through pinned against captured fixtures; one writer, one lock, loopback only.
