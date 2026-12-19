# [§3.11 Per-turn](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.11-memory-store-commit-cadence/per-turn-turn-repository.md)

**As it stands:**

```
#### Per-turn (turn repository)

Every turn commits its writes to the turn repository at turn close (the ≤1-turn durability
```

**Becomes:**

```
#### Per-turn

Every turn's writes reach a commit point together at turn close (the ≤1-turn durability
```

