# [Anti-patterns to push back on](../../PROJECT_DOCS/ARCHITECTURE/anti-patterns-to-push-back-on.md)

**As it stands:**

```
| "Use SQLite for the thread registry" | Storage violation; loses inspectability + git-diffability | Text + git; a derived index only, if scale forces one (ROADMAP Far-horizon). |
```

**Becomes:**

```
| "Mix SQLite into the git backend" (a SQLite thread registry beside text files) | Two sources of truth in one store; loses the git backend's inspectability and diffability | The SQLite backend as a whole, chosen by setting (see "SQLite backend"); in the git backend, a derived index only, if scale forces one (ROADMAP Far-horizon). |
```

