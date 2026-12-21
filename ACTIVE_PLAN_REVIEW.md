# Periodic review: findings since the host-boundary and SQLite restructure

Subject: the change from `4c588aa^` (`315545b`) to `55c84bd`. Panel: R1–R13 of `ACTIVE_PLAN.md`. Each
entry is one defect, naming every seat that reported it by the seat's own finding label. Severity is
the highest any seat gave it (Critical / Warning / Note, by when the cost lands). Fault kinds for
document findings follow `references/project-documents.md` *Full review*: 1 vocabulary, 2 novelty,
3 contradiction, 4 undefined term or requirement sent elsewhere, 5 mechanism in the wrong document,
6 a piece past its "is not". "Verified" marks a claim the session re-checked against the code at
`55c84bd`; the rest are the seats' readings, each resting on the file:line given.

Counts as reported: R1 2C/9W/4N, R2 0/11/6, R3 0/3/7, R4 0/3/5, R5 0/8/9, R6 0/4/8, R7 3/4/3,
R8 0/7/6, R9 0/3/3, R10 0/5/3, R11 1/6/2, R12 0/8/4, R13 0/2/5 — 144 seat findings (6 Critical,
73 Warning, 65 Note), merged below into the entries of groups A–P. Entry IDs are not contiguous.

## Settled during the review

- **S1 "compaction".** The user's ruling: "we should never be using the word compaction to mean any
  process in our memory system." The word's one remaining sense is the host's (opencode's) transcript
  compaction that mempro replaces. Applies wherever the word names a mempro process (PR-28, PR-50).

## Decisions for the user

Each is one line; the entry holds the readings.

1. PR-03: on a failed record check at day rollover, refuse to open (SPEC §4.5.8 (5) as written) or
   recover to a working service?
2. PR-08: record life events of folded gap days, or restore SPEC's stated limit?
3. PR-11: is `spine.entry-max-chars` read from `defaults.md` (document admits it) or compiled in?
4. PR-15: the topic tag in opencode's stored transcript — strip it on the host side now, or state the
   outcome conditionally on U3; and which question does U3 hold (SPEC's, or ROADMAP's narrower one)?
5. PR-16: THESIS "Working with the model" last sentence — cut the figure, or is "tools" a decision on
   U3?
6. PR-20: does the checkpoint gate run the plugin and Python suites (`test` depends on them), or does
   CONVENTIONS name them per changed tree?
7. PR-24: is the SQLite file format a consumer interface SPEC promises, or ARCHITECTURE's mechanism?
8. PR-26: SPEC §1.8 "reversibility through permanent history" — drop it, or mark a revert path
   "Not built"?
9. PR-27: check permanent history at open, or narrow SPEC §4.5.8 (7)'s "corrupt"?
10. PR-28: is "the file shrinks" a requirement, or is "freed space is reused" the outcome?
11. PR-31: turn boundaries — SPEC §1.9 names the request's message list as crossing the boundary
    (with host guarantees), or the plugin sends explicit turn calls?
12. PR-33: THESIS rows — name the host side's further jobs (database cleanup, installer, release
    check), `mempro serve`, and host-neutrality; or move SPEC instead?
13. PR-34: THESIS "Why" — keep (with a carve-out for deliberate discard) or move to README?
14. PR-45: CONVENTIONS metrics rule — give `serve` a metrics sink, or restate the rule as its outcome?
15. PR-48: where a late dependency vetting record goes.

---

## A. The memory service's trust boundary

### PR-01 The service answers any local caller, browser pages included — Critical

- **Seats:** R1-C1. Adjacent: R7 (seen, `sourceDelta` reads the workspace).
- **Where:** `internal/memservice/calls.go:63-104` (`callEndpoint`) decodes any POST body as JSON
  with no `Content-Type`, `Host` or credential check; `cmd/serve.go:51` listens on TCP;
  `internal/memservice/service.go:39-51` constrains only the listen address;
  `service.go:530-541` (`sourceDelta`) reads any path a `tool` call names; `service.go:445-447`
  creates a project for any `directory`. Verified: the decode path and the TCP listen.
