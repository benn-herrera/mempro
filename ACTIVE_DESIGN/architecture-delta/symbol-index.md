# [Symbol index](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/symbol-index-symbols-jsonl.md)

**As it stands:**

```markdown
### Symbol index (`symbols.jsonl`)

[Derived] Inverse index, sorted by `symbol`, rebuilt from `spine.jsonl` and `threads/*/thread.md`
frontmatter on every index refresh.
```

**Becomes:**

```markdown
### Symbol index

[Derived] Inverse index, keyed by `symbol`, rebuilt from the thread registry and each thread's
metadata on every index refresh.
```

**As it stands:**

```markdown
`superseded_in` is rebuilt from the frontmatter `lifecycle`, the only source of supersession state.
```

**Becomes:**

```markdown
`superseded_in` is rebuilt from each history symbol's `lifecycle`, the only source of supersession state.
```

