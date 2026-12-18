# [Module map](../../PROJECT_DOCS/ARCHITECTURE/module-map.md)

**As it stands:**

```
`serve` runs the memory service (`internal/opencodehook/`) until stopped; `init` also installs the plugin and writes opencode's settings (see "Integration shape"). |
```

**Becomes:**

```
`serve` runs the memory service (`internal/memservice/`) until stopped; `init` also installs the plugin in opencode's `plugins/` directory through `opencode-plugin/` (see "Integration shape"); `cmd/` holds no opencode knowledge. |
```

**As it stands:**

```
| `internal/opencodehook/` | the memory service: the loopback HTTP + JSON handlers the plugin calls, which drive `internal/turn` phases under one lock; per-session correlation state (registered prompts, held tool results, the turn's response text, checkpoint cadence); hook-input decoding; the host-request channel and the embedder over it (see "Model access and inference telemetry") |
| `opencode-plugin/` | the plugin (TypeScript): forwards hooks and events, applies answers, runs the service's host requests through opencode, per-RPC timeout and fail-open count; a Go file embeds its source for `mempro init` |
```

**Becomes:**

```
| `internal/memservice/` | the memory service: the loopback HTTP + JSON handlers for the plugin's calls (see "Service protocol"), which drive `internal/turn` phases under one lock; per-session correlation state (registered prompts, held tool results, the turn's response text, the count of turns closed since the session's last mark); the host-request channel and the embedder over it (see "Model access and inference telemetry"). It decodes no opencode format and imports nothing of `opencode-plugin/`. |
| `opencode-plugin/` | the host side (SPEC §1.9). The plugin (TypeScript, `index.ts`): translates opencode's hooks and events into the service's calls and builds opencode's request from the answers, answers the title and compaction hooks, schedules checkpoint compactions, runs the service's host requests through opencode, per-RPC timeout and fail-open count. A Go package for `mempro init`: embeds the plugin's source and installs it in opencode's `plugins/` directory; the opencode database cleanup (not built, ROADMAP B3). |
```

For the plan: ROADMAP U14 cites `internal/opencodehook/service.go`, and B21 cites
`internal/opencodehook/hostchannel.go`. Both become `internal/memservice/`.

