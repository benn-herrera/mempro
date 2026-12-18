# [opencode-in-loop harness](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/opencode-in-loop-harness.md)

**As it stands:**

```
  writes the isolated opencode config (the mock provider, `compaction.auto: false`, the plugin
  entry).
```

**Becomes:**

```
  writes the isolated opencode config (the mock provider), and installs the plugin in that config
  directory's `plugins/`, as `mempro init` does.
```

