# ACTIVE PLAN – Roadmap format normalization

Every item in `ROADMAP.md` becomes a ticket a tool can see: a `###` heading under a `##`
category, so the board and `check-roadmap` read one item where a human does. The 73 items are
kept as they stand — none dropped, merged or re-scoped — and each keeps its text verbatim.
Pruning done and superseded items is not part of this plan.

No design precedes this plan: no SPEC or ARCHITECTURE statement changes, so a design would carry
no delta (its only sections are the three deltas). The build recipe and the house rule P6 adds
are carried here.

Package order: P1, P2, P3, P4, P5, P6, then P7 and P8. P2 edits a category heading P1 creates,
so the run is serial.

## Status

| Package | Scope | State | Rating |
|---|---|---|---|
| P1 | `ROADMAP.md` — Sequence: Part A and Part B headings; Part A's 13 items | landed | mechanical |
| P2 | `ROADMAP.md` — Part B's 17 items | landed | mechanical |
| P3 | `ROADMAP.md` — Near-term's 23 items | landed | mechanical: own model, owner's direction |
| P4 | `ROADMAP.md` — Mid-term's 13 items | in progress | mechanical: own model, owner's direction |
| P5 | `ROADMAP.md` — Far-horizon's 7 items | dispatchable | mechanical: own model, owner's direction |
| P6 | `ROADMAP.md` — Parked plans; `justfile`; CONVENTIONS "Docs stay current" | dispatchable | mechanical: own model, owner's direction |
| P7 | `ACTIVE_PLAN_REVIEW.md` — post-plan review | drafted | expert |
| P8 | Post-plan burndown | drafted | mechanical: own model, owner's direction |

## Facts shared by P1–P6

Re-run rather than trusted:

```
$ just docdicer check-roadmap ROADMAP.md
roadmap checked: ROADMAP.md, tickets: 9, problems: 0

$ grep -c '^### ' ROADMAP.md ; grep -c '^- \[ \]' ROADMAP.md ; grep -c '^## ' ROADMAP.md
9
73
7

$ grep -c '^#### ' ROADMAP.md ; grep -c -E '^[[:space:]]+- ' ROADMAP.md ; grep -c -E '^\*\*' ROADMAP.md
0
0
0

$ grep -c '^---$' ROADMAP.md
4

$ grep -c '^- \[ \] \*\*' ROADMAP.md
73

$ grep -cE '^ [^[:space:]]|^ {3,}|^\t' ROADMAP.md
0
```

The nine visible tickets are the two under Maintenance, the five under Pending decisions, and
`### Part A:` and `### Part B:` under Sequence. The 73 items are invisible because a `- [ ]` line
is category text until a `###` heading names it — the defect this plan fixes. No item carries a
`####` heading, an indented bullet or a bold paragraph start. Every item's lead span is on its
opening line (73 of 73), and no line carries any indent but exactly two spaces or a tab.
Continuation lines are indented exactly two spaces; four `---` thematic breaks close sections.

The transformation, identical in every package:

- **Extent.** An item runs from its `- [ ] ` line to the line before whichever comes first: the
  next `- [ ] ` line, the next heading of any level, or a `---` line. A thematic break belongs to
  no ticket and stays where it is.
- **Lead.** The lead is the first `**`-delimited span on the item's opening line. (`A10`'s line
  carries three such spans; the lead is the one opening the line.)
- **Heading.** `### ` followed by the lead's text without its `**`. Where the character before the
  lead's closing `**` is not `.`, `?` or `!` — the lead ends mid-clause — the heading continues
  through the end of the sentence the lead begins: scanning from the lead's closing `**`, the
  sentence ends at the first `.`, `?` or `!` that is followed by a space, a line's end or the
  item's end, onto continuation lines if that is where it falls. Any `**` inside that span is
  dropped; every other character — backticks, parentheses, §-citations — passes through. The
  sentence's closing punctuation stays in the heading. A heading
  never ends mid-clause, and a ticket whose whole text is that sentence has no body.
