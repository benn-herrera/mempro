# Kickoff decisions

- **Run order.** P1 → P2 → … → P17 → P17a → P18 → … → P26 → P26a → P27 → P28, then the
  burndown section. Each package
  starts only after the one before it lands. Every code package shares the Go build, and later
  packages read what earlier ones leave, so no two packages run at once.
- **Before P1.** Commit the plan, the status table, the design and the `ROADMAP.md` B27 ticket.
  The same commit deletes the ROADMAP ticket "Memory store backend: SQLite in place of
  git-backed files.", which this design supersedes. No package's commit carries a hunk outside its
  Scope.
- **The design's own order.** The "Order across this design's code entries" bullet of
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md)
  fixes three orderings. The run order keeps all three:
  - `internal/memops/backend`'s home resolution (P5) lands before `cmd/` is routed through it (P6);
  - every bypass routing (P2–P18) lands before the package moves (P19);
  - `memopstest` and the contract suite (P8) land before `sqliteadapter` (P20).
- **Stopping gate: harness project creation.** P1 adds the comparison test that the
  "Harness through the port" bullet of
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md)
  describes, and lands only if it passes. P13 switches the harness only if that test still
  passes at P13's start, and keeps the switch only if `sim-fidelity` passes after it. Any of
  these stops the package:
  - a difference in any `memops.ProjectMeta` field;
  - a `sim-fidelity` key that moves.

  The executor reports it to the user, naming the field or key and both values. It is never
  reconciled in setup code and never absorbed by re-recording a baseline. No package in this plan
  runs `just sim-baseline`.
- **Stopping gate: the live recall session on SQLite (P27).** A failing grade criterion stops the
  plan and is reported to the user.
- **Retiring a mechanism after its replacement works.**
  - `MemoryOps.ComposeWorkingSet`: P9 first wires `internal/compose`, then runs its done-line
    with the port method still in place. Only after that does it delete the method and re-run.
  - The harness's `VerifyArchiveResolvable`: P14 deletes it. Its precondition is P11's done-line
    run, which shows `Verify` checking every archive entry.
- **Doc deltas land together in P24, after the code they describe.** Several entries describe the
  state after more than one code package. For example, the `internal/memops/fileadapter/` row of
  [Module map](../ACTIVE_DESIGN/architecture-delta/module-map.md) covers P12's `opstate`, P19's
  moves and P20's `sqliteadapter`. Until P24 lands, the contract documents lag the code, and each
  code package's commit body says that P24 updates them. The plan that landed at `253f927` did the
  same.
- **Delta links.** Each fenced passage is written relative to its target. For example,
  [§2.1](../ACTIVE_DESIGN/spec-delta/2-1-storage-layout.md) links `../../3-core-algorithms/…` from
  `SPEC/2-data-model/2.1-storage-layout/index.md`. P24 applies every passage verbatim, with no
  rebasing.
- **SPEC leaf slugs stay; a ROADMAP item records the rename.** Eight leaves get new headings but
  keep their slugs: §2.2, §2.3, §2.4, §2.5.1, §2.5.2, §3.11 per-turn, §3.11 per-day and §8.3. The
  design's entry headings link those slugs. Two readers use the design until the commit that lands
  the plan deletes it: `check-design --deltas-applied` and the post-plan reviewers. Renaming the
  slugs inside this plan would break the design's links while they still read it. P24 adds the
  ROADMAP item.
- **ROADMAP.** The superseded ticket "Memory store backend: SQLite in place of git-backed files."
  leaves in the Before-P1 commit, so no package edits it. ROADMAP tickets are cited by heading and
  their lines by quoted text, never by line number: the tree's line numbers move with every
  ROADMAP edit.
- **Stored formats.** No package changes a stored format of the git backend.
  `archive/index.jsonl` keeps its form (P18). A format change needs a home-format migration
  (CONVENTIONS
  [Pre-production](../PROJECT_DOCS/CONVENTIONS/repo-state/pre-production-no-transition-scaffolding.md)).
  A package that finds it needs one reports it instead of making it.
- **Version.** P26 bumps `Substrate` (`internal/version/version.go:29`) from `0.2.10` to
  `0.2.11`, once for the plan
  ([Versioning and acceptance](../PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md)).
  P26 is the plan's last package that changes the service or port; P26a changes only scripts
  under `tools/test/`.
- **Measurement before and after** (the [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md)
  code entry). P1 runs `just DURATION=28d sim` at the plan base before any edit, and records the
  wall time in its commit body. P28 runs it again after P27, the last package the design names, and
  records both wall times and the second run's `verify_ms` histogram in its commit body. The wall time is the
  number on the `--- PASS: TestSim (…s)` or `--- FAIL: TestSim (…s)` line. A failing run is still
  recorded, together with its outcome.
- **Sim harness gate.** This plan changes files under `internal/`, so P28 runs
  `just DURATION=1d sim-fidelity` before the post-plan review
  ([Sim harness gates](../PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)).
- **The design is deleted**, with its `ACTIVE_DESIGN/` tree, in the commit that lands the plan.

