# Switchable SQLite memory-store backend

The memory service gets a second memory-store backend, chosen by a `config.toml` setting: one
SQLite database in the store directory. The git-backed file backend stays the default. Both
backends give the memory logic the same guarantees:
- a turn's writes land together or not at all;
- a crash loses at most one turn;
- each completed day is sealed into permanent history once;
- archived threads restore against an integrity hash.

Both pass the same checks: one port contract suite, the crash-recovery scenarios and
`sim-fidelity` against the committed baselines. The work serves whoever iterates on mempro: they
can run the simulation without the cost of two git repositories. To get there, `MemoryOps` becomes
the only route to memory-store data, and the Go compiler enforces it. SPEC keeps records, fields and
backend-neutral outcomes; file formats and git mechanics move to ARCHITECTURE. This design
supersedes the ROADMAP ticket "Memory store backend: SQLite in place of git-backed files.", which
the plan retires.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The summary text is not to be consistency checked. The design is authoritative.

Contents:

- [SPEC delta](spec-delta/index.md)
  - [§1.8 Memory vetting](spec-delta/1-8-memory-vetting.md)
  - [§2 Data model](spec-delta/2-data-model.md)
  - [§2.1 Storage layout](spec-delta/2-1-storage-layout.md)
  - [§2.2 Thread registry record schema](spec-delta/2-2-thread-registry-record-schema.md)
  - [§2.3 Thread record](spec-delta/2-3-thread-record.md)
  - [§2.4 Symbol index](spec-delta/2-4-symbol-index.md)
  - [§2.5 Project metadata schema](spec-delta/2-5-project-metadata-schema.md)
  - [§2.5.1 Authoritative: project metadata](spec-delta/2-5-1-authoritative-project-metadata.md)
  - [§2.5.2 Derived: project digest](spec-delta/2-5-2-derived-project-digest.md)
  - [§3.0.1 The delta taxonomy](spec-delta/3-0-1-the-delta-taxonomy.md)
  - [§3.1 Truncation policy](spec-delta/3-1-truncation-policy.md)
  - [§3.3 Symbol extraction (two passes)](spec-delta/3-3-symbol-extraction-two-passes.md)
  - [§3.5 Closing a thread](spec-delta/3-5-closing-a-thread.md)
  - [§3.8 Cold storage](spec-delta/3-8-cold-storage.md)
  - [§3.8 Runs only at day rollover](spec-delta/3-8-runs-only-at-day-rollover.md)
  - [§3.8.1 Mechanism](spec-delta/3-8-1-mechanism.md)
  - [§3.8.2 Storage properties](spec-delta/3-8-2-storage-properties.md)
  - [§3.8.3 Restore](spec-delta/3-8-3-restore.md)
  - [§3.9.1 Persistent storage and retention](spec-delta/3-9-1-persistent-storage-and-retention.md)
  - [§3.10.2 Staging buffer](spec-delta/3-10-2-staging-buffer.md)
  - [§3.10.4 Promotion](spec-delta/3-10-4-promotion.md)
  - [§3.11 Memory store commit cadence](spec-delta/3-11-memory-store-commit-cadence.md)
  - [§3.11 Per-turn](spec-delta/3-11-per-turn.md)
  - [§3.11 Per-day](spec-delta/3-11-per-day.md)
  - [§3.11 gc cadence](spec-delta/3-11-gc-cadence.md)
  - [§4.1 CLI command surface](spec-delta/4-1-cli-command-surface.md)
  - [§4.5.8 Startup recovery after unclean shutdown](spec-delta/4-5-8-startup-recovery-after-unclean-shutdown.md)
  - [§8 Bootstrap and lifecycle](spec-delta/8-bootstrap-and-lifecycle.md)
  - [§8.1 First-run scaffolding (`mempro init`)](spec-delta/8-1-first-run-scaffolding-mempro-init.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [§8.3 Memory store validation at commit](spec-delta/8-3-memory-store-validation-at-commit.md)
  - [§8.3 No git pre-commit hook is installed](spec-delta/8-3-no-git-pre-commit-hook-is-installed.md)
  - [SPEC entry point](spec-delta/spec-entry-point.md)
- [ARCHITECTURE delta](architecture-delta/index.md)
  - [Port-and-adapter at the memory store boundary](architecture-delta/port-and-adapter-at-the-memory-store-boundary.md)
  - [Module map](architecture-delta/module-map.md)
  - [Storage non-negotiables](architecture-delta/storage-non-negotiables.md)
  - [Anti-patterns to push back on](architecture-delta/anti-patterns-to-push-back-on.md)
  - [Storage and record formats](architecture-delta/storage-and-record-formats.md)
  - [Store directory layout](architecture-delta/store-directory-layout.md)
  - [Thread directory (`threads/thr_<id>/`)](architecture-delta/thread-directory-threads-thr-id.md)
  - [SQLite backend (`PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`, new leaf)](architecture-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md-new-leaf.md)
  - [Mechanisms](architecture-delta/mechanisms.md)
  - [ARCHITECTURE entry point](architecture-delta/architecture-entry-point.md)
  - [Crash recovery and the turn and history repositories](architecture-delta/crash-recovery-and-the-turn-and-history-repositories.md)
  - [Commit cadence (`PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/commit-cadence.md`, new leaf)](architecture-delta/commit-cadence-project-docs-architecture-mechanisms-crash-recovery-and-the-turn-and-history-repositories-commit-cadence-md-new-leaf.md)
  - [Mechanism names](architecture-delta/mechanism-names.md)
  - [Automatic vs model-controlled](architecture-delta/automatic-vs-model-controlled.md)
  - [Hook-driven turn phases](architecture-delta/hook-driven-turn-phases.md)
  - [The composed request and its slots](architecture-delta/the-composed-request-and-its-slots.md)
  - [File layout — `internal/scenarios/`](architecture-delta/file-layout-internal-scenarios.md)
  - [Acceptance-run mechanics](architecture-delta/acceptance-run-mechanics.md)
  - [Event log format](architecture-delta/event-log-format.md)
- [Code delta](code-delta/index.md)
  - [Port-and-adapter at the memory store boundary](code-delta/port-and-adapter-at-the-memory-store-boundary.md)
  - [Module map](code-delta/module-map.md)
  - [SQLite backend (`PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`)](code-delta/sqlite-backend-project-docs-architecture-mechanisms-sqlite-backend-md.md)
  - [§4.1 CLI command surface](code-delta/4-1-cli-command-surface.md)
  - [Event log format](code-delta/event-log-format.md)
  - [Acceptance-run mechanics](code-delta/acceptance-run-mechanics.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [§2.1 Storage layout](code-delta/2-1-storage-layout.md)
