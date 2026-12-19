# [Service protocol](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/service-protocol.md)

**As it stands:**

```
| `session-status` | `session` | `turnsSinceMark`: the session's turns closed since its last `session-mark` |
```

**Becomes:**

```
| `session-status` | `session` | `turnsSinceMark`: the session's turns closed since its last `session-mark`; `turnMessageID`: the user message id of the session's earliest turn not yet closed, its open turn's where it has one, else its earliest registered prompt's that opened no turn, a refused one included; empty where it has neither |
```