- **Body.** The item's remaining text, as paragraphs separated by blank lines, each continuation
  line losing exactly two leading spaces. `**` inside the body stays. Text that followed the
  heading's sentence on the opening line starts the body as its first paragraph, with the single
  space that separated it dropped.
- The item keeps its place and order. No other text changes.
- `Open:` lines, SPEC §-citations, code identifiers and prose pass through unaltered.

Every package ends with `just docdicer check-roadmap ROADMAP.md` reporting `problems: 0` and the
ticket count its done-line states. The count rises by one per converted item, less one for each
`###` heading promoted to a category.

Nothing in P1–P6 edits a line outside the scope its section names. Text that looks like a defect —
a stale citation, a superseded item, a contradiction — is reported as a finding, not fixed.

## P1 — Sequence: the part headings, and Part A's 13 items

Scope: `ROADMAP.md` — the `## Sequence` category, the `### Part A:` and `### Part B:` headings,
and the 13 items under `Part A`.

- `### Part A: blocks a first usable build of the plugin route` becomes
  `## Part A: blocks a first usable build of the plugin route`, in place.
- `### Part B: after the first usable build` becomes
  `## Part B: after the first usable build`, in place. Its items are P2's.
- The items `A2`, `A3`, `A4`, `A5`, `A6`, `A7`, `A8`, `A9`, `A10`, `A11`, `A11b`, `A12`, `A12a`
  become `###` tickets by the transformation above, in their present order. `A10`'s lead ends
  mid-clause, so its heading extends through the sentence the lead begins:
  `### A10. Session-as-thread routing per U12, settling U3.`.
- `## Sequence` keeps its heading and nothing else; it carries no text and no ticket. Whether it
  earns its place is pruning's question, not this plan's.

Two `###` headings become categories (9 − 2) and 13 items become tickets: tickets 20.

Lifetime: shipped. Done-line: `just docdicer check-roadmap ROADMAP.md` — `problems: 0`,
tickets 20.

## P2 — Part B's 17 items

Scope: `ROADMAP.md` — the 17 items under `## Part B`.

- The items `B2`, `B3`, `B4`, `B4a`, `B5`, `B6`, `B6a`, `B7`, `B8`, `B9`, `B10`, `B11`, `B11a`,
  `Career memory has no store or write path`, `B12`, `B13`, `B14` become `###` tickets by the
  transformation above, in their present order.

Lifetime: shipped. Done-line: `just docdicer check-roadmap ROADMAP.md` — `problems: 0`,
tickets 37.

## P3 — Near-term's 23 items

Scope: `ROADMAP.md` — the 23 items under `## Near-term`.

- The 23 items become `###` tickets by the transformation above, in their present order. Their
  leads are sentences rather than labels — `Tracked-file content in the history repository.`,
  `` `digest.json` is tracked in both repositories. `` — and 22 of the 23 end with `.`. The
  exception, `` `store.ThreadTurnWindow` imported directly by `internal/turn/engage.go` ``, ends
  with a backtick, so its heading extends through the sentence the lead begins, across its
  continuation line:
  `` ### `store.ThreadTurnWindow` imported directly by `internal/turn/engage.go`, bypassing the `MemoryOps` port. ``.

Lifetime: shipped. Done-line: `just docdicer check-roadmap ROADMAP.md` — `problems: 0`,
tickets 60.

## P4 — Mid-term's 13 items

Scope: `ROADMAP.md` — the 13 items under `## Mid-term`.

- The 13 items become `###` tickets by the transformation above, in their present order. Most
  leads end with a period; `Synonym cluster resolution` is the one exception — its lead ends
  mid-clause, and its heading extends through the sentence the lead begins:
  `### Synonym cluster resolution, if empirical pressure appears.`.

Lifetime: shipped. Done-line: `just docdicer check-roadmap ROADMAP.md` — `problems: 0`,
tickets 73.

## P5 — Far-horizon's 7 items

Scope: `ROADMAP.md` — the 7 items under `## Far-horizon`.

