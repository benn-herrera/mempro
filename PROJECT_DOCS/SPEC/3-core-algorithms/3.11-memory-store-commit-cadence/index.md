### 3.11 Memory store commit cadence

Policy: **a turn's writes reach a commit point together at turn close; each day rollover seals the
day before it into permanent history at most once**, the store's day-grain career record. How each backend commits:
ARCHITECTURE "Commit cadence" (git) and "SQLite backend".

Contents:

- [§3.11 Per-turn](per-turn-turn-repository.md)
- [§3.11 Per-day](per-day-history-repository.md)
- [§3.11 gc cadence](gc-cadence.md)
- [§3.11 Durability](durability.md)