- **Effect:** a web page can post `text/plain` (no preflight) and write turns into memory; through
  DNS rebinding it can read `compose` answers, including file content it caused the service to read.
  ARCHITECTURE "Automatic vs model-controlled" says the service never reads the user's workspace.
- **Direction:** refuse a non-matching `Host`, require `application/json`, bound `sourceDelta` to the
  session directory; SPEC §8.2.3 (or §1.9) states "the memory service answers only its plugin".

## B. Single writer and the day rollover

### PR-02 No single-process lock; CLI verbs and a second `serve` run crash recovery on a live turn — Critical

- **Seats:** R7-C1, R1-W4, R7-W4.
- **Where:** every verb but `version`, `thread show`, `store days`, `store dump` opens through
  `reconciledOpsWith` (`cmd/main.go:192`) → `Adapter.Reconcile`
  (`internal/memops/sqliteadapter/turn.go:191`, journal handling `:216-243`); `cmd/serve.go:47`
  reconciles before `net.Listen`; `cmd/verify.go:21`, `cmd/archive.go:31`, `cmd/index.go:53` promise
  "never writes". No lock exists (verified: no file lock or single-process guard under `cmd/`,
  `internal/`). `archive recover` and `index rebuild` write before the pending seal, so their rows
  seal into the previous day (`seal.go:132-141`).
- **Effect:** `mempro verify` mid-turn moves the live journal to `recovery/`, truncates it, logs a
  rollback for a turn that later commits, then writes derived tables or times out on SQLite's lock.
  A second `serve` is a second writer. THESIS: "A single-writer local process".
- **Direction:** read verbs open read-only; `serve` holds a store lock for its run and writing verbs
  refuse while it is held; writing verbs run the day rollover after Reconcile. ARCHITECTURE
  "SQLite backend" *Connection and reads* and Module map `cmd/` row name the lock.

### PR-03 A failed record check at day rollover silently stops all memory capture — Critical

- **Seats:** R1-C2, R8-W3, R7 (seen).
- **Where:** `seal.go:211-213, 224-237` (`refuseUnsoundRecords`); `internal/verify/records.go:67-69`
  rejects anchors outside 3–50 characters while extraction admits up to 64; the rollover runs only in
  `BeginTurn` (`internal/turn/phases.go:84-87`); refusal is logged only as
  `session.uncaptured-request … turn-not-opened` (`service.go:480-490`). A closing summary has no
  length check (`internal/turn/closure.go:276`), unreachable under `serve` until B16.
- **Effect:** from the first turn of a new day every turn is refused, re-running the whole seal each
  time, while opencode carries on; the user sees nothing. SPEC §4.5.8 orders the rollover before
  service-run load and says "refuses to open"; the code does neither.
- **Direction:** bound anchors and summaries where written (the two ROADMAP Near-term tickets, whose
  text must state this consequence); run the rollover at `serve` open. **Decision 1.**
- **Document:** ARCHITECTURE "The model drafts, deterministic code writes" closing-summary row names
  a "history-repository write" (fault 1) and understates the effect (fault 3).

### PR-04 `MaybeDayBarrier` never runs at service-run open — Warning

- **Seats:** R7 (seen), R1-C2 (evidence).
- **Where:** sole production caller `internal/turn/phases.go:84`; SPEC §4.5.8 (5) "at the first
  service-run open or turn of a new day". Fault 3. Fixed with PR-03's direction.

## C. Permanent history and life events

### PR-05 Life events are sourced from event-log lines written before the turn commits — Critical

- **Seats:** R7-C3, R1-W6.
- **Where:** `engage.go:748, 762` (`thread.created` logged inside the open turn), `closure.go:305`
  (`retire.complete`); `eventlog.LifecycleEvents` (`internal/eventlog/lifecycle.go:30-61`) parses
  free-form lines; `seal.go:199-210` inserts into insert-only `lifecycle_events` with
  `INSERT OR IGNORE` on `(kind, id, event)` (`schema.sql:318-325`). ARCHITECTURE says "a line
  survives a turn rollback".
