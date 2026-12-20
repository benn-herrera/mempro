# [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)

**As it stands:**

```markdown
[store]
backend = "git"
```

**Becomes:**

```markdown
[store]
backend = "sqlite"
```

**As it stands:**

```markdown
- `[store] backend` — optional; the memory store's backend ([§2.1](../../2-data-model/2.1-storage-layout/index.md)): `"git"`, the default, or
  `"sqlite"`. It takes effect when the store directory is created; a store directory keeps the
  backend it was created with. When it names a backend other than the one the store directory
  holds, the memory service and every CLI verb refuse to open the store, and the refusal names both
  backends. Any other value refuses to open, naming the value. Nothing converts a store from one
  backend to the other.
```

**Becomes:**

```markdown
- `[store] backend` — optional; the memory store's backend ([§2.1](../../2-data-model/2.1-storage-layout/index.md)): `"sqlite"`, the default and
  only backend. Any other value, `"git"` included, makes the memory service and every CLI verb
  refuse to open the store; the refusal names the value and the backend this mempro has.
```

