### Memory consolidation

Built: `MemoryOps.Consolidate` runs a WAL checkpoint (see "SQLite backend", "Maintenance"), and `measure.RebuildTrees` rebuilds the within-thread summary trees. Only the simulation's day off (the harness's `SleepCycle` step) runs both; outside the simulation nothing runs either (ROADMAP "No production trigger for consolidation"). SPEC §3.10.8's content-retention keep/toss stage, which cites this section by name, is not built (ROADMAP Far-horizon, "Memory consolidation").

