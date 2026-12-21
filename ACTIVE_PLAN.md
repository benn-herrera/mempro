# Plan: Periodic review of the project documents since the host-boundary and SQLite restructure

Plan base: commit `55c84bd`. Every fact below is at `55c84bd`.

## Kickoff decisions

- **Not the first periodic review; the history records no earlier one, so the interval count is
  not read from it.** `git log --oneline -i -E --grep='periodic[- ]review' --all` → one line,
  `55c84bd`, which names the review as forthcoming.
- **This review's landing commit says it lands a periodic review**, in its subject, so the next
  review's count reads from history.
- **Baseline: `4c588aa^` (`315545b`).** The restructure opens with
  `4c588aa 2026-12-18 design, plan: an opencode-neutral memory service`; its parent is
  `315545b 2026-12-18 conventions: a SPEC shipping constraint is not a pre-release defect`
  (`git show -s --format='%h %ad %s' --date=short 4c588aa^`). Plans landed since
  (`git log --format='%h %s' -i --grep='landed\|Landing\|land the' 4c588aa^..55c84bd`, with the
  hits that land a single package or a design omitted): `253f927 plan: land the host boundary
  (P1-P15)`, `3c911fc plan landed: switchable SQLite memory-store backend`, `a4aaea0 plan landed:
  retire the git memory-store backend`, `7b524a0 Landing: the plan and its status document retire`
  (the CONVENTIONS burndown); then the standalone `55c84bd`.
- **The change record.** `git diff --shortstat 4c588aa^..55c84bd` at `55c84bd`:
  - `-- PROJECT_DOCS/` → 157 files changed, 1134 insertions, 1275 deletions;
  - `-- PROJECT_DOCS/entry-point.md` (THESIS) → 1 file, 17 insertions, 4 deletions;
  - `-- README.md tools/test/recall-session.md` → 2 files, 319 insertions, 66 deletions;
  - `-- cmd internal go.mod go.sum` → 265 files, 33554 insertions, 58545 deletions;
  - `-- opencode-plugin/index.ts` → 432 insertions, 192 deletions;
    `-- opencode-plugin/index.test.ts` → 670 insertions, 87 deletions;
  - `-- tools` → 15 files, 3026 insertions, all added (Python, `stage-integration-test.sh`,
    `recall-session.md`, fixtures);
  - `-- ROADMAP.md` → 206 insertions, 160 deletions; `-- justfile` → 227 insertions, 53 deletions;
  - `-- AGENTS.md` → no output; `-- ROADMAP_DESIGNS OPENCODE_RESEARCH .github` → 7 files,
    deletions only. Neither is a subject.
- **Scope rule, every seat.** A seat reads its documents whole. A finding is in scope where
  anything it cites — the passage or code it concerns, or the passage or code it compares that
  against — changed in the seat's change record; its evidence is that hunk. Anything else is
  settled and is not reopened.
- **Coder seats.** The project's coder agent is `devpro:go-coder` (R7, R8). The plugin in
  `opencode-plugin/` is TypeScript (`index.ts`, 777 lines; `index.test.ts`, 735), changed
  substantially since the baseline, so `devpro:typescript-coder` holds its ARCHITECTURE pair (R9),
  its conformance (R10) and the host-boundary pair (R13). The code added under `tools/test/` gets
  the coder for its language:
  `devpro:python-coder` for the Python (R11), `devpro:shell-dsl-coder` for
  `stage-integration-test.sh` and the changed `justfile` (R12).
- **Human-facing texts:** `README.md` and `tools/test/recall-session.md`. Every tracked markdown
  file outside `PROJECT_DOCS/` was listed (`git ls-files '*.md'`); the rest are agent
  instructions, pointer stubs, the roadmap and parked designs, probe records under
  `OPENCODE_RESEARCH/`, and the pull-request template — none a guide to using the system.
  `recall-session.md` is driven by an agent ("You drive it."), so R5 reads it too.
- **No simulation fidelity run.** This plan changes no file under `internal/`; the run is owed only
  by "a plan other than a probe plan whose work changes any file under `internal/`"
  (`PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md`).
- **The review document.** Once R1–R13 have returned, the session synthesizes their reviews into
  `ACTIVE_PLAN_REVIEW.md`: one ID and one entry per defect, naming every seat that reported it and
  keeping the fault kind each document finding names. The commit that adds it sets R1–R13
  `landed`.
