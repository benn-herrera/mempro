# The host boundary: an opencode-neutral memory service

mempro's memory service knows nothing of opencode. No opencode message, hook, event, tool or
configuration format reaches it, and nothing it does depends on which opencode release runs.
Everything that depends on opencode is on the host side, in the plugin. That covers translating
opencode's hooks and events into the service's calls, building opencode's request from the
service's answers, and answering opencode's title and compaction hooks. `mempro init` installs the
plugin by copying it to where opencode loads plugins, and mempro writes nothing into opencode's
configuration. No compaction opencode runs, under any of its settings, makes a model request,
changes what a composed request carries or loses a turn. The plugin stays a
stateless adapter, and
the service stays the single writer of memory. The plugin reports opencode's version each time it
connects, and the service only logs it. No supported release is pinned, so following opencode's
current release changes the host side alone. SPEC states where the boundary lies, for the
project's maintainers and for any compliant implementation.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The summary text is not to be consistency checked. The design is authoritative.

Contents:

- [SPEC delta](spec-delta/index.md)
  - [§1.9 The host boundary (new leaf `PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md`)](spec-delta/1-9-the-host-boundary-new-leaf-project-docs-spec-1-operating-model-1-9-the-host-boundary-md.md)
  - [§1 Operating model](spec-delta/1-operating-model.md)
  - [SPEC entry point](spec-delta/spec-entry-point.md)
  - [§1.1 Sessions and service runs](spec-delta/1-1-sessions-and-service-runs.md)
  - [§1.6 Resume](spec-delta/1-6-resume.md)
  - [§4.5.8 Startup recovery after unclean shutdown](spec-delta/4-5-8-startup-recovery-after-unclean-shutdown.md)
  - [§5.1.1 Format](spec-delta/5-1-1-format.md)
  - [§3.1 Slots for opencode content](spec-delta/3-1-slots-for-opencode-content.md)
  - [§8.1 opencode settings](spec-delta/8-1-opencode-settings.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [§8.2.1 Model access through the host](spec-delta/8-2-1-model-access-through-the-host.md)
- [ARCHITECTURE delta](architecture-delta/index.md)
  - [ARCHITECTURE entry point](architecture-delta/architecture-entry-point.md)
  - [Plugin route](architecture-delta/plugin-route.md)
  - [Tense](architecture-delta/tense.md)
  - [Pinned release](architecture-delta/pinned-release.md)
  - [Service protocol (new leaf `PROJECT_DOCS/ARCHITECTURE/plugin-route/service-protocol.md`)](architecture-delta/service-protocol-new-leaf-project-docs-architecture-plugin-route-service-protocol-md.md)
  - [Service protocol](architecture-delta/service-protocol.md)
  - [Failure handling](architecture-delta/failure-handling.md)
  - [Integration shape](architecture-delta/integration-shape.md)
  - [Event observation](architecture-delta/event-observation.md)
  - [Ordering and correlation](architecture-delta/ordering-and-correlation.md)
  - [Injection handling](architecture-delta/injection-handling.md)
  - [Hook-driven turn phases](architecture-delta/hook-driven-turn-phases.md)
  - [Close ordering](architecture-delta/close-ordering.md)
  - [Start order and resume](architecture-delta/start-order-and-resume.md)
  - [opencode database cleanup](architecture-delta/opencode-database-cleanup.md)
  - [Module map](architecture-delta/module-map.md)
  - [Model access and inference telemetry](architecture-delta/model-access-and-inference-telemetry.md)
  - [Token ceiling and model context window](architecture-delta/token-ceiling-and-model-context-window.md)
  - [The composed request and its slots](architecture-delta/the-composed-request-and-its-slots.md)
  - [One inspection location](architecture-delta/one-inspection-location.md)
  - [opencode-in-loop harness](architecture-delta/opencode-in-loop-harness.md)
  - [Event log format](architecture-delta/event-log-format.md)
- [Code delta](code-delta/index.md)
  - [Failure handling](code-delta/failure-handling.md)
  - [Invariant for the production phase split](code-delta/invariant-for-the-production-phase-split.md)
  - [Integration shape](code-delta/integration-shape.md)
  - [Service protocol](code-delta/service-protocol.md)
  - [Token ceiling and model context window](code-delta/token-ceiling-and-model-context-window.md)
