# [Hook-driven turn phases](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/index.md)

**As it stands:**

```
Under opencode, opencode owns the model call and the tool loop, so the memory service is driven by
hook events through entry points exported from `internal/turn`, one per turn phase. The in-process
```

**Becomes:**

```
Under opencode, opencode owns the model call and the tool loop, so the memory service is driven by
the plugin's calls (see "Service protocol") through entry points exported from `internal/turn`,
one per turn phase. The in-process
```

**As it stands:**

```
The `session.prompt` hook registers a prompt (its message id, its text and the session's
directory) and answers `delivery: queue`, so no prompt enters a running turn (SPEC §3.0.4). A turn
opens at the first `session.context` call whose input holds a registered prompt's message, so a
prompt opencode holds back opens nothing early.
```

**Becomes:**

```
The `prompt` call registers a prompt (its message id, its text and the session's directory); once
the service accepts it, the plugin answers opencode's `session.prompt` hook with
`delivery: queue`, so no prompt enters a running turn (SPEC §3.0.4). A turn opens at the first
`compose` call whose transcript holds a registered prompt's message, so a prompt opencode holds
back opens nothing early.
```

**As it stands:**

```
| `BeginTurn` | the first `session.context` call whose input holds a registered prompt's message |
```

**Becomes:**

```
| `BeginTurn` | the first `compose` call whose transcript holds a registered prompt's message |
```

**As it stands:**

```
| `ComposeRequest` | `session.context` | recall over the turn's content so far, each accepted candidate fetched into the active set (see "Recall paths"), then working-set composition and request assembly, from this turn's messages in the hook input |
| `IngestToolResult` | `tool.execute.after`, applied at the next `session.context` |
```

**Becomes:**

```
| `ComposeRequest` | `compose` | recall over the turn's content so far, each accepted candidate fetched into the active set (see "Recall paths"), then working-set composition and request assembly, from this turn's messages in the transcript |
| `IngestToolResult` | `tool`, applied at the next `compose` |
```

**As it stands:**

```
| `AbortTurn` | `session.execution.failed`, `.interrupted`, or a phase error |
```

**Becomes:**

```
| `AbortTurn` | an `ended` event with outcome `failed` or `interrupted`, or a phase error |
```

