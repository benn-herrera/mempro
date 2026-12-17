# [§8.1 opencode settings](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-mempro-init/opencode-settings.md)

**As it stands:**

```
Init writes the settings opencode must hold for the plugin integration — automatic
compaction off (`compaction.auto: false`) and the plugin entry — into opencode's own configuration,
in opencode's own format (not built, ROADMAP A12). It adds nothing else to opencode's configuration.
```

**Becomes:**

```
Init writes the settings opencode must hold for the plugin integration — automatic
compaction off (`compaction.auto: false`) and the plugin entry — into opencode's global
configuration file, in opencode's own format, and installs the plugin that entry names. It adds
nothing else to opencode's configuration. Where that file holds what init cannot rewrite unchanged
(comments), init leaves the file as it is, names the two settings to add, and fails.
```

