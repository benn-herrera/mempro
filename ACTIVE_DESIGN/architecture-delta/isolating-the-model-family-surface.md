# [Isolating the model-family surface](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/isolating-the-model-family-surface.md)

**As it stands:**

```markdown
assumptions. Everything else (the memory store, port boundaries, recall scoring, dedup, automatic
git) is model-agnostic and survives a move to another storage backend cleanly.
```

**Becomes:**

```markdown
assumptions. Everything else (the memory store, port boundaries, recall scoring, dedup, automatic
commits) is model-agnostic and survives a move to another storage backend cleanly.
```

