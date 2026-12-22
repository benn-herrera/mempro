# CONVENTIONS – mempro

Project-specific process and house rules

Must-see:

- No consumer-facing behaviors or outcomes are designed here – that belongs to SPEC
- No project mechanisms or code structure are put forth – that belongs to ARCHITECTURE
- Always read [Two gates](build-test/two-gates-do-not-conflate-them.md) before choosing a gate check
- A question re-asked is reopened in zed, not retyped: [Pending questions](house-rules-for-agents/pending-questions.md)

Contents:

- [Before a change](before-a-change.md)
- [Plan & Execute Process](plan-execute-process/index.md)
  - [Sim harness gates](plan-execute-process/sim-harness-gates.md)
  - [Probe work](plan-execute-process/probe-work.md)
  - [ROADMAP](plan-execute-process/roadmap.md)
- [Repo state](repo-state/index.md)
  - [Pre-production: no transition scaffolding](repo-state/pre-production-no-transition-scaffolding.md)
  - [Versioning and acceptance](repo-state/versioning-and-acceptance.md)
- [Build / test](build-test/index.md)
  - [Two gates — do not conflate them](build-test/two-gates-do-not-conflate-them.md)
- [House rules for agents](house-rules-for-agents/index.md)
  - [Dependencies](house-rules-for-agents/dependencies.md)
  - [All clock reads use `internal/clock`](house-rules-for-agents/all-clock-reads-use-internal-clock.md)
  - [Match the data model](house-rules-for-agents/match-the-data-model.md)
  - [Serialized data is debuggable](house-rules-for-agents/serialized-data-is-debuggable.md)
  - [opencode clone: referent only](house-rules-for-agents/opencode-clone-referent-only.md)
  - [Spawned processes: verified dead](house-rules-for-agents/spawned-processes-verified-dead.md)
  - [Test-cache hygiene](house-rules-for-agents/test-cache-hygiene.md)
  - [Pending questions](house-rules-for-agents/pending-questions.md)
- [Document conventions](document-conventions.md)
