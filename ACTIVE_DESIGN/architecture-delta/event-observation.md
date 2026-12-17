# [Event observation](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/event-observation.md)

**As it stands:**

```
| `user.prompt` | `session.prompt` hook, before the prompt is stored |
```

**Becomes:**

```
| `user.prompt` | `session.prompt` hook, before the prompt is stored, registers it; its turn opens at the first `session.context` call whose input holds its message |
```

**As it stands:**

```
| `model.response` | `session.text.ended` and `session.step.ended` events, ingested at turn close |
| turn close | `session.execution.succeeded` |
```

**Becomes:**

```
| `model.response` | the turn's assistant text in the next turn's `session.context` input, else its `session.text.ended` events; `session.step.ended` for usage; ingested at turn close (see "Close ordering") |
| turn close | the next turn's `session.context` call, else `session.execution.succeeded` (see "Close ordering") |
```

**As it stands:**

```
| `fs.commit` | `tool.execute.after` of the shell tool, for a commit of a tracked path |
| `user.shell-capture` | `session.shell.ended` event (context-injections report) |
```

**Becomes:**

```
| `fs.commit` | `tool.execute.after` of the shell tool, for a commit of a tracked path (not built) |
| `user.shell-capture` | `session.shell.ended` event (context-injections report; not built) |
```

**As it stands:**

```
| fork, revert, delete | `session.forked`, `session.revert.committed`, `session.deleted` events |
```

**Becomes:**

```
| fork, revert, delete | `session.forked`, `session.revert.committed`, `session.deleted` events (not observed; ROADMAP B6) |
```

**As it stands:**

```
The service records which deltas it has applied per turn, so a missing one is detectable (the
`oc_missed_deltas` check, see "opencode-in-loop harness").

The prototype service maps only `read`, `write` and a shell `git commit` to deltas
(`internal/opencodehook/service.go`, `tool`); other tools' `tool.result` deltas are not mapped.

**Open:** `edit` — SPEC §3.0.1 requires the post-edit file bytes as an `fs.write` delta; no
measurement probe established that opencode's `edit` exposes them, and the prototype does not map
`edit`.
```

**Becomes:**

```
Not built (ROADMAP B17): the service records which deltas it has applied per turn, so a missing one
is detectable (the `oc_missed_deltas` check, see "opencode-in-loop harness").

The service maps a successful text `read` to `fs.read` and a successful `write` or `edit` to
`fs.write`, each carrying the file's bytes (see "Ordering and correlation", file content). Every
other tool result, a failed one included, is a `tool.result` delta carrying the result's text.
```

