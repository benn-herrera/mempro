# [§3.9.1 Persistent storage and retention](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)

**As it stands:**

```
File content is kept only as long as composition needs it. The tracked-file store is held in the
store working tree and the turn repository, which is deleted at each day rollover; the history
repository never holds it.
```

**Becomes:**

```
File content is kept only as long as composition needs it; permanent history never holds it.
```

