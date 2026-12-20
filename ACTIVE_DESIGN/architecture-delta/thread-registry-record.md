# [Thread registry record](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/thread-registry-record-spine-jsonl/index.md)

**As it stands:**

```markdown
### Thread registry record (`spine.jsonl`)

The file `spine.jsonl` holds the thread registry: one JSON object per line, sorted by `id`, so
diffs stay line-grain.
```

**Becomes:**

```markdown
### Thread registry record

The thread registry holds one record per thread, keyed by `id`, stored as JSON text in this
shape (see "SQLite backend").
```

**As it stands:**

```markdown
  recall_fires: number;              // recall matches that led to a fetch; orders each symbol's thread lists in symbols.jsonl
```

**Becomes:**

```markdown
  recall_fires: number;              // recall matches that led to a fetch; orders each symbol's thread lists in the symbol index
```

**As it stands:**

```markdown
the registry slot are generated from the record alone (SPEC §2.2, §2.2.2); without the stored copy, composing a request would read every `thread.md`.
```

**Becomes:**

```markdown
the registry slot are generated from the record alone (SPEC §2.2, §2.2.2); without the stored copy, composing a request would read every thread's metadata.
```

