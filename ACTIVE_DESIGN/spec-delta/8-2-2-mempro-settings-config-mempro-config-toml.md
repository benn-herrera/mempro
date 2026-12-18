# [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)

**As it stands:**

```
The reference names one of opencode's providers and an embedding model it serves. The memory
service starts before opencode, so the reference is checked once opencode is running: when
opencode does not serve the reference as an embedding model, the memory service logs it once and
requests no embeddings until the plugin next attaches, and recall runs symbolic-only ([§3.4](../../3-core-algorithms/3.4-recall-matching/index.md)).
```

**Becomes:**

```
The reference names one of opencode's providers and an embedding model it serves. The memory
service passes it to the plugin unchanged, and the plugin resolves it against opencode
([§1.9](../../1-operating-model/1.9-the-host-boundary.md)). The reference is checked once the plugin
connects: when the plugin reports that opencode does not serve it as an embedding model, the
memory service logs it once and requests no embeddings until the plugin next connects, and recall
runs symbolic-only ([§3.4](../../3-core-algorithms/3.4-recall-matching/index.md)).
```