- **D1 — Agent: `devpro:architect`. Lifetime: persistent. Rating: expert. Done-line:
  `just devpro-check-plan` passes on the revised plan.** The drafting ticket's body holds only its
  placeholder until the review lands; its work is stated here. D1 drafts, from
  `ACTIVE_PLAN_REVIEW.md`, work packages under `## Post-plan burndown`, one per root-cause group,
  each citing the review IDs it fixes and closing in one commit. Each item states its own ID,
  lifetime, rating, scope, facts and done-line. The items fix document faults in the order of
  `references/project-documents.md` *Full review*, each resting on those before it, and a revised
  document is cold-read before the next item that rests on it. Where any item revises document
  text, D1 writes into the burndown section's opening the vocabulary inventory — each concept, its
  one term, its meaning in a sentence, every variant in use and where — and one line per
  contradiction or "is not" question with its proposed answer, each contradiction already checked
  against the code; the user settles them when the items are offered for approval, and no item
  waits on the user. Then one `devpro:prompt-engineer` usability review over the drafted items
  together, and the architect's revision. Where the review finds nothing to fix, D1 lands having
  drafted no items.

## Session preparation

Before the first seat is dispatched, the session makes the reading copies, each into an empty
directory under `.devpro-temp/periodic-review/`:

- **Current:** SPEC, ARCHITECTURE and CONVENTIONS undiced at `55c84bd` (the `devpro:docdicer`
  skill's `undice <tree> <dir>` on `PROJECT_DOCS/SPEC`, `PROJECT_DOCS/ARCHITECTURE`,
  `PROJECT_DOCS/CONVENTIONS`). `55c84bd`'s commit body records that these trees undice clean. An
  existing copy the session has confirmed matches `55c84bd` serves in place of a fresh one.
- **Baseline:** the same three, undiced from `315545b`'s trees
  (`git archive 315545b PROJECT_DOCS | command tar -x -C <empty dir>`, then `undice` each tree).
  The baseline SPEC undice exits 1, naming the three leaves `55c84bd` renamed (§3.5, §4.2, §4.3),
  and still writes the whole document; that copy is used as written. It is a diff source only:
  the extracted tree is never edited and the copy is never diced back.
- **Document change records:** `diff -u <baseline undiced> <current undiced>` per document, saved
  beside them. THESIS is one file in both trees, so its change record is
  `git diff 4c588aa^..55c84bd -- PROJECT_DOCS/entry-point.md`. A hunk whose only difference is a
  link target puts nothing in scope.

Each brief names the current copies and the per-document change records its seat reads. A code
change record is the `git diff` its package names.

## Every package

- **Read-only.** A seat changes no tracked file: no edit to `PROJECT_DOCS/`, `ROADMAP.md`, source,
  tests, the justfile, this plan, `ACTIVE_PLAN_REVIEW.md` or `ACTIVE_PLAN_STATUS.md`. No executor
  edits `ACTIVE_PLAN_STATUS.md`; the session writes every row. A seat commits nothing. Its one write
  is its review file at the package's Output path.
- **Reading.** Every seat reads THESIS (`PROJECT_DOCS/entry-point.md`) and the undiced current copies
  of SPEC, ARCHITECTURE and CONVENTIONS its brief names, whole, plus its package's subject.
- **Commands.** Read-only queries only: `git log`, `git show`, `git diff`, `git grep`, the language
  server, and the read-only checks `just docs-check-links` and `just roadmap-check` (seconds each).
  No build, test or sim target runs; there is no done-line battery.
- **Each finding**, beyond its seat definition's finding form, carries: severity, Critical /
  Warning / Note as the seat definitions define it (by when the cost lands); the change-record hunk
  that puts it in scope; and, for a document finding, its fault kind from
  `references/project-documents.md` *Full review*. A finding whose fix needs a contract document
  changed names the document and the change, argued from THESIS.
- **An exception to the scope rule: coder conformance seats (R7, R10, R11, R12) judge changed
  code.** Unchanged code against a
  changed document passage is the consistency seats' (R8, R9, R13).
- **Done-line.** No runner target checks a scratch file. A seat is done when its review file
  exists at its Output path and every finding in it carries the evidence above; a seat with no
  findings writes a file saying so, naming the change records it read.

## Sequence

Keep up to four seats running; start the next as one returns, in any order. R1–R13 share no build
and write disjoint files. (`git grep -n -F 'concurrent dispatches:' -- '*CONVENTIONS*'` → no
output: the default, 4.) D1 runs after the commit that adds `ACTIVE_PLAN_REVIEW.md`.

