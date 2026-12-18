### Event observation

Every context change reaches the per-delta pipeline (see "The per-delta pipeline (§3.0)") through one of
these opencode mechanisms:

| Context change | opencode mechanism |
|---|---|
| `user.prompt` | `session.prompt` hook, before the prompt is stored, registers it; its turn opens at the first `session.context` call whose input holds its message |
| `tool.result`, `fs.read`, `fs.write` | `tool.execute.after` |
| `fs.commit` | `tool.execute.after` of the shell tool, for a commit of a tracked path (not built) |
| `user.shell-capture` | `session.shell.ended` event (context-injections report; not built) |
| `model.response` | the turn's assistant text in the next turn's `session.context` input, else its `session.text.ended` events; `session.step.ended` for usage; ingested at turn close (see "Close ordering") |
| turn close | the next turn's `session.context` call, else `session.execution.succeeded` (see "Close ordering") |
| turn abort | `session.execution.failed`, `session.execution.interrupted` |
| fork, revert, delete | `session.forked`, `session.revert.committed`, `session.deleted` events (not observed; ROADMAP B6) |

Not built (ROADMAP B17): the service records which deltas it has applied per turn, so a missing one
is detectable (the `oc_missed_deltas` check, see "opencode-in-loop harness").

The service maps a successful text `read` to `fs.read` and a successful `write` or `edit` to
`fs.write`, each carrying the file's bytes (see "Ordering and correlation", file content). Every
other tool result, a failed one included, is a `tool.result` delta carrying the result's text.

**Open:** fork, revert and sub-minds — how a branch's work is incorporated or discarded (SPEC
§1.1), decided together (ROADMAP B6). The fork, revert and delete events are not observed yet.

**Open:** agents and skills — whether and how opencode agent definitions and skills are supported (ROADMAP B7).

**Open:** provenance — no thread carries `derived_from` through opencode, while in-process runs do
(probe results §5). The cause is unverified; candidates are tool deltas now applying after
`user.prompt` (probe results §11) and the mid-turn fetch not firing.

