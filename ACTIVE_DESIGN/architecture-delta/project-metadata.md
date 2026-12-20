# [Project metadata](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/project-metadata.md)

**As it stands:**

```markdown
**`projects/prj_<n>/meta.json`** (authoritative). Two identity levels: the internal handle `id`
```

**Becomes:**

```markdown
**Project metadata** (authoritative). Two identity levels: the internal handle `id`
```

**As it stands:**

```markdown
  thread_count: number;              // not maintained: nothing writes it, so it reads 0; a project's thread count is digest.json's
```

**Becomes:**

```markdown
  thread_count: number;              // not maintained: nothing writes it, so it reads 0; a project's thread count is its digest's
```

**As it stands:**

```markdown
**`projects/prj_<n>/digest.json`** ([derived], regenerated with the other derived files: at the day rollover, archival, restore and `mempro index rebuild`; other-projects slot content):
```

**Becomes:**

```markdown
**Project digest** ([derived], regenerated with the other derived records: at the day seal, archival, restore and `mempro index rebuild`; other-projects slot content):
```

