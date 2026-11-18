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
| P4 | `ROADMAP.md` — Mid-term's 13 items | landed | mechanical: own model, owner's direction |
| P5 | `ROADMAP.md` — Far-horizon's 7 items | landed | mechanical: own model, owner's direction |
| P6 | `ROADMAP.md` — Parked plans; `justfile`; CONVENTIONS "Docs stay current" | landed | mechanical: own model, owner's direction |
| P7 | `ACTIVE_PLAN_REVIEW.md` — post-plan review | landed | expert |
| P8 | Post-plan burndown | in progress | mechanical: own model, owner's direction |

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

Drafted from `ACTIVE_PLAN_REVIEW.md`: the findings that cite a rule the project
states, and only those. Scope: `justfile` (`roadmap-check` only),
`PROJECT_DOCS/CONVENTIONS/build-test/docs-stay-current.md`, and `ROADMAP.md`
(three ticket bodies' indentation).

**R1 — the leaf stops contradicting itself.** In `docs-stay-current.md`, replace

```
ROADMAP.md is updated when an item ships or is superseded; a known defect is a ROADMAP item,
checked off by the change that fixes it.
```

with

```
ROADMAP.md is updated when an item ships or is superseded; a known defect is a ROADMAP item,
removed by the change that fixes it.
```

That paragraph is then the leaf's one statement of the rule; the bullet's own second copy of it
goes with R6's edit below.

**R2, R3, R4, R5, R6, R7 — the recipe.** Replace the `roadmap-check:` line and its body — the
file's last recipe, `justfile:515-520` — with:

```make
# Check ROADMAP.md's shape: no bold or bullet item outside a ticket, no checked-off item.
roadmap-check:
    @[[ -f '{{ ROADMAP_FILE }}' ]] || { echo "roadmap-check: no such file: {{ ROADMAP_FILE }}" >&2; exit 1; }
    just docdicer check-roadmap '{{ ROADMAP_FILE }}'
    awk '/^[[:space:]]*(```|~~~)/ { f = !f } \
         !f && /^##?[^#]/ { t = 0 } \
         !f && /^###[^#]/ { t = 1 } \
         /^[[:space:]]*- \[[xX]\]/ { printf "roadmap-check: %s:%d: finished item still present: %s\n", FILENAME, FNR, $0 ; bad = 1 ; next } \
         !f && (/^[[:space:]]*([-*+] |[0-9]+[.)] )/ || /^[[:space:]]*\*\*/) { \
           if (!t) { printf "roadmap-check: %s:%d: item outside a ticket: %s\n", FILENAME, FNR, $0 ; bad = 1 } \
           next } \
         END { exit bad }' '{{ ROADMAP_FILE }}'
```

The comment block already above `ROADMAP_FILE` stays as it is; the new comment goes directly
above the recipe line. By finding: fenced blocks tracked (R2); `#` closes a ticket (R3); both
expansions quoted (R4); a missing file named before awk sees it (R5); a checked-off item flagged
anywhere, which is what lets the bullet claim that clause (R6); the list description (R7).

**R6 (second half) — the bullet's claim.** In the `**Shape.**` bullet of the same leaf, replace

```
  or bullet item never stands at category level, and a finished item is removed, never checked
  off. `just roadmap-check` holds this.
```

with

```
  or bullet item never stands at category level. `just roadmap-check` fails on that, and on any
  item still carrying a checkbox.
```

The removal rule then stands once, in R1's paragraph, and the recipe's claim is exact.

**R10 (format half) — three bodies.** In `ROADMAP.md`, the bodies of
`### U9 Restart persistence`, `### U10 Model family` and `### U11 CONVENTIONS rule` are indented
two spaces; remove exactly two leading spaces from each of their lines, 17 in all
(`grep -cE '^  [^ ]' ROADMAP.md` reads 22 before, 5 after — the five remaining are the
Parked-plans continuations). Their text does not otherwise change: `U11`'s `Not adopted.**`
fragment and `U7`'s headless last sentence are content, and wait on the owner.

**Not in this list.** R8 (nothing invokes `roadmap-check`) edits the checkpoint gate's definition
in CONVENTIONS, which is the owner's call. R9 (three dangling U-tags) is content the prune pass
takes up. R11 was declined when the plan was approved. R12 is upstream.

**Acceptance, each run recorded under `.devpro-temp/`.** `roadmap-check` on `ROADMAP.md`, green;
`grep -cE '^  [^ ]' ROADMAP.md` reading 5; `just docdicer check-roadmap ROADMAP.md` at tickets
81. Then four fixture copies, each `ROADMAP.md` with one line changed or inserted, run as
`just ROADMAP_FILE=.devpro-temp/<name>.md roadmap-check`, each failing with the named awk line:

| fixture | change | must print |
|---|---|---|
| `-a-` | under `## Parked plans`, before its ticket: a line `- probe item` | `item outside a ticket:` |
| `-b-` | the same, with `# H1` inserted above the bullet and below the ticket | `item outside a ticket:` |
| `-c-` | inside any ticket: a line `- [x] done item` | `finished item still present:` |
| `-d-` | a copy of `ROADMAP.md` at a path containing a space | the same green line as `ROADMAP.md` |

A fifth run, `just ROADMAP_FILE=.devpro-temp/absent.md roadmap-check`, fails printing
`no such file:` before `docdicer` reports anything. The bullet `- probe item` is a plain bullet on
purpose: opened `- **`, `check-roadmap` fails first and the awk never runs.

Lifetime: shipped. Done-line: `just roadmap-check` — all three commands green —
and `just docdicer check-roadmap ROADMAP.md` reporting tickets 81.
