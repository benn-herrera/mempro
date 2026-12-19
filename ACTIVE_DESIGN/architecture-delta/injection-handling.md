# [Injection handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/injection-handling.md)

**As it stands:**

```
`AGENTS.md`, reminders, MCP content, tool definitions (context-injections report §1). The service
turns each into state rather than history, so that nothing is stale and nothing is counted twice
(SPEC §1.3).
```

**Becomes:**

```
`AGENTS.md`, reminders, MCP content, tool definitions (context-injections report §1). The plugin
picks each out of opencode's request and sends it with the `compose` call as content for its slot
(SPEC §3.1 "Slots for opencode content", §1.9); the service turns each into state rather than
history, so that nothing is stale and nothing is counted twice (SPEC §1.3).
```

**As it stands:**

```
unchanged ahead of the working set, and its other injections reach the model only inside the
turn's own messages (see "Integration shape").
```

**Becomes:**

```
unchanged ahead of the working set, and its other injections reach the model only inside the
turn's own messages (see "Integration shape"). Built: a compaction's replay carries the turn's own
messages and no summary (see "Integration shape", Compaction), and the plugin drops provider
compaction parts from the turn's messages, which only a session compacted by its provider before
the plugin answered its compactions carries.
```

**As it stands:**

```
- **Instructions slot.** Rebuilt each request from the full per-source texts in the instructions
  system part's `metadata.experimental.instructions`, a list of `{key, text}`. A source's content
  hash decides whether the slot changes. opencode's instruction-update diff messages are not used,
  so no stale baseline exists to patch.
- **Nested `AGENTS.md`.** opencode injects one once, on a `read` into its directory, and never
  re-sends it (context-injections report §3). The service captures it into the instructions slot
  as its own keyed source, where it stays for as long as it applies.
```

**Becomes:**

```
- **Instructions slot.** The plugin sends the full per-source texts from the instructions system
  part's `metadata.experimental.instructions`, a list of `{key, text}`, with each `compose` call;
  the service rebuilds the slot from them, and a source's content hash decides whether the slot
  changes. opencode's instruction-update diff messages are not used, so no stale baseline exists
  to patch.
- **Nested `AGENTS.md`.** opencode injects one once, on a `read` into its directory, and never
  re-sends it (context-injections report §3). The plugin sends it as its own keyed source, and the
  service keeps it in the instructions slot for as long as it applies.
```

**As it stands:**

```
- **Message rows are typed by joining** the hook input's message `id` against the plugin's session
  API, because the hook input drops metadata on synthetic messages (context-injections report §2).
```

**Becomes:**

```
- **Message rows are typed by joining,** in the plugin, the hook input's message `id` against
  opencode's session API, because the hook input drops metadata on synthetic messages
  (context-injections report §2).
```

**As it stands:**

```
  for instructions, by stored message `id` for message rows. The plugin drops
  checkpoint-compaction messages (context-injections report §5).
- **Expectations slot.**
```

**Becomes:**

```
  for instructions, by stored message `id` for message rows.
- **Expectations slot.**
```

**As it stands:**

```
  reminders still in force, the subagent session ID needed to continue a child, and background-job
  results render as current state, not history. The slot is dynamic: its content changes mid-turn
```

**Becomes:**

```
  reminders still in force, the subagent session ID needed to continue a child, and background-job
  results, which the plugin sends with each `compose` call, render as current state, not history.
  The slot is dynamic: its content changes mid-turn
```

**As it stands:**

```
  report §5). MCP tools are recognizable by the `<server>_` name prefix.
```

**Becomes:**

```
  report §5). The plugin sends them, recognizing MCP tools by the `<server>_` name prefix.
```

