# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**As it stands:**

```
- `mempro search <query>` — symbol/text search across the thread registry and threads (not built, ROADMAP A12).
```

**Becomes:**

```
- `mempro serve` — run the memory service in the foreground until stopped: open the store
  directory (the format check, then startup recovery), listen on `MEMPRO_SERVICE_ADDR` (§8.2.3) and
  serve the opencode plugin. Start it before opencode. A clean stop (SIGINT or SIGTERM) takes a
  checkpoint (§3.11).
- `mempro search <query>` — symbol/text search across the thread registry and threads (not built, ROADMAP A12).
```