- **Effect:** a crash or failed commit leaves a false created/retired row in permanent history; a
  reused id keeps the phantom's timestamp; renaming an event silently stops recording; the seal's
  own `archive.archived` lines are written after its commit and can be lost.
- **Direction:** derive life events from committed store state inside the seal transaction.
  ARCHITECTURE *Day rollover* step 5 changes (fault 3, against THESIS "Durability" and "Event log"
  rows).

### PR-06 A thread created by a mixed tag never gets a "created" life event — Critical

- **Seats:** R7-C2.
- **Where:** `internal/turn/engage.go:760` logs `created-meta-only`; `lifecycle.go:41` maps only
  `thread.created`. Verified. SPEC §2.1: `store days` shows thread creation. The contract suite tests
  only `thread.created`. Resolved by PR-05's direction, or by mapping the second line.

### PR-07 Thread ids are reused once the highest-numbered thread is archived — Warning

- **Seats:** R1-W5, R7-C3 (consequence).
- **Where:** `sqliteadapter/threads.go:295-301` (`NextThreadID` = max over the live registry + 1);
  archival deletes current rows; `RecoverThread` then refuses the original (`seal.go:660-662`) and
  re-archiving hits `archive_entries.thr_id PRIMARY KEY` (`schema.sql:65`), failing the seal (PR-03).
  Reachable in the in-process simulation now; under `serve` after B16.
- **Direction:** a stored high-water serial, or the max over registry and archive together.

### PR-08 The seal drops life events dated on folded gap days — Warning

- **Seats:** R2-W2.
- **Where:** `seal.go:45` seals `today()-1`; `seal.go:201` reads logs from that day; `lifecycle.go:52`
  skips other days. SPEC §4.5.8 (5), §2.1, §4.1 promise them; the baseline's stated limit was
  dropped. Fault 3. **Decision 2.**

### PR-09 "Exactly one sealed day per day" contradicts folding — Warning

- **Seats:** R2-W11.
- **Where:** SPEC §4.5.8 (9) and ARCHITECTURE repeat it; SPEC §3.11 folds gap days; §2.1 "every
  completed day". Fault 3. Direction: "no day is sealed twice", "every sealed day".

### PR-10 SPEC §8.3 equates seal validation with the full `mempro verify` — Note

- **Seats:** R2-N4. The seal runs registry and project record checks only. Fault 3.

## D. Directive files and the seeded bodies

### PR-11 `spine.entry-max-chars` is read from `defaults.md`, which SPEC and ARCHITECTURE forbid — Warning

- **Seats:** R1-W1, R8-W2.
- **Where:** `internal/directive/entrymax.go:28-79`, called from `seal.go:225, 910`; SPEC §2.6.1 "No
  parameter is read from directive files"; ARCHITECTURE "No §2.6.1 parameter is served by the
  directive files". Fault 3. **Decision 3.**

### PR-12 The seeded `defaults.md` and `user.md` bodies are wrong and reach every composed request — Warning

- **Seats:** R1-W2, R5-04.
- **Where:** `internal/directive/seed.go:42-75, 78` — parameter values disagree with SPEC and
  `memops_types.go:374` (`E: 8` vs 12, `B: 50` vs 55), an extra key, missing thresholds; the body
  says overrides take effect and cites "spec §2.6", which the model cannot open. Bodies reach the
  directives slot of every request. SPEC §8.1 says only `defaults.md` is seeded; `seed.go` also
  writes `user.md` (R5, off-seat).
- **Direction:** seed `parameters: {}` and a body holding only what the model should act on;
  model-facing text gets prompt-engineer wording.

## E. What the model is told

### PR-13 The composed system part carries two identities, one past THESIS's "is not" — Warning

- **Seats:** R5-05.
- **Where:** `opencode-plugin/index.ts:311` (`assembleRequest`) joins opencode's "You are an AI agent
  … coding agent harness" with `internal/prompt/template.go:27` "You are mempro — a
  research-assistant runtime". THESIS: the plugin is not an agent runtime. Fault 6. Effect on
  behavior unmeasured (probe named in R5-05).
- **Direction:** a preamble that introduces the working set as the coding agent's memory and asserts
  no identity. Moves with PR-14.

