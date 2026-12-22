# Kickoff decisions

- **Lifetimes.** P2, P3 and P4 are shipped: they change the memory service (`internal/`) and the
  calibration constants. P1 and P5 are persistent: recipes, test scripts, the session guide,
  documents and ROADMAP.md. The plan holds shipped packages, so it ends with P6 (post-plan review)
  and the `## Post-plan burndown` section.
- **Stops.** Every stop below ends the plan's run at that point: the package reports what the stop
  names and commits nothing further. None is a planning blocker.
- **Delta check.** The package that lands last — the last burndown item, or P7 where it drafts
  none — runs `just devpro-check-design-deltas-applied` in its closing step. Pass: `pairs: 4,
  landed: 4`. The new leaf [Live-session stage](../ACTIVE_DESIGN.md#live-session-stage) is not a
  pair; P1 applies it and `just docs-check-links` confirms its index links.
- **Landing.** The semver PATCH bump in `internal/version`
  ([Versioning and acceptance](../PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md))
  has landed (`Substrate = "0.2.13"`, commit `4a64b46`) and is not repeated. The commit that lands
  the last burndown item deletes `ACTIVE_DESIGN.md`, `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and
  `ACTIVE_PLAN_REVIEW.md`.
- **P7, the drafting ticket.** Lifetime persistent, rating expert. Its work is the development
  skill's drafting-ticket work (`devpro:architect` drafts the items from `ACTIVE_PLAN_REVIEW.md`;
  one `devpro:prompt-engineer` usability review over them; the revision). Done-line:
  `just devpro-check-plan` reports no problems. Its body below holds only the line the skill gives
  it until the review lands.

