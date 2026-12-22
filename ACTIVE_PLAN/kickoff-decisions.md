# Kickoff decisions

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
- **Simulation fidelity run: owed by the burndown, not by R1–R13.** R1–R13 change no file. The
  burndown items change files under `internal/`, which owes the run ("a plan other than a probe plan
  whose work changes any file under `internal/`",
  `PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md`). The post-plan review landed
  before any of them, so the run goes in the last item that changes `internal/` (B21), where a
  failure blocks that item, as the rule places it for a plan with no post-plan review. Before the
  plan is offered, the session runs `just DURATION=1d sim-fidelity` at HEAD and records the result
  here, so B21 starts from a known-green baseline. Result at `2a64e0c`: `--- PASS: TestSim (19.80s)`,
  `ok mempro/internal/scenarios/sim`. The run fails on any metric that differs from
  `internal/scenarios/testdata/baselines/sim-1d.json` (`justfile`, `sim-fidelity`). B7–B11 change
  behavior on purpose; the metrics each is expected to move, and the re-baseline step limited to
  them, are in B21. B7 moves anchors, which recall matches on; B8 and B9 change what the store
  holds; B10 and B11 shrink the system part, changing what fits the slot budgets.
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