- The 7 items become `###` tickets by the transformation above, in their present order.
  `Encrypted at-rest storage`, `Multi-user` and `Configuration migration on system upgrade` end
  mid-clause and take their sentence into the heading.

Lifetime: shipped. Done-line: `just docdicer check-roadmap ROADMAP.md` — `problems: 0`,
tickets 80.

## P6 — Parked plans, the format rule, and the check that holds it

Scope: `ROADMAP.md` (`## Parked plans` only), `justfile`,
`PROJECT_DOCS/CONVENTIONS/build-test/docs-stay-current.md`.

1. `ROADMAP.md`: `## Parked plans` keeps its heading; under it, a new ticket
   `### Parked plans in ROADMAP_DESIGNS` takes that category's opening line
   ("`ROADMAP_DESIGNS/` holds designs not under way. Those that still apply:") and its four file
   bullets, unchanged. The category is left with no text of its own before the ticket.
2. `justfile`, beside the docdicer import at the end of the file:

   ```make
   # The roadmap's shape: every item is a ### ticket under a ## category, so the board and
   # check-roadmap read one item where a human does. Override to check an older copy:
   # just ROADMAP_FILE=.devpro-temp/roadmap-before.md roadmap-check
   ROADMAP_FILE := "ROADMAP.md"

   roadmap-check:
       just docdicer check-roadmap {{ ROADMAP_FILE }}
       awk '/^##[^#]/ { t = 0 } /^###[^#]/ { t = 1 } \
            /^[[:space:]]*([-*+] |[0-9]+[.)] )/ || /^[[:space:]]*\*\*/ { \
              if (!t) { printf "roadmap-check: %s:%d: item outside a ticket: %s\n", FILENAME, NR, $0; bad = 1 } ; next } \
            END { exit bad }' {{ ROADMAP_FILE }}
   ```

   Run as `just roadmap-check`. Its first command is `check-roadmap`, which the categories already
   obey; its second fails on any bullet, numbered or bold-lead line read outside a ticket.
3. `PROJECT_DOCS/CONVENTIONS/build-test/docs-stay-current.md`: one bullet appended under that
   leaf's heading:

   ```markdown
   - **Shape.** A category is a `##` heading and every item is a `###` ticket inside one. A bold
     or bullet item never stands at category level, and a finished item is removed, never checked
     off. `just roadmap-check` holds this.
   ```

Order 1, 2, 3: the recipe is run once the file it checks satisfies it. The leaf carries no
relative links; nothing to rebase. That leaf's existing last sentence — "a known defect is a
ROADMAP item, checked off by the change that fixes it" — contradicts the roadmap header's "do not
mark it as done": reported as a finding, not edited here.

Acceptance evidence, beyond the passing run: `just ROADMAP_FILE=.devpro-temp/roadmap-before.md
roadmap-check`, against a pre-change copy taken with
`git show HEAD:PATH > .devpro-temp/roadmap-before.md`, must fail naming a `- [ ]` line, showing
the awk fires rather than passing vacuously.

Lifetime: shipped. Done-line: `just roadmap-check` — both commands green — and
`just docdicer check-roadmap ROADMAP.md` reporting tickets 81.

## P7 — Post-plan review

Scope: `ACTIVE_PLAN_REVIEW.md`, new.

Reviewers, given the project documents and not this plan:

- `devpro-prompt-engineer` — `ROADMAP.md` is model-facing text and CONVENTIONS gains a rule.
- `devpro-shell-dsl-coder` — P6 adds a justfile recipe whose awk decides pass or fail. No README,
  guide or Go code changes, so no technical-writer or coder seat.

Findings go to `ACTIVE_PLAN_REVIEW.md`; the commit that adds it sets this row `landed`.

Lifetime: shipped. Done-line: `just roadmap-check` green with `ACTIVE_PLAN_REVIEW.md` present.

## P8 — Post-plan burndown

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.

Lifetime: shipped. Done-line: named when the burndown's work list is written, from what it
touches.
