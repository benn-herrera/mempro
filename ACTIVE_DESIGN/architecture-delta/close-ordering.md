# [Close ordering](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/close-ordering.md)

**As it stands:**

```
- **The next turn's `session.context` call.** opencode runs a queued prompt as a fresh turn in the
  same busy period, and `session.execution.succeeded` fires once per busy period, not once per
  turn. A queued prompt is promoted only after the running turn's steps have ended, so when a
  `session.context` input holds a registered prompt while a turn is open, the service closes the
  open turn first. Its response is the assistant text parts between its user message and the new
  one in that input, in message order. The input is the source, not the events: a hook can reach
  the service ahead of events opencode published before it (probe results §6, lesson 1).
- **`session.execution.succeeded`** for the turn's session. The response is the turn's
  `session.text.ended` texts concatenated in event order.

Either way, usage is the last `session.step.ended` token count received for the turn's assistant
messages; where none has arrived, the ceiling check logs `system.context-ceiling-unenforceable`.
```

**Becomes:**

```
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
```

**As it stands:**

```
on a context call with no preceding prompt: the service composes the request without a turn (see
```

**Becomes:**

```
on a `compose` call with no preceding prompt: the service composes the request without a turn (see
```