### PR-14 The grader keys composed requests on the preamble's wording — Note

- **Seats:** R5-17. `tools/test/staged_session.py:42` `MEMPRO_PREAMBLE = "You are mempro"`, a second
  home for model-facing text. Direction: a marker the service owns.

### PR-15 The topic tag appears in what opencode stores and shows; SPEC states removal as both outcome and Open — Warning

- **Seats:** R2-W1, R5-02, R5-01.
- **Where:** SPEC §5.1.1 "The tag never appears in what opencode stores and shows" then "Open: U3 —
  whether the tag stays", citing §5.1 from inside §5.1; the composed prompt asks for the tag every
  request (`internal/turn/phases.go:189-195`, `template.go:138`); the plugin has no tag handling;
  no "Not built" marker (ARCHITECTURE `IngestModelResponse` row). SPEC/ARCHITECTURE "U3" ask whether
  the tag is kept; ROADMAP U3 now asks only about anchors, with A13 removing the tag. Fault 3.
- **Decision 4.**
- Observed, settled text: `TopicTagDirective` refers to "the spine (above)" but the spine follows it.

### PR-16 THESIS "tools shaped like its hands" contradicts SPEC read literally — Warning

- **Seats:** R6-4, R5-15.
- **Where:** THESIS "Working with the model"; SPEC §4 and §5.5 give the model no mempro tool;
  `index.ts:319` registers none. Commit `c01fec8`'s body states the literal claim the paragraph
  already makes. Fault 3 / 1. **Decision 5.**

## F. Embedding through the host and the opencode release

### PR-17 The plugin depends on an embed route opencode v2.6.6 does not have, and ARCHITECTURE no longer says so — Warning

- **Seats:** R9-1, R8-W1, R10-F1 (part), R12 (passed to R13).
- **Where:** `index.ts:571-572` calls `ctx.experimental.generate.embed`; `../opencode` at v2.6.6
  has no `embed` in `ExperimentalGenerateApi` (`packages/client/src/effect/api/api.ts:1654`);
  `tools/test/stage-integration-test.sh:14,64` requires a fork binary. ARCHITECTURE says mempro "runs
  under unmodified opencode" and the plugin is "written and tested against" v2.6.6; the caveat was
  deleted with no "Not built" marker (CONVENTIONS pre-production rule). README and ROADMAP A12a still
  record it. Runtime: `no-route`, symbolic-only recall. Fault 3.

### PR-18 Plugin tests use opencode v2.6.4 captures while ARCHITECTURE says tested against v2.6.6 — Note

- **Seats:** R9-4, R8 (seen), R13 (seen). Only commit `7793199` explains it. R11 found the pinned
  schema unchanged between the two releases.

### PR-19 Readiness bullet says the plugin attaches "once" the embed route exists, then that it attaches without it — Note

- **Seats:** R9-6. The code attaches immediately.

## G. Gates and checks

### PR-20 Neither gate runs the plugin's or the Python tests; nothing type-checks the plugin — Warning

- **Seats:** R1-W7, R8-W5, R10-F1, R11-F2, R12-W5, R12-W4.
- **Where:** `_test-body` (`justfile:207-219`) is Go only; `plugin-test` (`justfile:742-753`) and
  `py-test` (`justfile:698-699`) are standalone; no `tsc`, lint or format check for TypeScript; no
  shellcheck recipe though the script carries a directive; `py-test` runs whatever `python3` is on
  the path, not the 3.9 floor. CONVENTIONS "Two gates" dropped "Go" in this range, so it now reads as
  complete. R10 lists type errors no target catches (`index.ts:277-285`, the test context stand-in,
  `captured()` returning `any`). Fault 4. **Decision 6.**

## H. SPEC holding mechanism

### PR-24 SPEC names the storage engine, its shell and `.schema` — Warning

- **Seats:** R2-W6, R5-13.
- **Where:** SPEC §2.1 "in the **SQLite** backend", "`sqlite3` shell, whose `.schema` lists every
  table". SPEC Must-see: any implementation is valid. Fault 5. **Decision 7.**

### PR-25 `[store] backend` has one legal value and exists to refuse `"git"` — Warning

