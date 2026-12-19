# [§1.1 Sessions and service runs](../../PROJECT_DOCS/SPEC/1-operating-model/1.1-sessions-and-service-runs.md)

**As it stands:**

```
- A session never requires `/clear` or `/compact`, and neither command discards memory.
- A compaction opencode starts, on its own or by `/compact`, makes no model request and changes
  nothing a composed request carries.
```

**Becomes:**

```
- A session never requires `/clear` or `/compact`, and neither command discards memory.
- A compaction opencode runs, whatever starts it and whatever opencode's compaction settings, makes
  no model request, changes nothing a composed request carries, and loses no turn: the turn under
  way when it lands is recorded like any other, from its user message to the close of its
  response. A composed request is built from memory and the turn's own messages, never from what
  a compaction left of opencode's transcript.
```

