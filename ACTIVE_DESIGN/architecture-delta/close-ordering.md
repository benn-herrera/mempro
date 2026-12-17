# [Close ordering](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/close-ordering.md)

**As it stands:**

```
The response is the turn's `session.text.ended` texts concatenated in event
order, with the last `session.step.ended` token counts as usage (the prototype's buffering, probe
results §9, item 4; `internal/opencodehook/service.go`, `close`).

**Open:** the resumed turn (SPEC §3.0.4; see "Start order and resume"). No phase covers an entry
on a context call with no preceding prompt: the prototype service answers it with an error
(`compose`). Undecided: which `BeginTurn` steps a resumed turn runs, and what its `user.prompt`
content is — opencode's synthetic continue text or the original prompt (resume probe §5.3, item 1).

**Open:** mid-turn prompt — a `steer` prompt (a prompt the user sends while a turn is running) can arrive after tool results; whether it opens a new
turn or joins the turn in progress (SPEC §3.0.4). `BeginTurn` is written for one prompt per turn.
```

**Becomes:**

```
A turn closes at whichever comes first:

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

**Open:** the resumed turn (SPEC §3.0.4; see "Start order and resume"). No phase covers an entry
on a context call with no preceding prompt: the service composes the request without a turn (see
"Integration shape"; not built, ROADMAP A8). Undecided: which `BeginTurn` steps a resumed turn
runs, and what its `user.prompt` content is — opencode's synthetic continue text or the original
prompt (resume probe §5.3, item 1).
```

