# [§3.8.2 Storage properties](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.8-cold-storage/3.8.2-storage-properties.md)

**As it stands:**

```
mempro never rewrites the history repository's commits, so archived threads stay restorable
however the repositories are packed.
```

**Becomes:**

```
mempro never rewrites permanent history, so archived threads stay restorable however the store is
compacted.
```

