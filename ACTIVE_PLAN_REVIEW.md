# Periodic review: findings since the host-boundary and SQLite restructure

Subject: the change from `4c588aa^` (`315545b`) to `55c84bd`. Panel: R1–R13 of `ACTIVE_PLAN.md`. Each
entry is one defect, naming every seat that reported it by the seat's own finding label. Severity is
the highest any seat gave it (Critical / Warning / Note, by when the cost lands). Fault kinds for
document findings follow `references/project-documents.md` *Full review*: 1 vocabulary, 2 novelty,
3 contradiction, 4 undefined term or requirement sent elsewhere, 5 mechanism in the wrong document,
6 a piece past its "is not". "Verified" marks a claim the session re-checked against the code at
`55c84bd`; the rest are the seats' readings, each resting on the file:line given.

The panel reported 144 findings (6 Critical, 73 Warning, 65 Note). The project is pre-alpha: only
findings whose text or code would mislead the next build, or is wrong as shipped, are kept. Polish
items — outcomes nobody has decided yet, taxonomy and structure refinements — were struck at the
user's direction. Entry IDs keep their original numbers and their gaps.

## Settled

- **S1 "compaction".** "we should never be using the word compaction to mean any process in our
  memory system." The word's one remaining sense is the host's (opencode's) transcript compaction
  that mempro replaces. Applies to PR-28 and PR-50.
- **S2 Python floor.** Non-shipping tooling stays Python, with 3.12 as the floor, modern annotations
  (built-in generics, `X | None`), no `from __future__ import annotations`, and `encoding="utf-8"` on
  every file open. Applies to PR-20, PR-53, PR-54 and ARCHITECTURE "Languages".
- **S3 No identity or role text.** "that identity text injection needs to go. we do need to inject a
  short skill into context on using the memory system, but that is separate. we do not add behavior
  or role nudges, that is not mempro's job." Applies to PR-13 and PR-14.
- **S4 Space words.** "'compressed' for space reduction with no data loss, recycled/reused for lossy
  scratch space." Applies to PR-28 and PR-50.
