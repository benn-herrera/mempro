### 3.11 Memory store commit cadence

Policy: **a turn's writes reach a commit point together at turn close; each day rollover seals the
day before it into permanent history at most once**. How the store commits:
ARCHITECTURE "SQLite backend".

Contents:

- [§3.11 Per-turn](per-turn.md)
- [§3.11 Per-day](per-day.md)
- [§3.11 Space reuse](space-reuse.md)
- [§3.11 Durability](durability.md)