## R1 Post-plan review: `devpro:architect` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:architect`.
- **Question:** the agent's own review dimensions, over the code's structure, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no consistency pair.
- **Subject and change record:** `cmd/`, `internal/`, `opencode-plugin/`, `go.mod`, `justfile`;
  `git diff 4c588aa^..55c84bd -- cmd internal opencode-plugin go.mod justfile`, and the document
  change records.
- **Output:** `.devpro-temp/periodic-review/R1-architect-conformance.md`.

## R2 Post-plan review: `devpro:architect` consistency — SPEC against ARCHITECTURE

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:architect`.
- **Question:** where ARCHITECTURE fails to meet, contradicts or exceeds a SPEC outcome; where SPEC
  holds mechanism or ARCHITECTURE holds a consumer-facing outcome.
- **Subject and change record:** SPEC and ARCHITECTURE; their document change records.
- **Output:** `.devpro-temp/periodic-review/R2-architect-spec-architecture.md`.

## R3 Post-plan review: `devpro:tech-writer` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:tech-writer`.
- **Question:** the agent's own review criteria over the human-facing texts, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface, and statements the code
  no longer bears out. Owns no consistency pair. Examples are not run; list each unrun example
  under the review's out-of-scope section.
- **Subject and change record:** `README.md`, `tools/test/recall-session.md`;
  `git diff 4c588aa^..55c84bd -- README.md tools/test/recall-session.md`, and, read for comparison
  only, `git diff 4c588aa^..55c84bd -- cmd internal opencode-plugin justfile` and the document change
  records.
- **Output:** `.devpro-temp/periodic-review/R3-tech-writer-conformance.md`.

## R4 Post-plan review: `devpro:tech-writer` consistency — SPEC's coverage of the human-facing texts

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:tech-writer`.
- **Question:** where `README.md` or `tools/test/recall-session.md` tells a reader something SPEC
  contradicts or does not state, and where a SPEC outcome a user meets is missing from or misstated
  in them.
- **Subject and change record:** SPEC, `README.md`, `tools/test/recall-session.md`; SPEC's document
  change record and `git diff 4c588aa^..55c84bd -- README.md tools/test/recall-session.md`.
- **Output:** `.devpro-temp/periodic-review/R4-tech-writer-spec-guides.md`.

## R5 Post-plan review: `devpro:prompt-engineer` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:prompt-engineer`.
- **Question:** the agent's own review criteria over the model-facing text, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no consistency pair.
- **First step:** search `cmd/`, `internal/` and `opencode-plugin/` for every prompt, template or
  other text that reaches a model's context and that the memory service or the plugin authors,
  whoever transmits it, wherever it lives; record in the review each
  search command and its answer, and the list of sites found.
- **Subject and change record:** the four documents, `ROADMAP.md`, `tools/test/recall-session.md`,
  and the sites the first step found; the document change records and
  `git diff 4c588aa^..55c84bd -- ROADMAP.md tools/test/recall-session.md cmd internal opencode-plugin`
  (for the code, only the hunks touching the sites found).
- **Output:** `.devpro-temp/periodic-review/R5-prompt-engineer-conformance.md`.

## R6 Post-plan review: `devpro:prompt-engineer` consistency — THESIS against SPEC

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:prompt-engineer`.
- **Question:** where SPEC pushes a THESIS piece past its "is not", contradicts THESIS, uses a term
  THESIS settles in another sense, or carries novelty language outside THESIS's closed list; where
  THESIS holds an outcome or mechanism.
- **Subject and change record:** THESIS and SPEC; their change records.
- **Output:** `.devpro-temp/periodic-review/R6-prompt-engineer-thesis-spec.md`.

## R7 Post-plan review: `devpro:go-coder` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:go-coder`.
- **Question:** the agent's own review criteria over the Go code and its tests, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no consistency pair.
- **Subject and change record:** `cmd/`, `internal/`, `opencode-plugin/*.go`, `go.mod`;
  `git diff 4c588aa^..55c84bd -- cmd internal 'opencode-plugin/*.go' go.mod`.
- **Output:** `.devpro-temp/periodic-review/R7-go-coder-conformance.md`.

