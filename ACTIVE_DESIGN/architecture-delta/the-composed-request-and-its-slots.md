# [The composed request and its slots](../../PROJECT_DOCS/ARCHITECTURE/the-composed-request-and-its-slots/index.md)

**As it stands:**

```
  constructor override. The post-flight prompt token count is the real check (opencode reports it in
  `session.step.ended`; see "Model access and inference telemetry"); the byte
```

**Becomes:**

```
  constructor override. The post-flight prompt token count is the real check (the plugin reports it
  in a `usage` event; see "Model access and inference telemetry"); the byte
```

