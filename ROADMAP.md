# ROADMAP – mempro

Future intent only. Not part of the contract doc set; not handed to coding dispatches.
A finished item leaves nothing. Do not mark it as done and let it persist. Just remove it.

## Maintenance

### Installation path needed
mempro needs to be installable via a conventional, expected opencode "front door"
Whether that is self-installing or some other mechanism, TBD.

### Spawned-process rules leave CONVENTIONS once the coder definitions carry them.
CONVENTIONS "Spawned processes: verified dead" holds rules that name nothing of mempro's; devpro
has change request `CR_CODER_AGENT_PROCESS_SPAWN_RULE.md` to carry them in its coder agent
definitions. Delete the leaf and its contents lines once every installed coder definition that
carries "Nothing you start outlives your work" also carries the PID-kill, kill-verification and cleanup-stderr rules, and go-coder
the in-process-contention rule. First check, which prints `0` once they do:
`command grep -l -F 'Nothing you start outlives' .claude/skills/devpro/agents/*.md | command xargs command grep -L -F 'jobs -p' | command wc -l`.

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
CONVENTIONS "Document conventions" defines the ARCHITECTURE "Not built" marker. These ARCHITECTURE
statements are in neither of its forms; bring each to one.

- "Career memory": "Cross-project recall … is not built (recall path 3)".
- "Concurrent sessions": the opening "Not built.".
- "Many projects, one career": "Cross-project recall is not built (recall path 3)".
- "Memory vetting": "Not built; outcomes and open items: SPEC §1.8.".
- "Thread lifecycle": fallback dissection "is not built (see "Fallback dissection")".
- "The model drafts, deterministic code writes": the table's "Not built." rows for the clusterer's
  grouping and memory-vetting review, its lifetime-tag row "Not built (the keep/toss stage is
  deferred)", and "Memory vetting"'s write path, "which is not built".
- "Integration shape": "(not built: the instructions and tool-definition slots, ROADMAP A6, A7)";
  a second session's call "(not built: concurrent sessions, see "Concurrent sessions")".
- "Memory consolidation": "is not built (ROADMAP Far-horizon, "Memory consolidation")".
- "Start order and resume": "not built for opencode's managed background server, ROADMAP A8";
  "Not built (ROADMAP A8)." closing with a period; "is not built (ROADMAP A8)" on the retraction
  record.

## Pending decisions
SPEC and ARCHITECTURE tag clauses that wait on a decision with `Open: Un`. Once a decision is made,
the tagged clauses get a follow-up pass. Each entry states when it must be decided.

