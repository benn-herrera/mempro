# [Anti-patterns to push back on](../../PROJECT_DOCS/ARCHITECTURE/anti-patterns-to-push-back-on.md)

**As it stands:**

```markdown
| "Mix SQLite into the git backend" (a SQLite thread registry beside text files) | Two sources of truth in one store; loses the git backend's inspectability and diffability | The SQLite backend as a whole, chosen by setting (see "SQLite backend"); in the git backend, a derived index only, if scale forces one (ROADMAP Far-horizon). |
| "Have the model run `git commit` on the store working tree" | Mixes model-controlled with automatic git | The service commits automatically |
```

**Becomes:**

```markdown
| "Have the model write the memory store directly" | Mixes model-controlled with automatic commits | The service commits automatically; the model drafts, deterministic code writes |
```

**As it stands:**

```markdown
| "Reset the store working tree when it's dirty on startup" | A markerless-dirty tree is a legitimate hand-edit; resetting on dirtiness destroys user work (and, when it is not yet in the history repository, a whole day) | Make `reset --hard` conditional on the operation marker/journal signal, never on dirtiness; absorb hand-edits forward (see "Crash recovery and the turn and history repositories", case 3) |
| "Commit durability writes async / deferred (flush later)" | A commit lagging its authoritative writes reintroduces the torn-window ambiguity the operation marker/commit protocol exists to eliminate | Commit ordering is synchronous, always; cost comes from cheaper steps (scoped add, disposable turn repository), never from widening the loss window |
```

**Becomes:**

```markdown
| "Commit durability writes async / deferred (flush later)" | A commit lagging its authoritative writes reintroduces the torn-window ambiguity the journal and turn transaction exist to eliminate | Commit ordering is synchronous, always; cost comes from cheaper steps, never from widening the loss window |
```

