# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**As it stands:**

```
- `mempro index rebuild` — regenerate derived files from authoritative files ([§2.1](../2-data-model/2.1-storage-layout/index.md)).
- `mempro index check` — validate derived files match authoritative files; non-zero on mismatch.
```

**Becomes:**

```
- `mempro index rebuild` — regenerate derived records from authoritative records ([§2.1](../2-data-model/2.1-storage-layout/index.md)).
- `mempro index check` — validate derived records match authoritative records; non-zero on mismatch.
```

**As it stands:**

```
- `mempro verify` — full structural validation.
```

**Becomes:**

```
- `mempro verify` — full structural validation, including that every archived thread's bytes are present and match the hash recorded at archival ([§3.8.1](../3-core-algorithms/3.8-cold-storage/3.8.1-mechanism.md)).
```

**As it stands:**

```
- `mempro archive list` / `mempro archive recover <thr_id>` — cold-storage archive ([§3.8.3](../3-core-algorithms/3.8-cold-storage/3.8.3-restore.md)).
- `mempro serve` — run the memory service in the foreground until stopped: open the store
```

**Becomes:**

```
- `mempro archive list` / `mempro archive recover <thr_id>` — cold-storage archive ([§3.8.3](../3-core-algorithms/3.8-cold-storage/3.8.3-restore.md)).
- `mempro thread show <thr_id>` — print the thread's registry record ([§2.2](../2-data-model/2.2-thread-registry-record-schema-spine-jsonl/index.md)) as one JSONL line, the same under either backend. Exits with status 2, naming the id, when no thread has it; any other failure exits 1. A read: it changes nothing in the store and runs no startup recovery, so it is safe while the memory service runs.
- `mempro serve` — run the memory service in the foreground until stopped: open the store
```

