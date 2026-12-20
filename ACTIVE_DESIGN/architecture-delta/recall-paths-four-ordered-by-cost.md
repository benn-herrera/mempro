# [Recall paths (four, ordered by cost)](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/recall-paths-four-ordered-by-cost/index.md)

**As it stands:**

```markdown
   scorer. The label is read from the thread's frontmatter `lifecycle`, not from the derived index:
   `symbols.jsonl` `superseded_in` is the cheap-scan filter ("which threads abandoned premise X",
```

**Becomes:**

```markdown
   scorer. The label is read from the history symbol's `lifecycle` in the thread metadata, not from
   the derived index: the symbol index's `superseded_in` is the cheap-scan filter ("which threads abandoned premise X",
```
