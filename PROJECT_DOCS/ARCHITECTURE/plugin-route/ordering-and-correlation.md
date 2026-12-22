### Ordering and correlation

- **Tool results apply in tool-call order.** opencode runs one response's tool calls concurrently
  (probe results §6, lesson 3), so arrival order is not repeatable. The service holds tool results
  and applies them in call order at the next `compose` call or at turn close. This makes
  memory state independent of completion order (SPEC §1.5). Call order is the order of the
  tool-call ids in the next `compose` call's transcript, which the plugin takes from the tool-call
  parts of the response's assistant message; the service matches them to held results by call id
  (the `tool` call's `callID`, opencode's `tool.execute.after` `id`). A result still held at turn
  close, when no step followed it,
  applies in plugin sequence order. A call that Code Mode's `execute` tool makes
  (`tool.execute.after` with `codemode: true`) has no tool-call part of its own, so its result is
  held to turn close and applied there in plugin sequence order, which is the order the results
  arrived. Not built (ROADMAP B19): applying those results in tool-call order, as SPEC §1.5
  requires; calls a script runs together can complete in either order.
- **Sequence numbers are taken in the plugin as each event arrives,** with forwarding chained,
  because RPCs can reach the service out of order (probe results §6, lesson 6). Every call body
  also carries `load`, an identifier drawn once per plugin load, which scopes its `seq`. An event
  call that gets no HTTP answer (a transport error or a timeout) is re-posted unchanged, same
  `load` and `seq`, up to 3 times after waits of 1, 2 and 4 seconds, before the next event is
  forwarded; a call answered with any HTTP status is not retried, and after the last attempt the
  plugin fails open. The service keeps, per `load`, the highest event `seq` it applied and answers
  an event call at or below it without applying it, so a retry whose first post did arrive
  is not applied twice. A `connect` of a newer `load` drops what the service keeps for every other
  `load`. A body with no `load` is refused (see "Failure handling").
- **Events correlate by message ID** (opencode's assistant message id, opaque to the service), not
  by "the current turn", so a resumed execution's late events cannot close another turn (resume
  probe §5.3, item 3). A `response-text` or `usage` event whose `messageID` belongs to its
  session's most recently closed turn (one whose `compose` transcript or events carried it) is
  dropped; any other attaches to its session's open turn.
- **Model requests are counted at the provider side** (by the opencode-in-loop harness; not built, ROADMAP B17), never from `session.model.request`, which
  reports `title` and `compaction` kinds even when hooks answered them (probe results §6, lesson
  4).
- **File content.** A file delta carries the file's bytes as they are on disk when the tool
  result reaches the service: the service reads the path the `tool` call names (the tool input's,
  as the plugin passes it), resolved against the session's directory, and holds the bytes with the
  held result. The disk is their one
  source. The tracked-file store holds file bytes (SPEC §3.9.1), and no tool result carries them:
  `write`'s output is a confirmation line (probe results §6, lesson 5), `edit`'s metadata a patch,
  `read`'s output a page with `N: ` line prefixes, and opencode may reformat a written file after
  the tool's input is applied. A later tool of the same response that changes the file before its
  result arrives leaves the delta holding the later bytes. A read of a missing or non-text file is
  a `tool.result` delta.

