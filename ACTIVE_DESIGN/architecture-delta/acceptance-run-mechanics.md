# [Acceptance-run mechanics](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/simulation-harness-structure/acceptance-run-mechanics.md)

**As it stands:**

```
- Long-span precision decline is the SPEC §9.1 corpus-saturation floor.
```

**Becomes:**

```
- `STORE_BACKEND` selects the memory-store backend for `just sim`, `sim-baseline`, `sim-fidelity`
  and `sim-profile`; empty is the default backend. The metrics blob carries the backend as the
  `store_backend` label. The baseline comparison compares backend-specific keys (a named set in
  `metric_keys.go`) only when the run's and the baseline's `store_backend` labels match, and an
  unlabeled baseline is the default backend's; every other key is compared across backends.
- Long-span precision decline is the SPEC §9.1 corpus-saturation floor.
```

**As it stands:**

```
  operation, discards in-memory state and drives `Reconcile` against the on-disk result. The matrix
```

**Becomes:**

```
  operation, discards in-memory state (under the SQLite backend, closing the database, which
  abandons its open transaction) and drives `Reconcile` against the on-disk result, under each
  backend. The matrix
```

**As it stands:**

```
  turn-repository init. Each fixture asserts the full invariant suite plus
```

**Becomes:**

```
  turn-repository init under the git backend, and the SQLite backend's points (see "SQLite
  backend"). Each fixture asserts the full invariant suite plus
```

**As it stands:**

```
  journal bytes, empty `RevertedPaths` on rollover and archival paths, exactly one day-commit, and an
```

**Becomes:**

```
  journal bytes, empty `RevertedPaths` on rollover and archival paths, exactly one sealed day per
  day, and an
```