- **Seats:** R1-W3, R2-W6, R5-13, R6-11.
- **Where:** SPEC §8.2.2; `internal/memops/backend/backend.go:13-56`, `cmd/settings.go:58-73`,
  `cmd/store_backend_test.go`; `backend=sqlite` on every `store.*` line. Against THESIS "One embedded
  database", "Port abstraction policy" rule 2, CONVENTIONS "Pre-production: no transition
  scaffolding". Faults 5 and 6. Direction: remove the key from SPEC and the code that serves it. R5
  notes commit `342fb26` applied a design that kept the key; the user decides whether that stands.

### PR-26 SPEC §1.8 promises reversibility through permanent history; nothing reverses — Warning

- **Seats:** R2-W4. Fault 3. **Decision 8.**

### PR-27 Corrupt permanent history is refuse-to-open; nothing checks it at open — Warning

- **Seats:** R2-W5.
- **Where:** `turn.go:191-260` (`Reconcile`) reads no history table; `integrity_check` only in
  `Verify` (`seal.go:915`). Fault 3. **Decision 9.**

### PR-28 SPEC §3.11 "Compaction" is a mechanism; ARCHITECTURE says nothing needs compacting and marks it Not built — Warning

- **Seats:** R2-W9, R6-1, S1.
- **Where:** SPEC §3.11 "The store is compacted automatically as it grows", §3.8.2 "however the store
  is compacted"; ARCHITECTURE "Maintenance". Faults 5 and 1. S1 retires the word; the outcome is
  **Decision 10.**

### PR-29 Archival and rollover crash outcomes are written as write-ahead and roll-forward mechanism — Warning

- **Seats:** R2-W8.
- **Where:** SPEC §3.8.1 "recorded durably before any thread is removed", §4.5.8 (5) "completed
  forward"; ARCHITECTURE: one transaction, discarded and re-run. Faults 5 and 3. Direction: SPEC
  states the outcome (nothing committed lost; no half-archived thread; next open finishes).

### PR-30 SPEC "checkpoint" is a commit point the sole backend never needs — Note

- **Seats:** R2-N1, R1-N2.
- **Where:** SPEC §3.11; `sqliteadapter.Checkpoint` only logs `store.checkpoint`. Fault 5. Direction:
  SPEC states "a clean stop loses nothing"; `Checkpoint` leaves the port.

## I. The host boundary

### PR-31 The service infers turn boundaries from opencode behaviors SPEC does not name — Warning

- **Seats:** R13-F1.
- **Where:** `composeTranscript`, `closeAtNextTurn` (`internal/memservice/service.go`) rely on
  `session.execution.succeeded` firing per busy period, hooks preceding events, and stable replay ids.
  SPEC §1.9: boundaries cross in SPEC terms and the service depends on no opencode release. Fault 3.
  **Decision 11.**

### PR-32 SPEC §1.9's list of what crosses the boundary is incomplete; "mark" is undefined — Warning

- **Seats:** R2-W3, R2-W7, R5-06, R13-F3.
- **Where:** SPEC §1.9 "count of turns closed since the host last marked it" — "mark" defined nowhere,
  serving only the plugin's compaction cadence; the list omits the model's input and output limits,
  per-request token usage and `session-status`'s `turnMessageID`. The token ceiling and output
  reserve follow the model's limits (`service.go:433-466`), an outcome only ARCHITECTURE states;
  SPEC §2.6.1/§3.1 tie budgets to `context.token-budget` (commit `48b6d00` updated ARCHITECTURE only).
  Faults 4, 5, 3.
- **Direction:** SPEC §3.1 states the ceiling as the smaller of the budget and the model window less a
  reserve; §1.9 adds the model limits; "mark" is defined in SPEC terms or moves to ARCHITECTURE.

### PR-33 THESIS rows do not name what SPEC gives the host side and the CLI — Warning

