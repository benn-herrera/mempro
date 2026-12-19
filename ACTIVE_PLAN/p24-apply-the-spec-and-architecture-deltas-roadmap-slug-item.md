# P24 Apply the SPEC and ARCHITECTURE deltas; ROADMAP slug item

- **Lifetime:** persistent. **Rating:** mechanical.
- **Design:** every entry under [SPEC delta](../ACTIVE_DESIGN/spec-delta/index.md) and
  [ARCHITECTURE delta](../ACTIVE_DESIGN/architecture-delta/index.md). Facts: F5.
- **Scope:**
  - Apply each pair to its target verbatim.
  - Create `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md` and
    `PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/commit-cadence.md`
    from their fenced text.
  - Delete
    `PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.3-memory-store-validation-in-automatic-git-operations/no-git-pre-commit-hook-is-installed.md`.
    The [§8.3](../ACTIVE_DESIGN/spec-delta/8-3-memory-store-validation-at-commit.md) and
    [SPEC entry point](../ACTIVE_DESIGN/spec-delta/spec-entry-point.md) pairs remove its two inbound
    links.
  - `ROADMAP.md`, category `## Maintenance`: add the ticket
    `### SPEC leaf slugs predate their headings.`, with this text: "The leaves for §2.2, §2.3,
    §2.4, §2.5.1, §2.5.2, §3.11 per-turn, §3.11 per-day and §8.3 keep directory and file names
    drawn from headings they no longer carry. A rename moves each leaf to the slug of its current
    heading and updates every inbound link; `just docs-check-links` confirms them."
- **Check:** `git grep -n -E '(^|[^/])internal/(store|autogit|recovery)\b' -- PROJECT_DOCS` →
  empty.
- **Done-line:** `just devpro-check-design-deltas-applied` reports every pair landed.
  `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap` pass.

