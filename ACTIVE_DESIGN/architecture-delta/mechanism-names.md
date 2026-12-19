# [Mechanism names](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/mechanism-names.md)

**As it stands:**

```
Core recovery (`internal/recovery`) only detects
day-rollover and archival cases and returns a typed `RecoveryReport.Pending`
```

**Becomes:**

```
Core recovery (`internal/memops/fileadapter/internal/recovery`) only detects
day-rollover and archival cases and returns a typed pending completion
```

**As it stands:**

```
(`internal/recovery/stamp.go`) finds an already-landed deletion commit by a
```

**Becomes:**

```
(`internal/memops/fileadapter/internal/recovery/stamp.go`) finds an already-landed deletion commit by a
```
