# [Memory consolidation](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/memory-consolidation.md)

**As it stands:**

```markdown
Built: `MemoryOps.Consolidate` packs both git repositories (git gc and repack, SPEC §3.11), and `measure.RebuildTrees` rebuilds the within-thread summary trees. Only the simulation's day off (the harness's `SleepCycle` step) runs both. Outside the simulation, `Consolidate` runs only from the turn-repository loose-object check (see "Mechanism names"), and nothing runs `RebuildTrees` (ROADMAP "No production trigger for consolidation").
```

**Becomes:**

```markdown
Built: `MemoryOps.Consolidate` runs a WAL checkpoint (see "SQLite backend", "Maintenance"), and `measure.RebuildTrees` rebuilds the within-thread summary trees. Only the simulation's day off (the harness's `SleepCycle` step) runs both; outside the simulation nothing runs either (ROADMAP "No production trigger for consolidation").
```

