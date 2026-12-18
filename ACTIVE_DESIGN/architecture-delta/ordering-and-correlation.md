# [Ordering and correlation](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/ordering-and-correlation.md)

**As it stands:**

```
  and applies them in call order at the next `session.context` call or at turn close. This makes
```

**Becomes:**

```
  and applies them in call order at the next `compose` call or at turn close. This makes
```

**As it stands:**

```
  memory state independent of completion order (SPEC §1.5). Call order is the order of the tool-call parts in the response's assistant message, read
  from the next `session.context` input and matched to held results by call id
  (`tool.execute.after` `id`). A result still held at turn close, when no step followed it,
```

**Becomes:**

```
  memory state independent of completion order (SPEC §1.5). Call order is the order of the
  tool-call ids in the next `compose` call's transcript, which the plugin takes from the tool-call
  parts of the response's assistant message; the service matches them to held results by call id
  (the `tool` call's `callID`, opencode's `tool.execute.after` `id`). A result still held at turn
  close, when no step followed it,
```

**As it stands:**

```
  because RPCs can reach the service out of order (probe results §6, lesson 6). Every envelope
  also carries `load`, an identifier drawn once per plugin load, which scopes its `seq`. An event
```

**Becomes:**

```
  because RPCs can reach the service out of order (probe results §6, lesson 6). Every call body
  also carries `load`, an identifier drawn once per plugin load, which scopes its `seq`. An event
```

**As it stands:**

```
  plugin fails open. The service keeps, per `load`, the highest event `seq` it applied and answers
  an event envelope at or below it without applying it, so a retry whose first post did arrive
  is not applied twice. An envelope with no `load` is always applied.
- **Events correlate by opencode message ID,** not by "the current turn", so a resumed execution's
  late events cannot close another turn (resume probe §5.3, item 3). A `session.text.ended` or
  `session.step.ended` event whose `assistantMessageID` belongs to a closed turn (one whose
  `session.context` input or events carried it) is dropped; any other attaches to its session's
  open turn.
```

**Becomes:**

```
  plugin fails open. The service keeps, per `load`, the highest event `seq` it applied and answers
  an event call at or below it without applying it, so a retry whose first post did arrive
  is not applied twice. A body with no `load` is refused (see "Failure handling").
- **Events correlate by message ID** (opencode's assistant message id, opaque to the service), not
  by "the current turn", so a resumed execution's late events cannot close another turn (resume
  probe §5.3, item 3). A `response-text` or `usage` event whose `messageID` belongs to a closed turn
  (one whose `compose` transcript or events carried it) is dropped; any other attaches to its
  session's open turn.
```

**As it stands:**

```
  result reaches the service: the service reads the path the tool input names, resolved against
  the session's directory, and holds the bytes with the held result. The disk is their one
```

**Becomes:**

```
  result reaches the service: the service reads the path the `tool` call names (the tool input's,
  as the plugin passes it), resolved against the session's directory, and holds the bytes with the
  held result. The disk is their one
```

