# [Event log format](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md)

**As it stands:**

```
a prompt admitted without the prompt hook; the open turn's user message missing from the input; the turn refused to open; another session while a turn is open), `messages=` (the input's message count), `last_user=` (the input's last user message id),
```

**Becomes:**

```
a prompt the plugin did not register; the open turn's user message missing from the transcript; the turn refused to open; another session while a turn is open), `messages=` (the transcript's message count), `last_user=` (the transcript's last user message id),
```

**As it stands:**

```
`warning` (forensic; the plugin's setup call reported an opencode release other than the supported one — `reason=unsupported-opencode`, `version=` as opencode reports it, `supported=`, once per service run for each reported version; see "Pinned release"; or a failed turn commit left the turn's recovery marker, so no turn opens until a restart reconciles it — `reason=restart-required`, once per service run), `hook-refused` (forensic; a plugin call the service refused with HTTP 422, or whose answer it could not write — `hook=` the call's route, `seq=` and `version=` from the call's envelope, `error=`), `hook-slow` (forensic; a plugin call whose handling, lock wait included, took longer than 5 seconds, half the plugin's per-RPC timeout — `hook=` the call's route, `ms=`) |
```

**Becomes:**

```
`plugin-connected` (a plugin's `connect` call — `host_version=` the opencode version as the plugin reports it, logged and never compared; see "Service protocol"), `warning` (forensic; a failed turn commit left the turn's recovery marker, so no turn opens until a restart reconciles it — `reason=restart-required`, once per service run), `call-refused` (forensic; a plugin call the service refused with HTTP 422 or 409, or whose answer it could not write — `call=` the call's route, `seq=` from the call's body, `error=`), `call-slow` (forensic; a plugin call whose handling, lock wait included, took longer than 5 seconds, half the plugin's per-RPC timeout — `call=` the call's route, `ms=`) |
```

**As it stands:**

```
`request-usage` (the plugin route's service; one line per `session.step.ended` with token counts in an open turn — `input=`, `cache_read=`, `cache_write=`, `output=` as opencode reports them, `ceiling=` the open turn's token ceiling, `turn=`) |
```

**Becomes:**

```
`request-usage` (the plugin route's service; one line per `usage` event in an open turn — `input=`, `cache_read=`, `cache_write=`, `output=` as the plugin reports them, `ceiling=` the open turn's token ceiling, `turn=`) |
```

For the plan: ROADMAP B22 cites "`session.hook-slow` lines (`hook=`,". It becomes
"`session.call-slow` lines (`call=`,".

