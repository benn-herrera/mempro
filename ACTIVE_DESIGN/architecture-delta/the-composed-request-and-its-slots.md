# [The composed request and its slots](../../PROJECT_DOCS/ARCHITECTURE/the-composed-request-and-its-slots/index.md)

**As it stands:**

```markdown
  - *registry:* `spine.jsonl` filtered to `project == active`, one display line per record (see
```

**Becomes:**

```markdown
  - *registry:* the thread registry filtered to `project == active`, one display line per record (see
```

**As it stands:**

```markdown
  - *other-projects:* `projects/<id>/digest.json` of every other project except `prj_default`, one
```

**Becomes:**

```markdown
  - *other-projects:* the project digest of every other project except `prj_default`, one
```

**As it stands:**

```markdown
  - *active-threads:* `threads/thr_<id>/` for each id in the active set, up to `layer.b-top-k`,
    most recently engaged first, each rendered as a heading, a frontmatter line and the body; a
```

**Becomes:**

```markdown
  - *active-threads:* the thread record for each id in the active set, up to `layer.b-top-k`,
    most recently engaged first, each rendered as a heading, a metadata line and the body; a
```

**As it stands:**

```markdown
  - *dormant-threads:* the `spine.jsonl` records of the dormant set, one display line per record.
```

**Becomes:**

```markdown
  - *dormant-threads:* the thread registry records of the dormant set, one display line per record.
```
