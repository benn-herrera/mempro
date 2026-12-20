# P36 The turn crash points are walked under SQLite

- **Lifetime:** shipped (the harness is shipped code:
  [Sim harness gates](../../PROJECT_DOCS/CONVENTIONS/plan-execute-process/sim-harness-gates.md)).
  **Rating:** mechanical.
- **Review:** R7.
- **Facts:**
  - `internal/turn/turn.go:33-34` registers `turn.postJournalPreCanonical` and
    `turn.betweenCanonicalRenames` in the turn pipeline, so both backends cross them.
    `turn.postJournalPreCanonical` is at `internal/turn/phases.go:241`, after the response is
    journaled (`:236`).
  - `TestCrashMatrix_WTurn` (`internal/scenarios/crash_matrix_test.go:248`) walks them, with rows at
    `:256` (`postJournalPreCanonical`, hit 0) and `:259-261` (`betweenRenames.k1`–`k3`, hits 1–3,
    under a three-thread response). It builds the home with `backend.Default` (`:267`, `:283`).
  - `TestCrashMatrix_SQLiteTurn` (`:408`) has three rows (`:416-418`), each on an adapter crash
    point, under a one-thread response (`:423-424`). Each row carries `preserved bool`, which the
    test checks against `rep.PreservedContentPath` and against the prompt's bytes.
  - `crashScenarioCoverage` (`:60`) maps both turn points to `scenarios.TestCrashMatrix_WTurn` only
    (`:62-63`).
  - [§4.5.8](../../PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)
    (9): every crash point is exercised "under each backend".
- **Scope** (`internal/scenarios/crash_matrix_test.go`):
  - `TestCrashMatrix_SQLiteTurn` gains four rows, each `preserved: true`:
    `postJournalPreCanonical` (`turn.postJournalPreCanonical`, hit 0), and `betweenRenames.k1`,
    `k2` and `k3` (`turn.betweenCanonicalRenames`, hits 1–3).
  - Each row names its response. The `betweenRenames` rows use `TestCrashMatrix_WTurn`'s
    three-thread response (`thr_1`, `thr_2`, `thr_3`), so the point is crossed three times. The
    existing rows keep the one-thread response.
  - `crashScenarioCoverage` names both scenarios for the two turn points.
- **TEST:** the four new rows are the test.
  - Behavior: SPEC §4.5.8 (9) and the durability bar: a torn turn under SQLite rolls back whole,
    and its journaled bytes are preserved.
  - Tier: integration (the real turn pipeline through `turn.RunWithInfo`).
  - Oracle: `SnapshotTurnOracle`, taken before the crash; `AssertPostRecovery` compares against
    it.
  - Fails on: a `write` that commits each turn write on its own after the first. Rows k2 and k3
    then leave a partial turn behind, which the oracle rejects.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
