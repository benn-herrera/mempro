# [Key abstractions](../../PROJECT_DOCS/ARCHITECTURE/key-abstractions.md)

**As it stands:**

```markdown
| **Thread registry record** | authoritative thread bookkeeping (id, project, anchors, summary, state, timestamps, turn_count, recall_fires) (under the git backend, one line of `spine.jsonl`) | "Storage and record formats" |
| **Thread** | the turns, not necessarily consecutive, that work on one specific problem (SPEC §1.1, §3.2); identified by `thr_<n>` (stable forever); its metadata, serial turn excerpts and a tracked-file store (under the git backend, a directory holding `thread.md` with YAML frontmatter) | "Storage and record formats" |
```

**Becomes:**

```markdown
| **Thread registry record** | authoritative thread bookkeeping (id, project, anchors, summary, state, timestamps, turn_count, recall_fires) | "Storage and record formats" |
| **Thread** | the turns, not necessarily consecutive, that work on one specific problem (SPEC §1.1, §3.2); identified by `thr_<n>` (stable forever); its metadata, serial turn excerpts and a tracked-file store | "Storage and record formats" |
```

**As it stands:**

```markdown
| **`MemoryOps` port** | the conceptual operations interface (`internal/memops`) the application layer depends on. One adapter per backend (`fileadapter`, git; `sqliteadapter`, SQLite); callers depend only on the interface. | port-and-adapter |
```

**Becomes:**

```markdown
| **`MemoryOps` port** | the conceptual operations interface (`internal/memops`) the application layer depends on. One adapter implements it (`sqliteadapter`, SQLite); callers depend only on the interface. | port-and-adapter |
```

