# ROADMAP – mempro

Future intent only. Not part of the contract doc set; not handed to coding dispatches.
A finished item leaves nothing. Do not mark it as done and let it persist. Just remove it.

## Maintenance

### Installation path needed
mempro needs to be installable via a conventional, expected opencode "front door"
Whether that is self-installing or some other mechanism, TBD.

### Review of CONVENTIONS
particularly house rules. some or all of the conventions
may have undergone some rot or may have become superseded/duplicates to changes in global
CLAUDE.md/AGENTS.md or agent definitions. Reviewed; the changes to make, with their rulings, are in
`ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md`.

### `OPENCODE_RESEARCH/` reports describe an older opencode.
The reports survey opencode v2.2.x, while the host side follows the release ARCHITECTURE "Tense"
names. ARCHITECTURE "Plugin route" and "Document map" and several ROADMAP tickets cite them as
evidence. Retire the directory: re-verify each cited fact against the current opencode release and
state it where it is used, in the ticket or the ARCHITECTURE leaf, then delete the reports and the
citations to them.

### Parked designs in `ROADMAP_DESIGNS/` hold obsolete text.
Designs parked before later work landed describe mechanisms since removed or replaced. Delete each
design that no longer applies. A design that is mostly dead is reduced to one ROADMAP ticket
holding what still applies, and deleted. One that survives loses its obsolete parts.

### "Not built" markers outside the CONVENTIONS form
CONVENTIONS "Document conventions" defines the ARCHITECTURE "Not built" marker: a sentence opening
"Not built (ROADMAP X):", or "(not built, ROADMAP X)" inside a sentence, X naming the ROADMAP
ticket. These ARCHITECTURE statements predate it. Bring each to the form, naming its ticket, or
file the ticket it lacks.

Name no ticket:
- "Career memory": "Cross-project recall … is not built (recall path 3)".
- "Concurrent sessions": the opening "Not built." (B5 is named in the next sentence), and
  `session.started active=` "(not built)", which is B25.
- "Many projects, one career": "Cross-project recall is not built (recall path 3)".
- "Memory vetting": "Not built; outcomes and open items: SPEC §1.8.", and "consolidation's content
  review is not built".
- "Thread lifecycle": fallback dissection "is not built (see "Fallback dissection")".
- "The model drafts, deterministic code writes": the table's "Not built." rows for the clusterer's
  grouping, model judgment on recall candidates, memory-vetting review and the lifetime tag, and
  "Memory vetting"'s write path, "which is not built".
- "Store directory layout": `logs/archive/`, "moving old day files there is not built".
- "Integration shape": a second session's call "(not built: concurrent sessions, see "Concurrent
  sessions")".

Name a ticket, in neither form:
- "Integration shape": "(not built: the instructions and tool-definition slots, ROADMAP A6, A7)".
- "Recall paths (four, ordered by cost)", path 3: "Not built: … (SPEC §3.1, §3.2; ROADMAP
  "Cross-project recall")".
- "Fallback dissection (worst-case path)": "Not built: … the work is ROADMAP B11."
- "Memory consolidation": "is not built (ROADMAP Far-horizon, "Memory consolidation")".
- "Start order and resume": "not built for opencode's managed background server, ROADMAP A8";
  "Not built (ROADMAP A8)." closing with a period; "is not built (ROADMAP A8)" on the retraction
  record.

The Plugin route index's "what is not built yet says so (see "Tense")" restates the marker rule;
"Tense" now cites CONVENTIONS for it.

### SPEC leaf slugs predate their headings.
The leaves for §2.2, §2.3, §2.4, §2.5.1, §2.5.2, §3.11 per-turn, §3.11 per-day and §8.3 keep
directory and file names drawn from headings they no longer carry. A rename moves each leaf to the
slug of its current heading and updates every inbound link; `just docs-check-links` confirms them.

## Pending decisions
SPEC and ARCHITECTURE tag clauses that wait on a decision with `Open: Un`. Once a decision is made,
the tagged clauses get a follow-up pass. Each entry states when it must be decided.

### U3 Model-supplied anchors
Under **A13**, the model sets thread boundaries through memory tools and the topic tag
goes. Open: whether the model still contributes per-turn anchors (`source = model`) through a
tool, or not at all; and whether a recall tool the model calls replaces the §5.5 fetch trigger.
Tagged at SPEC §3.0.1, §3.1, §5.1, §5.5, §9.1. **Decide in A13.**

### U7 Plugin failure policy
Fail open (leave the hook input unmodified; opencode's own
composition reaches the model and memory silently misses the step) or fail closed (refuse the
request; the session stops while the service is down). What opencode does when the `context` hook
throws or the service refuses is unestablished (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §6). Blocks
ARCHITECTURE "Plugin route". The plugin fails open as the interim (ARCHITECTURE "Failure handling"); **Decide in A9.**

### U9 Restart persistence
After a service restart the model sees no earlier conversation
while the TUI shows all of it (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §3); today only the working set
reloads. The in-run history and the turn counter live only in the service's memory: in the first
demo run, "please continue" after a restart was answered against an earlier thread, not the one
in progress. (a) Persist in-run history and the turn counter. (b) Rebuild them from opencode's stored
messages. (c) Accept: threads carry the memory. (d) Recommended: rebuild in-run history and the turn
counter from memory's committed turn excerpts, and state the owner-default thread (the head of
active-set order) to the model. Sets a SPEC continuity outcome (SPEC §1.6,
§4.5.8), and settles SPEC §4.3.3's rollback, which restores run-volatile state whose restart
persistence is this question. The same counter drives turn-based decay and the unknown-thread-id
owner fallback through the stored `last_engaged_turn` (`internal/turn/closure.go`
`decayEligible`). **Decide before A8.**

### U11 CONVENTIONS rule
Not adopted.** External state (an agent's data home, telemetry) never
lives inside `~/.mempro/` or a test store directory, because crash recovery quarantines untracked files.
The requirement for opencode's data home holds either way (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §5,
ARCHITECTURE "Start order and resume"); the question is whether it becomes a general CONVENTIONS
rule. Yes or no; adopt into CONVENTIONS if yes.

