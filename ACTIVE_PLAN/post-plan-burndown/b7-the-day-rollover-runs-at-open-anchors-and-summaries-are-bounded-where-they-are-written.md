# B7 The day rollover runs at open; anchors and summaries are bounded where they are written

- **Fixes:** PR-03, PR-04, PR-02 (rollover after Reconcile for writing verbs, R7-W4), PR-51 (the
  anchor and summary tickets), PR-50 (the "history-repository" variant).
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `cmd/main.go`, `cmd/serve.go`; `internal/turn/projection.go`, `internal/turn/closure.go`,
  `internal/verify/records.go`, `internal/memops/memops_model.go` (the anchor length bounds as
  named constants beside `AnchorProjectionMax`), their tests; ARCHITECTURE
  `recurring-patterns/the-model-drafts-deterministic-code-writes.md` (topic-tag and
  closing-summary rows), `mechanisms/sqlite-backend.md` (the rollover's open-time run); ROADMAP
  Near-term "Anchor projection can emit an anchor `mempro verify` rejects." and "Closing summaries
  are not length-bounded before they are written." (both removed: this item accomplishes them).
- **Work.** `serve`, `index rebuild` and `archive recover` run the day rollover
  (`MaybeDayBarrier`) after Reconcile and before their own work; at `serve`, a failure refuses to
  open, exiting non-zero with the check the error names. The projection never projects a symbol
  outside the anchor length bounds; the next-ranked symbol takes its place. The closing summary is
  cut at a rune boundary to `spine.entry-max-chars` before the write. `verify`'s bound and the
  projection's read one pair of constants.
- **Facts.**
  - `git grep -n 'MaybeDayBarrier(' -- '*.go' ':!*_test.go' ':!internal/memops/*'` →
    `internal/turn/phases.go:84` only.
  - `grep -n 'n < 3' internal/verify/records.go` → `:67`, `n < 3 || n > 50` as literals.
  - `sed -n 270,276p internal/turn/closure.go` → `rec.Summary = summary`, no length check.
  - `internal/turn/projection.go:46` `ProjectAnchors(syms, max, turn)`.
- **Test entry.**
  - New `TestServeRefusesOpenOnFailedRollover`: shows SPEC §4.5.8 (5) "refuses to open". Integration
    through the built binary: a store whose last commit is on an earlier day and whose project record
    fails the record check (the setup `TestSealRefusesInvalidProjectRecord` uses, `seal_test.go:59`);
    `serve` exits non-zero naming the check and never listens. Fails on a rollover left to the first
    turn.
  - New `TestArchiveRecoverSealsPendingDayFirst` (`cmd`): shows the rollover's order. A store with
    an unsealed earlier day and an archived thread; `archive recover` on a later day; `store dump
    --day` of the earlier day does not hold the recovered thread's registry record. Integration,
    through the built binary. Fails on a verb that writes before the seal.
  - New `TestProjectAnchorsSkipsOutOfBoundSymbols` (`internal/turn`): a top-ranked 64-character
    path is not projected and the next symbol is. Unit (the projection is tricky logic). Oracle:
    the bounds `verify` checks. Fails on a projection that truncates the symbol instead.
  - New `TestClosureBoundsSummary` (`internal/turn`), on `TestClosure_DecayedThreadClosesResolved`'s
    setup: a 300-byte multi-byte summary draft is written as at most `spine.entry-max-chars` bytes,
    valid UTF-8, a prefix of the draft. Unit. Fails on a byte cut mid-rune or no cut.
- **Check:** `just test-run ./internal/turn 'TestProjectAnchorsSkipsOutOfBoundSymbols|TestClosureBoundsSummary'`
  and `just test-run ./cmd 'TestServeRefusesOpenOnFailedRollover|TestArchiveRecoverSealsPendingDayFirst'`
  fail before the change completes.
- **Done-line:** `just test`, `just docs-check-links`, `just roadmap-check`,
  `just devpro-check-roadmap` pass.

