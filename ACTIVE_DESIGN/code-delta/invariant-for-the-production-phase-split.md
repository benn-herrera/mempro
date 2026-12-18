# [Invariant for the production phase split](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/invariant-for-the-production-phase-split.md)

**CODE:** Refactor. The memory service drives the same `internal/turn` phases, in the same order,
from the new calls as it did from the hook inputs; no code of `internal/turn` changes. The leaf
stays true.

**TEST:** none. The in-process simulation reproduces its committed baselines with no metric change
(`just DURATION=1d sim-fidelity`), which the package's done-line run confirms.
