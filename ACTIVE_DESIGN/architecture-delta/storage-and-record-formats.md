# [Storage and record formats](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/index.md)

**As it stands:**

```markdown
SPEC §2 states the records and their outcomes. This section holds the git backend's layout and
record formats; the SQLite backend's are in "SQLite backend".
`mempro verify` enforces the constraints marked below; `mempro index rebuild` regenerates
derived files.

Contents:

- [Store directory layout](store-directory-layout.md)
- [Thread registry record (`spine.jsonl`)](thread-registry-record-spine-jsonl/index.md)
- [Thread directory (`threads/thr_<id>/`)](thread-directory-threads-thr-id.md)
- [Symbol index (`symbols.jsonl`)](symbol-index-symbols-jsonl.md)
```

**Becomes:**

```markdown
SPEC §2 states the records and their outcomes. This section holds the store directory's layout
and each record's fields; how the store keeps them is in "SQLite backend".
`mempro verify` enforces the constraints marked below; `mempro index rebuild` regenerates
derived records.

Contents:

- [Store directory layout](store-directory-layout.md)
- [Thread registry record](thread-registry-record-spine-jsonl/index.md)
- [Thread record](thread-directory-threads-thr-id.md)
- [Symbol index](symbol-index-symbols-jsonl.md)
```

**As it stands:**

```markdown
- [Archive index (`archive/index.jsonl`)](archive-index-archive-index-jsonl.md)
```

**Becomes:**

```markdown
- [Archive entry](archive-index-archive-index-jsonl.md)
```

