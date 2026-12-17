# [Start order and resume](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/start-order-and-resume.md)

**As it stands:**

```
- **The memory service is listening before opencode starts,** including opencode's managed
```

**Becomes:**

```
- **The memory service is listening before opencode starts** (the user starts `mempro serve`
  first; not built for opencode's managed background server, ROADMAP A8), including opencode's managed
```

**As it stands:**

```
- **opencode's data home never lives inside the store directory** (default `~/.mempro/`; see
```

**Becomes:**

```
- **opencode's data home never lives inside the store directory** (not checked; ROADMAP A8) (default `~/.mempro/`; see
```

**As it stands:**

```
The service opens a resumed turn on a context call with no open turn, derives the turn's
  suffix from the hook input or stored message IDs rather than from in-process state, composes the
  request and ingests the resumed reply (SPEC §1.6, §4.5.8 (10)).
```

**Becomes:**

```
The service opens a resumed turn on a context call with no open turn, derives the turn's
  suffix from the hook input or stored message IDs rather than from in-process state, composes the
  request and ingests the resumed reply (SPEC §1.6, §4.5.8 (10)). Not built (ROADMAP A8): the
  service composes such a request (see "Integration shape") without opening a turn, and logs
  `session.uncaptured-request reason=no-prompt`.
```

**As it stands:**

```
- **Reconcile at service start.** After crash recovery
```

**Becomes:**

```
- **Reconcile at service start.** Not built (ROADMAP A8). After crash recovery
```

