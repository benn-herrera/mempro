#### opencode settings

Init installs the plugin where opencode loads plugins, under opencode's global configuration
directory, so opencode loads it with no configuration entry. Re-running init replaces it with the
plugin of the running binary. mempro writes nothing into opencode's configuration files and needs no
opencode setting: opencode's own settings, automatic compaction among them, stay as the user has
them ([§1.9](../../1-operating-model/1.9-the-host-boundary.md)).

