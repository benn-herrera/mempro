# [Failure handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/failure-handling.md)

**As it stands:**

```
The prototype plugin fails open: on
timeout or error it leaves the hook input as opencode built it and reports a fail-open count.
```

**Becomes:**

```
The plugin fails open, the interim policy until U7 is
decided. Each hook RPC times out after 10 seconds. On timeout, error or a refusal from the service it leaves the hook input as opencode built
it, counts the fail-open and logs it to opencode's log. The service refuses input that fails its
boundary checks and logs the refusal.
```

