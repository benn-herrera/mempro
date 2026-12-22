### 8.2 Configuration sources and precedence

mempro reads three kinds of configuration: its own settings ([§8.2.2](8.2.2-mempro-settings-config-mempro-config-toml.md)), directives ([§8.2.4](8.2.4-directive-precedence.md)) and
the environment ([§8.2.3](8.2.3-environment-variables.md)). opencode's configuration is read by opencode as it is; mempro writes nothing into
opencode's configuration files, and installs only its plugin ([§8.1](../8.1-first-run-scaffolding-mempro-init/opencode-settings.md)).

Contents:

- [§8.2.1 Model access through the host](8.2.1-model-access-through-the-host.md)
- [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](8.2.2-mempro-settings-config-mempro-config-toml.md)
- [§8.2.3 Environment variables](8.2.3-environment-variables.md)
- [§8.2.4 Directive precedence](8.2.4-directive-precedence.md)
