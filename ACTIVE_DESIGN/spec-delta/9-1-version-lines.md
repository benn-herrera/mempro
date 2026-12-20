# [§9.1 Version lines](../../PROJECT_DOCS/SPEC/9-measurement-and-validation-regime/9.1-the-four-month-simulation-the-v0-5-0-acceptance-criterion/version-lines.md)

**As it stands:**

```markdown
store's on-disk layout number. The store records it as one integer, the layout the store was written in (where each backend keeps it: ARCHITECTURE "Store directory layout" for git, "SQLite backend" for SQLite; its authoritative class, [§2.1](../../2-data-model/2.1-storage-layout/index.md)); this binary writes one revision and
```

**Becomes:**

```markdown
store's on-disk layout number. The store records it as one integer, the layout the store was written in (where the store keeps it: ARCHITECTURE "SQLite backend"; its authoritative class, [§2.1](../../2-data-model/2.1-storage-layout/index.md)); this binary writes one revision and
```

