# [§3.8.1 Mechanism](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.8-cold-storage/3.8.1-mechanism.md)

**As it stands:**

```
durably before any thread directory is removed, so a crash mid-batch can be completed. Each
archived thread's bytes stay reachable in the history repository and verifiable against a hash
recorded at archival. The batch leaves the registry in one change and adds a bounded number of
commits, not one per thread. `archive/index.jsonl` (authoritative, sorted by `thr_id`) lists each
archived thread with its summary and anchors as they stood at archival, its project, its archive
time and, once restored, its restore time. Losing the index loses no thread bytes.
```

**Becomes:**

```
durably before any thread is removed, so a crash mid-batch can be completed. Each archived thread's
bytes stay reachable in permanent history and verifiable against a hash recorded at archival. The
batch leaves the registry in one change. The **archive index** (authoritative) lists each archived
thread with its summary and anchors as they stood at archival, its project, its archive time and,
once restored, its restore time. Losing the archive index loses no thread bytes.
```

