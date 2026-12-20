# [Applying the thesis](../../PROJECT_DOCS/ARCHITECTURE/applying-the-thesis.md)

**As it stands:**

```markdown
| Deterministic (Go service) | authoritative state holder; integrity enforcer; build/query/index operations; automatic git management of the store directory |
```

**Becomes:**

```markdown
| Deterministic (Go service) | authoritative state holder; integrity enforcer; build/query/index operations; automatic commits of the memory store |
```
