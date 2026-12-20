# [§3.11 Memory store commit cadence](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.11-memory-store-commit-cadence/index.md)

**As it stands:**

```
The memory store is backed by **two** git repositories ([§4.5.8](../../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)): the **turn repository**
(`.git-daily/`, disposable, per-turn) and the **history repository** (`.git/`, permanent, day-grain
career history). Policy: **per-turn commit to the turn repository, day-grain commit to the history
repository**.
```

**Becomes:**

```
Policy: **a turn's writes reach a commit point together at turn close; each day rollover seals the
day before it into permanent history at most once**, the store's day-grain career record. How each backend commits:
ARCHITECTURE "Commit cadence" (git) and "SQLite backend".
```

**As it stands:**

```
- [§3.11 Per-turn (turn repository)](per-turn-turn-repository.md)
- [§3.11 Per-day (history repository)](per-day-history-repository.md)
```

**Becomes:**

```
- [§3.11 Per-turn](per-turn-turn-repository.md)
- [§3.11 Per-day](per-day-history-repository.md)
```