- **THESIS kept:** "Working with the model" keeps its figure, now opening "Metaphorically," ("'tools'
  is generic and will, in fact be doing so"; the hands are the metaphor), and THESIS "Why" ("written for the agents as well … a star to steer by in cases of
  uncertainty"); their findings (PR-16, PR-34) are struck.
- **Settled by the written record** (the entry states the answer and what settles it): PR-03, PR-08,
  PR-11, PR-15, PR-24, PR-26, PR-27, PR-31.

## Decisions for the user

None open.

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
- **Settled by the record:** SPEC §4.5.8 (5) "refuses to open" stands; a design reopens no SPEC
  outcome, and THESIS "the model drafts, deterministic code writes" puts the bound at the write.
  Bound anchors and summaries where they are written (the two ROADMAP Near-term tickets, whose text
  must state this consequence), and run the rollover at `serve` open so a persistent failure refuses
  to open, naming the check.
- **Document:** ARCHITECTURE "The model drafts, deterministic code writes" closing-summary row names
  a "history-repository write" (fault 1) and understates the effect (fault 3).

### PR-04 `MaybeDayBarrier` never runs at service-run open — Warning

- **Seats:** R7 (seen), R1-C2 (evidence).
- **Where:** sole production caller `internal/turn/phases.go:84`; SPEC §4.5.8 (5) "at the first
  service-run open or turn of a new day". Fault 3. Fixed with PR-03.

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
  dropped. Fault 3.
- **Settled by the record:** SPEC's newer text promises the events; the code moves. PR-05's
  committed-state source records each event under the seal that folds its day.

### PR-09 "Exactly one sealed day per day" contradicts folding — Warning

- **Seats:** R2-W11.
- **Where:** SPEC §4.5.8 (9) and ARCHITECTURE repeat it; SPEC §3.11 folds gap days; §2.1 "every
  completed day". Fault 3. Direction: "no day is sealed twice", "every sealed day".

## D. Directive files and the seeded bodies

### PR-11 `spine.entry-max-chars` is read from `defaults.md`, which SPEC and ARCHITECTURE forbid — Warning

- **Seats:** R1-W1, R8-W2.
- **Where:** `internal/directive/entrymax.go:28-79`, called from `seal.go:225, 910`; SPEC §2.6.1 "No
  parameter is read from directive files"; ARCHITECTURE "No §2.6.1 parameter is served by the
  directive files". Fault 3.
- **Settled by the record:** SPEC §2.6.1 — compile it in beside the other `memops` constants and
  delete `entrymax.go`.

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

### PR-13 The composed system part carries an identity preamble — Warning

- **Seats:** R5-05.
- **Where:** `internal/prompt/template.go:27` `systemPromptPreamble` ("You are mempro — a
  research-assistant runtime"), joined after opencode's own system parts by
  `opencode-plugin/index.ts:311` (`assembleRequest`).
- **Settled (S3):** the preamble goes, with no replacement persona; mempro adds no behavior or role
  text. Moves with PR-14.

### PR-14 The grader keys composed requests on the preamble's wording — Note

- **Seats:** R5-17. `tools/test/staged_session.py:42` `MEMPRO_PREAMBLE = "You are mempro"`, a second
  home for model-facing text, broken by PR-13. Direction: a marker the service owns.

### PR-15 The topic tag appears in what opencode stores and shows; SPEC states removal as both outcome and Open — Warning

- **Seats:** R2-W1, R5-02, R5-01.
- **Where:** SPEC §5.1.1 "The tag never appears in what opencode stores and shows" then "Open: U3 —
  whether the tag stays", citing §5.1 from inside §5.1; the composed prompt asks for the tag every
  request (`internal/turn/phases.go:189-195`, `template.go:138`); the plugin has no tag handling;
  no "Not built" marker (ARCHITECTURE `IngestModelResponse` row). SPEC/ARCHITECTURE "U3" ask whether
  the tag is kept; ROADMAP U3 now asks only about anchors, with A13 removing the tag. Fault 3.
- **Settled by the record:** the SPEC outcome stands, and CONVENTIONS "Pre-production: no transition
  scaffolding" requires a "Not built" marker on the ARCHITECTURE statement; drop SPEC's
  self-citation. ROADMAP is future intent and does not steer the contract, so ROADMAP U3 is restated
  to hold SPEC's question.

## F. Embedding through the host and the opencode release

### PR-17 The plugin depends on an embed route opencode v2.6.6 does not have, and ARCHITECTURE no longer says so — Warning

- **Seats:** R9-1, R8-W1, R10-F1 (part), R12 (passed to R13); R9-4, R8 and R13 (seen) on the test
  captures.
- **Where:** `index.ts:571-572` calls `ctx.experimental.generate.embed`; `../opencode` at v2.6.6
  has no `embed` in `ExperimentalGenerateApi` (`packages/client/src/effect/api/api.ts:1654`);
  `tools/test/stage-integration-test.sh:14,64` requires a fork binary. ARCHITECTURE says mempro "runs
  under unmodified opencode" and the plugin is "written and tested against" v2.6.6, while its test
  captures are from v2.6.4; the caveat was deleted with no "Not built" marker (CONVENTIONS
  pre-production rule). README and ROADMAP A12a still record it. Runtime: `no-route`, symbolic-only
  recall. Fault 3.

## G. Gates and checks

### PR-20 Neither gate runs the plugin's or the Python tests — Warning

- **Seats:** R1-W7, R8-W5, R10-F1, R11-F2, R12-W5, R12-W4.
- **Where:** `_test-body` (`justfile:207-219`) is Go only; `plugin-test` (`justfile:742-753`) and
  `py-test` (`justfile:698-699`) are standalone; `py-test` runs whatever `python3` is on the path,
  and must run an interpreter at or above the 3.12 floor (S2). CONVENTIONS "Two gates" dropped "Go"
  in this range, so it now reads as complete. Fault 4. TypeScript type-checking is out: the
  integration test verifies the plugin against opencode. R12-W4 (no shellcheck recipe) stands.
- **Settled:** `just test` runs `plugin-test` and `py-test` as well, so the checkpoint gate binding
  (`just test`) is unchanged and covers every suite; R10-F4's real 10 s wait moves to a fake clock so
  the plugin suite stays seconds long. CONVENTIONS "Two gates" describes the gate as covering all
  three suites.

## H. SPEC holding mechanism

### PR-24 SPEC names the storage engine, its shell and `.schema` — Warning

- **Seats:** R2-W6, R5-13.
- **Where:** SPEC §2.1 "in the **SQLite** backend", "`sqlite3` shell, whose `.schema` lists every
  table". Fault 5.
- **Settled by the record:** SPEC Must-see (any implementation is valid; no mechanism);
  `references/project-documents.md` ("tools and checks are mechanism"); commit `cccc857` ("SPEC keeps
  records, fields and backend-neutral outcomes"). SPEC states the inspection outcome; the engine and
  shell move to ARCHITECTURE "SQLite backend".

### PR-25 `[store] backend` has one legal value and exists to refuse `"git"` — Warning

- **Seats:** R1-W3, R2-W6, R5-13, R6-11.
- **Where:** SPEC §8.2.2; `internal/memops/backend/backend.go:13-56`, `cmd/settings.go:58-73`,
  `cmd/store_backend_test.go`; `backend=sqlite` on every `store.*` line. Against THESIS "One embedded
  database", "Port abstraction policy" rule 2, CONVENTIONS "Pre-production: no transition
  scaffolding". Faults 5 and 6. Direction: remove the key from SPEC and the code that serves it. R5
  notes commit `342fb26` applied a design that kept the key.

### PR-26 SPEC §1.8 promises reversibility through permanent history; nothing reverses — Warning

- **Seats:** R2-W4. Fault 3.
- **Settled by the record:** the restructure kept "reversibility" as a SPEC outcome, and CONVENTIONS
  "Pre-production: no transition scaffolding" records an unbuilt outcome with a "Not built" marker
  in ARCHITECTURE.

### PR-27 Corrupt permanent history is refuse-to-open; nothing checks it at open — Warning

- **Seats:** R2-W5.
- **Where:** `turn.go:191-260` (`Reconcile`) reads no history table; `integrity_check` only in
  `Verify` (`seal.go:915`). Fault 3.
- **Settled by the record:** SPEC §4.5.8 (7) states the outcome; ARCHITECTURE meets it with a
  bounded check at open, or marks it "Not built".

### PR-28 SPEC §3.11 "Compaction" is a mechanism; ARCHITECTURE says nothing needs compacting and marks it Not built — Warning

- **Seats:** R2-W9, R6-1, S1.
- **Where:** SPEC §3.11 "The store is compacted automatically as it grows", §3.8.2 "however the store
  is compacted"; ARCHITECTURE "Maintenance". Faults 5 and 1.
- **Settled (S4):** the store's space that deletions free is reused; SPEC §3.11 and §3.8.2 say so in
  S4's terms, and ARCHITECTURE's "Not built" marker and the ROADMAP ticket "The store file is never
  compacted." go.

### PR-29 Archival and rollover crash outcomes are written as write-ahead and roll-forward mechanism — Warning

- **Seats:** R2-W8.
- **Where:** SPEC §3.8.1 "recorded durably before any thread is removed", §4.5.8 (5) "completed
  forward"; ARCHITECTURE: one transaction, discarded and re-run. Faults 5 and 3. Direction: SPEC
  states the outcome (nothing committed lost; no half-archived thread; next open finishes).

## I. The host boundary

### PR-31 The service infers turn boundaries from opencode behaviors SPEC does not name — Warning

- **Seats:** R13-F1.
- **Where:** `composeTranscript`, `closeAtNextTurn` (`internal/memservice/service.go`) rely on
  `session.execution.succeeded` firing per busy period, hooks preceding events, and stable replay ids.
  SPEC §1.9: boundaries cross in SPEC terms and the service depends on no opencode release. Fault 3.
- **Settled by the record:** THESIS's plugin row ("a stateless adapter") rules out explicit turn
  calls from the plugin; SPEC §1.9 and §3.0.4 name the request's message list as crossing the
  boundary and state what the host must guarantee.

### PR-32 SPEC ties budgets to a fixed token budget; the ceiling follows the model's limits; "mark" is undefined — Warning

- **Seats:** R2-W3, R2-W7, R5-06, R13-F3 (part).
- **Where:** the token ceiling and output reserve follow the model's limits (`service.go:433-466`),
  an outcome only ARCHITECTURE states; SPEC §2.6.1 and §3.1 tie every budget to
  `context.token-budget` (commit `48b6d00` updated ARCHITECTURE only); SPEC §1.9's list of what
  crosses omits the model's limits. SPEC §1.9 "count of turns closed since the host last marked it" —
  "mark" is defined nowhere. Faults 3 and 4.
- **Direction:** SPEC §3.1 states the ceiling as the smaller of the budget and the model window less
  a reserve; §1.9 adds the model's limits; "mark" is defined in SPEC terms or moves to ARCHITECTURE's
  protocol.

### PR-35 `[embedding] model` is validated as `provider/model` though SPEC says it passes through unchanged — Warning

- **Seats:** R13-F2.
- **Where:** `cmd/serve.go` `settings.embedding()`; SPEC §8.2.2 both passes it through and defines
  opencode's grammar as a mempro setting. The plugin already reports `unknown-model`. Fault 3.

## J. SPEC contradictions

### PR-37 SPEC §8.2 says mempro writes opencode configuration entries; §8.1 says it writes none — Warning

- **Seats:** R2-W10, R5-03. `install.go:11-20` writes only the plugin file. Fault 3.

### PR-38 SPEC §8.1 says `init` writes a `config.toml` template; it does not, unmarked — Warning

- **Seats:** R4-F1, R3-N7. `cmd/init.go` agrees with README. Fault 3.

### PR-40 README overstates what a service restart loses — Note

- **Seats:** R4-F4, R3-N6. README says a restart loses the current thread; ARCHITECTURE and ROADMAP
  U9 say only the working set reloads and in-run history and the turn counter are lost.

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

### PR-44 Further ARCHITECTURE claims the code contradicts — Note

- **Seats:** R8-N1 (Project identity `projects/prj_<n>/`; fault 1), R8-N2 (event rows: stale
  `measure.go:1689`, unlisted `recall.W1-diag-tally`, producerless `archive.skip`/`archive.error`),
  R9-3 (Injection handling states an unbuilt step in present tense above its marker), R9-5
  (`connect` retried on an HTTP error too), R11-F8 (`tools/` scripts said to run through runner
  targets; the capture relay starts from `env.sh`).

### PR-45 The CONVENTIONS metrics rule cannot be met — Warning

- **Seats:** R1-W8. `internal/metrics` has no production user; the service measures through event-log
  lines.
- **Settled:** the rule is restated as its outcome — new code's latencies and counts reach the
  simulation's metrics output or an event-log line.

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

### PR-53 The Python grader fails falsely below 3.11 in UTC — Critical as found; resolved by S2

- **Seats:** R11-F1, R8-N4.
- **Where:** `tools/test/staged_session.py:134` uses `datetime.fromisoformat` on Go RFC3339
  timestamps (`internal/eventlog/eventlog.go:56`); 3.9/3.10 reject `Z`. Under the 3.12 floor the
  parse is correct; the action is the floor change (ARCHITECTURE "Languages", PR-20's interpreter).

### PR-54 Python tooling defects — Warning/Note

- **Seats:** R11-F3 (`find_topic_tag` duplicates the tag grammar and already differs from the Go
  parser), R11-F4 (the grader reads `working-set.json` and `.recall-cache` write times, against the
  harness coupling rule), R11-F6 (deprecated `typing` aliases; S2's modern annotations replace them
  in `capture_relay.py`, `recall_session.py`, `staged_session.py`, `test_recall_session.py`),
  R11-F7 (`Grader.add` swaps two positional strings silently), R11-F9 (test cuts).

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
  grades as a leak; no recipe sends text to the pane), R3-N2 (README "Gates" drops the probe-plan
  exception), R3-N3 and R3-N4 (the guide's check list and the CARRIES rule differ from the grader's).

## P. Vocabulary and ROADMAP

### PR-50 Vocabulary collisions and retired names — Warning

- **Seats:** R6-1 and S1 ("compaction"), R6-2 ("reconcile" for both startup recovery and re-ingest
  at plugin connect; SPEC §1.6, §1.9, §4.5.8 (10)), R5-09 and R6 (seen) ("checkpoint": mempro's commit
  point, opencode's cadence compaction, the SQLite WAL checkpoint), R2-N2 and R6-6 ("restored
  files"), R6-7 (event logs counted among authoritative records, SPEC §4.5.8), R6-8 (permanent
  history called a "career record"), R1-N1 and R8-W3 ("history-repository"), R8-N1
  (`projects/prj_<n>/`), R7 (seen: "substrate"), R5-10 (ROADMAP `symbols.jsonl`, "thread
  directory"), ARCHITECTURE "What this is" and "Maintenance" use "compaction" for mempro processes
  (R8 seen, R9 seen). Fault 1. The fix items open with the vocabulary inventory the user accepts.

### PR-51 ROADMAP tickets out of step — Warning

- **Seats:** R5-07 (the "Not built" ticket requires ticket naming that CONVENTIONS made optional),
  R1-C2 and R7 (seen) (the anchor and summary length tickets omit the outage consequence of PR-03).

### PR-48 The `modernc.org/sqlite` vetting record is incomplete — Warning

- **Seats:** R7-W3, R8-W6, R8-N5.
- **Where:** commit `6b5d6f7` lacks release date, Imported-by count and deprecation status;
  `justfile:109` cites a "CONVENTIONS.md vetting checklist" that now lives in the coder definitions.
- **Settled:** the three items are measured and recorded in the body of the commit that fixes the
  `justfile:109` pointer, naming `6b5d6f7`, so the record is complete for later readers.
