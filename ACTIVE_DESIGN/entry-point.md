# Retire the git memory-store backend

mempro keeps one memory-store backend, SQLite. For the person running mempro: `[store] backend`
takes `"sqlite"`, the default and only value, and any other value, `"git"` included, makes the
memory service and every verb refuse to open the store. The format check refuses a store written
in any format revision older than the current one. Two new read-only verbs, `mempro store days`
and `mempro store dump`, list the sealed days and print the store's records, as they stand now or
as they stood after any sealed day, so that ordinary `diff` compares two days. For people working on mempro: the
`memops` port and its contract suite stay as the boundary a future backend would plug into. The
port loses the fields and operations that only the git backend gave meaning to, and it gains the
two history reads the new verbs use. The project documents describe one store mechanism. The
simulation records and compares no git-only gauges, and `go-git` leaves the dependency graph.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The summary text is not to be consistency checked. The design is authoritative.

Contents:

- [SPEC delta](spec-delta/index.md)
  - [§2 Data model](spec-delta/2-data-model.md)
  - [§2.1 Storage layout](spec-delta/2-1-storage-layout.md)
  - [§2.3 Thread record](spec-delta/2-3-thread-record.md)
  - [§3.11 Memory store commit cadence](spec-delta/3-11-memory-store-commit-cadence.md)
  - [§3.11 Per-day](spec-delta/3-11-per-day.md)
  - [§4.1 CLI command surface](spec-delta/4-1-cli-command-surface.md)
  - [§4.5.8 Startup recovery after unclean shutdown](spec-delta/4-5-8-startup-recovery-after-unclean-shutdown.md)
  - [§8.1 First-run scaffolding (`mempro init`)](spec-delta/8-1-first-run-scaffolding-mempro-init.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [§9.1 Version lines](spec-delta/9-1-version-lines.md)
- [ARCHITECTURE delta](architecture-delta/index.md)
  - [ARCHITECTURE entry point](architecture-delta/architecture-entry-point.md)
  - [Mechanisms](architecture-delta/mechanisms.md)
  - [Crash recovery and the turn and history repositories](architecture-delta/crash-recovery-and-the-turn-and-history-repositories.md)
  - [Observables](architecture-delta/observables.md)
  - [Turn transaction and journal](architecture-delta/turn-transaction-and-journal.md)
  - [Recovery cases](architecture-delta/recovery-cases.md)
  - [Repository invariants](architecture-delta/repository-invariants.md)
  - [Day rollover](architecture-delta/day-rollover.md)
  - [Mechanism names](architecture-delta/mechanism-names.md)
  - [Commit cadence](architecture-delta/commit-cadence.md)
  - [SQLite backend](architecture-delta/sqlite-backend.md)
  - [Storage and record formats](architecture-delta/storage-and-record-formats.md)
  - [Store directory layout](architecture-delta/store-directory-layout.md)
  - [Thread registry record](architecture-delta/thread-registry-record.md)
  - [Thread record](architecture-delta/thread-record.md)
  - [Symbol index](architecture-delta/symbol-index.md)
  - [Project metadata](architecture-delta/project-metadata.md)
  - [Archive entry](architecture-delta/archive-entry.md)
  - [Port-and-adapter at the memory store boundary](architecture-delta/port-and-adapter-at-the-memory-store-boundary.md)
  - [Storage non-negotiables](architecture-delta/storage-non-negotiables.md)
  - [Module map](architecture-delta/module-map.md)
  - [Key abstractions](architecture-delta/key-abstractions.md)
  - [Automatic vs model-controlled](architecture-delta/automatic-vs-model-controlled.md)
  - [Anti-patterns to push back on](architecture-delta/anti-patterns-to-push-back-on.md)
  - [Closing a thread](architecture-delta/closing-a-thread.md)
  - [Memory consolidation](architecture-delta/memory-consolidation.md)
  - [Memory vetting](architecture-delta/memory-vetting.md)
  - [Isolating the model-family surface](architecture-delta/isolating-the-model-family-surface.md)
  - [Project identity](architecture-delta/project-identity.md)
  - [Start order and resume](architecture-delta/start-order-and-resume.md)
  - [Event log format](architecture-delta/event-log-format.md)
  - [Acceptance-run mechanics](architecture-delta/acceptance-run-mechanics.md)
  - [File layout — `internal/scenarios/`](architecture-delta/file-layout-internal-scenarios.md)
  - [Topic-tag mechanics](architecture-delta/topic-tag-mechanics.md)
  - [The composed request and its slots](architecture-delta/the-composed-request-and-its-slots.md)
  - [One inspection location](architecture-delta/one-inspection-location.md)
  - [Applying the thesis](architecture-delta/applying-the-thesis.md)
  - [Recall paths (four, ordered by cost)](architecture-delta/recall-paths-four-ordered-by-cost.md)
  - [Thread lifecycle](architecture-delta/thread-lifecycle.md)
  - [Projection](architecture-delta/projection.md)
  - [Symbol normalization](architecture-delta/symbol-normalization.md)
  - [Active-set and dormant-set order](architecture-delta/active-set-and-dormant-set-order.md)
  - [Asymmetric cost: prove ahead of time](architecture-delta/asymmetric-cost-prove-ahead-of-time.md)
- [Code delta](code-delta/index.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [Port-and-adapter at the memory store boundary](code-delta/port-and-adapter-at-the-memory-store-boundary.md)
  - [§3.9.1 Persistent storage and retention](code-delta/3-9-1-persistent-storage-and-retention.md)
  - [§4.1 CLI command surface](code-delta/4-1-cli-command-surface.md)
  - [Acceptance-run mechanics](code-delta/acceptance-run-mechanics.md)
  - [SQLite backend](code-delta/sqlite-backend.md)
