# [Event log format](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md)

**As it stands:**

```
| `consolidate` | `sleep-cycle` |
```

**Becomes:**

```
| `consolidate` | `sleep-cycle` |
| `store` | (the memory store's commit points, the same names and fields under both backends, `backend=` last on the line with the backend's configured name, so two runs on different backends compare line for line; the `barrier` lines, and the `recovery` lines other than `journal-recovered` and `unrepairable`, are the git backend's own detail) `reconciled` (once per `Reconcile` — `outcome=clean\|repaired`, `rolled-back=` the torn turn's id or `-`, `completed=day-seal\|archival\|-`), `turn-committed` (`turn=`), `turn-released` (`turn=`), `day-sealed` (`day=`, `archived=`), `consolidated` (a `Consolidate` pass — `reason=`), `checkpoint` (`reason=`) |
```

