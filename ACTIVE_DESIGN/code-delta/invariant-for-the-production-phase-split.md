# [Invariant for the production phase split](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/invariant-for-the-production-phase-split.md)

Refactor. The memory service drives the same `internal/turn` phases, in the same order, from the
new calls as it did from the hook inputs; no code of `internal/turn` changes. The in-process
simulation reproduces its committed baselines with no metric change. The leaf stays true.
