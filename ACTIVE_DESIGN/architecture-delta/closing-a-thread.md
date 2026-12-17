# [Closing a thread](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/closing-a-thread.md)

**As it stands:**

```
gated on `State.Curator` alone.
```

**Becomes:**

```
gated on `State.Curator` alone. The memory service installs no curator until judgments through the
host are built (SPEC §8.2.1; ROADMAP B16), so no thread closes under it.
```

