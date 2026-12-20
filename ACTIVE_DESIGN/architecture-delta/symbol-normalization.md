# [Symbol normalization](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/symbol-normalization.md)

**As it stands:**

```markdown
Multi-word entity stop words (per-project additions in `meta.json`): the, a, an, of, in, on, at,
```

**Becomes:**

```markdown
Multi-word entity stop words (per-project additions in the project metadata's `ignore_symbols`): the, a, an, of, in, on, at,
```
