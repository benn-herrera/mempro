# [Failure handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/failure-handling.md)

**As it stands:**

```
Hooks have no timeout and run sequentially (integration-options report §2.2), so every plugin RPC
carries its own timeout. A Promise-API hook's rejection becomes an Effect defect (a rejected Promise-API hook surfaces as an unhandled failure in opencode's Effect runtime, integration-options report §2.2), so the plugin
catches every failure itself. The plugin fails open, the interim policy until U7 is
decided.
```

**Becomes:**

```
Hooks have no timeout and run sequentially (integration-options report §2.2), so every plugin RPC
carries its own timeout. opencode's session hooks have no failure channel: a failure in one is a
defect that fails the work the hook runs for, so the plugin catches every failure itself. It
raises one on purpose: the `session.compaction` hook fails for a background summary, so that
opencode discards it (see "Integration shape", Compaction). The plugin fails open, the interim
policy until U7 is decided, except at the `session.compaction` hook, which answers with a window
of its whole input where its `session-status` call fails, rather than leave opencode to summarize.
```
