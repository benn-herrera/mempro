# [Crash recovery and the turn and history repositories](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/index.md)

**As it stands:**

```
Standard pattern: THESIS "The building blocks", row "Durability and crash recovery".
```

**Becomes:**

```
Standard pattern: THESIS "The building blocks", row "Durability and crash recovery".

This is the git backend's mechanism, inside `internal/memops/fileadapter`. The SQLite backend
meets the same SPEC §4.5.8 outcomes with transactions (see "SQLite backend").
```

**As it stands:**

```
disposable, and the history repository, day-grain and permanent (cadence, cost bar and ≤1-turn
```

**Becomes:**

```
disposable, and the history repository, day-grain and permanent (cadence: "Commit cadence"; cost bar and ≤1-turn
```

**As it stands:**

```
- [Mechanism names](mechanism-names.md)
```

**Becomes:**

```
- [Mechanism names](mechanism-names.md)
- [Commit cadence](commit-cadence.md)
```