### U3 The in-band topic tag
SPEC's question: whether the in-band topic tag stays in the response, which needs a stream
abort-and-re-issue for the §5.5 fetch and the plugin stripping the tag from the text opencode
stores and shows, or goes, as **A13** proposes, with the model setting thread boundaries through
memory tools. If it goes: whether the model still contributes per-turn anchors (`source = model`)
through a tool, or not at all; and whether a recall tool the model calls replaces the §5.5 fetch
trigger. Tagged at SPEC §3.0.1, §3.1, §3.3, §5.1, §5.5, §9.1. **Decide in A13.**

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
specificity-weighted overlap — query-side containment weighted by symbol rarity (the symbol
index gives each symbol's thread count; `memops.IsHighSpecificity` exists) — with thresholds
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
A recovery turn on a `compose`
call with no preceding prompt; re-ingest at the plugin's first `connect` of a service run,
from the stored turns the plugin reports in it (SPEC §1.6, §1.9; ARCHITECTURE "Service
protocol" defines no field for them yet); start order (service listening
before opencode, managed background server included); opencode's data home outside
`~/.mempro/`; restart persistence per **U9**. Add a record that
distinguishes a retraction rollback from a crash rollback, so re-ingest takes in
crash rollbacks and never a retracted turn (SPEC §4.3.3, "The retraction rule"). (`OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §§4–5; SPEC §1.6,
§4.5.8.)

### A9. Plugin failure policy.
Spike what opencode does when the `context` hook throws or the
service refuses, then decide **U7** and adjust the plugin's fail-open interim. (ARCHITECTURE "Plugin
route"; `OPENCODE_RESEARCH/OPENCODE_RESUME_PROBE.md` §6.)

### A11. Re-measure memory-side cost with opencode in the loop.
Measure per-turn memory-side cost with opencode in the loop, worth running when it can show
memory-side cost under real inference that a mock run cannot. (`OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md` §§4, 11; SPEC §3.11, §9.1.)

### A11b. Whole-thread reads grow with thread length.
`LoadThread` (`internal/memops/sqliteadapter/threads.go`) reads every excerpt in a thread's assembly
window, up to `memops.ThreadTurnWindow` (512) turns, with no byte budget (`memops.ThreadBody` called
with 0), so its per-turn CPU rises with sim-day. Its callers in a mock run are
`turn.fetchThroughChain` and `turn.draftClosure`. (SPEC §9.1.)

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

### A13. Memory tools, not a topic tag: thread switching, kept text and notes.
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
model dependency, and no in-text markup is parsed.

The set-aside call is the model's to make, and carries a label; the text the model keeps from the
set-aside work, at the length it judges right, an empty text dropping the set-aside content; and,
optionally, a note to keep for future work. What is kept
and how much is the model's judgment: no category list, decision table or prescriptive rule governs
it. The memory skill gives guidelines through illustrative cases, not an exhaustive list: ephemeral
tool output is dropped; an expected outcome becomes a one-line precis; a surprising outcome keeps
its detail, what was expected and what happened; a natural pattern that caused a problem becomes a
note on avoiding a repeat; a consequence the user names as bad becomes a rule.

Notes are one kind in storage: THESIS "Three kinds of memory" is not stored as a category. Each note
carries a one-sentence statement of where it applies, and that statement is embedded. The scope it
states is a category of project, never one project, the source project falling within its
category; a behavior note applies to everything. Each project carries a one-sentence description,
embedded: the model drafts it when it first sees the project, the user can correct it, and every
revision is re-embedded. A project's stable context holds, ranked within the slot budget (A7), the
notes that apply to everything and the notes whose applicability embedding is close enough to the
project's description embedding, the bar calibrated as recall's cosine bars are (SPEC §3.4): Go
lessons reach a Go project's stable context, multiplayer-game-server lessons a game server's.
Applicability never restricts search: recall searches every note. A project has one description
sentence; it gets more only if measurement shows a blended project, such as a Go game server,
missing notes it should get.

Every note bound for stable context takes SPEC §1.8's reviewed write path, whatever kind of memory
it is: delivery decides, not kind. The reviewer is a model applying the §1.8 rubric, with no human
in the loop by default; the user inspects, corrects or removes notes through the CLI at any time,
and manual acceptance stays available as a policy. A consequence the user names is enough to
propose a behavior note; §1.8's rule that a behavior change comes only from patterns aggregated
across projects holds for lessons the model infers.

The review, and any other small judgment mempro needs, is a side question to the session's own
model through the host, not a request to a second, smaller model. Under local inference two models
often cannot both stay loaded, and unloading the main model to load a small one costs more than
the small one saves.

The kept text replaces the closing-summary prompt (SPEC §5.2) and provisional transient
classification at delta time (SPEC §3.10.1). The other separate judgment prompts — fallback
clustering, recognition context and the system-injected mid-turn fetch (SPEC §5.3–§5.5) — are
retired in favour of the same skill; how each judgment is served instead is the design's to
settle. With no per-family prompts left, ARCHITECTURE "Model-family as platform" is
removed; its "Token ceiling and model context window" leaf, which consumes the limits
opencode reports, moves to a parent the design names. The topic tag's thread list, unknown-thread-id
resolution, the missing-tag fallback, the tag-triggered §5.5 fetch and the tag-fidelity measures go;
the sim generator drives sessions and tool calls instead of tags. Text that still describes tag
behavior is revised with it: U9's unknown-thread-id owner fallback, U15's step whose tag binds,
U16's fetch by the tag naming a thread, U17's thread marked finished by the tag. Threads created
through opencode carry no `derived_from` lineage (`OPENCODE_RESEARCH/OPENCODE_PROBE_RESULTS.md`
§11); re-check it once tags are gone. (THESIS "Three kinds of memory"; SPEC §1.1, §1.8, §2.5.1,
§3.0.4, §3.2, §3.3, §3.5, §3.10.1, §5.1–§5.5, §9.1.)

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
rubric; a single write path for every note bound for stable context, whatever its kind of memory
(A13), with provenance on every outcome; a user-configurable acceptance policy that never blocks a
turn, defaulting to the model's review with no human in the loop; periodic re-review of standing
notes. Open within it: the rubric's content, which model reviews (through opencode, SPEC §8.2.1),
the re-review cadence. (SPEC §1.8; ARCHITECTURE "Memory vetting".)

### B11. Feedback directive tuning aggregation.
The cross-project digest, fallback dissection and
feedback directive tuning (the old "Phase 5"): tuning proposes notes into A13's note store, through
the B10 review path; a behavior note it infers comes only from patterns aggregated across projects.
Open within it: whether a role in the work also scopes a note, and how the active role is
determined (B7's per-agent directives are a candidate). (SPEC §1.8; THESIS "Three kinds of
memory"; ARCHITECTURE "Personalization through feedback directive tuning".)

### B11a. Fallback dissection.
Intended design: it fires when budget pressure
exceeds `dissect.pressure-threshold` and normal closing is not keeping up; the clusterer groups
the oldest poorly threaded content into related clusters; each cluster becomes a thread
record and registry record shaped like a normally closed thread and closes through the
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
`cmd/init.go`, `Init` (`internal/memops/sqliteadapter/sqliteadapter.go`) and the init tests.

### B14. Rune-safe truncation of thread descriptions and summaries.
`descriptionFromNewThread`
and `summarizeForNewThread` (`internal/turn/excerpt.go`) cut with `s[:maxLen-3]`, a byte index, so
multi-byte text can be split mid-rune; the invalid bytes reach the thread registry record, whose
JSON encoding (`internal/memops/sqliteadapter/sqliteadapter.go` `encode`) silently substitutes
U+FFFD. Cut at a rune boundary, as SPEC §3.1 requires for layer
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
§8.2.1); every model judgment it needs — fallback clustering, recall's model-judgment signal — is
requested through opencode (A13's kept text replaces the closing summary). The host-request channel
from the service through the plugin to opencode and back exists and carries embeddings, but has no
text-generation request kind, so nothing that needs a judgment runs under opencode. Add a
text-generation request kind to the channel (the plugin context of the
release the host side follows offers `experimental.generate.text`,
`../opencode/packages/plugin/src/effect/plugin.ts`; its top-level `generate` is
deprecated) and route the judgments over it. Recall's
model-judgment signal is built under "Recall's model-judgment signal is not built" and uses this
path; "Deterministic-only memory" would remove the need for it. (SPEC §5.3, §8.2.1.)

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
plugin call takes. Candidate: embed the query off the critical path
and compose with a vector one step behind, which may need SPEC §3.4 wording. With chat and
embedding on separate hosts, 14 of 43 query embeds still failed at the 2-second bound (the rest took
305-1120 ms), nine of them in one 50-second span, with no index batch running; the cause is not yet
known. (SPEC §3.4; ARCHITECTURE "Model access and inference telemetry".)

### B22. Turn close and the day rollover run inside the next prompt's hook RPC.
Closing the previous turn (its commit and the working-set save) and the day rollover
run inside the next prompt's hook call, under the service lock and within the plugin's 10-second
per-RPC timeout; a slow one fails the plugin open for that prompt. Move the save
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

### B26. No commit point is reached after a project is created.
SPEC §3.11 requires a commit point after a project is created; the memory service reaches none then.
(ARCHITECTURE "SQLite backend".)

---

## Near-term

Concrete, mostly single-package items; independent of the sequence above unless noted.

### The capture relay falls through to IPv6 upstream addresses.
`tools/test/capture_relay.py` opens a new upstream connection per request through
`http.client.HTTPConnection`, which resolves the upstream host each time and tries every returned
address, IPv6 first. The LAN inference endpoints accept only IPv4, so when a lookup of the
`.local` name returns no usable IPv4 address the relay fails with `No route to host` and every
chat request in that window returns 502, stalling a live session's turn. The relay resolves the
upstream for IPv4 only, retries a lookup that returns no IPv4 address a few times within a couple
of seconds, and then fails with a message naming the missing IPv4 address; it never falls through
to IPv6. `tools/test/test_capture_relay.py` pins it with a resolver that returns only IPv6. Until
then, a live session sets `MEMPRO_LIVE_URL` to the endpoint's IPv4 address.

### The capture relay does not record embedding traffic.
A live session's staged opencode sends embedding requests straight to the embedding endpoint, so a
recall miss or a slow query embed shows only mempro's own log lines, not the exact input the
endpoint received or how long the endpoint took. The relay process gains a second listener: chat
stays on its port and forwards to the chat endpoint, embeddings get their own port and forward to
the embedding endpoint, and the staged opencode configuration points each provider's `baseURL` at
its port. Both write to the one `capture/` directory under one sequence, each record naming its
upstream. Embedding requests are recorded in full; responses are recorded as status, input count,
vector dimension, token usage and timing, with an optional short hash per vector instead of the
vectors. Taken up after "The capture relay falls through to IPv6 upstream addresses.", which
changes the same file.

### The embedding query-instruction file is not validated.
`internal/prompt/embedding-query-instructions.json` is read without checking its entries: an entry
whose `match` is missing or misspelled reads as empty and matches every model, and a `match` with
an uppercase letter matches none, both silently. Its two entries repeat one prefix, and
`tools/test/embed_corpus.py` reimplements the Go matching rule with nothing checking that the two
agree. Parsing rejects unknown fields and empty or uppercase `match` and empty `prefix`; `match`
takes a list, so one prefix is written once; a test runs both readers over the file's entries.

### Recall's cosine bars are not per-model calibration data.
The embedding floor and the auto-fetch and clearly-related bars are constants in
`internal/recall/scoring` and `internal/turn`, calibrated for one model, so an in-loop simulation on
a smaller, faster embedding model runs against bars that are not its own. The bars become
calibration data keyed by embedding model, in the form of the query-instruction file, written from
`just recall-corpus-test`'s metrics, with the calibration figures kept there rather than in code
comments.

### The query-embed latency verb misclasses and never refuses.
`just session-query-embed-latency` (`tools/test/staged_session.py`) classes each
`recall.query-embed` line by the instant it finished, so an embed slowed by an overlapping chat
exchange that ends after it counts as outside chat. With no chat captures or no
`recall.query-embed` lines it still exits 0 and writes a result. It classes by the span
`[finish - ms, finish]`, and exits 2 when the stage holds nothing to measure.

### Live-run recipe defaults.
`just recall-embed-data` does not pass `--model`, so `MEMPRO_LIVE_EMBEDDING_MODEL` is ignored there
and the model name lives in the justfile and in `tools/test/embed_corpus.py`. `just
recall-corpus-test`'s `-run 'Corpus|Embed'` over `./internal/scenarios/...` also selects sim tests,
under Go's 10-minute default timeout. `LIVE_CHAT_MODEL` defaults to empty, so a live run that needs
chat fails late rather than at start.

### `stage-tmux-down` relies on SIGHUP alone.
The recipe ends a stage's tmux server and waits, so a pane process that ignores SIGHUP or runs in
its own session survives and the recipe fails, leaving the user to kill it. It sends TERM to the
pids it collected after ending the server. Separately, `STAGE_ROOT` is the directory beside the
checkout: a worktree nested inside the repository stages inside it, and sibling worktrees share one
stage root.

### Storage cost has no benchmark or regression check.
No benchmark exercises the `memops` port, so a rise in storage cost under SQLite goes unseen. Add
storage-neutral benchmarks to `internal/memops/memopstest`, written once against the port and run
by the adapter package (`internal/memops/sqliteadapter`) through a one-line `Benchmark…` wrapper, as the contract suite is
(`memopstest.Run`): `ProposeRecall` across a sweep of live-thread counts, a turn commit, and a day
rollover. `just bench ./internal/memops/sqliteadapter` runs them. Detecting degradation also needs a committed
baseline and a compare step (`benchstat`, a development-only Go tool; CONVENTIONS
"Dependencies"), run when a change could move storage cost. Taken up when performance needs
guarding: when the sim runs start slowing development, or ahead of a public alpha or beta.

### `Verify` re-hashes every archived thread.
`MemoryOps.Verify` checks each archive entry's bytes against its recorded hash (SPEC §4.1), so its
cost grows with the archive. Add a depth
option, a quick structural pass by default and the archive re-hash on request, when
`mempro verify` becomes slow in use or when `Verify` joins a per-start or per-day path.

### Recall does not match on images.
Recall matches text only, so an image the user shows ("does this graph ring a bell") recalls
nothing. The live embedding model, Qwen3-VL-Embedding-8B, embeds text and images in one space.
Image recall needs image parts captured from opencode messages, an embed route through the host
that carries images, and an image used as the query against all stored vectors. Open: whether the
store keeps an image's bytes, or a reference to it plus its vector. (SPEC §3.4; ARCHITECTURE
"Recall paths (four, ordered by cost)".)

### Project metadata's `thread_count` is never written.
`memops.ProjectMeta.ThreadCount` is
decoded and `mempro verify` checks it is non-negative (`internal/verify/records.go`), but no
code assigns it, so every project reads 0; the live count is the project digest's
(`internal/index/digests.go`).

### Tag-less conversational turns are not kept.
`internal/turn/engage.go` returns before
writing any excerpt for a turn with no topic tag and no file edits, so its prompt and response
are unfindable, against SPEC §3.4's completeness invariant. A13's routing gives
every turn an owner: the session's current thread, or for a session's first turn the thread it
returned to or a new one.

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
Comments in `internal/memops`, `internal/clock` and `internal/scenarios/sim` still say six-month; the
acceptance gate is 120 days. Sweep each file when next touched. (SPEC §9.1.)

### `last_active` is never refreshed.
Project metadata's `last_active` (ARCHITECTURE "Project
metadata": updated on any engagement) has no writer, so the other-projects slot's
most-recently-active order (`internal/workset/workset.go`, SPEC §3.1) is the creation order.

### Intra-thread recall finds but does not deliver.
An intra-thread match is logged as a
match-fire and not fetched: nothing puts a thread's earlier excerpts into the composed request
(SPEC §3.4 in-context exclusion; `internal/turn/recall.go`).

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
Nothing rotates the day logs (`logs/YYYY-MM-DD.log`), and nothing creates `logs/archive/`, which
startup's torn-line healing already skips as the rotated-log location (`internal/eventlog/heal.go`
`HealTails`). Intended layout: monthly gzipped tarballs of logs older than 90 days
(`logs/archive/YYYY-MM.tar.gz`).

### Cross-project recall.
Not built: the other-projects slot carries each project's digest,
but no recall path scans it, and a cross-project fetch or engagement is declined
(`internal/turn/lru.go` `crossProjectDecline`; SPEC §3.1, §3.2), though SPEC §2.6.1 names
`recall.cross-project-threshold`. Intended design: the digests scanned each turn
by the automatic-fetch path, at a higher threshold.

### No production trigger for consolidation.
`MemoryOps.Consolidate` (a WAL checkpoint) and
`measure.RebuildTrees` run only from the scenario harness's day-off step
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

### Life events for project open, close and switch.
The day rollover records thread and project *created*/*retired*/*archived* life events
(`internal/eventlog/lifecycle.go`; SPEC §2.1); *opened*/*closed*/*switched* are deferred because their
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

### Transient-data event-log recycling and class-aware tool-output budget.
Recycling the space the
event log's transient data holds, and a budget on tool output that differs by data class. Builds on A7,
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
`ARCHITECTURE.md` keeps a short now-stub covering what is built (`MemoryOps.Consolidate`'s WAL
checkpoint, SPEC §3.11; `measure.RebuildTrees`) plus the interface fact SPEC §3.10.8 needs.

mempro's memory layering is deliberately analogous to organic memory: working short-term (the
live working set), consolidated long-term (thread registry and thread bodies, mostly read), archival cold
storage (off the thread registry, rarely touched), and a metadata layer for operating on active context fast.
Under sustained use this organization fragments — threads close out of order, the thread registry accretes,
derived structures and archival boundaries drift from ideal packing. In-turn maintenance keeps the
memory store *correct* but not *orderly*.

The remedy is an offline **consolidation cycle**. During idle time (the day off, or any unused
window) the runtime runs reorganization it cannot afford mid-turn: re-packing fragmented
structures (the thread registry included), advancing archival (beyond the WAL checkpoint and summary-tree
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

- `within-thread-interleaving.md` — design for within-thread topic interleaving in the sim
  workload; not implemented (SPEC §9.1 "Workload interleaving").
