### Event observation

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

Not built (ROADMAP B17): the service records which deltas it has applied per turn, so a missing one
is detectable (the `oc_missed_deltas` check, see "opencode-in-loop harness").

The plugin names a successful `read` as source `fs.read` and a successful `write` or `edit` as
`fs.write`, with the path the tool input names. The service turns a file source into a delta
carrying the file's bytes, and only a text file's: a file source whose path names a missing or
non-text file (an image or PDF `read` among them) becomes a `tool.result` delta carrying the
`tool` call's `text` (see "Ordering and correlation", file content). Every other tool result,
a failed one included, is a `tool.result` delta carrying the `tool` call's `text`, which the plugin
takes from the result: an error's message, or the result's content, a string or its text items
joined by newlines.

**Open:** fork, revert and sub-minds — how a branch's work is incorporated or discarded (SPEC
§1.1), decided together (ROADMAP B6). The fork, revert and delete events are not observed yet.

**Open:** agents and skills — whether and how opencode agent definitions and skills are supported (ROADMAP B7).

**Open:** provenance — no thread carries `derived_from` through opencode, while in-process runs do
(probe results §5). The cause is unverified; candidates are tool deltas now applying after
`user.prompt` (probe results §11) and the mid-turn fetch not firing.

