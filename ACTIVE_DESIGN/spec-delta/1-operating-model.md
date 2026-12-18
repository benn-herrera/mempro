# [§1 Operating model](../../PROJECT_DOCS/SPEC/1-operating-model/index.md)

**As it stands:**

```
letting the model call tools by writing code) work unchanged. The
components and their wiring: ARCHITECTURE "Plugin route".
```

**Becomes:**

```
letting the model call tools by writing code) work unchanged. Everything that depends on opencode
is on the host side, and the memory service is host-neutral ([§1.9](1.9-the-host-boundary.md)). The
components and their wiring: ARCHITECTURE "Plugin route".
```

**As it stands:**

```
- [§1.8 Memory vetting](1.8-memory-vetting.md)
```

**Becomes:**

```
- [§1.8 Memory vetting](1.8-memory-vetting.md)
- [§1.9 The host boundary](1.9-the-host-boundary.md)
```

