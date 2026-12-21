# CONVENTIONS review — burndown (ROADMAP "Review of CONVENTIONS")

Reviewed at commit `fc8b293`; not yet applied. Paths are relative to `PROJECT_DOCS/CONVENTIONS/`
unless they start at the repo root. "Skill" = `.claude/skills/devpro/skills/development/SKILL.md`
(reinstalled, mtime 2026-12-20, untracked: `.gitignore:22 .claude/`). "go-coder" etc. =
`.claude/skills/devpro/agents/<seat>.md`. Excluded per brief: the five passages ACTIVE_PLAN.md P8
already changes.

Governing rule for "duplicate": `references/project-documents.md:34-36` — "CONVENTIONS.md: the
project's own process and house rules. A rule that would hold in every project using this skill is
not the project's: report it as a change to the installed agent set". Classes follow
`references/adopting.md:12-21` where a skill rule is the counterpart.

Order: by impact (wrong acts most likely, most often, most costly first).

## Rulings

These settle every item below that leaves a choice to the owner; where an item's text offers
options, the ruling here governs.

- **9a, checkpoint gate:** stays `just test`. A package's done-line names the targets that check
  what it changes (development skill, *Dispatchability*), so a plugin, Python or document change
  runs `plugin-test`, `py-test` or `docs-check-links` there. 9a's text is not changed.
- **5, clock scope:** tests are not exempt; the rule says "forbidden outside `internal/clock`". The
  test files that read `time.Now` directly are fixed to use `clock.Profiling()` / `clock.Since()`,
  and a check in `just test` enforces the rule.
- **10c, approval vs concession:** no conflict. CONVENTIONS "Before a change" says who authorizes a
  backend concept at the `memops` port (the user); ARCHITECTURE's port policy rule 4 says how an
  authorized concession is written. Both stay.
- **3c, dependency bans:** the "Permanently out" line and the `langchaingo/llms` line are removed:
  a topic named only to dismiss it is purged (development skill, `references/project-documents.md`
  "What the documents leave out"). The "modernc.org/sqlite first" bullet is removed: `go.mod` is the
  catalog.
- **7c, MINOR bumps:** "developer fiat at the milestones" stands as written; the user confirmed it
  as their practice (2026-12-20).
- **16, purposeful departures:** take the item's replacement sentence; the marker is ARCHITECTURE's
  "Not built (ROADMAP X)".
- **1, spawned-process rules:** filed with devpro as `CR_CODER_AGENT_PROCESS_SPAWN_RULE.md`. Until
  devpro lands it, move them to their own leaf as item 1 proposes; once landed, delete the leaf.

---

## 1. Spawned-process rules live under the wrong heading, and are universal

- **Leaf:** `house-rules-for-agents/opencode-clone-referent-only.md:9-24`
- **Quoted:** "**Spawned processes: self-limiting, or verified dead** (origin: commit 4fcb0e5).
  Binding on any background process an agent starts …" through rule 5 "Prefer in-process
  contention. `go test -cpu 8,8,...` …"
- **Class:** misplaced + duplicate (rule 1) + misplaced decision history ("origin: commit").
- **Evidence:**
  - The leaf's heading and its contents line are "opencode clone: referent only"; an agent looking
    for process hygiene finds nothing under that title in `entry-point.md` or
    `house-rules-for-agents/index.md`, and every agent opening the opencode-clone rule gets 16 lines
    of unrelated text.
  - Rule 1 ("Every spawned process bounds its own lifetime … `timeout N`") is carried by every coder
    seat: go-coder.md:33 "**Nothing you start outlives your work.** No process you start is still
    running when you finish … one that can block runs under a timeout." Same text in
    typescript-coder.md:44, python-coder.md:34, generalist-coder.md:32, shell-dsl-coder.md:35.
  - Rules 2–5 (zsh `$(jobs -p)`, verify the kill, never silence cleanup stderr, `go test -cpu`)
    name nothing of mempro's; they hold in any project → per project-documents.md:34-36, not the
    project's.
  - `git log -S'Spawned processes'` → `4fcb0e5 2026-08-05 docs(agents): process-hygiene guardrail`
    (CONVENTIONS side older than the coder definitions' "Nothing you start outlives" text, which
    arrived with the 2026-12-20 reinstall).
