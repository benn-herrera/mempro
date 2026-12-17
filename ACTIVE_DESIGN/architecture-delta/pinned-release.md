# [Pinned release](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/pinned-release.md)

**As it stands:**

```
The supported opencode release is not yet stated: the production plugin and service are not built. The prototype states it in the version check of its `sim-opencode` recipe, on `probe-path`. The source clone at `../opencode` is kept on the installed release's tag, so the code read is the code run.
```

**Becomes:**

```
The supported opencode release is v2.6.3. The source clone at `../opencode` is kept on the
installed release's tag, so the code read is the code run. At setup the plugin sends opencode's
version (`app.version` in the plugin context) to the service, which logs a warning when it is not
the supported release: hooks marked experimental, `experimental.idle` among them, change between
releases.

Embedding recall needs opencode's `experimental.generate.embed` plugin route, which no release
offers yet (opencode issue #62794). Until one does, embedding recall runs only on a local opencode
build of v2.6.3 that adds that route; it reports a version other than v2.6.3, so the service logs
the version warning under it. Unmodified v2.6.3 runs everything else, with recall symbolic-only
(see "Model access and inference telemetry").
```