- **Seats:** R6-3, R6-9, R6-12, R13-F4, R10 (seen).
- **Where:** THESIS plugin row "a stateless adapter that forwards … and applies its answers"; SPEC
  §1.9 and §8.1 add the opencode database cleanup (not built, B3, and it cannot run in opencode's
  process), the release-support check, plugin installation by `mempro init`; the plugin decides the
  checkpoint cadence, the session title, compaction answers and tool withholding. The CLI row does not
  name `serve` or installing the plugin; THESIS does not state the service's host-neutrality, which
  SPEC's Must-see does. Faults 6 and 5. **Decision 12.**

### PR-34 THESIS "Why" — "does not forget" contradicts deliberate discard; it is motivation for a person — Note

- **Seats:** R6-5, R5-14. SPEC §3.10.5–6, §3.9.1, §3.4 discard deliberately. Fault 3.
  **Decision 13.**

### PR-35 `[embedding] model` is validated as `provider/model` though SPEC says it passes through unchanged — Warning

- **Seats:** R13-F2.
- **Where:** `cmd/serve.go` `settings.embedding()`; SPEC §8.2.2 both passes it through and defines
  opencode's grammar as a mempro setting. The plugin already reports `unknown-model`. Fault 3.

### PR-36 Smaller boundary wording — Note

- **Seats:** R13-F5 (§3.1 slots named after opencode; §3.0.1 defines `fs.read`/`fs.write` by
  opencode tool names; fault 1), R13-F6 (§8.2.2 "until the plugin next connects" vs reset on a new
  host-channel instance; fault 1), R13-F7 (`cmd/init.go` help repeats the install location
  `install.go` owns), R11-F5 (ARCHITECTURE "everything that depends on opencode is in
  `opencode-plugin/`" while `tools/test/staged_session.py` reads opencode tables; fault 3; SPEC §1.9
  already scopes it to what ships), R13 (seen: §3.0.4 opens a turn on `user.prompt`, the code at the
  first `compose` holding the prompt).

## J. SPEC contradictions and gaps

### PR-37 SPEC §8.2 says mempro writes opencode configuration entries; §8.1 says it writes none — Warning

- **Seats:** R2-W10, R5-03. `install.go:11-20` writes only the plugin file. Fault 3.

### PR-38 SPEC §8.1 says `init` writes a `config.toml` template; it does not, unmarked — Warning

- **Seats:** R4-F1, R3-N7. `cmd/init.go` agrees with README. Fault 3.

### PR-39 Failed or aborted turns: README says the prompt is lost; SPEC covers interrupts only — Warning

- **Seats:** R4-F3. SPEC §4.3.3, §4.5.8 (3); ROADMAP U14. Fault 4.

### PR-40 Outcomes stated only outside SPEC — Note