## R8 Post-plan review: `devpro:go-coder` consistency — ARCHITECTURE against the Go code; CONVENTIONS against the repository

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:go-coder`.
- **Question:** for each ARCHITECTURE claim about the code other than the TypeScript plugin (R9's),
  what the code does instead, with file:line; for each CONVENTIONS rule, whether the repository
  behaves as it states (its recipes, its tests, its layout).
- **Subject and change record:** ARCHITECTURE and CONVENTIONS against `cmd/`, `internal/`,
  `opencode-plugin/*.go`, `tools/test/`, `justfile`; their document change records and
  `git diff 4c588aa^..55c84bd -- cmd internal 'opencode-plugin/*.go' tools justfile`. This includes
  the Python language line in `PROJECT_DOCS/ARCHITECTURE/languages.md`, checked by the imports under
  `tools/test/`.
- **Output:** `.devpro-temp/periodic-review/R8-go-coder-architecture-conventions.md`.

## R9 Post-plan review: `devpro:typescript-coder` consistency — ARCHITECTURE against the plugin

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:typescript-coder`.
- **Question:** for each ARCHITECTURE claim about the plugin's TypeScript code, what the code does
  instead, with file:line.
- **Subject and change record:** ARCHITECTURE against `opencode-plugin/index.ts`,
  `opencode-plugin/index.test.ts` and `opencode-plugin/testdata/`; ARCHITECTURE's document change
  record and `git diff 4c588aa^..55c84bd -- opencode-plugin ':!opencode-plugin/*.go'`.
- **Output:** `.devpro-temp/periodic-review/R9-typescript-coder-architecture-plugin.md`.

## R10 Post-plan review: `devpro:typescript-coder` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:typescript-coder`.
- **Question:** the agent's own review criteria over the plugin's TypeScript and its tests,
  reporting the departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no
  consistency pair.
- **Subject and change record:** `opencode-plugin/index.ts`, `opencode-plugin/index.test.ts`,
  `opencode-plugin/testdata/`; `git diff 4c588aa^..55c84bd -- opencode-plugin ':!opencode-plugin/*.go'`.
- **Output:** `.devpro-temp/periodic-review/R10-typescript-coder-conformance.md`.

## R11 Post-plan review: `devpro:python-coder` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:python-coder`.
- **Question:** the agent's own review criteria over the Python test tooling and its tests,
  reporting the departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no
  consistency pair.
- **Subject and change record:** `tools/test/*.py` and `tools/test/testdata/`;
  `git diff 4c588aa^..55c84bd -- 'tools/test/*.py' tools/test/testdata`.
- **Output:** `.devpro-temp/periodic-review/R11-python-coder-conformance.md`.

## R12 Post-plan review: `devpro:shell-dsl-coder` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:shell-dsl-coder`.
- **Question:** the agent's own review criteria over the shell and runner code, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no consistency pair.
- **Subject and change record:** `tools/test/stage-integration-test.sh`, `justfile`;
  `git diff 4c588aa^..55c84bd -- tools/test/stage-integration-test.sh justfile`.
- **Output:** `.devpro-temp/periodic-review/R12-shell-dsl-coder-conformance.md`.

## R13 Post-plan review: `devpro:typescript-coder` consistency — the host boundary

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:typescript-coder`.
- **Question:** the host boundary as THESIS's plugin row and SPEC §1.9
  (`PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md`) state it, against the host side —
  the plugin and the Go code that installs it — and the service and command-line code. A finding is
  plugin code doing more than adapting opencode's hooks and applying the service's answers, or
  opencode-specific behavior on the service side or in a `mempro` command: something the plugin
  sends in opencode's terms rather than SPEC's, traced into the code that receives it, or service or
  command code that depends on opencode where no plugin call leads.
- **Subject and change record:** THESIS and SPEC against `opencode-plugin/` (TypeScript, its tests,
  `testdata/` and the Go installer `opencode-plugin/*.go`), `cmd/`, and `internal/` as far as the
  starting points lead; the THESIS and SPEC change records,
  `git diff 4c588aa^..55c84bd -- opencode-plugin cmd`, and
  `git diff 4c588aa^..55c84bd -- internal/memservice` as the starting change record for the trace.
  A second starting point: `git grep -n -i opencode -- cmd internal ':!*_test.go'` → 10 lines, in
  `cmd/init.go` and `cmd/serve.go`.
- **Output:** `.devpro-temp/periodic-review/R13-typescript-coder-host-boundary.md`.

## Post-plan burndown

### D1 Post-plan burndown: draft the items

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
