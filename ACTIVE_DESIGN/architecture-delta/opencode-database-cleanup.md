# [opencode database cleanup](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/opencode-database-cleanup.md)

**As it stands:**

```
read again by the runner but stay on disk (server survey §4.4; SPEC §1.7). The cleanup is
host-side (SPEC §1.9): its code is in `opencode-plugin/`, and the memory service takes no part in
it. Not built (ROADMAP B3). Its rules:
```

**Becomes:**

```
read again by the runner but stay on disk (server survey §4.4; SPEC §1.7). The cleanup is
host-side (SPEC §1.9): its code is in `opencode-plugin/` (not built, ROADMAP B3), and the memory
service takes no part in it. Its rules:
```

