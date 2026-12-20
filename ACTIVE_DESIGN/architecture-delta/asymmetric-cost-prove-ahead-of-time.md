# [Asymmetric cost: prove ahead of time](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/asymmetric-cost-prove-ahead-of-time.md)

**As it stands:**

```markdown
- Migration cost counts at decision time (e.g. YAML over TOML for thread frontmatter: the
  off-standard gain was modest, the migration cost high). The design takes the standard path
  wherever migration cost is high.
```

**Becomes:**

```markdown
- Migration cost counts at decision time. The design takes the standard path wherever migration
  cost is high.
```