### U13 Symbolic recall on a thread with history
The symbolic score is |Q∩T| / |Q∪T|, with T a thread's anchors plus its history symbols, up to 40
(`internal/recall/scoring/scoring.go`, `internal/turn/history.go`). With every query symbol in T
the score is at most |Q|/|T|: on threads of 37–42 symbols, as in the first demo run, a query needs
about 16 shared symbols to reach the 0.4 floor and 26–28 to reach the 0.65 auto-fetch bar. A
natural-language prompt carries few or none, and composition recall adds unrelated identifiers to
Q, lowering the score further. The simulation's recall steps are shaped to avoid this dilution
(`internal/scenarios/sim/campaign.go`), so its recall-fidelity series do not show it. In
symbolic-only mode (released opencode v2.6.6, which offers no embed route) SPEC §3.4's findability does not hold for a dormant
thread. Open: which overlap measure scores symbolic recall. Recommended option: an asymmetric,
specificity-weighted overlap — query-side containment weighted by symbol rarity (`symbols.jsonl`
gives each symbol's thread count; `memops.IsHighSpecificity` exists) — with thresholds
recalibrated on live-shaped queries. It changes THESIS "The building blocks" Recall row ("Symbolic
(Jaccard)"), SPEC §3.4 signal 1 and SPEC §3.4 "Superseded symbols still match in recall". With
U16, settles SPEC §1.4 and §5.5. **Decide in the next design.**

### U14 Failed executions and execution-event correlation
`session.execution.failed` and every `session.execution.interrupted` reason take SPEC §4.3.3's
retraction path (`internal/memservice/service.go`; `interrupted.reason` is never decoded), so a
failed execution loses the user's prompt and the record of tool effects already on disk, as a user
interrupt does. The first demo run logged 11 `system.turn-aborted` in about 45 turns, and
`turn-aborted` carries no cause. opencode v2.6.6's execution events carry only `sessionID`, so they
cannot be matched to a turn by message ID, and a late `succeeded` can close the next turn. Open:
what a failed execution leaves in memory, and how an execution event finds its turn. Recommended
option: SPEC §4.3.3 distinguishes a user interrupt (retracted) from a failure (the prompt and the
landed effects kept, committed with a failure marker or with the prompt carried as pending); the
plugin forwards `session.execution.started` to give each execution an identity; the service
decodes `interrupted.reason`; `turn-aborted` gains `cause=`. **Decide in the next design.**

### U15 What a turn is, and step-boundary delivery
SPEC §3.0.4 makes a turn the user's prompt through the model's final answer, every tool step
inside it. Seen in the first demo run: a queued prompt (opencode's `delivery: queue`) waits for the
whole multi-step task, so the user cannot redirect between steps; an aborted turn costs the whole
task; the model emits a topic tag per step while SPEC §5.1 assumes one per response (17
`topic.warning … ignored`; the first tag wins though the last is the settled view; step texts are
joined with no separator). Open: (a) a turn is one model step, as in an agent loop; or (b) the turn
stays prompt-to-final-answer and a message is delivered at a step boundary, joining the running
turn or splitting it. Either way: which step's topic tag binds, and whether later steps tag.
**Decide in the next design.**

### U16 Recognition by display line
The first demo run's return to an earlier project came from that thread's dormant display line and
the model's topic tag naming it, engaging it at turn close: recognition, which is not one of SPEC
§3.4's three signals and which nothing measures. Its inputs are weak: placeholder closing summaries
(B16); display lines render `summary`, not `description` (`internal/workset/workset.go`); a fixed
10% registry slot; and display lines render thread state `ACTIVE` for every open thread, which the
model read as active-set membership. Composition recall discards the thread ids the model's tag
names (`internal/turn/recall.go`), so a dormant thread named in one step is not fetched for the
next. SPEC §1.4 and §5.5 state recall as an unconditional outcome, though recall fetches only an
auto-fetch candidate; this decision and U13 settle them. Open: whether SPEC owns recognition as a
recall outcome. Recommended option: SPEC states a recognition outcome, measured on the
opencode-in-loop rung (A4); a dormant thread the model's tag names is fetched at the next
composition with no threshold, the model being the matcher, which settles that part of U3; display
lines use `description` until closing summaries exist. **Decide in the next design.**

### U17 Finished threads holding active slots
An active thread rides along in the composed request near-verbatim, about 78 KB each of a 500 KB
budget in the first demo run. A finished or one-turn thread holds its active slot by recency alone,
and non-owner engagement re-admits a thread merely mentioned. Open: whether a finished thread —
retired, or marked finished by the model's tag — leaves the active set early. Measure first: the
per-step `model.request-usage` line gives each request's tokens against the ceiling.
**Decide in the next design.**

## Sequence

## Part A: blocks a first usable build of the plugin route

Runner-target done-lines are written when each item is planned. A8, A9, A12 and A13 wait on the
decisions named in them.

### A4. Decide whether acceptance needs an opencode-in-loop rung.
The SPEC §9.1 gate is the
in-process four-month simulation; nothing written says whether it also needs a rung with opencode
in the loop. A yes adds the rung to the SPEC §9.1 ladder and settles the
**Open:** A4 line there; brings back the mock model endpoint from
`probe-path:internal/model/mockserver.go`; rebuilds the opencode driver and the `opencode`
executor, for which `probe-path:internal/scenarios/opencode/` is reference only, not ported; and
adds to SPEC §9.2 that the mock is also reachable as a model endpoint the host calls.

### A6. Injection handling.
Instructions slot rebuilt each request from per-source
`{key, text}` with content hashes; nested `AGENTS.md` captured as its own keyed source;
opencode-expectations slot; history rows typed by joining on message `id`; content already
accounted for dropped on re-injection; the evicted-content thunk. Unblocks A7's accounting.
(`OPENCODE_RESEARCH/OPENCODE_CONTEXT_INJECTIONS.md` §§1–5; SPEC §1.3–§1.4.)

### A7. Per-slot budgets, including the tool-definition slot.
For every slot (instructions,
opencode expectations, tool definitions, existing layers) fix budget bounds (A14's minimum and
maximum), internal priority, overflow form and underusage; a slot's unused share goes to the
working space at the end of the request (B15). Tool definitions count
against the token ceiling but are pass-through today, with no budget or overflow form
(`OPENCODE_RESEARCH/OPENCODE_CONTEXT_INJECTIONS.md` §5); candidate overflow forms are omitting rarely used tools
or listing them by name with definitions on demand (MCP tools carry a `<server>_` prefix).
Without this slot the whole-request ceiling cannot be enforced. Absorbs static-prompt-scaffolding
byte accounting (orientation preamble, memory skill text and headers ride on top of the byte
proxy unaccounted; a fixed deduction would zero the tiny ceilings the acceptance tests use).
Settles whether `conventions_paths` (SPEC §2.5.1) overlaps the instructions slot, and the
stable-prefix claim for the now-dynamic expectations slot. (SPEC §3.1 "Slot policies".)

### A8. Resume and recovery.
First: `newHarness` (`internal/scenarios/harness_setup.go`)
does not run the startup reconcile that production runs, so a harness store directory's files stay
uncommitted and crash recovery quarantines them; crash scenarios through the shared harness are
not evidence until it does. Then: a recovery turn on a `compose`
call with no preceding prompt; reconcile at the plugin's first `connect` of a service run,
against the stored turns the plugin reports in it (SPEC §1.6, §1.9; ARCHITECTURE "Service
protocol" defines no field for them yet); start order (service listening
before opencode, managed background server included); opencode's data home outside
`~/.mempro/`; restart persistence per **U9**. Add a record that
distinguishes a retraction rollback from a crash rollback, so reconcile re-ingests
crash rollbacks and never a retracted turn (**U8**). (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §§4–5; SPEC §1.6,
§4.5.8.)

### A9. Plugin failure policy.
Spike what opencode does when the `context` hook throws or the
service refuses, then decide **U7** and adjust the plugin's fail-open interim. (ARCHITECTURE "Plugin
route"; `OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §6.)

### A11. Commit-cost growth: fixed; opencode-in-loop re-measure remains.
Single-load staging
(`793890f`) and excerpt bundles (`1cecf0c`–`631cd48`) hold per-turn commit cost flat (13–21 ms/turn
over 54 mock sim-days, `test/rundata/sim-workload-seed24095-dur2880h0m0s.261101104107`, stopped at
day 54) and the daily index near 2,000 entries. What remains is the re-measure with opencode in the
loop, worth running when it can show memory-side cost under real inference that a mock run
cannot. (`OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md` §§4, 11; SPEC §3.11, §9.1.)

### A11b. Whole-thread reads grow with thread length.
`store.ReadThreadBody` reads every
excerpt of a thread (`store.LoadThread` passes no byte budget), so its per-turn CPU rises with
sim-day. Its callers in a mock run are `turn.fetchThroughChain` and `turn.draftClosure`, via
`FileAdapter.LoadThread`. Measured per-turn ratio over the seed-24095 mock sim: 1.27 from day 9 to
day 20 and 1.47 from day 9 to day 31 (`ReadThreadBody` → `readExcerptText` alone: 1.21 and 1.44),
against a flat band of 1.25. Small in absolute terms (≈ 1.3% of sim CPU at day 31). (SPEC §9.1.)

### A12. Install and config.
`mempro init` writes the
`~/.config/mempro/config.toml` template as SPEC §8.2.2 states it; the store directory holds no
settings file. Implement the CLI verbs SPEC §4.1 keeps but `cmd/`
lacks (`search`, `deps`, `log`), or remove them from SPEC. (SPEC §2.1, §4.1, §8; ARCHITECTURE
"One inspection location".)

### A12a. Embeddings through opencode.
Embedding recall runs only on a local opencode build that adds the `experimental.generate.embed`
plugin route; no opencode release offers it. Once a release ships an embed route (opencode issue
#62794), move embedding recall onto it and move the host side onto it (SPEC §1.9). (ARCHITECTURE
"Model access and inference telemetry".)

### A13. Thread switching through memory tools, not a topic tag.
The model is instructed to emit a machine-readable topic tag in every response, and the tag decides
thread creation and switching (SPEC §3.2, §5.1; §3.3's missing-tag fallback): an instruction shaped
like mempro's mechanism, which taxes every turn with a meta-judgment. A missing or malformed tag
parses as new-topic, so each such turn opens a new thread.
Replace the tag per THESIS "Working with the model": a minimal memory skill, written into the
stable part of the composed request as text (not opencode's on-demand skill mechanism), states what
memory offers, and the model calls a tool when it sets work aside
to start something new or returns to earlier work; a turn with no such call continues in the
current thread. A session has no current thread until its first turn closes: that turn joins the
thread the model returned to, or else opens a new one, which becomes the session's current thread.
mempro's deterministic code keeps thread ids and lifecycle, and records on the thread every
session ID that works on it. The tools are registered through the plugin as host tools, so opencode turns each
provider's tool-call format into one call: neither the plugin nor the memory service carries a
model dependency, and no in-text markup is parsed. The separate judgment prompts — closing
summary, fallback clustering, recognition context and the system-injected mid-turn fetch (SPEC
§5.2–§5.5) — are retired in favour of the same skill; how each judgment is served instead is the
design's to settle. With no per-family prompts left, ARCHITECTURE "Model-family as platform" is
removed and U10 closes; its "Token ceiling and model context window" leaf, which consumes the limits
opencode reports, moves to a parent the design names. The topic tag's thread list, unknown-thread-id
resolution, the missing-tag fallback, the tag-triggered §5.5 fetch and the tag-fidelity measures go;
the sim generator drives sessions and tool calls instead of tags. Text that still describes tag
behavior is revised with it: U9's unknown-thread-id owner fallback, U15's step whose tag binds,
U16's fetch by the tag naming a thread, U17's thread marked finished by the tag. Threads created
through opencode carry no `derived_from` lineage (`OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md`
§11); re-check it once tags are gone. (SPEC §1.1, §3.0.4, §3.2, §3.3, §5.1–§5.5, §9.1.)

### A14. Slot budgets scale with the model's window between per-slot bounds.
B15 sets the request's bands and the working space at its end; this sets how each band is sized.
Each band's budget has a minimum and a maximum, and is interpolated between them by the model's
context size, so a larger window does not grow a band without bound and the rest goes to the
working space. The token ceiling composition enforces is the smaller of
`memops.DefaultTokenCeiling` (200000) and the model's reported context limit less the output
reserve; mempro sets no overall ceiling of its own, so that constant, `context.token-budget` and
`layer.budget.percentages` go, and SPEC §9.1's out-of-context-space criterion is measured against
the limits opencode reports. A window too small for the bands' minimums plus the output reserve
fails open, as today. Whether the output reserve keeps its own cap
(`memops.DefaultResponseReserveTokens`) is the design's to settle. This sets the budget form A7's
per-slot policies fill in. (SPEC §2.6.1, §3.1, §3.1 "Slot policies", §9.1; ARCHITECTURE "Token
ceiling and model context window"; ROADMAP B15, "Directive-file plumbing for the §2.6.1
parameters.")

## Part B: after the first usable build

### B2. `recall_query_latency_*` does not measure recall.
The sim's p50/p95/p99 gauges
(`metricRecallQueryLatencyP50/P95/P99`, `internal/scenarios/sim/workload.go`, populated in
`sim/telemetry.go`) copy turn-duration percentiles instead of timing recall queries. (SPEC §9.4.)

### B3. opencode database cleanup.
Compactions the plugin answers (checkpoint, automatic, overflow and `/compact`, each storing the
session's unclosed turn's messages as its window) must not grow opencode's database without
bound and cleanup must never break a kept session's scrollback, fork or revert; use
`modernc.org/sqlite` for any Go SQLite need. (SPEC §1.7; ARCHITECTURE "opencode database cleanup";
`OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md` §3.4 for the measured growth.)

### B4. MCP prompt expansions and injection unknowns.
Detect MCP prompt expansions, which are
indistinguishable from typed prompts in the hook input and are treated as user input until a
route is found; establish hook order after a plugin reload and how system-role messages lower on
provider routes other than openai-chat. (`OPENCODE_RESEARCH/OPENCODE_CONTEXT_INJECTIONS.md` §§2, 6; SPEC §1.2.)

### B4a. Events missed across a plugin reload.
opencode reloads a local plugin when its files
change. Whether `event.subscribe` delivers events published during the reload is unverified; the
source suggests a live bus with no replay, in which case recovery reads stored messages instead.
(`OPENCODE_RESEARCH/OPENCODE_INTEGRATION_OPTIONS.md` §5, item 5.)

### B5. Concurrent sessions.
Full design capture is kept here; `ARCHITECTURE.md` keeps a short
now-stub. The plugin route makes this reachable (the service is already the single writer).

A user routinely interleaves work: two tasks open at once, attention alternating. CWD-scoped
agents get this for free, since each directory is an isolated context. mempro cannot take that
shortcut: its premise is a single unified awareness and career, so a context per directory would
fragment what the system exists to keep whole. It must multitask: multiple live conversations
open against one shared memory.

Consequences, roughly in the order they bite: **thread safety** (concurrent sessions read and
mutate shared authoritative state — thread registry, thread files, the §3.0 chain — and need real
synchronization at the memory store boundary); **per-session working set** ("the active thread"
becomes session-scoped; so does `session.started active=`, which is logged per service run while
the active project is per opencode session); **cross-reference vs. isolation** (two active
threads may legitimately cross-reference, but the user must also be able to declare two lines of
work unrelated, which recall and working-set composition would have to honor).

Concurrency is also a fragmentation source: interleaved work touches threads out of order and
lets per-session working sets drift apart, which makes it prime material for the consolidation
cycle (Far-horizon, "Memory consolidation"). Distinct from multi-user (v2.0, locked): one user,
one career, many conversations. (ARCHITECTURE "Concurrent sessions"; SPEC §1.1.)

### B6. Fork and revert with sub-minds.
Design fork and revert together with sub-mind split
and re-merge: each decides whether a branch's work is incorporated or discarded. Memory side of
agent work: session memory readable by a sub-agent through recall-as-a-tool, no working-set dump
and no writes; a sub-agent may *propose* that a finding be cached, and promotion into career
memory is the main session's write. (SPEC §1.1.)

### B6a. Delegated large-file work.
A task that needs a file too large for its thread's Layer
B share is handed whole to a sub-mind: it reads, edits and checks the file, and returns a summary
of what it did and learned, with the identifiers of files it read or changed and the diffs it
made, so the main mind can check the summary against them. The returned summary is the main
thread's excerpt; no file literal crosses back. The size threshold forces delegation, and the main
mind may also delegate smaller work. On the plugin route, whether the plugin can route such a read
to an opencode child session, or only steer the model toward one, is an open research question.
Shares the sub-mind mechanics of B6. (SPEC §3.9.)

### B7. Agents and skills.
Whether and how opencode agent definitions and skills are
supported; candidate mapping: agent definitions as directives-slot directives scoped per agent, skill
content as transient task-class.

### B8. `/compact` and `/clear` mapping.
Both are no-ops today because memory is not keyed on
session (SPEC §1.1). Decide what they eventually map to and whether a TUI plugin can replace or
disable them. (`OPENCODE_RESEARCH/OPENCODE_CONTEXT_INJECTIONS.md` §§4, 6.)

### B9. Resume cases not exercised.
A graceful stop with a turn in flight; a standalone-kill
claim later swept by a managed server; the resume budget, background-job, subagent and shell
recovery; how a real model answers a resumed request. (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §6.)

### B10. Memory vetting build.
Review of memory text before commit by a model applying a fixed
rubric; a single write path for behavior and process memory with provenance on every outcome; a
user-configurable acceptance policy that never blocks a turn; periodic re-review of standing
behavior and process memory; mechanical write checks and batch content review for career memory. Open within
it: the default acceptance policy, the rubric's content, which model reviews (through opencode, SPEC §8.2.1), the
re-review cadence. (SPEC §1.8; ARCHITECTURE "Memory vetting".)

### B11. Feedback directive tuning aggregation.
The cross-project digest, fallback dissection and
feedback directive tuning (the old "Phase 5"): tuning may propose a behavior-memory change only from
patterns aggregated across projects, through the B10 review path. Define the boundary between
behavior memory and process memory: every behavior adjustment learned in a project resolves to
exactly one of (a) promotion to universal behavior memory, or (b) a process-memory proposal
scoped to a project category or role, never a per-project behavior variant. Build the
process-memory store it proposes into: directive text whose changes take the B10 review path.
Open within it: the store's file layout and scope values, its place in directive precedence, how
the categories that apply to a project and the active role are determined (B7's per-agent
directives are a candidate for role). (SPEC §1.8; THESIS "Three kinds of memory"; ARCHITECTURE "Personalization through feedback directive
tuning".)

### B11a. Fallback dissection.
Intended design: it fires when budget pressure
exceeds `dissect.pressure-threshold` and normal closing is not keeping up; the clusterer groups
the oldest poorly threaded content into related clusters; each cluster becomes a thread
directory and registry record shaped like a normally closed thread and closes through the
closing flow; one mechanism covers the wandering user, one thread overrunning its share, and
content never cleanly threaded.

### Career memory has no store or write path.
SPEC §1.8 routes a pattern seen in one project
to career memory (a technique); nothing writes one and no layout exists, so B10's career-memory
write checks and batch review have no subject yet (ARCHITECTURE "Career memory").

### B12. Enforcement of "the service is the only writer of the store directory" (ARCHITECTURE "Automatic vs model-controlled").
opencode's shell reaches
`~/.mempro/`, so the statement cannot hold as written. Decide whether to enforce it (for
example a plugin hook on shell tool calls) or restate it as intention in SPEC and ARCHITECTURE.

### B13. `mempro init` refuses an existing store directory.
`init` creates a store directory and nothing else: it
succeeds on an absent or empty directory and otherwise exits non-zero, naming the path and
pointing to `mempro verify`. Drops "idempotent" from SPEC §4.1 and §8.1; touches
`cmd/init.go`, `store.Init` and the init tests.

### B14. Rune-safe truncation of thread descriptions and summaries.
`descriptionFromNewThread`
and `summarizeForNewThread` (`internal/turn/excerpt.go`) cut with `s[:maxLen-3]`, a byte index, so
multi-byte text can be split mid-rune; the invalid bytes reach `spine.jsonl`, where the JSON
encoder silently substitutes U+FFFD. Cut at a rune boundary, as SPEC §3.1 requires for layer
truncation, with a test on multi-byte input.

### B15. Budget shape for long-running agentic work.
Order the composed request by
decreasing stability from its start to its end. First, a constrained, budgeted portion holds what
stays in view for the whole task: opencode's own system text, directives (the AGENTS.md
equivalent), conventions and other standing content. Next comes content that changes more slowly
than the current work's. Last is operating room for throwaway content, the current work's tool
results and file reads, bounded only by the model's context limit, not by a fixed share; what
falls out of it is recalled when needed. Replaces SPEC §3.1's live-turn reserve (`live_turn`,
15%) and per-slot budgets with that structure; take it up once the first usable build shows how
the current budgets behave over a long task. Whether A7's per-slot budgets survive inside it is
decided then. (SPEC §3.1, §2.6.1.)

### B16. Judgments through the host.
The memory service never calls a model (SPEC
§8.2.1); every model judgment it needs — the closing summary, fallback clustering, recall's
model-judgment signal — is requested through opencode. The host-request channel from the service
through the plugin to opencode and back exists and carries embeddings, but has no text-generation
request kind, so no thread closes and nothing that needs a judgment runs under opencode. Add a
text-generation request kind to the channel (the plugin context of the
release the host side follows offers `experimental.generate.text`,
`../opencode/packages/plugin/src/effect/plugin.ts`; its top-level `generate` is
deprecated) and route the judgments over it. Recall's
model-judgment signal is built under "Recall's model-judgment signal is not built" and uses this
path; "Deterministic-only memory" would remove the need for it. (SPEC §3.5, §5.2, §5.3, §8.2.1.)

### B17. Opencode-in-loop measurement: request counting and missed deltas.
Count model
requests at the provider side and record which deltas the memory service never received
(`oc_missed_deltas`), so a run with opencode in the loop can show mempro saw every event. Needs a
harness that drives opencode (A4's yes branch); if A4 answers no, this ticket decides where the
counts come from instead.

### B18. Compose opencode's `/goal` judge requests.
opencode's `/goal` judge sends model
requests through `session.generate`, which the plugin route passes through as opencode built
them, so mempro does not own what enters those requests (SPEC §1). Compose them, or state in SPEC
why they stay outside.

### B19. Tool-call order for Code Mode inner calls.
SPEC §1.5 requires a response's tool
results to be applied in tool-call order. A call made inside opencode's Code Mode `execute` tool
(`tool.execute.after` with `codemode: true`) has no tool-call part of its own, and the call index
Code Mode assigns at issue reaches no plugin hook, so those results apply at turn close in the
order they arrive. Settle whether `tool.execute.before` fires in issue order (it depends on how
Code Mode's script interpreter starts calls launched together) and order by it, or get the issue
index exposed upstream. (SPEC §1.5; ARCHITECTURE "Ordering and correlation".)

### B21. The embedding query runs on the composition's critical path.
With embedding available, each composition waits up to 2 seconds for its query vector
(`internal/memservice/hostchannel.go` `queryTimeout`) while holding the service lock that every
plugin call takes. In the first demo run every query timeout was a reply wait, clustered with chat
generation on the same local inference server. Candidate: embed the query off the critical path
and compose with a vector one step behind, which may need SPEC §3.4 wording. Re-measure the
2-second bound from the `recall.query-embed` lines (`ms=`, `outcome=`) first. (SPEC §3.4;
ARCHITECTURE "Model access and inference telemetry".)

### B22. Turn close and the day barrier run inside the next prompt's hook RPC.
Closing the previous turn (its commit, post-commit gc and the working-set save) and the day barrier
run inside the next prompt's hook call, under the service lock and within the plugin's 10-second
per-RPC timeout; a slow one fails the plugin open for that prompt. Move post-commit gc and the save
off the RPC path where crash recovery allows; size it from the `session.call-slow` lines (`call=`,
`ms=`, logged past 5 seconds). (ARCHITECTURE "Close ordering", "Failure handling".)

### B23. Shell-tool commits and shell output are not observed.
Nothing produces `fs.commit` (a shell-tool commit of a tracked path) or `user.shell-capture`
(opencode's `session.shell.ended`), so neither enters memory. A background `!` shell command's
completion is admitted to the session as a synthetic message without the prompt hook, so the model
steps that answer it compose with no turn (`session.uncaptured-request reason=no-prompt`) and
enter no turn's record; the first demo run lost five steps so. Build both producers and give a
shell completion a turn; the turnless composition is A8's recovery turn on a `compose` call with no
preceding prompt. (ARCHITECTURE "Event observation".)

### B24. The simulation does not drive tool steps or model text through the phases.
The in-process loop composes once per attempt, with no tool steps or model text between
compositions, and `turn.AddModelText` has one caller, the memory service. The simulation therefore
does not exercise the production composition query, and its recall-fidelity series cannot detect
a recall failure that query produces. Drive tool steps and model text through the phases in the
simulation. (SPEC §9.1; ARCHITECTURE "Testing as the measurement instrument".)

### B25. The service writes no `session.started` / `session.ended` line.
The event log format defines `session.started` (a service run started, with `active=`) and
`session.ended` (a service run ended); the memory service writes neither. (SPEC §1.1; ARCHITECTURE
"Event log format".)

### B26. No checkpoint is taken after a project is created.
SPEC §3.11 requires a checkpoint after a project is created; the memory service takes none then.
(ARCHITECTURE "Turn transaction and journal", "Commit cadence".)

### B27. Compare the store backends; decide whether the git backend retires.
Compare the git and SQLite backends on wall time and store size at 28 days, `verify_ms`, the code
each needs, inspection and control (history browsing, hand-edits and quarantine against the
`sqlite3` shell, triggers and tombstones), and the recall session's result on each. Retiring the
git backend makes SQLite the default shape, which changes the THESIS row "The memory store". The
port, its contract suite (`memopstest`) and the single backend selector (`internal/memops/backend`)
keep a later backend possible should SQLite's limits start costing workarounds. (ARCHITECTURE "Port-and-adapter at the memory store boundary", "Port abstraction
policy".)

---

## Near-term

Concrete, mostly single-package items; independent of the sequence above unless noted.

### Storage cost has no benchmark or regression check.
No benchmark exercises the `memops` port, so a rise in storage cost under SQLite goes unseen. Add
storage-neutral benchmarks to `internal/memops/memopstest`, written once against the port and run
by each backend package through a one-line `Benchmark…` wrapper, as the contract suite is
(`memopstest.Run`): `ProposeRecall` across a sweep of live-thread counts, a turn commit, and a day
seal. `just bench <backend package>` runs them. Detecting degradation also needs a committed
baseline per backend and a compare step (`benchstat`, a development-only Go tool; CONVENTIONS
"Dependencies"), run when a change could move storage cost. Taken up when performance needs
guarding: when the sim runs start slowing development, or ahead of a public alpha or beta.

### `Verify` re-hashes every archived thread.
`MemoryOps.Verify` checks each archive entry's bytes against its recorded hash (SPEC §4.1), so its
cost grows with the archive: `verify_ms` rose roughly linearly to about 2.8 s over 28 simulated
days (git backend, `just DURATION=28d sim`), projecting to about 12 s at four months. Add a depth
option, a quick structural pass by default and the archive re-hash on request, when
`mempro verify` becomes slow in use or when `Verify` joins a per-start or per-day path. B27 compares
`verify_ms` across the two backends.

### The recall cache does not record its embedding model.
Each `.recall-cache/` sidecar's staleness key covers its content, not the model that embedded it
(`internal/recall/measure/veccache.go`; ARCHITECTURE "Store directory layout"). After the
configured embedding model changes, sidecars from the old model load as fresh: vectors of another
dimension fail, and vectors of the same dimension score silently wrong against the new model's
queries. The key gains the embedding model's id and the vector dimension, so a sidecar from another
model is stale and rebuilt on load. Wanted before the embedding model changes.

### Embedding model: Qwen3-VL-Embedding-8B.
A multimodal embedding model, served on the inference host and confirmed there to embed text and
images. Its vector space is incompatible with the current model's, so the switch is one-way: every
existing vector is re-embedded. Taken up after "The recall cache does not record its embedding
model." lands. The switch re-runs the live recall session
(`tools/test/recall-session.md`) on the new model to recalibrate recall's acceptance thresholds,
and measures query-embedding latency against chat generation on the shared host, where query
embeds already time out. Text recall only: matching on images needs image parts captured from
opencode and an embed route that carries them, a separate design. (SPEC §3.4; ARCHITECTURE "Recall
paths (four, ordered by cost)".)

### Tracked-file content in the history repository.
The day commit puts each thread's
tracked-file store (`files.jsonl`, `files/`) in the history repository, and archival's capture
commit pins it there too, so the content of every file the assistant read or wrote is kept
permanently. SPEC §3.9.1 requires that permanent history never hold it. Day-rollover completion's restore of the store
from history repository HEAD depends on the current behavior (ARCHITECTURE "Tracked-file store").

### Anchor projection can emit an anchor `mempro verify` rejects.
`turn.ProjectAnchors`
ranks high-specificity identifiers first with no length bound, and extraction admits URLs, file
paths and hex ids up to 64 characters (`internal/turn/chain.go`), while `verify` errors on an
anchor outside 3–50 characters (`internal/verify/records.go`), so a thread whose top symbol is a
long path fails the day-commit's thread registry integrity check.

### `digest.json` is tracked in both repositories.
The managed gitignore block
(`internal/memops/fileadapter/internal/store/init.go` `seedGitignoreBody`) ignores `symbols.jsonl` as derived but not
`projects/prj_<n>/digest.json`, so the day-commit step captures each digest before the
derived-rebuild step refreshes it, and a history-repository commit can pair a `spine.jsonl` with
a stale digest. Quarantine-and-proceed treats derived files as absent from history-repository
HEAD (`internal/memops/fileadapter/fileadapter_barrier.go`).

### `meta.json` `thread_count` is never written.
`memops.ProjectMeta.ThreadCount` is
decoded and `mempro verify` checks it is non-negative (`internal/verify/records.go`), but no
code assigns it, so every project reads 0; the live count is `digest.json`'s
(`internal/index/digests.go`).

### Closing summaries are not length-bounded before they are written.
`curator.DraftClosure` (`internal/curator/curator.go`) only trims the summarizer's draft, and
`applyClosureResolution` (`internal/turn/closure.go`) writes it to `spine.jsonl` as is. The only
check is `mempro verify`'s `spine.entry-max-chars` bound (`internal/verify/records.go`), which
`CheckSpineIntegrity` runs at the day-commit, so an over-long draft fails the day rollover's
thread registry integrity check (SPEC §2.2).

### Tag-less conversational turns are not kept.
`internal/turn/engage.go` returns before
writing any excerpt for a turn with no topic tag and no file edits, so its prompt and response
are unfindable, against SPEC §3.4's completeness invariant. A13's routing gives
every turn an owner: the session's current thread, or for a session's first turn the thread it
returned to or a new one.

### Wire the mid-day re-baseline arming trigger.
The default-off knob that nukes and recreates
the turn repository when loose objects cross a threshold mid-session has recovery handling and marker
plumbing in place; the arming trigger is not wired. Adjacent: whether intra-day derived-watermark
staleness needs finer handling. (SPEC §3.11, §4.5.8 "Intra-day derived staleness".)

### Directive-file plumbing for the §2.6.1 parameters.
No §2.6.1 parameter is read from directive files; every
key (`history.cap-per-thread`,
`anchor.projection-max`, `spine.entry-max-chars`, and so on) is a compiled-in constant. The
reader is built with its first consumer. (SPEC §2.6.1, §3.10.3, §3.1.)

### Intra-thread recall-preservation follow-ups.
Re-verify
`recall_intra_descent_divergence == 0` at a narrower beam (now k=8); build the brute-force O(n)
backstop for the user-asserted-confidence fallback path. (SPEC §3.4.)

### Turn-time (delta-time) budget enforcement.
The §3.0.2 step-4 budget check is a documented
no-op (guarded by `TestBudgetCheckIsExplicitNoOpV01`); the live protections are the FIFO
turn-pair cap and render-time byte truncation. Enabling delta-time eviction is a deliberate
decision, not an incremental fill-in. (SPEC §3.0.2 step 4, §9.1.)

### LLM-authored summary key for the within-thread summary tree.
Node keys are deterministic
exemplar sets (`recall/measure.ExemplarSummarizer`); an LLM-authored key at the same seam is
deferred. (SPEC §3.4.)

### Non-ASCII symbols in the lexical completeness floor.
`exact.isWordRune`
(`internal/recall/exact/exact.go`) admits ASCII letters and digits only, so symbols containing
other letters are invisible to the floor. (SPEC §3.4.)

### Hop-0 embedding recall below aspiration.
Under live embedding, `wander_current_recall` at
hop 0 measured 0.882 against ~0.95 on the 14-day rung (report-only). Investigate threshold and
query composition if it persists on the next long rung. (`internal/scenarios/sim/wander.go`.)

### User-contributed file content sim.
The §3.9 file-editing workload models agentic edits,
where content arrives via tool deltas and the prompt stays generic. The variant models
user-dictated content: the prompt carries the literal lines. It exercises user-prompt symbol
extraction, transient-data classification (`RetentionDecision` vs `RetentionTask`) and
§3.9.2/§3.9.4 live-window handling of one literal appearing in prompt and file. (SPEC §3.9, §9.1.)

### "Six-month" phrasings in Go comments.
Comments in `internal/memops`, `internal/memops/fileadapter/internal/autogit`,
`internal/clock`, `internal/memops/fileadapter/internal/store` and `internal/scenarios/sim` still say six-month; the
acceptance gate is 120 days. Sweep each file when next touched. (SPEC §9.1.)

### `last_active` is never refreshed.
`meta.json` `last_active` (ARCHITECTURE "Project
metadata": updated on any engagement) has no writer, so the other-projects slot's
most-recently-active order (`internal/workset/workset.go`, SPEC §3.1) is the creation order.

### Intra-thread recall finds but does not deliver.
An intra-thread match is logged as a
match-fire and not fetched: nothing puts a thread's earlier excerpts into the composed request
(SPEC §3.4 in-context exclusion; `internal/turn/recall.go`).

### The sim never resolves a project.
The harness seeds projects with
`store.SaveProjectMeta` (`internal/scenarios/harness_setup.go`), so `ResolveActiveProject`
(SPEC §4.5.7) runs only in unit tests.

### Named §9.4 scenarios and churn tests are missing.
SPEC §9.4's heavy-closing and
same-anchor-collision scenarios and the churn level have no test in `internal/scenarios`.

### Store format migration and adoption.
Not built: adopting a store written in an earlier format revision into the current format and
into permanent history, as SPEC §9.1 and §4.5.8 (8) require. The format check refuses every
older revision (ARCHITECTURE "SQLite backend", "Maintenance"), and dev and sim stores are
recreated instead until CONVENTIONS "Pre-production: no transition scaffolding" declares the
project ready for migrations. Required before release.

---

## Mid-term

### No metric measures recall fetches.
Recall fidelity scores match-fires, and the sim
oracle copies the runtime's own fetches, so the auto-fetch bar, the top-3 bound and the
resident skip have unit tests but no acceptance series (SPEC §9.4).

### Recall's model-judgment signal is not built.
SPEC §3.4 signal 3; candidates are fetched
on the symbolic and embedding signals alone (ARCHITECTURE "The model drafts, deterministic code
writes").

### Event-log rotation.
`mempro init` creates `logs/archive/` (`internal/memops/fileadapter/internal/store/init.go`)
and startup recovery leaves it alone (`internal/memops/fileadapter/internal/recovery/logs.go`), but nothing rotates logs
into it. Intended layout: monthly gzipped tarballs of logs older than 90 days
(`logs/archive/YYYY-MM.tar.gz`), which would be the store's only non-text file and needs a
storage class.

### Cross-project recall.
Not built: the other-projects slot carries each project's digest,
but no recall path scans it, and a cross-project fetch or engagement is declined
(`internal/turn/lru.go` `crossProjectDecline`; SPEC §3.1, §3.2), though SPEC §2.6.1 names
`recall.cross-project-threshold`. Intended design: the digests scanned each turn
by the automatic-fetch path, at a higher threshold.

### No production trigger for consolidation.
`MemoryOps.Consolidate` runs only from the
turn-repository loose-object check (`internal/memops/fileadapter/fileadapter_recovery.go`) and
the scenario harness's day-off step, and `measure.RebuildTrees` only from that step
(`internal/scenarios/harness_run.go`), so outside the simulation no summary tree is built and
intra-thread recall always takes the flat scan (SPEC §3.4 *Long threads*).

### Deterministic-only memory.
Replace the memory-side model judgments — the summarizer,
the clusterer, recall's model-judgment signal and the vetting reviewer (SPEC §8.2.1) — with
deterministic code, so the memory service needs no model's services at all.

### Archive recall.
Match `archive/index.jsonl` anchors and fetch on restore so a
cold-storage thread resurfaces through the same automatic mechanism as a live one. The index
already carries `anchors` and `spine_summary`: additive, no schema change. (SPEC §3.8.4.)

### Synthesis-attribution residual.
When a thread synthesizes a prior thread's idea by
paraphrase with no recall hit, `derived_from` is left empty. Attributing it is a fuzzy judgment
reserved for an LLM-inference or human-declaration path; an open decision. (SPEC §2.7.3.)

### Git tags for project open/close lifecycle navigation.
Thread and project
*created*/*retired*/*archived* tags ship; *opened*/*closed*/*switched* are deferred because their
semantics are ambiguous (a project is never explicitly closed; open/switch overlap, and under
opencode the project follows the session directory). Resolve the vocabulary first. (SPEC §4.5.8.)

### Prompt/response timestamp index.
A metadata index of when each prompt was sent and each
response received, kept out-of-band and never injected into model context. The §2.8 event log
carries clock stamps; this is for efficient temporal queries. (SPEC §2.8.)

### Inter-agent data-sharing security.
Deterministic containment for sharing mempro's
memory with a client's agent system under NDA-class restrictions. Principle: exclusion, not
redaction; secret bytes never enter the model's context. Sketch: (1) prepare a redacted base
dataset offline (allow-list, default-deny hides existence); (2) rebuild all derived structures
(embedding index, `derived_from` edges, digests) from the clean set only; (3) `chown` the tree to
an unprivileged guest OS user; (4) run the liaison under OS-level containment, failing closed.
Reuses the rebuild-on-open primitive. Irreducible limit: prose cross-references inside allowed
content need human verification at prep time.

### Synonym cluster resolution, if empirical pressure appears.

### Phrasal-concept symbol extraction.

---

## Far-horizon

### Derived index if scale forces it.
bbolt first (a read-heavy, pure-Go B+ tree); SQLite
only if queries become SQL-shaped; Pebble (write-optimized) and LMDB (CGo) rejected. Trigger:
simulation data showing storage I/O dominates the sim's wall-clock per simulated month, most
plausibly in long inference- or embedding-in-loop runs; not a planned upgrade. The index sits
beside the authoritative text files, which stay authoritative, behind the `MemoryOps` port, and
is rebuilt by `MemoryOps.RegenerateDerivedState` and drift-checked like any derived file.

### Transient-data event-log compaction and class-aware tool-output budget.
Compaction of the
event log's transient data, and a budget on tool output that differs by data class. Builds on A7,
which sets per-slot budgets and the whole-request bound but does not classify tool output by
class. (SPEC §3.0, §3.1.)

### Encrypted at-rest storage (back of mind).

### Configuration migration on system upgrade, covering `~/.config/mempro/` and the installed plugin.

### Multi-user (v2.0; locked, not under active consideration).

### Weight-baked instinct from outcome history.
Once local fine-tuning is mature and stable,
the memory store's *outcome record*, not its content, becomes a training signal for a personal
alignment adapter. The memory store stays recall; weights become instinct. Baking memories by tuning on
raw memory store content is a bad trade (it displaces pretrained factual capacity for narrow recall
the memory store already holds verifiably); instead train on the shape of what worked and failed
(decision durability, estimate calibration, code-survival durability, user-correction patterns)
by preference-pair learning (DPO/IPO-style) over `(situation, approach_taken, observed_outcome)`
triples, producing a small low-rank LoRA on later layers. Constraints: the memory store remains
source of truth; each training pass is gated, reviewed and reversible (pre-tuned model
preserved, LoRA tagged with its memory store snapshot hash, eval-gated promotion, rollback on
failed evals); memory store items used in a pass get a `consolidated_at:` annotation so nothing
bakes twice. Depends on mature local fine-tuning, outcome-labeled memory store content at scale and a
tested eval methodology.

### Memory consolidation.
Full design capture is kept here;
`ARCHITECTURE.md` keeps a short now-stub covering what is built (`MemoryOps.Consolidate` git
gc/repack, SPEC §3.11; `measure.RebuildTrees`) plus the interface fact SPEC §3.10.8 needs.

mempro's memory layering is deliberately analogous to organic memory: working short-term (the
live working set), consolidated long-term (thread registry and thread bodies, mostly read), archival cold
storage (off the thread registry, rarely touched), and a metadata layer for operating on active context fast.
Under sustained use this organization fragments — threads close out of order, the thread registry accretes,
derived structures and archival boundaries drift from ideal packing. In-turn maintenance keeps the
memory store *correct* but not *orderly*.

The remedy is an offline **consolidation cycle**. During idle time (the day off, or any unused
window) the runtime runs reorganization it cannot afford mid-turn: re-packing fragmented
structures, compacting the thread registry, advancing archival (beyond the git gc/repack and summary-tree
rebuild already wired), and making the final keep/toss calls on data the faster in-turn
transient-data lifecycle (§3.0) left questionable — the SPEC §3.10.8 content-retention precision
layer. It is also where batch content review of career memory (B10) runs. Concurrent sessions
(B5) create exactly the tangle this pass would clear. The day-off is already a real idle window
in the acceptance workload model, and closing (§3.5) and archival (§3.8) are the mechanisms a
consolidation pass would tidy.

---

## Parked plans

### Parked plans in ROADMAP_DESIGNS
`ROADMAP_DESIGNS/` holds designs not under way. Those that still apply:

- `OPENCODE_SERVER_REPLACEMENT.md` — the fallback if the plugin route cannot give the memory system
  the control it needs (ARCHITECTURE "Plugin route").
- `code-mode-support.md` — applies only to that fallback.
- `within-thread-interleaving.md` — design for within-thread topic interleaving in the sim
  workload; not implemented (SPEC §9.1 "Workload interleaving").
- `folio-deferred-shrink.md` — unbind writes loose copies without fsync and drops the duplicate
  excerpt-bundle entries only once the copies are sealed in a day-commit; follows the excerpt-bundle plan.
  Open: whether a power-loss-torn loose copy is accepted as a residual or readers fall back to the
  excerpt bundle.
