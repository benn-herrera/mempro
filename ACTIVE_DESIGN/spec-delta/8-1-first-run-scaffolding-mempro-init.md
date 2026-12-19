# [§8.1 First-run scaffolding (`mempro init`)](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-mempro-init/index.md)

**As it stands:**

```
Idempotent. Creates the directory layout from [§2.1](../../2-data-model/2.1-storage-layout/index.md); runs `git init`; writes seed
```

**Becomes:**

```
Idempotent. Creates the store directory ([§2.1](../../2-data-model/2.1-storage-layout/index.md)) in the backend `[store] backend` selects ([§8.2.2](../8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)); writes seed
```

