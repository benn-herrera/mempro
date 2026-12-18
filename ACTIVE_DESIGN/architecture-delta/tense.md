# [Tense](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md)

**As it stands:**

```
In every Plugin route leaf, present tense states the production design: the plugin in
`opencode-plugin/`, the memory service in `internal/opencodehook/`, run by `mempro serve`, and the
```

**Becomes:**

```
In every Plugin route leaf, present tense states the production design: the plugin in
`opencode-plugin/`, the memory service in `internal/memservice/`, run by `mempro serve`, and the
```

**As it stands:**

```
  adapter that holds no memory state: it forwards hook inputs and events to the service and applies
  the answers, and imports only what the host supplies, so all memory logic is in Go
  (integration-options report §2.1).
```

**Becomes:**

```
  adapter that holds no memory state: it translates opencode's hooks and events into the service's
  calls (see "Service protocol") and applies the answers to opencode, and imports only what the
  host supplies, so all memory logic is in Go (integration-options report §2.1). Everything that
  depends on opencode is in `opencode-plugin/`: this plugin and the Go package that installs it
  (SPEC §1.9).
```

**As it stands:**

```
Data flow: opencode's session runner calls the plugin's hooks and emits events; the plugin forwards
each to the memory service over loopback HTTP + JSON; the handler drives an `internal/turn`
phase, which reaches storage through the `memops` port; the answer returns the same way.
```

**Becomes:**

```
Data flow: opencode's session runner calls the plugin's hooks and emits events; the plugin
translates each into a call to the memory service over loopback HTTP + JSON; the handler drives an
`internal/turn` phase, which reaches storage through the `memops` port; the answer returns the
same way, and the plugin applies it to opencode.
```

