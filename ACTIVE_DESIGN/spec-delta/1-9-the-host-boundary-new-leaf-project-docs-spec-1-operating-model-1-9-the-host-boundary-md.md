# §1.9 The host boundary (new leaf `PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md`)

```
### 1.9 The host boundary

opencode is the **host**. Everything in mempro that depends on opencode is on the host side of
the boundary. That covers opencode's message, prompt, event and hook formats, its tool names, its
storage and configuration formats, and every way these differ between opencode releases. The host
side is the plugin, the code that installs it where opencode loads plugins
([§8.1](../8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-mempro-init/opencode-settings.md)),
and the cleanup of opencode's database ([§1.7](1.7-opencode-storage.md)), all shipped and
versioned with mempro. The memory service is host-neutral. So is the `mempro` command line
([§4.1](../4-user-surface/4.1-cli-command-surface.md)): a `mempro` command, `mempro init`
among them, may run host-side code, but reads and writes nothing of opencode's itself. The memory
service's behavior does not depend on which opencode release is running.

- What crosses the boundary is expressed in this SPEC's terms, never in opencode's:
  - deltas ([§3.0.1](../3-core-algorithms/3.0-all-content-enters-through-one-pipeline-deltas/3.0.1-the-delta-taxonomy.md))
  - turn boundaries ([§3.0.4](../3-core-algorithms/3.0-all-content-enters-through-one-pipeline-deltas/3.0.4-turn-boundaries-and-per-turn-engagement-coalescing.md))
  - content for the slots that carry opencode content ([§3.1](../3-core-algorithms/3.1-working-set-composition/slots-for-opencode-content.md))
  - the composed request ([§3.1](../3-core-algorithms/3.1-working-set-composition/index.md))
  - model judgments ([§8.2.1](../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.1-model-access-through-the-host.md))
  - the turns opencode stored, for reconcile ([§1.6](1.6-resume.md))
  - the embedding model reference, and whether the host serves it
    ([§8.2.2](../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md))
- The plugin turns opencode's activity into these terms, and turns each answer from the memory
  service into what opencode takes.
- Session, message and tool-call ids reach the memory service as opaque keys: it stores them,
  tests them for equality and logs them, and never derives anything from their form.
- The opencode version reaches the memory service as an opaque value that it only logs: it is not
  stored elsewhere, compared or tested, and no behavior of the memory service depends on it.
- opencode's project directory reaches the memory service as a filesystem path
  ([§4.5.1](../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.1-active-project-directory.md)),
  a host-neutral value.
- The event log records the opencode version as the plugin reports it, each time a plugin
  connects to the memory service.
- Any check of whether the running opencode release is supported is made on the host side.
  Supporting a different release changes only the host side. The memory service, the store format
  ([§2.1](../2-data-model/2.1-storage-layout/index.md)) and the event-log vocabulary
  ([§2.8](../2-data-model/2.8-log-event-format-logs-yyyy-mm-dd-log/index.md)) stay as they are.
- The memory service never reads or writes opencode's storage or configuration. Reading opencode's
  stored turns ([§1.6](1.6-resume.md)) and cleaning up its database ([§1.7](1.7-opencode-storage.md))
  happen on the host side. mempro writes nothing into opencode's configuration files
  ([§8.1](../8-bootstrap-and-lifecycle/8.1-first-run-scaffolding-mempro-init/opencode-settings.md)).
```