- **Proposed change:**
  1. Blocker (owner: devpro, request where the `!GENERATED!` banner says): add rules 2–4 to the
     coder seats' "Nothing you start outlives your work" paragraph, rule 5 to go-coder's
     *Testing*. Proposed text for the coder paragraph's tail: "Kill what you started by the PIDs
     you recorded at spawn (`$!`), never `$(jobs -p)` — in zsh it expands in a subshell with an
     empty job table; a count of your processes after cleanup returning 0 is part of done; never
     redirect a cleanup command's stderr away."
  2. Until devpro absorbs them: move lines 9-24 to a new leaf
     `house-rules-for-agents/spawned-processes.md`, dropping rule 1 and "(origin: commit 4fcb0e5)";
     add it to both contents lists. Once absorbed: delete the leaf.

## 2. `active plan:` and `reference search:` bind terms the skill now fixes; `edit gate:` binds no term

- **Leaf:** `plan-execute-process/index.md:3-5`; `build-test/two-gates-do-not-conflate-them.md:3`
- **Quoted:** "- active plan: `ACTIVE_PLAN.md` at the repo root, or `ACTIVE_PLAN/entry-point.md`
  when the plan is diced" / "- reference search: `git grep -l '<name>' -- '*.go'`" /
  "- edit gate: `just build` plus `just test-run <pkg> <regexp>` for only the touched tests"
- **Class:** superseded.
- **Evidence:**
  - Commit `7a73f93` (2026-11-05, "CONVENTIONS adopts the dev-process skill") records these as
    "value, recorded as a binding: 4 (active plan, reference search, edit gate, checkpoint gate)".
  - Skill now lists `active plan` and `reference search` under **Fixed terms** (SKILL.md:30, :35),
    not bindable; the bindable table (SKILL.md:43-50) has no `edit gate`. The skill side moved last.
  - `active plan` value is identical to the fixed term (SKILL.md:30) → pure duplicate.
  - `reference search` narrows the fixed `git grep -l '<name>'` to `'*.go'`. The repo holds
    referencing code outside Go: `opencode-plugin/index.ts`, `opencode-plugin/index.test.ts`,
    `tools/test/*.py`. Wrong act: a Dispatchability "every referencing file" list (SKILL.md:304-306)
    built with this search omits the plugin's spelling of a protocol name.
  - `edit gate` as a `term: value` line looks like a binding the skill reads; the skill's counterpart
    is prose: SKILL.md:368-372 "the default is reading the file; a test runs only where the edit's
    correctness is genuinely in doubt, and it is the smallest test that could fail."
