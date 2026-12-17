# [Injection handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/injection-handling.md)

**As it stands:**

```
opencode injects content into a request besides the user's prompt: instruction files, nested
`AGENTS.md`, reminders, MCP content, tool definitions (context-injections report §1). The service
turns each into state rather than history, so that nothing is stale and nothing is counted twice
(SPEC §1.3).
```

**Becomes:**

```
opencode injects content into a request besides the user's prompt: instruction files, nested
`AGENTS.md`, reminders, MCP content, tool definitions (context-injections report §1). The service
turns each into state rather than history, so that nothing is stale and nothing is counted twice
(SPEC §1.3).

Not built (ROADMAP A6): everything below. Until it is, opencode's system parts reach the model
unchanged ahead of the working set, and its other injections reach the model only inside the
turn's own messages (see "Integration shape").
```

