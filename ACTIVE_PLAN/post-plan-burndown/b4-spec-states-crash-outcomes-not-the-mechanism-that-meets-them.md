# B4 SPEC states crash outcomes, not the mechanism that meets them

- **Fixes:** PR-29. Waits on cold read 2.
- **Agent:** `devpro:prompt-engineer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** SPEC `3.8-cold-storage/3.8.1-mechanism.md`,
  `4.5.8-startup-recovery-after-unclean-shutdown.md` ((5), (6), "Roll-forward completion").
- **Work.** SPEC states the outcome — a crash loses nothing committed, leaves no half-archived
  thread, and the next open finishes the rollover — in place of "recorded durably before any thread
  is removed" and "completed forward"; ARCHITECTURE's one-transaction account stays.
- **Facts.** `git grep -n -i -e durably -e 'completed forward' -e 'roll-forward' -- PROJECT_DOCS/SPEC`
  → `3.8.1-mechanism.md:4`, `4.5.8-…:37,61,63,77`.
- **Done-line:** `just docs-check-links` passes.

