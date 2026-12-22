# Every review seat (R1–R13)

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

