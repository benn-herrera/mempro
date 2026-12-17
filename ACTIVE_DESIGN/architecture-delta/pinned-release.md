# [Pinned release](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/pinned-release.md)

**As it stands:**

```
The supported opencode release is not yet stated: the production plugin and service are not built. The prototype states it in the version check of its `sim-opencode` recipe, on `probe-path`. The source clone at `../opencode` is kept on the installed release's tag, so the code read is the code run.
```

**Becomes:**

```
The supported opencode release is v2.5.1. The source clone at `../opencode` is kept on the
installed release's tag, so the code read is the code run. At setup the plugin sends opencode's
version (`app.version` in the plugin context) to the service, which logs a warning when it is not
the supported release: hooks marked experimental, `experimental.idle` among them, change between
releases.
```

