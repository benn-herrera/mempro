# [ARCHITECTURE entry point](../../PROJECT_DOCS/ARCHITECTURE/entry-point.md)

**As it stands:**

```markdown
  - [Thread registry record (`spine.jsonl`)](storage-and-record-formats/thread-registry-record-spine-jsonl/index.md)
    - [Constraints enforced by `mempro verify`](storage-and-record-formats/thread-registry-record-spine-jsonl/constraints-enforced-by-mempro-verify.md)
  - [Thread directory (`threads/thr_<id>/`)](storage-and-record-formats/thread-directory-threads-thr-id.md)
  - [Symbol index (`symbols.jsonl`)](storage-and-record-formats/symbol-index-symbols-jsonl.md)
```

**Becomes:**

```markdown
  - [Thread registry record](storage-and-record-formats/thread-registry-record-spine-jsonl/index.md)
    - [Constraints enforced by `mempro verify`](storage-and-record-formats/thread-registry-record-spine-jsonl/constraints-enforced-by-mempro-verify.md)
  - [Thread record](storage-and-record-formats/thread-directory-threads-thr-id.md)
  - [Symbol index](storage-and-record-formats/symbol-index-symbols-jsonl.md)
```

**As it stands:**

```markdown
  - [Archive index (`archive/index.jsonl`)](storage-and-record-formats/archive-index-archive-index-jsonl.md)
```

**Becomes:**

```markdown
  - [Archive entry](storage-and-record-formats/archive-index-archive-index-jsonl.md)
```

**As it stands:**

```markdown
  - [Memory vetting](mechanisms/memory-vetting.md)
  - [Crash recovery and the turn and history repositories](mechanisms/crash-recovery-and-the-turn-and-history-repositories/index.md)
    - [Observables](mechanisms/crash-recovery-and-the-turn-and-history-repositories/observables.md)
    - [Turn transaction and journal](mechanisms/crash-recovery-and-the-turn-and-history-repositories/turn-transaction-and-journal.md)
    - [Recovery cases](mechanisms/crash-recovery-and-the-turn-and-history-repositories/recovery-cases.md)
    - [Repository invariants](mechanisms/crash-recovery-and-the-turn-and-history-repositories/repository-invariants.md)
    - [Day rollover](mechanisms/crash-recovery-and-the-turn-and-history-repositories/day-rollover.md)
    - [Mechanism names](mechanisms/crash-recovery-and-the-turn-and-history-repositories/mechanism-names.md)
    - [Commit cadence](mechanisms/crash-recovery-and-the-turn-and-history-repositories/commit-cadence.md)
  - [Memory consolidation](mechanisms/memory-consolidation.md)
```

**Becomes:**

```markdown
  - [Memory vetting](mechanisms/memory-vetting.md)
  - [Memory consolidation](mechanisms/memory-consolidation.md)
```

