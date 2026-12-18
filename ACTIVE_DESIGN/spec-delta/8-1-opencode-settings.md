# [§8.1 opencode settings](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-mempro-init/opencode-settings.md)

**As it stands:**

```
Init writes the settings opencode must hold for the plugin integration — automatic
compaction off (`compaction.auto: false`) and the plugin entry — into opencode's global
configuration file, in opencode's own format, and installs the plugin that entry names. It adds
nothing else to opencode's configuration. Where that file holds what init cannot rewrite unchanged
(comments), init leaves the file as it is, names the two settings to add, and fails.
```

**Becomes:**

```
Init installs the plugin where opencode loads plugins, under opencode's global configuration
directory, so opencode loads it with no configuration entry. Re-running init replaces it with the
plugin of the running binary. mempro writes nothing into opencode's configuration files and needs no
opencode setting: opencode's own settings, automatic compaction among them, stay as the user has
them ([§1.9](../../1-operating-model/1.9-the-host-boundary.md)).
```

