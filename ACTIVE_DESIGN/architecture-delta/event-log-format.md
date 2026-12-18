# [Event log format](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md)

**As it stands:**

```
**Open:** U3 — `cause=missing-thread` has no producer under opencode)
```

**Becomes:**

```
**Open:** U3 — no cause has a producer under the memory service (SPEC §3.3))
```

**As it stands:**

```
| `session` | `started` (a service run started, SPEC §1.1 — `active=`; distinct from `system.bootstrap`; the plugin route's service; not built), `ended` (a service run ended; the plugin route's service; not built), `working-set-save-error`, `checkpoint-error` (the plugin route's service; not built) |
```

**Becomes:**

```
| `session` | `started` (a service run started, SPEC §1.1 — `active=`; distinct from `system.bootstrap`; the plugin route's service; not built), `ended` (a service run ended; the plugin route's service; not built), `working-set-save-error`, `checkpoint-error` (the plugin route's service; not built), `uncaptured-request` (a model request no turn records — `session=`, `reason=no-prompt\|prompt-not-found\|turn-not-opened\|other-session` (no registered prompt, as for a resumed turn or a prompt admitted without the prompt hook; the open turn's user message missing from the input; the turn refused to open; another session while a turn is open), `composed=yes\|no`; see "Integration shape"), `warning` (forensic; the plugin's setup call reported an opencode release other than the supported one — `reason=unsupported-opencode`, `version=` as opencode reports it, `supported=`; see "Pinned release"), `hook-refused` (forensic; a plugin call the service refused with HTTP 422, or whose answer it could not write — `hook=` the call's route, `error=`) |
```

