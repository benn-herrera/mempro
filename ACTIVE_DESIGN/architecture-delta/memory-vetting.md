# [Memory vetting](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/memory-vetting.md)

**As it stands:**

```markdown
Threads are protected (SPEC §1.8) by the slots and the turn and history repositories; consolidation's content review is not built (see "Memory consolidation",
"The composed request and its slots", "Crash recovery and the turn and history repositories").
```

**Becomes:**

```markdown
Threads are protected (SPEC §1.8) by the slots, the turn transaction and permanent history; consolidation's content review is not built (see "Memory consolidation",
"The composed request and its slots", "SQLite backend").
```

