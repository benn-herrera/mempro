# [Hook-driven turn phases](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/hook-driven-turn-phases/index.md)

**As it stands:**

```
`turn.RunWithInfo` owns a whole turn in-process. Under opencode, opencode owns the model call and
the tool loop, so the memory service is driven by hook events through entry points, one per turn
phase, instead. Composition is already separable: `workset.Compose` is a pure renderer
reached through the `MemoryOps.ComposeWorkingSet` port.

| Phase | Driven by | Covers |
|---|---|---|
| `BeginTurn` | `session.prompt` | budget, live-turn reject (refuse a single user prompt that exceeds its live-turn share; `internal/turn/livebudget.go`), day rollover, pre-turn snapshot, `TurnNumber++`, prompt journal, expiry of staged symbols, pre-event deltas (file deltas a step carries ahead of its prompt, `Step.PreEvents`), `user.prompt` delta |
| `ComposeRequest` | `session.context` | working-set composition and request assembly, from this turn's messages in the hook input |
| `IngestToolResult` | `tool.execute.after` | tool-result deltas, held and applied in call order |
| `IngestModelResponse` | `session.execution.succeeded` | tag strip (from the body the service keeps for in-run history; whether the text opencode stores and shows is stripped is U3, see "Topic-tag mechanics"), response journal, ceiling check, `model.response` delta |
| `CloseTurn` | `session.execution.succeeded`, after `IngestModelResponse` | engagement, closing scan (the decay check for threads due to close), `CommitTurn`, working-set persist, transcript tail; idempotent |
| `AbortTurn` | `session.execution.failed`, `.interrupted`, or a phase error | pre-authoritative rollback (before any authoritative write has landed) to the pre-turn snapshot |

In the prototype, the phases exist in `internal/turn/probe_phases.go`; `RunTurnInProcess`
recomposes them into the in-process turn. `RunWithInfo` is not yet re-expressed over them. The
phases call 34 unexported identifiers of `internal/turn` (probe results §8), so they stay in that
package; `just probe-deps` regenerates the list.
```

**Becomes:**

```
Under opencode, opencode owns the model call and the tool loop, so the memory service is driven by
hook events through entry points exported from `internal/turn`, one per turn phase. The in-process
turn, `turn.RunWithInfo`, is composed from the same phases plus its own consult loop: streaming
through the topic-tag filter, the three re-prompt causes and their caps, and the silent-turn
guard. Only that loop reads `State.Client`; no phase does, and the
service builds its `State` with no client and no curator. Composition is separable:
`workset.Compose` is a pure renderer reached through the `MemoryOps.ComposeWorkingSet` port.

The `session.prompt` hook registers a prompt (its message id, its text and the session's
directory) and answers `delivery: queue`, so no prompt enters a running turn (SPEC §3.0.4). A turn
opens at the first `session.context` call whose input holds a registered prompt's message, so a
prompt opencode holds back opens nothing early.

| Phase | Driven by | Covers |
|---|---|---|
| `BeginTurn` | the first `session.context` call whose input holds a registered prompt's message | budget, live-turn reject (refuse a single user prompt that exceeds its live-turn share; `internal/turn/livebudget.go`; under opencode the prompt hook cannot refuse it, so its turn does not open and its requests are composed without a turn, see "Integration shape"), day rollover, pre-turn snapshot, `TurnNumber++`, prompt journal, expiry of staged symbols, pre-event deltas (file deltas a step carries ahead of its prompt, `Step.PreEvents`), `user.prompt` delta |
| `ComposeRequest` | `session.context` | recall over the turn's content so far, each accepted candidate fetched into the active set (see "Recall paths"), then working-set composition and request assembly, from this turn's messages in the hook input |
| `IngestToolResult` | `tool.execute.after`, applied at the next `session.context` | tool-result deltas, held and applied in call order; returns the deltas as `boundTaskResultDeltas` bounded them, which the composed request's tool results take (SPEC §3.1 "Tool output in composed requests") |
| `IngestModelResponse` | turn close (see "Close ordering") | tag strip (from the body the service keeps for in-run history; whether the text opencode stores and shows is stripped is U3, see "Topic-tag mechanics"), response journal, ceiling check from the provider's prompt-token count, the `model.inference-telemetry` line from the usage it is passed, the `system.empty-response` line, `model.response` delta, in the in-process order; no re-prompt fires (SPEC §3.3) |
| `CloseTurn` | turn close, after `IngestModelResponse` | engagement, turn-close recall, the `recall_fires` increments of the turn's accepted candidates, closing scan (the decay check for threads due to close), `CommitTurn`, working-set persist, transcript tail; idempotent |
| `AbortTurn` | `session.execution.failed`, `.interrupted`, or a phase error | pre-authoritative rollback (before any authoritative write has landed) to the pre-turn snapshot, which undoes the active-set changes of the turn's recall accepts |
```

