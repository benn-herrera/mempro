# [Event observation](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/event-observation.md)

**As it stands:**

```
Every context change reaches the per-delta pipeline (see "The per-delta pipeline (§3.0)") through one of
these opencode mechanisms:

| Context change | opencode mechanism |
|---|---|
| `user.prompt` | `session.prompt` hook, before the prompt is stored, registers it; when its turn opens: see "Hook-driven turn phases" |
| `tool.result`, `fs.read`, `fs.write` | `tool.execute.after` |
| `fs.commit` | `tool.execute.after` of the shell tool, for a commit of a tracked path (not built, ROADMAP B23) |
| `user.shell-capture` | `session.shell.ended` event (context-injections report; not built, ROADMAP B23) |
| `model.response` | the turn's assistant text in the next turn's `session.context` input, else its `session.text.ended` events; `session.step.ended` for usage; ingested at turn close (see "Close ordering") |
| turn close | the next turn's `session.context` call, else `session.execution.succeeded` (see "Close ordering") |
| turn abort | `session.execution.failed`, `session.execution.interrupted` |
| fork, revert, delete | `session.forked`, `session.revert.committed`, `session.deleted` events (not observed; ROADMAP B6) |
```

**Becomes:**

```
Every context change reaches the per-delta pipeline (see "The per-delta pipeline (§3.0)") through one of
these service calls (see "Service protocol"), which the plugin makes from the opencode mechanism
beside it:

| Context change | Service call | opencode mechanism |
|---|---|---|
| `user.prompt` | `prompt` registers it; when its turn opens: see "Hook-driven turn phases" | `session.prompt` hook, before the prompt is stored |
| `tool.result`, `fs.read`, `fs.write` | `tool` | `tool.execute.after` |
| `fs.commit` | not built (ROADMAP B23) | `tool.execute.after` of the shell tool, for a commit of a tracked path |
| `user.shell-capture` | not built (ROADMAP B23) | `session.shell.ended` event (context-injections report) |
| `model.response` | the turn's assistant text in the next turn's `compose` transcript, else its `response-text` events; `usage` events for usage; ingested at turn close (see "Close ordering") | `session.context`; `session.text.ended`; `session.step.ended` |
| turn close | the next turn's `compose` call, else an `ended` event with outcome `completed` (see "Close ordering") | `session.context`; `session.execution.succeeded` |
| turn abort | an `ended` event with outcome `failed` or `interrupted` | `session.execution.failed`, `session.execution.interrupted` |
| fork, revert, delete | none (not observed; ROADMAP B6) | `session.forked`, `session.revert.committed`, `session.deleted` events |
```

**As it stands:**

```
The service maps a successful text `read` to `fs.read` and a successful `write` or `edit` to
`fs.write`, each carrying the file's bytes (see "Ordering and correlation", file content). Every
other tool result, a failed one included, is a `tool.result` delta carrying the result's text.
```

**Becomes:**

```
The plugin names a successful `read` as source `fs.read` and a successful `write` or `edit` as
`fs.write`, with the path the tool input names. The service turns a file source into a delta
carrying the file's bytes, and only a text file's: a file source whose path names a missing or
non-text file (an image or PDF `read` among them) becomes a `tool.result` delta carrying the
`tool` call's `text` (see "Ordering and correlation", file content). Every other tool result,
a failed one included, is a `tool.result` delta carrying the `tool` call's `text`, which the plugin
takes from the result: an error's message, or the result's content, a string or its text items
joined by newlines.
```

