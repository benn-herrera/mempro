# [Module map](../../PROJECT_DOCS/ARCHITECTURE/module-map.md)

**As it stands:**

```
| `cmd/` | Standard pattern: THESIS "The building blocks", row "The CLI". cobra subcommands: `init`, `index`, `verify`, `archive`, `version`; persistent flags `--home`, `--allow-newer-home`. Every verb that opens the memory store goes through the one `openHome` helper (format check, then Reconcile); `version` is exempt from the format check. |
```

**Becomes:**

```
| `cmd/` | Standard pattern: THESIS "The building blocks", row "The CLI". cobra subcommands: `init`, `index`, `verify`, `archive`, `serve`, `version`; persistent flags `--home`, `--allow-newer-home`. Every verb that opens the memory store goes through the one `openHome` helper (format check, then Reconcile); `version` is exempt from the format check. `serve` runs the memory service (`internal/opencodehook/`) until stopped; `init` also installs the plugin and writes opencode's settings (see "Integration shape"). |
```

**As it stands:**

```
| `internal/turn/` | the per-delta pipeline, the turn loop, per-turn coalescing (the turn buffer), the staging buffer, recall candidates and the decay-triggered flow for closing a thread |
```

**Becomes:**

```
| `internal/turn/` | the per-delta pipeline, the turn phases the memory service drives (see "Hook-driven turn phases"), the in-process turn (`RunWithInfo`) composed from them, per-turn coalescing (the turn buffer), the staging buffer, recall candidates and the decay-triggered flow for closing a thread |
```

**As it stands:**

```
| `internal/model/` | model client surface for the in-process runtime and the live tests: `Client`, `MockClient`, the OpenAI-compatible `HTTPClient`; the binary does not link it |
```

**Becomes:**

```
| `internal/model/` | model client surface for the in-process runtime and the live tests: `Client`, `MockClient`, the OpenAI-compatible `HTTPClient`; the memory service constructs no `Client` (SPEC §8.2.1) |
```

**As it stands:**

```
| `internal/opencodehook/` | Not in this tree (on `probe-path`): prototype memory service: the loopback handlers the plugin calls, each driving one `internal/turn` phase |
| `opencode-plugin/` | Not in this tree (on `probe-path`): prototype plugin: forwards hooks and events, applies answers, per-RPC timeout and fail-open count |
```

**Becomes:**

```
| `internal/opencodehook/` | the memory service: the loopback HTTP + JSON handlers the plugin calls, which drive `internal/turn` phases under one lock; per-session correlation state (registered prompts, held tool results, the turn's response text, checkpoint cadence); hook-input decoding; the host-request channel and the embedder over it (see "Model access and inference telemetry") |
| `opencode-plugin/` | the plugin (TypeScript): forwards hooks and events, applies answers, runs the service's host requests through opencode, per-RPC timeout and fail-open count; a Go file embeds its source for `mempro init` |
```

