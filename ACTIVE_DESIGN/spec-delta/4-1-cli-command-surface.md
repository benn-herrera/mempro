# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**As it stands:**

```markdown
- `mempro thread show <thr_id>` — print the thread's registry record ([§2.2](../2-data-model/2.2-thread-registry-record-schema-spine-jsonl/index.md)) as one JSONL line, the same under either backend. Exits with status 2, naming the id, when no thread has it; any other failure exits 1. A read: it changes nothing in the store and runs no startup recovery, so it is safe while the memory service runs.
```

**Becomes:**

```markdown
- `mempro thread show <thr_id>` — print the thread's registry record ([§2.2](../2-data-model/2.2-thread-registry-record-schema-spine-jsonl/index.md)) as one JSONL line. Exits with status 2, naming the id, when no thread has it; any other failure exits 1. A read: it changes nothing in the store and runs no startup recovery, so it is safe while the memory service runs.
- `mempro store days` — list the sealed days of permanent history ([§3.11](../3-core-algorithms/3.11-memory-store-commit-cadence/index.md)), oldest first, one JSONL line per day: its UTC date, its day index ([§4.5.8](4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md) (5)) and the life events recorded with it ([§2.1](../2-data-model/2.1-storage-layout/index.md)), each naming its kind (`thread` or `project`), its id, its event (`created`, `retired` for a closed thread, or `archived`) and its instant. A store with no sealed day prints nothing and exits 0. A read, as `thread show` is.
- `mempro store dump [--day <YYYY-MM-DD>]` — print the store's authoritative records ([§2.1](../2-data-model/2.1-storage-layout/index.md)): thread registry records, thread metadata, excerpts, project metadata, archive entries and directive files, one JSONL line per record naming its kind and key, ordered by kind and then key. Without `--day`, the records as of the last commit point; with it, as they stood after that UTC day's seal. Derived records and the tracked-file index and content are not printed. A day that is not sealed exits with status 2, naming the day; any other failure exits 1. A read, as `thread show` is.
```

