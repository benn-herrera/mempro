# [Invariant for the production phase split](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/invariant-for-the-production-phase-split.md)

Refactor. `turn.RunWithInfo` (`internal/turn/turn.go`) is re-expressed on the exported phases
`BeginTurn`, `ComposeRequest`, `IngestToolResult`, `IngestModelResponse`, `CloseTurn` and
`AbortTurn`, with the in-process consult loop staying in `RunWithInfo` as "Hook-driven turn
phases" states. `Run`, `RunWithDeltas` and
`RunWithInfo` keep their signatures, so the sim harness and the `internal/turn` tests call them
unchanged. Every write and every event-log line of an in-process turn keeps its order, so
`just DURATION=1d sim-fidelity` reproduces `internal/scenarios/testdata/baselines/` with no metric
change, and `AbortTurn` keeps the retraction rollback the leaf states. The leaf stays true.

The leaf's evidence is a `sim-fidelity` run of the split alone against the unchanged baselines;
recall at every request composition changes in-process behavior and re-commits the baselines, so
it is not part of that run.
