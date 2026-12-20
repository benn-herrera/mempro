# [Topic-tag mechanics](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/topic-tag-mechanics.md)

**As it stands:**

```markdown
thread it reads `threads/thr_<n>/` (frontmatter from `thread.md`; body assembled from the
recent-excerpt window and, when needed, from `folio.jsonl`), truncates it to its active-threads
```

**Becomes:**

```markdown
thread it reads the thread through the port (its metadata, and a body assembled from its
recent-excerpt window), truncates it to its active-threads
```
