# [Model access and inference telemetry](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md)

**As it stands:**

```
counts reach the memory service through opencode's step and usage events (`session.step.ended`); no
source for the timing fields is established. Each step event with token counts in an open turn logs
```

**Becomes:**

```
counts reach the memory service in the plugin's `usage` events, which it sends for opencode's
`session.step.ended`; no source for the timing fields is established. Each `usage` event in an
open turn logs
```

**As it stands:**

```
its answer to the plugin's setup call; the plugin calls `experimental.generate.embed` with that
```

**Becomes:**

```
its answer to the plugin's `connect` call; the plugin calls `experimental.generate.embed` with that
```

**As it stands:**

```
  does not. An opencode without the route attaches and reports `no-route`. The plugin retries an
  unanswered setup, waiting 1 second and doubling to 30, and runs setup again whenever the channel
  ends: at once when a poll gets no answer, after 60 seconds when the service refuses it (404 or
```

**Becomes:**

```
  does not. An opencode without the route attaches and reports `no-route`. The plugin retries an
  unanswered `connect` call, waiting 1 second and
  doubling to 30, and calls `connect` again whenever the channel
  ends: at once when a poll gets no answer, after 60 seconds when the service refuses it (404 or
```