- **Proposed change:**
  - Delete both bullets of `plan-execute-process/index.md:3-5` (the fixed terms apply).
  - Replace two-gates line 3 with prose that refines the skill rather than binding: "Where an edit
    needs a test (the skill's verification discipline), it is `just build` plus
    `just test-run <pkg> <regexp>` for the touched tests only."

## 3. Dependencies leaf: vetting restates the coder seats; bans name dismissed topics; history; a misfiled ARCHITECTURE rule

- **Leaf:** `house-rules-for-agents/dependencies.md`
- **Items:**
  - (a) Lines 9-15 "**Vet adoption and maintenance before proposing a dependency — from the
    registry, not the README.** Record, measured not asserted: (1) last release date; (2) `Imported
    by` count … For a port, verify the port's activity … Default to the well-trodden option …" —
    **duplicate** of go-coder.md:113-123 (same five items, "The port trap", "Default to the
    well-trodden option"); also architect.md:91-100, generalist/shell/python/typescript coders. The
    project delta is only where the record goes: coder seats say "record these in the justification
    (task report or Blocker)" (go-coder.md:113); CONVENTIONS says the pinning commit's message.
    **Replace with:** "- **The vetting record** the coder definitions require goes in the message of
    the commit that pins the module with `just add-dependency` (a tool: `just add-tool`), and is
    written before that recipe runs."
  - (b) "(Origin: commit 5692c75.)" — **misplaced** decision history (prompt-engineer rule: provenance
    stays out of the body; skill SKILL.md:380-385 keeps history out of direction). Delete.
  - (c) Lines 5-8 "**Permanently out** (architectural conflict): `langchaingo/memory`,
    `langchaingo/chains`, `mattn/go-sqlite3`. Do not reintroduce." / "**SQLite:** any Go SQLite need
    takes `modernc.org/sqlite` first." / "`langchaingo/llms` stays out: the memory service makes no
    model calls (SPEC §8.2.1)." — **misplaced / stale**. project-documents.md:74-77: "A topic named
    only to dismiss it is purged, not disclaimed". `grep -n -i "langchain\|sqlite" go.mod` →
    `11: modernc.org/sqlite v1.64.0` only: the SQLite choice is made and `go.mod is the catalog`
    (line 4) carries it; no-model-calls is THESIS row "Model access" and SPEC §8.2.1. **Delete** the
    three bullets. Owner confirms: these were rulings, so removal is the owner's call (item for the
    plan's approval, not a silent cut). Git-backend residue: the SQLite bullet dates from when
    SQLite was a candidate beside the git backend.
  - (d) Lines 16-18 "**Application code talks to `MemoryOps`, not to the memory store directly.**
    Package-level detail …: ARCHITECTURE "Port-and-adapter at the memory store boundary"." —
    **misplaced + duplicate**: a structure rule, not a dependency rule; ARCHITECTURE
    `recurring-patterns/port-and-adapter-at-the-memory-store-boundary.md:3-5` states it ("Every
    reader and writer of memory store data outside a backend goes through `memops.MemoryOps`").
    Delete.
  - (e) Lines 3-4 "A dependency lands with its first consumer, never before; no hand-built complex
    substitute …; `go.mod` is the catalog." — **sound** (project delta; matches `justfile:115`
    comment "Run it once the module's first import is in the tree").
- **Blocker:** `justfile:112` comment "The CONVENTIONS.md vetting checklist (release date,
  importers, …)" must re-point once (a) lands — owner `devpro:shell-dsl-coder`. Proposed comment:
  "The coder definitions' vetting record is a PRECONDITION of running this".

## 4. Auxiliary-scripts exception names a recipe and tool that no longer exist; the 3.9 feature list restates python-coder

- **Leaf:** `language-constraints/auxiliary-scripts-python-stdlib-only.md`
- **Items:**
  - (a) Lines 9-12 "**Exception: user-installed tooling.** A Python tool … installed into the
    project virtualenv by a `just` recipe (today `docdicer`, via `_venv`) …" — **stale**.
    `grep -n "_venv\|venv\|docdicer" justfile` → only `143:# Python stdlib only — no venv, no deps.`;
    `git log -1 -S'_venv' -- justfile` → `ada6b7a 2026-11-06 updated to adjagent 0.15.0` (removal).
    docdicer now runs through the installed wrapper `.claude/skills/devpro/tools/devpro.sh`
    (docdicer SKILL.md:68), installed by `just agents` (`devpro install .`), and every installed file
    carries "do not edit here: request changes to devpro". **Delete** the paragraph.
  - (b) Lines 4-6 "no `match`, no runtime `X | Y` unions (use `typing.Optional`/`Union`), no
    `zip(strict=)`, no 3.10+ stdlib APIs" — **duplicate**: python-coder.md:62-67 "*Python floor*: …
    or the minimum its documents state … Code you write runs on the floor", and :76-80 handles
    annotations below 3.10. Keep the floor value (python-coder reads it from "the minimum its
    documents state"). **Replace lines 3-6 with:** "No `pip`, no virtualenvs, no lockfiles, and no
    exception for one small dependency. **Python 3.9 is the floor** (macOS command-line tools)."
  - (c) "No `pip`, no virtualenvs …" — **sound**: a recorded local override of python-coder.md:140
    "always work inside a venv" (adopting.md "contradiction → local rule").
  - (d) "The shipped Go binary never depends on Python; Python may generate committed or derived
    fixtures through a runner target." — sound.

## 5. Clock rule is a machine guarantee left in prose, and tests already break it

- **Leaf:** `house-rules-for-agents/all-clock-reads-use-internal-clock.md`
- **Quoted:** "Direct reads of the `time` package clock (`time.Now`, `time.Since`) are forbidden
  outside `internal/clock`."
- **Class:** sound rule; defective form (machine guarantee in prose — *exhaustiveness*: every call
  site, no mechanical check) + unstated scope.
- **Evidence:** `git grep -n -E "time\.(Now|Since)\(" -- '*.go' ':!internal/clock' ':!*_test.go'` →
  none. Same over `*_test.go` → 4 files (`internal/recall/measure/intra_recall_test.go:23`,
  `veccache_test.go:56,236`, `watermark_tie_internal_test.go:77`, `internal/turn/embed_recall_test.go:116`),
  all real-time poll deadlines. `git grep -l forbidigo` → nothing; no recipe checks it.
  `internal/clock/clock.go` exports `Timeline`, `Profiling`, `Since` as the leaf says.
- **Proposed change:** owner decides whether test poll deadlines are in scope (wording either
  "outside `internal/clock` and `_test.go` files" or keep and fix the 4 sites). Blocker, owner
  `devpro:go-coder`: a check in `just test` (a vet analyzer or a test over `go list` sources) that
  fails on a direct read, so the rule's text can shrink to the pointer.

## 6. "dispatchability review" names no skill term; sim harness gate rule restates lifetime in its own words

- **Leaf:** `plan-execute-process/sim-harness-gates.md:3-10`
- **Quoted:** "is always shipped code: it passes the checkpoint gate, the dispatchability review and
  the post-plan review, and no plan exempts harness changes from them" / "runs `just DURATION=1d
  sim-fidelity` once, before its post-plan review"
- **Class:** superseded vocabulary (Clarity); otherwise sound.
- **Evidence:** `grep -rn -i "dispatchability review" .claude/skills/devpro/` → nothing. The skill
  has *Dispatchability* conditions (SKILL.md:296-334, incl. the prompt-engineer usability review)
  and lifetimes (SKILL.md:169-176: "**shipped** … the whole of this skill"). "before its post-plan
  review" has no referent in a plan with no shipped package (SKILL.md:447-448: such a plan has no
  post-plan review) yet changing `internal/`. `ls internal/scenarios/testdata/baselines/` →
  `sim-1d.json sim-1w.json` (recipe value resolves).
- **Proposed change:** lines 3-5 → "Every package that changes a file under `internal/scenarios/`
  (the simulation harness, `internal/scenarios/sim/` included) has lifetime shipped, whatever the
  plan states, except in a probe plan ("Probe work")." Line 7-8 → "… runs `just DURATION=1d
  sim-fidelity` once, in the post-plan review package before its reviewers are dispatched, or in
  the plan's last package where it has none; a failure is a finding of that review."

## 7. "acceptance claim" collides with the skill's term; "closing package" is undefined; an owner-practice claim

- **Leaf:** `repo-state/versioning-and-acceptance.md`
- **Items:**
  - (a) Line 11 "An acceptance claim states its coverage (simulated, modeled, parked) as SPEC §9.1's
    honesty clause requires." — **Consistency**: SKILL.md:414 "An acceptance claim names which
    done-line items and audit classes it checked" means accepting dispatched work; here it means the
    SPEC §9.1 acceptance criterion. Also a **duplicate** of SPEC's own requirement (kept as a
    "refinement" in 7a73f93). **Replace with:** "A claim that the SPEC §9.1 acceptance criterion is
    met states its coverage as §9.1's honesty clause requires." — or delete as a SPEC restatement
    (owner's choice; it was kept deliberately in 7a73f93).
  - (b) Lines 7-8 "once per plan, in the plan's closing package" — **Clarity**: the skill names no
    "closing package"; a plan with burndown items lands when the last item lands
    (post-plan-review.md:26-27), in no fixed order. **Replace with** "in the package whose landing
    lands the plan".
  - (c) Line 5 "MINOR bumps of the semver line are developer fiat at the milestones." — owner-practice
    claim (project-documents.md:92-94). `git log -S'developer fiat'` → `aed6dcd 2026-07-27
    feat(version): wave A` (commit text, not quoted owner words). **Unverified**: confirm with the
    owner or reword as a rule: "A MINOR bump is made only at the user's direction."
  - (d) Lines 3-5 (values in `internal/version`, never restated; `mempro version`), PATCH rule —
    sound. `ls internal/version` → `home.go version.go version_test.go`.

## 8. "Docs stay current" is a ROADMAP rule the skill now carries, filed under Build / test

- **Leaf:** `build-test/docs-stay-current.md`
- **Items:**
  - (a) Line 3 "ROADMAP.md is updated when an item ships or is superseded" — **superseded**:
    SKILL.md:291-292 "Work leaves the roadmap when it becomes the active tasking, when other work
    accomplishes it, or when it is abandoned; superseded work counts as abandoned." The timing
    differs (active tasking vs ships). CONVENTIONS leaf last moved `d333cbf 2026-11-18`; skill
    reinstalled 2026-12-20. Delete.
  - (b) Line 3 "a known defect is a ROADMAP item, removed by the change that fixes it" — keep "A
    known defect is a ROADMAP ticket" (project rule); drop the removal clause (skill (a) governs).
  - (c) Lines 6-8 "**Shape.** A category is a `##` heading and every item is a `###` ticket inside
    one. A bold or bullet item never stands at category level." — **duplicate** of SKILL.md:285-290.
    Project delta: no `[x]` items and the recipe. **Replace with:** "`check-roadmap` (SKILL
    *Roadmap tickets*) runs as `just roadmap-check`, which also fails on an item checked off with
    `[x]`."
  - (d) Placement: AGENTS.md "The contract moves with the work" already carries "docs stay current";
    the leaf's title promises that and holds only ROADMAP. **Misplaced**: retitle "ROADMAP" and move
    to `plan-execute-process/` (contents lists follow).
