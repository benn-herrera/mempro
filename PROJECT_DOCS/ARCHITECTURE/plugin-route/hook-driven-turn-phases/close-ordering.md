#### Close ordering

A turn closes at whichever comes first:

- **The next turn's `compose` call.** opencode runs a queued prompt as a fresh turn in the
  same busy period, and `session.execution.succeeded` fires once per busy period, not once per
  turn. A queued prompt is promoted only after the running turn's steps have ended, so when a
  `compose` transcript holds a registered prompt while a turn is open, the service closes the
  open turn first. Its response is the assistant texts between its user message and the new
  one in that transcript, in message order. The transcript is the source, not the events: a hook
  can reach the service ahead of events opencode published before it (probe results §6, lesson 1).
- **An `ended` event with outcome `completed`** for the turn's session, which the plugin sends for
  `session.execution.succeeded`. The response is the turn's `response-text` texts concatenated in
  event order.

Either way, usage is the counts of the turn's `usage` event with the most prompt tokens
(`input` + `cacheRead` + `cacheWrite`); where no
`usage` event has arrived, the ceiling check logs `system.context-ceiling-unenforceable`.

**Open:** the resumed turn (SPEC §3.0.4; see "Start order and resume"). No phase covers an entry
on a `compose` call with no preceding prompt: the service composes the request without a turn (see
"Integration shape"; not built, ROADMAP A8). Undecided: which `BeginTurn` steps a resumed turn
runs, and what its `user.prompt` content is — opencode's synthetic continue text or the original
prompt (resume probe §5.3, item 1).

