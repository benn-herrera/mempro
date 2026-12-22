### 8.1 First-run scaffolding (`mempro init`)

Idempotent. Creates the store directory ([§2.1](../../2-data-model/2.1-storage-layout/index.md)); writes seed
`directives/defaults.md`; writes seed `directives/user.md` where absent; writes mempro's configuration file under
`~/.config/mempro/` ([§8.2.2](../8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)) as a template with a commented-out example block.

Contents:

- [§8.1 opencode settings](opencode-settings.md)