- **Unverified / Blocker:** whether `roadmap-check`'s awk (`justfile:672-679`) still catches anything
  `check-roadmap` misses beyond `[x]` — owner `devpro:shell-dsl-coder`; probe: plant a bullet
  outside a ticket and run each alone.

## 9. Two gates: the checkpoint gate omits the plugin and Python suites; parenthetical and cache prose restate the justfile and Go

- **Leaf:** `build-test/two-gates-do-not-conflate-them.md`
- **Items:**
  - (a) Line 4 binding `checkpoint gate: \`just test\`` — binding **matches** the skill term
    (`git grep -n -F 'checkpoint gate:' -- '*CONVENTIONS*'` → this line). **Gap, unsettled (owner:
    user)**: `just test` runs only Go (`justfile:208-210`); `plugin-test` (bun, `opencode-plugin/`),
    `py-test` (`tools/test/`), `docs-check-links` and `roadmap-check` are in no gate. Wrong act: a
    checkpoint touching `opencode-plugin/index.ts` commits with its tests unrun. Owner decides
    whether the binding lists them.
  - (b) Line 4-5 parenthetical "(`fmt-check` and `go vet` across the Go packages; `go test` across
    every Go package except `internal/scenarios/sim`, …)" — **duplicate** of the recipe's own doc
    (`justfile:213-219` "CHECKPOINT GATE: fmt-check + go vet + go test over every package but the
    sim"); project-documents.md:80-84 (transcription is a second home). Keep only "(the sim package
    excepted: "Sim harness gates")".
  - (c) Lines 7-10 "Go's test cache scopes `just test`, so a package reruns only when … by stat info
    (size, mode, mtime) …" — **duplicate** of Go toolchain knowledge every Go seat carries;
    constrains nothing.
  - (d) Lines 10-13 the three consequences ("a generator that rewrites a file tests read leaves
    identical content untouched; a test never creates or removes entries in a directory another
    package's tests read (run memory stores under `test/rundata/` are emptied, never replaced); a
    miss is diagnosed with `just test-cache-why <pkg>`") — **sound content, misplaced**: rules for
    whoever writes generators and tests, not gate selection. Move to a house-rules leaf "Test-cache
    hygiene" stating the three rules alone. (`ls -d test/rundata` → exists; `test-cache-why` at
    `justfile:235`.)
  - (e) "Probe plans gate as "Probe work" states." — sound.

## 10. Before a change: two duplicates, a hedge list, a rule that disagrees with ARCHITECTURE, git residue

- **Leaf:** `before-a-change.md`
- **Items:**
  - (a) Line 26 "Tests land with the feature, not after." — **duplicate**: SKILL.md:100-104 (every
    code change is a `## Code delta` entry with a `**TEST:**` part) and Dispatchability SKILL.md:312-316.
    Delete.
  - (b) Lines 14-21, the six questions — **intent presented as control** (no single act violates
    them) and partly **duplicate**: "Could deterministic code do this…" / "is its role narrow" =
    THESIS "Working with the model" and row "Model judgments", ARCHITECTURE "The model drafts,
    deterministic code writes"; "measurement story" = the design's `**TEST:**` part; "migration cost
    we can't recover from" pulls against SKILL.md:465-467 (pre-release: replace outright, git is the
    rollback). Delete the list; keep one line if the owner wants it: "A change that inverts a
    recurring pattern (ARCHITECTURE "Recurring patterns") is reported like the rows above."
  - (c) Line 12 "a backend concept added at the `memops` port without the user's approval." —
    **contradiction** with ARCHITECTURE `storage-non-negotiables/port-abstraction-policy.md` rule 4
    ("it's an explicit exception: name the concession, state the rationale, state what would cause
    it to be revisited" — no approval step). Both last moved `195b29f 2026-11-07`; nothing written
    separates them → owner decides which governs; the loser is edited to match.
  - (d) Line 25 "Bake metrics emission into new code from day one" — **Clarity**: names no
    mechanism. `internal/metrics` exists (ARCHITECTURE "Module map" row "metrics emission").
    Replace: "New code emits its metrics through `internal/metrics` in the change that adds it."
  - (e) Line 3 "Read THESIS and" — **duplicate**: THESIS is loaded every session
    (`AGENTS.md` → `@PROJECT_DOCS/entry-point.md`). Keep the two ARCHITECTURE pointers.
  - (f) Line 5 "derived files" — **git-backend residue** (derived index files → tables per P8's THESIS
    row). Replace with "derived indexes".
  - (g) Lines 8-11 anti-pattern row / SPEC §1.8 single write path — sound (references resolve:
    `anti-patterns-to-push-back-on.md`; §1.8 leaf line 24 "**Feedback directive tuning**").

## 11. Serialized data: the table restates the coder seats' data-format rule

- **Leaf:** `house-rules-for-agents/serialized-data-is-debuggable.md:3-10` (line 9's "`git diff`" is
  P8's; excluded)
- **Class:** duplicate, reduce to delta.
- **Evidence:** go-coder.md:109 "prefer TOML; YAML when the shape is genuinely a tree (deep nesting,
  nulls, top-level lists); JSON last. … JSONL for flat records one per line, sorted or append-only —
  the line is the record, so `grep` returns whole records …" — same in python-coder.md:156,
  typescript-coder.md:212, generalist-coder.md:59, shell-dsl-coder.md:101.
- **Project delta to keep:** command output is in scope (coders say "configuration and structured
  data files"); "Machine-emitted YAML decodes into typed structs and quotes string values on emit";
  "A format outside this mapping states its reason in the change that introduces it."
- **Proposed text (after P8 lands):** "The coder definitions' data-format order governs command
  output too. Machine-emitted YAML decodes into typed structs and quotes string values on emit. A
  format outside that order states its reason in the change that introduces it."

## 12. "Memory service: Go" body restates go-coder

- **Leaf:** `language-constraints/memory-service-go.md:3`
- **Quoted:** "Stdlib-first; a dependency enters only under House rules for agents, "Dependencies"."
- **Class:** duplicate — go-coder.md:46 "**Stdlib-first**: reach for the standard library before
  adding a dependency"; the Dependencies leaf applies without a pointer.
- **Proposed:** "The memory service — `cmd/` and `internal/` — is Go."

## 13. TypeScript leaf's second sentence restates ARCHITECTURE

- **Leaf:** `language-constraints/typescript-usage-limited-to-plugin.md:4`
- **Quoted:** "It takes no package dependency: it imports only what the opencode host supplies
  (ARCHITECTURE "Plugin route")."
- **Class:** duplicate — ARCHITECTURE `plugin-route/tense.md:18-19` "imports only what the host
  supplies, so all memory logic is in Go". Keep line 3; cut line 4 or reduce to the pointer.

## 14. Probe work restates AGENTS.md's recording rule

- **Leaf:** `plan-execute-process/probe-work.md:7-8`
- **Quoted:** "recorded as a ROADMAP item stating the fact and where it lives"
- **Class:** duplicate — AGENTS.md "A problem you record for later states the fact, not its
  surroundings … Name it and where it lives".
- **Proposed:** "A system defect found during probe work is a ROADMAP ticket, not fixed on the probe
  branch." Rest of leaf **sound** (gate/review exemption is the recorded contradiction kept in
  `7a73f93`).

## 15. Document conventions: an unchecked second view, and a marker form nothing checks

- **Leaf:** `document-conventions.md`
- **Items:**
  - (a) Lines 22-24 "**Unused SPEC section numbers** (§0, §4.2, §4.3, §4.3.1, …, §6–§6.5, §7) are
    never reassigned" — **unchecked derived view**: the SPEC leaves already say "Unused" (`grep -rln
    "^Unused\|likewise)" PROJECT_DOCS/SPEC` → 4.2, 4.3, 4.4, 4.5.4, 4.5.5, 4.5.6, 4.6, 6). Agrees
    today; nothing holds it. **Replace:** "A SPEC section number is never reassigned; code cites
    sections by number. A retired section keeps its heading, opening "Unused", and says what
    replaced it; §0 and §7 have no heading."
  - (b) Lines 17-21 "Not built" form — **machine guarantee in prose** (*byte fidelity* of a marker
    no tool parses), already drifted: `PROJECT_DOCS/ARCHITECTURE/mechanisms/concurrent-sessions.md:3`
    "Not built. Two live …" (no "(ROADMAP X):"), `career-memory.md:5` and
    `many-projects-one-career.md:5` "is not built (recall path 3)" with no ROADMAP id. Blocker,
    owner `devpro:shell-dsl-coder`: a recipe that flags a "not built" in ARCHITECTURE lacking the
    ROADMAP form. ARCHITECTURE fixes: `devpro:architect`.
  - (c) Field markings, pseudocode, cross-references, `Open:`, Moved sections — sound (`Format →
    ARCHITECTURE` in use at SPEC 2.2, 2.2.2, 2.3; U-tags present in ROADMAP).
  - (d) Possible git-backend residue, not P8's: line 5 "**JSONL schemas** use TypeScript-style
    `interface` notation" — holds only while ARCHITECTURE keeps JSONL record formats; re-check after
    the plan's ARCHITECTURE packages.

## 16. Pre-production paragraph 2: "on purpose" has no observable marker

- **Leaf:** `repo-state/pre-production-no-transition-scaffolding.md:6-7` (paragraph 1 is P8's)
- **Quoted:** "A SPEC requirement that states the shipping product — such as running under
  unmodified opencode — is not a defect while pre-release work departs from it on purpose. Do not
  report the departure."
- **Class:** sound (added `315545b 2026-12-18`), Clarity defect. A reviewer cannot tell a purposeful
  departure from drift, and AGENTS.md ("A mismatch you did not create … establish what") directs the
  opposite default. **Replace the last sentence:** "Such a departure is recorded where ARCHITECTURE
  marks the statement "Not built (ROADMAP X)"; a departure so marked is not reported." Owner confirms
  the marker choice.

## 17. Entry-point opening list words differ from the skill's

- **Leaf:** `entry-point.md:7-8`
- **Quoted:** "No user-facing behaviors or outcomes are designed here" / "No project mechanisms or code
  structure are put forth"
- **Class:** superseded wording (low). project-documents.md:38-42 requires "in these words, the same
  across the set: no consumer-facing behaviors or outcomes (SPEC.md's), no mechanisms or code
  structure (ARCHITECTURE.md's)". The set agrees with itself on "user-facing"; changing it is a
  set-wide edit (THESIS, SPEC, ARCHITECTURE entry points) for one plan package.

## 18. Bindable terms — status

- `checkpoint gate` — bound, `build-test/two-gates-do-not-conflate-them.md:4`; name matches SKILL.md:45.
- `step-down model`, `plan size limit`, `periodic review interval`, `concurrent dispatches` —
  unbound; defaults apply (SKILL.md:46-52). `git grep -n -F '<term>:' -- '*CONVENTIONS*'` → no hit
  for each; no `TODO:` notes.
- `step-down application` — unbound, no default; needed only "where this session's dispatch tool
  cannot set a model" (project-setup.md:12-13). The Claude Code Agent tool takes `model`, so no
  binding is needed now.
- No CONVENTIONS line binds a term the skill does not define, once item 2 lands.

## 19. Sound — keep (coverage)

- `house-rules-for-agents/match-the-data-model.md` (rest of line 3-5; references resolve:
  ARCHITECTURE "Storage and record formats", "Event log format", SPEC §2.6).
- `house-rules-for-agents/opencode-clone-referent-only.md:1-5` (read-only, tag follows the host side;
  Tense line 21 "`../opencode` is on its tag").
- `plan-execute-process/probe-work.md` lines 3-6, 9-13.
- `repo-state/versioning-and-acceptance.md` lines 3-5, PATCH rule.
- `build-test/index.md`; all `index.md` contents lists (update with items 1, 8, 9).

---

## Counts

Each change site counted once, under its primary class (secondary classes are in the item text).

| class | sites | which |
| --- | --- | --- |
| duplicate | 11 | 3a, 4b, 8c, 9b, 9c, 10a, 10e, 11, 12, 13, 14 |
| superseded/contradicted | 7 | 2 (active plan, reference search, edit gate), 6, 8a, 10c, 17 |
| stale | 3 | 3c, 4a, 10f |
| misplaced | 5 | 1, 3b, 3d, 8d, 9d |
| form defect (Clarity, term collision, machine guarantee in prose, unchecked view, intent as control, owner claim) | 9 | 5, 7a, 7b, 7c, 10b, 10d, 15a, 15b, 16 |
| gap for the owner | 1 | 9a |
| sound | 13 | §19 (5), 3e, 4c, 4d, 7d, 9e, 10g, 15c, 18 bindings |

Git-backend residue outside P8: 3c (SQLite bullet), 10f ("derived files"), 15d (JSONL notation —
conditional on ARCHITECTURE).

## Blockers (not CONVENTIONS text; owners named)

- devpro: spawned-process rules 2–5 into the coder seats (item 1); filed as
  `CR_CODER_AGENT_PROCESS_SPAWN_RULE.md`.
- `devpro:go-coder`: a check in `just test` for direct clock reads (item 5).
- `devpro:shell-dsl-coder`: `justfile:112` comment re-point (item 3); `roadmap-check` awk overlap
  (item 8); a "Not built" form check (item 15b).
- `devpro:architect`: ARCHITECTURE "Not built" sites lacking the ROADMAP form (item 15b).
- User: none; every owner choice is settled under "Rulings".

---

## Must-see of `PROJECT_DOCS/CONVENTIONS/entry-point.md`, judged

Rules (AGENTS.md "Must-see"): before any H2 or "Contents:"; bullet list, ≤1 nesting level; each line
≤120 chars; ≤20 lines; aggressively curated; may be empty.

Current (3 bullets): form passes — 3 lines, lengths 79, 86, 100 chars, before "Contents:".

- Bullets 1–2 ("No user-facing behaviors…", "No project mechanisms…") are the document's required
  opening list (project-documents.md:38-44, "A document kept as a tree … carries that list in its
  entry point") — keep; wording per item 17.
- Bullet 3 "Always read [Two gates](…) before choosing a gate check" — keep; earns its place (the
  gate is the most consequential binding and the leaf is three levels down). "Always" is emphasis
  with no second strength elsewhere; harmless.
- Candidate addition, one line: "- [`../opencode`](house-rules-for-agents/opencode-clone-referent-only.md)
  is read-only: never edit it" — the one CONVENTIONS rule whose breach damages state outside this
  repository, and agents reach the clone while debugging the host side without opening
  house-rules. 101 chars.
- Not added: the clock rule (belongs on a machine, item 5), Python 3.9 floor (read by python-coder at
  the moment it needs it), spawned processes (moving to the coder seats, item 1).

Proposed Must-see (4 lines, all ≤120 chars):

```
Must-see:

- No user-facing behaviors or outcomes are designed here – that belongs to SPEC
- No project mechanisms or code structure are put forth – that belongs to ARCHITECTURE
- Always read [Two gates](build-test/two-gates-do-not-conflate-them.md) before choosing a gate check
- [`../opencode`](house-rules-for-agents/opencode-clone-referent-only.md) is read-only: never edit it
```

Note: the link in the new bullet resolves only while the leaf keeps its path; `just docs-check-links`
confirms after the edit.
