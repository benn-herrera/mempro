# Post-plan review — roadmap format normalization

Findings on what landed in `b5fa221..e12f4ca`, reconciled from two seats:
`devpro-prompt-engineer` (text, `.devpro-temp/review-prompt-engineer.md`) and
`devpro-shell-dsl-coder` (recipe, `.devpro-temp/review-shell-dsl.md`). One ID per
defect; the seats that reported it are named.

Both seats judged the reformat itself sound: no item text lost, 81 tickets, all
ROADMAP citations in `PROJECT_DOCS/` and `*.go` resolving.

## R1 — the CONVENTIONS leaf contradicts itself — Warning

Seats: prompt-engineer, shell-dsl.
`PROJECT_DOCS/CONVENTIONS/build-test/docs-stay-current.md:3-8`: the older sentence
says a known defect is "checked off by the change that fixes it"; the added bullet
says "removed, never checked off". The older sentence is stale — `ROADMAP.md`'s own
preamble already said removal.
Fix: "removed by the change that fixes it", which also drops one of three
statements of the rule.

## R2 — the awk ignores fenced code blocks — Warning

Seat: shell-dsl.
`justfile` `roadmap-check`: the awk derives "inside a ticket" from headings alone,
while `check-roadmap` tracks fences. A fenced `### x` sets the ticket state inside
the fence; a fence after a category heading loses it.
Fix: track fence state and gate every heading/item rule on it.

## R3 — an H1 does not close a ticket — Warning

Seat: shell-dsl.
`/^##[^#]/` misses `#`. `check-roadmap` resets on any heading of level ≤ 2, so an
item after a mid-file H1 passes the awk.
Fix: `^##?[^#]`.

## R4 — `{{ ROADMAP_FILE }}` is expanded unquoted — Warning

Seat: shell-dsl.
A path containing a space splits: `just ROADMAP_FILE="a b.md" roadmap-check` →
`docdicer: error: unrecognized arguments: b.md`.
Fix: `'{{ ROADMAP_FILE }}'` on both lines.

## R5 — an empty override reads stdin — Note

Seat: shell-dsl.
`just ROADMAP_FILE= roadmap-check` passes the first line (default file) and sends
the awk to stdin, where it blocks on a terminal.
Fix: guard the file's existence above the awk, failing with its path.

## R6 — the bullet claims more than the recipe checks — Warning

Seats: prompt-engineer, shell-dsl.
The bullet says "`just roadmap-check` holds this" over three clauses. The recipe
does not check "never checked off": `- [x] finished item` inside a ticket passes
both halves. It also cannot see an empty ticket.
Fix: either check `- [x]` in the awk, or scope the sentence to the shape the
recipe does hold. Header-only tickets are legal and stay legal — the plan builds
them deliberately — so no empty-ticket check is added.

## R7 — the recipe is the only one `just --list` shows undescribed — Note

Seat: shell-dsl.
The comment block sits above the `ROADMAP_FILE` declaration, not the recipe.
Fix: one comment line directly above the recipe.

## R8 — nothing runs `roadmap-check` — Warning

Seats: prompt-engineer, shell-dsl.
`just test`, the checkpoint gate, does not invoke it, and the instruction agents
follow names `check-roadmap` — the half that misses category-level items. A check
nothing invokes does not hold anything.
Fix: a decision for the owner, because it edits the gate definition in
CONVENTIONS.

## R9 — three decision tags resolve to nothing — Warning

Seat: prompt-engineer.
`**U5**`, `**U8**`, `U12` are cited in `ROADMAP.md` but have no `## Pending
decisions` entry and appear nowhere in `PROJECT_DOCS/`; `git show 564d666` shows
all three deleted as completed entries, the citations left behind.
`PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md` still promises "ROADMAP
'Pending decisions' lists the U-tags".
Fix: inline each settled outcome at the sentence that cites it.

## R10 — residue in `## Pending decisions` — Note

Seats: prompt-engineer, shell-dsl, and the P5 report before them.
Three tickets' bodies are indented two spaces, against the shape every converted
ticket now uses; `U11`'s body opens `Not adopted.**` with its bold opener lost;
`U7`'s body ends in a headless lowercase sentence.
Fix: the indentation is format and belongs here; the two garbled bodies are content
and belong to the prune pass.

## R11 — `## Sequence` holds no ticket — declined

Seat: prompt-engineer.
The category keeps its heading with nothing under it. The plan states this
deliberately ("Whether it earns its place is pruning's question, not this plan's"),
and the owner deferred pruning. Not fixed here.

## R12 — the awk belongs upstream — Blocker, no local fix

Seat: prompt-engineer.
`check-roadmap`'s own rule is looser than this project needs, and the tool lives
in the banner-marked devpro install: the fix is a devpro change, with the local
recipe a wrapper until then.

## Not a defect

- `just --fmt --check` fails on pre-existing 2-space bodies in `agents` and
  `test-cache-why`; the new recipe is formatter-clean, and the justfile has no
  format gate of its own.
