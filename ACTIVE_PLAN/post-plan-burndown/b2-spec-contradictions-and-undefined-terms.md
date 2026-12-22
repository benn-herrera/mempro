# B2 SPEC contradictions and undefined terms

- **Fixes:** PR-09, PR-15, PR-26, PR-27, PR-31, PR-32, PR-37.
- **Agent:** `devpro:prompt-engineer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** SPEC leaves `1.9-the-host-boundary.md`, `3.0.4-turn-boundaries-and-per-turn-engagement-coalescing.md`,
  `3.1-working-set-composition/index.md`, `2.6.1-recognized-parameters.md` (the
  `context.token-budget` comment), `4.5.8-startup-recovery-after-unclean-shutdown.md` ((9)),
  `2.1-storage-layout/index.md` ("every completed day"), `5.1.1-format.md`,
  `8.2-configuration-sources-and-precedence/index.md`; ARCHITECTURE leaves
  `acceptance-run-mechanics.md`, `plugin-route/hook-driven-turn-phases/index.md`
  (`IngestModelResponse` row), `mechanisms/memory-vetting.md` (its present-tense "protected … by
  … permanent history", PR-26), `mechanisms/sqlite-backend.md` (PR-27); `ROADMAP.md` U3.
- **Work.**
  - PR-09: SPEC §4.5.8 (9) says "no day is sealed twice", §2.1 "every sealed day", and
    `acceptance-run-mechanics.md:53` the same, in place of "exactly one sealed day per day".
  - PR-27: ARCHITECTURE marks SPEC §4.5.8 (7)'s refuse-to-open on corrupt permanent history "Not
    built"; no check is added at open.
  - PR-32: SPEC §3.1 states the ceiling as the smaller of `context.token-budget` and the model's
    context window less its output reserve (`service.go:433-466`, `ceilingFor`); §2.6.1's comment
    agrees; §1.9 lists the model's limits as crossing; "since the host last marked it" becomes
    "since the host last reset that count".
  - PR-37: SPEC §8.2 says mempro writes nothing into opencode's configuration
    (`opencode-plugin/install.go:11-20` writes the plugin file only).
  - PR-15 (settled): drop SPEC's self-citation in §5.1.1; "Not built" on stripping the tag from
    what opencode stores and shows; ROADMAP U3 also holds SPEC's question of whether the tag stays.
  - PR-26 (settled): "Not built" on reversibility through permanent history.
  - PR-31 (settled): §1.9 names each model request's message list as crossing — each message's id,
    role, a response's text and its tool-call ids — and the host's obligation: every request of a
    turn carries that turn's messages from its user message on, in order, under the ids the host
    reported; §3.0.4 states that a turn opens and closes as those requests show.
- **Facts.** `git grep -n -i -e 'one sealed day' -e 'marked it' -e 'only the entries named' --
  PROJECT_DOCS` → `4.5.8-…:104`, `acceptance-run-mechanics.md:53`, `1.9-the-host-boundary.md:17`,
  `8.2-…/index.md:4-5`, and `per-day.md:5` ("at most one sealed day a day", which agrees with
  folding and stays). `5.1.1-format.md:41-43` holds the outcome, the U3 Open line and
  `([§5.1](index.md))`. `git grep -n 'U3' -- ROADMAP.md` → U3 asks only about anchors and a recall
  tool.
- **Done-line:** `just docs-check-links`, `just roadmap-check`, `just devpro-check-roadmap` pass.

