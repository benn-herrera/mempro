# [§1.1 Sessions and service runs](../../PROJECT_DOCS/SPEC/1-operating-model/1.1-sessions-and-service-runs.md)

**As it stands:**

```
- A session never requires `/clear` or `/compact`, and neither command discards memory.
```

**Becomes:**

```
- A session never requires `/clear` or `/compact`, and neither command discards memory.
- A compaction opencode starts, on its own or by `/compact`, makes no model request and changes
  nothing a composed request carries.
```

