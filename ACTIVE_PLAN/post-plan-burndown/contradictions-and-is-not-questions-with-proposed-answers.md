# Contradictions and "is not" questions, with proposed answers

Each was checked against the code at the evidence named. Entries whose answer the review document
settles are not repeated here.

- PR-09: SPEC §4.5.8 (9) "exactly one sealed day exists per day" against §3.11's folded gap days
  (`seal.go:45` seals `today()-1` alone, folding any gap) → "no day is sealed twice"; §2.1 "every
  sealed day"; ARCHITECTURE `acceptance-run-mechanics.md:53` the same.
- PR-17: ARCHITECTURE `plugin-route/tense.md` "runs under unmodified opencode" and "written and
  tested against" v2.6.6, against `opencode-plugin/index.ts:571-572` calling
  `experimental.generate.embed`, which v2.6.6 lacks, and test captures from v2.6.4
  (`index.test.ts:25,34`) → a "Not built" marker on embedding through a released opencode (ROADMAP
  A12a), and a clause that the captured hook inputs are v2.6.4's, which v2.6.6 leaves unchanged.
- PR-27: SPEC §4.5.8 (7) refuse-to-open on corrupt permanent history against `Reconcile`
  (`turn.go:191-260`), which reads no history table → ARCHITECTURE marks it "Not built"; no
  check is added at open.
- PR-32: SPEC ties every budget to `context.token-budget`, against `service.go:433-466` (`ceilingFor`)
  taking the model's limits → §3.1 states the ceiling as the smaller of `context.token-budget` and
  the model's context window less its output reserve; §1.9 lists the model's limits as crossing;
  "the host last marked it" becomes "since the host last reset that count".
- PR-35: SPEC §8.2.2 passes `[embedding] model` through unchanged yet defines opencode's
  `provider/model` grammar, against `cmd/serve.go:85` (`settings.embedding()`) refusing a value
  without `/` → the reference is opaque to the memory service; the grammar moves to ARCHITECTURE
  "Model access and inference telemetry"; the code check goes.
- PR-37: SPEC §8.2 "mempro writes only the entries named in §8.1" against §8.1 "writes none" and
  `opencode-plugin/install.go:11-20` (the plugin file only) → §8.2 says mempro writes nothing into
  opencode's configuration.
- PR-38, left alone: SPEC §8.1's `config.toml` template, which `cmd/init.go` does not write, is
  already marked where CONVENTIONS "Document conventions" puts the marker — ARCHITECTURE
  `plugin-route/integration-shape.md:115` "Not built (ROADMAP A12): the `config.toml` template" —
  and SPEC "needs no such marker". Nothing changes.
- PR-40: README "A service restart loses the current thread" against ARCHITECTURE "Start order and
  resume" (only the working set reloads) → README states what a restart loses: the in-run history
  and the turn counter.
- PR-42: ARCHITECTURE "The boundary is the compiler's", against
  `internal/memops/sqliteadapter/internal/` holding only `schema/` → both sentences say only the
  schema is internal, and an import test (beside `internal/clock/reads_test.go`) enforces the
  import rule.
- PR-43: ARCHITECTURE `acceptance-run-mechanics.md` names `nomicai-modernbert-embed-base-bf16` and
  `reaper.local`, against `justfile:441` (`Qwen3-Embedding-8B`) and `imp.local` → state no model id
  or host; point at the recipes that use `LIVE_ENV`.
- PR-44: `event-log-format.md` cites `measure.go:1689`, omits `recall.W1-diag-tally`
  (`measure.go:726`), and lists `archive.skip` and `archive.error`, which no code emits
  (`git grep -n LogCategoryArchive -- internal ':!*_test.go'` → `archived`, `under-drain`,
  `recovered` only) → the rows match the emitters. `injection-handling.md` states an unbuilt step
  above its "Not built (ROADMAP A6)" marker (`index.ts:259-261` sends no injection content) → the
  marker moves ahead of it. A `connect` answered with an HTTP error is retried
  (`index.ts:433-443`) → "Model access and inference telemetry" says a refusal is retried too.
  `languages.md` says the `tools/` scripts run through runner targets; the capture relay starts
  from a function `stage-integration-test.sh:194` writes → "or through functions those targets
  generate".
- PR-52 (R9-2): the compaction hook answers a background summary when stored messages cannot be
  read (`index.ts:733-750`) → settled by what opencode v2.6.6 does when the hook fails for a
  foreground compaction (B14 reads `../opencode` at its tag).
- PR-25, "is not": SPEC §8.2.2's `[store] backend` offers a choice past THESIS "One embedded
  database" → SPEC moves; THESIS stays.
- PR-12: SPEC §8.1 names only `directives/defaults.md` as seeded, against
  `internal/directive/seed.go:24-36` also writing `directives/user.md` where absent → SPEC §8.1
  adds `user.md`, seeded where absent (the alternative: `init` stops seeding it). B10 implements
  the answer given.