- **Seats:** R2-N3 (a restored thread keeps no file content), R2-N5 (§1.7 bounds growth only for
  checkpoint compactions), R2-N6 and R13-F4 (session title from the first prompt), R4-F4 and R3-N6
  (a service restart loses the current thread: README only, and it overstates what ARCHITECTURE and
  U9 say is lost), R4-F5 (the plugin's compaction cadence and placeholder summary: README and
  ARCHITECTURE only), R4-F7 (plugin install directory resolution: README only), R4-F8 (README "run
  `init` before `serve`" vs SPEC §8.3 first-run init; unverified). Fault 4/5.

### PR-41 SPEC §4.1 lists `search`, `deps`, `log`, which `cmd/` does not define — Note

- **Seats:** R4-F6, R3 (seen). The text is unchanged since the baseline (R3 holds it out of scope);
  recorded for the vocabulary pass only. `store days` field order differs between README and SPEC.

## K. ARCHITECTURE against the code

### PR-42 "The boundary is the compiler's" is untrue; only the schema is under the adapter's `internal/` — Warning

- **Seats:** R8-W4 (R1 lists the boundary as a strength, by import graph).
- **Where:** Module map and "Port-and-adapter"; storage code is package `sqliteadapter`, importable;
  no test enforces the import rule. Fault 3.

### PR-43 Live-run facts drift: model ids, hosts, the live-run list — Warning

- **Seats:** R8-W7, R12-W7, R8-N3, R12-N1.
- **Where:** "Acceptance-run mechanics" names `nomicai-modernbert-embed-base-bf16` and `reaper.local`;
  `justfile:441` defaults to `Qwen3-Embedding-8B`, embeddings also go to `imp.local`; the anti-pattern
  row's live runs omit `recall-returns-evicted-thread` and `stage-integration-test`. Fault 3.
  Direction: state no model ids or hosts; point at the `LIVE_ENV` users.

### PR-44 Further ARCHITECTURE drift — Note

- **Seats:** R8-N1 (Project identity `projects/prj_<n>/`; fault 1), R8-N2 (event rows: stale
  `measure.go:1689`, unlisted `recall.W1-diag-tally`, producerless `archive.skip`/`archive.error`),
  R8-N6 (a tool result for a session with no open turn is dropped silently, `calls.go:242-245`;
  fault 4), R5-11 (an undecided question without its Open line, "Model-family as platform"), R5-12
  ("Tense" holds the plugin route's pieces and release; two documents cite it there), R12-W8
  ("Languages" omits Bash and its floor; Module map `justfile` row narrow, no `tools/` row), R11-F8
  (`tools/` scripts said to run through runner targets; the capture relay starts from `env.sh`),
  R9-3 (Injection handling states an unbuilt step in present tense above its marker), R9-5 (`connect`
  retried on an HTTP error too), R9-2's document half (see PR-52).

### PR-45 The CONVENTIONS metrics rule cannot be met — Warning

- **Seats:** R1-W8. `internal/metrics` has no production user; the service measures through event-log
  lines. **Decision 14.**

## L. Code quality (Go)

### PR-46 Go defects outside the groups above — Warning/Note

- **Seats:** R1-W9 (`veccache.writeFileAtomic` duplicates `atomicfile.Write` without fsync;
  Warning), R7-W1 (`opstate`'s injected writer serves a retired backend; Warning), R7-W2
  (`dedup.UpdateTracked` swallows every `prev` error, hash mismatch included; Warning), R1-N3 (the
  service slices `ComposeRequest`'s list by position), R1-N4 (per-run maps never pruned), R7-N1
  (`ReleaseTurn` labels its failure `CommitTurn`), R7-N2 (`bodyBytes` discards an error), R7-N3
  (`frontmatter.Split` parses delimiters twice), R7 (seen: "substrate" in CLI strings,
  `cmd/main.go:199`, `cmd/version.go:17`).

## M. Code quality (plugin)

### PR-52 Plugin defects — Warning/Note

- **Seats:** R9-2 (if reading stored messages fails, `index.ts:733-739`, the background-summary
  refusal does not fire and the hook answers with a window; Warning), R10-F2 (no test for failed
  `read`/`write`/`edit` → `tool.result`, or `edit`/`write` → `fs.write`; Warning), R10-F3 (no test
  that event retry stops after three; Warning), R10-F4 (a test waits out the real 10 s timeout;
  `until` polls real time; Warning), R10-F5 (no rejection test for `parseSessionStatus`; a string
  `"8"` passes `>= 8`; Warning), R10-F6 (a failed `session.compact` is logged as a `session-status`
  fail-open, `index.ts:713-716`), R10-F7 (duplicated assertions), R10-F8 (test name claims a
  threshold the code lacks).

## N. Test tooling (Python, shell, justfile)

### PR-53 The Python grader fails falsely on the 3.9 floor in UTC — Critical

- **Seats:** R11-F1, R8-N4.
- **Where:** `tools/test/staged_session.py:134` uses `datetime.fromisoformat` on Go RFC3339
  timestamps (`internal/eventlog/eventlog.go:56`); 3.9/3.10 reject `Z`; `embedded_status` never
  passes and `session-wait-embedded` times out with no evidence. R11 confirmed on 3.9.6.

### PR-54 Python tooling defects — Warning/Note

- **Seats:** R11-F3 (`find_topic_tag` duplicates the tag grammar and already differs from the Go
  parser), R11-F4 (the grader reads `working-set.json` and `.recall-cache` write times, against the
  harness coupling rule), R11-F6 (deprecated `typing` aliases), R11-F7 (`Grader.add` swaps two
  positional strings silently), R11-F9 (test cuts).

### PR-55 Staging script and justfile hazards — Warning/Note

- **Seats:** R12-W1 (`stop_pid` hides errors and never verifies death; against CONVENTIONS
  "Spawned processes: verified dead"), R12-W2 (`stage_tree` runs `rm -rf .devpro-temp/NAME` for any
  one-component name — `just stage-integration-test periodic-review` would delete this review's
  scratch), R12-W3 (`LIVE_ENV` hard-codes `reaper.key`, masks a missing key file, unquoted `$HOME`,
  no override), R12-W6 (`timeout`, `curl`, `tmux`, `bun` undeclared in README Requirements),
  R12-N2 (macOS-only launcher, unexplained zsh shebang), R12-N3 (`compaction.buffer` 240000 against a
  262144 window, unexplained), R12-N4 (preflight greps opencode's JSON).

## O. Human-facing texts

### PR-56 README and recall-session guide defects — Warning/Note

- **Seats:** R3-W1 and R4-F2 (Acknowledgments lost its "how used" column; `staticcheck` and `effect`
  unlisted), R3-W2 (Requirements no longer names the opencode release), R3-W3 (recall-session
  prerequisites missing: fork binary, macOS Terminal, tmux, `~/.config/opencode`; "checks all three"
  is not the set), R5-08 (the driver must retype prompts byte-exactly; a slip in the control prompt
  grades as a leak; no recipe sends text to the pane), R3-N1 (README order and audience), R3-N2
  (README "Gates" drops the probe-plan exception), R3-N3 and R3-N4 (the guide's check list and the
  CARRIES rule differ from the grader's), R3-N5 (staging variables only partly documented), R5-16
  (`NAME` defined and never used).

## P. Vocabulary and ROADMAP

### PR-50 Vocabulary collisions and retired names — Warning

- **Seats:** R6-1 and S1 ("compaction"), R6-2 ("reconcile" for both startup recovery and re-ingest
  at plugin connect; SPEC §1.6, §1.9, §4.5.8 (10)), R5-09 and R6 (seen) ("checkpoint": mempro's commit
  point, opencode's cadence compaction, the SQLite WAL checkpoint; `Consolidate` vs SPEC §1.8
  "consolidation"; `just session-mark` vs the protocol's `session-mark`), R2-N2 and R6-6 ("restored
  files"), R6-7 (event logs counted among authoritative records, SPEC §4.5.8), R6-8 (permanent
  history called a "career record"), R6-10 (THESIS Indexes row "tables"), R1-N1 and R8-W3
  ("history-repository"), R8-N1 (`projects/prj_<n>/`), R7 (seen: "substrate"), R5-10 (ROADMAP
  `symbols.jsonl`, "thread directory"), ARCHITECTURE "What this is" and "Maintenance" use
  "compaction" for mempro processes (R8 seen, R9 seen). Fault 1. The fix items open with the
  vocabulary inventory the user accepts.

### PR-51 ROADMAP tickets out of step — Warning

- **Seats:** R5-07 (the "Not built" ticket requires ticket naming that CONVENTIONS made optional),
  R1-C2 and R7 (seen) (the anchor and summary length tickets omit the outage consequence of PR-03).

### PR-48 The `modernc.org/sqlite` vetting record is incomplete — Warning

- **Seats:** R7-W3, R8-W6, R8-N5.
- **Where:** commit `6b5d6f7` lacks release date, Imported-by count and deprecation status;
  `justfile:109` cites a "CONVENTIONS.md vetting checklist" that now lives in the coder definitions.
  **Decision 15.**

---

## Seat findings held out of scope

- R2: SPEC §4.5.8 (4)'s `recovery.unrepairable` clause, kept on purpose (commit `342fb26`).
- R2, R13: SPEC §1.7's grammar, unchanged since the baseline.
- R7: `memservice` discards `ops.Log` errors, moved unchanged from the baseline.
- R11: the capture relay's IPv6 fall-through and missing embedding traffic, already ROADMAP tickets;
  `recovery.begin`/`recovery.complete` in a probe fixture, read by nothing.
- R10: `post()` treating a non-JSON reply as no reply, unchanged since the baseline.
