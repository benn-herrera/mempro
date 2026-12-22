# B10 Directive files: no parameter read from them; seeded bodies hold only what the model acts on

- **Fixes:** PR-11, PR-12.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert. Before dispatch, the
  session has `devpro:prompt-engineer` word the two seeded bodies; the brief carries them verbatim.
- **Scope:** `internal/directive/entrymax.go` (deleted), `internal/directive/seed.go`,
  `internal/memops/memops_types.go` (the `spine.entry-max-chars` constant beside the other defaults),
  `internal/memops/sqliteadapter/seal.go:225,910`, tests; for the `user.md` question, SPEC
  `8.1-first-run-scaffolding-mempro-init/index.md` or `seed.go`'s `user.md` write, as the user's
  answer to PR-12's question (*Work*) directs.
- **Work.** `spine.entry-max-chars` is a compiled-in constant read where `seal.go` read the file.
  `DefaultsTemplate` and `UserTemplate` seed `parameters: {}` and the supplied bodies: no "spec §"
  pointer, no parameter claim, and (S3) no behavior or role instruction; a body is empty where
  nothing remains. PR-12's `user.md` question, put to the user at approval: SPEC §8.1 names only
  `defaults.md` as seeded, while `seed.go:24-36` also writes `user.md` where absent. Proposed: SPEC
  §8.1 adds `user.md`, seeded where absent; the alternative is that `init` stops seeding it. B10
  implements the answer given.
- **Facts.** `git grep -n -e EntryMaxChars -e DefaultEntryMaxChars -- '*.go'` → `entrymax.go`,
  `seal.go:225,910`. `sed -n 42,76p internal/directive/seed.go` → `E: 8`, `B: 50`,
  `anchors.cap-per-thread`, "Per spec §2.6 … take precedence". `memops_types.go:374` →
  `defaultPctLayerE = 12`, `defaultPctLayerB = 55`.
- **Test entry.** None new: SPEC §2.6.1 fixes the value, and the seal's record check
  (`TestSealRefusesInvalidProjectRecord`) runs through the constant. Existing tests reading
  `EntryMaxChars` or a template's text are deleted with what they test; the done-line run confirms
  no other breaks.
- **Done-line:** `just test` and `just docs-check-links` pass.

