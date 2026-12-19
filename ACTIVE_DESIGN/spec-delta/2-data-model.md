# [§2 Data model](../../PROJECT_DOCS/SPEC/2-data-model/index.md)

**As it stands:**

```
storage. The storage layout and the record, symbol and log formats this implementation uses are in
ARCHITECTURE "Storage and record formats" and "Event log format"; directive files
```

**Becomes:**

```
storage. The storage layout and the record, symbol and log formats each backend uses are in
ARCHITECTURE "Storage and record formats" (git), "SQLite backend" and "Event log format"; directive files
```

**As it stands:**

```
- [§2.2 Thread registry record schema (`spine.jsonl`)](2.2-thread-registry-record-schema-spine-jsonl/index.md)
- [§2.3 Thread file format (`threads/thr_<id>/`)](2.3-thread-file-format-threads-thr-id.md)
- [§2.4 Symbol index schema (`symbols.jsonl`)](2.4-symbol-index-schema-symbols-jsonl.md)
```

**Becomes:**

```
- [§2.2 Thread registry record schema](2.2-thread-registry-record-schema-spine-jsonl/index.md)
- [§2.3 Thread record](2.3-thread-file-format-threads-thr-id.md)
- [§2.4 Symbol index](2.4-symbol-index-schema-symbols-jsonl.md)
```

