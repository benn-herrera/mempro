# [Ordering and correlation](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/ordering-and-correlation.md)

**As it stands:**

```
The prototype reads each call's position from the id its mock executor assigns (`call_<step>_<index>`); **Open:** the production source of tool-call
  order — a real provider's call ids carry no such index, so the order must come from the response
  itself, and no source is established.
```

**Becomes:**

```
Call order is the order of the tool-call parts in the response's assistant message, read
  from the next `session.context` input and matched to held results by call id
  (`tool.execute.after` `id`). A result still held at turn close, when no step followed it,
  applies in plugin sequence order. A call that Code Mode's `execute` tool makes
  (`tool.execute.after` with `codemode: true`) has no tool-call part of its own, so its result is
  held to turn close and applied there in plugin sequence order, which is the order the results
  arrived. Not built (ROADMAP B19): applying those results in tool-call order, as SPEC §1.5
  requires; calls a script runs together can complete in either order.
```

**As it stands:**

```
- **File content.** `fs.write` content comes from the `write` tool's input; its output is only a
  confirmation line (probe results §6, lesson 5). The tracked-file store holds file bytes
  (SPEC §3.9.1), while opencode's `read` returns formatted output (a header and `N: ` line
  prefixes); the prototype stores that output as returned (probe results §9, item 3). **Open:** how
  the production service recovers the file bytes from `read`'s formatted output.
```

**Becomes:**

```
- **File content.** A file delta carries the file's bytes as they are on disk when the tool
  result reaches the service: the service reads the path the tool input names, resolved against
  the session's directory, and holds the bytes with the held result. The disk is their one
  source. The tracked-file store holds file bytes (SPEC §3.9.1), and no tool result carries them:
  `write`'s output is a confirmation line (probe results §6, lesson 5), `edit`'s metadata a patch,
  `read`'s output a page with `N: ` line prefixes, and opencode may reformat a written file after
  the tool's input is applied. A later tool of the same response that changes the file before its
  result arrives leaves the delta holding the later bytes. A read of a missing or non-text file is
  a `tool.result` delta.
```

**As it stands:**

```
- **Events correlate by opencode message ID,** not by "the current turn", so a resumed execution's
  late events cannot close another turn (resume probe §5.3, item 3).
```

**Becomes:**

```
- **Events correlate by opencode message ID,** not by "the current turn", so a resumed execution's
  late events cannot close another turn (resume probe §5.3, item 3). A `session.text.ended` or
  `session.step.ended` event whose `assistantMessageID` belongs to a closed turn (one whose
  `session.context` input or events carried it) is dropped; any other attaches to its session's
  open turn.
```

**As it stands:**

```
- **Model requests are counted at the provider side,** never from `session.model.request`, which
```

**Becomes:**

```
- **Model requests are counted at the provider side** (by the opencode-in-loop harness; not built, ROADMAP B17), never from `session.model.request`, which
```

