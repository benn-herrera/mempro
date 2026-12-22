# B3 ARCHITECTURE, CONVENTIONS and ROADMAP against the repository

- **Fixes:** PR-17, PR-43, PR-44 (R8-N2, R9-3, R9-5), PR-45, PR-51 (R5-07).
- **Agent:** `devpro:prompt-engineer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** ARCHITECTURE `plugin-route/tense.md`, `acceptance-run-mechanics.md`,
  `anti-patterns-to-push-back-on.md` (the live-run row),
  `testing-as-the-measurement-instrument/event-log-format.md` (`recall` and `archive` rows),
  `plugin-route/injection-handling.md`, `mechanisms/model-access-and-inference-telemetry.md`
  (Readiness bullet); CONVENTIONS `before-a-change.md`; `ROADMAP.md` '"Not built" markers outside
  the CONVENTIONS form'.
- **Work.**
  - PR-17: `tense.md` marks embedding through a released opencode "Not built (ROADMAP A12a)": the
    plugin calls `experimental.generate.embed` (`index.ts:571-572`), which v2.6.6 lacks. It adds
    that the captured hook inputs the tests read are v2.6.4's (`index.test.ts:25,34`), which v2.6.6
    leaves unchanged.
  - PR-43: `acceptance-run-mechanics.md` names no model id or host
    (`nomicai-modernbert-embed-base-bf16`, `reaper.local` go) and points at the recipes using
    `LIVE_ENV`; the anti-pattern row's live-run list does the same.
  - PR-44: the `recall` and `archive` rows of `event-log-format.md` match the emitters — drop the
    `measure.go:1689` citation, add `recall.W1-diag-tally` (`measure.go:726`), drop `archive.skip`
    and `archive.error` (`git grep -n LogCategoryArchive -- internal ':!*_test.go'` → `archived`,
    `under-drain`, `recovered` only). `injection-handling.md`'s "Not built (ROADMAP A6)" marker moves
    ahead of the sentence on picking injected content out (`index.ts:259-261` sends none). The
    Readiness bullet says a `connect` that gets a refusal is retried too (`index.ts:433-443`).
  - PR-45: the metrics rule
  becomes its outcome — new code's latencies and counts reach the simulation's metrics output or an
  event-log line.
  - R5-07: the ROADMAP ticket keeps only sites in neither CONVENTIONS form
  ("Not built:" or "(not built)"), without "naming its ticket, or file the ticket it lacks" and
  without its "Name no ticket" list; with no such site left, the ticket is removed.
- **Facts.** `git grep -n -e unmodified -e 'v2\.6\.6' -- PROJECT_DOCS/ARCHITECTURE` →
  `tense.md:14,21`. `git grep -n 'internal/metrics' -- PROJECT_DOCS/CONVENTIONS` →
  `before-a-change.md:15`. `git grep -n -l 'mempro/internal/metrics"' -- '*.go' ':!*_test.go'` →
  no production importer.
- **Done-line:** `just docs-check-links`, `just roadmap-check`, `just devpro-check-roadmap` pass.

