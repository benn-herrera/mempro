# Every burndown item

- **Reading.** THESIS (`PROJECT_DOCS/entry-point.md`), the entry points of SPEC, ARCHITECTURE and
  CONVENTIONS, every leaf the item's scope names, and its agent definition. The item uses the terms
  of the [vocabulary inventory](vocabulary-inventory.md).
- **Scope.** The item edits only the files its scope names, plus the referencing files a listed
  reference search returns. A change needed elsewhere is reported, not made. A contract document
  the item's change invalidates is in its scope and updated in its commit. A test failing on
  behavior the item does not state it changes is reported, never edited to pass.
- **Wording.** Text a model reads as instruction or context — seeded directive bodies (B10) and
  `tools/test/recall-session.md` (B20, held by `devpro:prompt-engineer` itself) — is worded by
  `devpro:prompt-engineer`. For B10, the session dispatches that wording before B10, and B10's brief
  carries the returned text verbatim. A project document a code item invalidates is updated by that
  item's agent, in the inventory's terms.
- **Tests.** Each item's test entry is in the form of the development skill's
  `references/design.md` (*Code delta*, `**TEST:**`), held to its criteria; the coder writes those
  tests and decides none. Edit gate: `just build` plus `just test-run <pkg> <regexp>` for the touched
  tests. The done-line runs once, at the item's end.
- **Tree and commits.** No edit to `ACTIVE_PLAN.md`, `ACTIVE_PLAN_REVIEW.md` or
  `ACTIVE_PLAN_STATUS.md`; the session writes every status row. The item closes in one commit of its own paths (`git commit -- <paths>`), with a body ending in the
  development skill's attribution line. A spawned process is verified dead
  (`PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/spawned-processes-verified-dead.md`).

