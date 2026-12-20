# [Acceptance-run mechanics](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md)

**As it stands:**

```markdown
- `STORE_BACKEND` selects the memory-store backend for `just sim`, `sim-baseline`, `sim-fidelity`
  and `sim-profile`; empty is the default backend. The metrics blob carries the backend as the
  `store_backend` label. The baseline comparison compares backend-specific keys (a named set in
  `metric_keys.go`) only when the run's and the baseline's `store_backend` labels match, and an
  unlabeled baseline is the default backend's; every other key is compared across backends.
```

**Becomes:**

```markdown
- Every run's store is SQLite; the metrics blob names no backend, and the baseline comparison
  compares every key outside its noise set.
```

**As it stands:**

```markdown
  operation, discards in-memory state (under the SQLite backend, closing the database, which
  abandons its open transaction) and drives `Reconcile` against the on-disk result, under each
  backend. The matrix
  covers every registered crashpoint (`crashScenarioCoverage` is the table): the turn orderings,
  every rollover step, every archival sub-window, standalone archival, recovery internals and
  turn-repository init under the git backend, and the SQLite backend's points (see "SQLite
  backend"). Each fixture asserts the full invariant suite plus
  `VerifyThreadMetaMatchesSpine`, at most one turn of loss against a pre-crash baseline, exact
  journal bytes, empty `RevertedPaths` on rollover and archival paths, exactly one sealed day per
  day, and an
  idempotent second `Reconcile`. The matrix is unit-grade (synthetic store directories; it runs in `just test`); `TestSimBarrier2Day`, in the sim package, adds a 2-day run configuration
  that crosses a rollover.
```

**Becomes:**

```markdown
  operation, discards in-memory state (closing the database, which abandons its open transaction)
  and drives `Reconcile` against the on-disk result. The matrix covers every registered crashpoint
  (`crashScenarioCoverage` is the table): the turn orderings and the points "SQLite backend"
  names. Each fixture asserts the full invariant suite plus `VerifyThreadMetaMatchesSpine`, at most
  one turn of loss against a pre-crash baseline, exact journal bytes, exactly one sealed day per
  day, and an idempotent second `Reconcile`. The matrix is unit-grade (synthetic store
  directories; it runs in `just test`).
```

