### Hook-driven turn phases

Under opencode, opencode owns the model call and the tool loop, so the memory service is driven by
the plugin's calls (see "Service protocol") through entry points exported from `internal/turn`,
one per turn phase. The in-process
turn, `turn.RunWithInfo`, is composed from the same phases plus its own consult loop: streaming
through the topic-tag filter, the three re-prompt causes and their caps, and the silent-turn
guard. Only that loop reads `State.Client`; no phase does, and the
service builds its `State` with no client and no curator. Composition is separable:
`workset.Compose` is a pure renderer called by `internal/compose` over port reads.

The `prompt` call registers a prompt (its message id, its text and the session's directory); once
the service accepts it, the plugin answers opencode's `session.prompt` hook with
`delivery: queue`, so no prompt enters a running turn (SPEC §3.0.4). A turn opens at the first
`compose` call whose transcript holds a registered prompt's message, so a prompt opencode holds
back opens nothing early.

| Phase | Driven by | Covers |
|---|---|---|
| `BeginTurn` | the first `compose` call whose transcript holds a registered prompt's message | budget, live-turn reject (refuse a single user prompt that exceeds its live-turn share; `internal/turn/livebudget.go`; under opencode the prompt hook cannot refuse it, so its turn does not open and its requests are composed without a turn, see "Integration shape"), day rollover, pre-turn snapshot, `TurnNumber++`, prompt journal, expiry of staged symbols, pre-event deltas (file deltas a step carries ahead of its prompt, `Step.PreEvents`), `user.prompt` delta |
| `ComposeRequest` | `compose` | recall over the turn's content so far, each accepted candidate fetched into the active set (see "Recall paths"), then working-set composition and request assembly, from this turn's messages in the transcript |
| `IngestToolResult` | `tool`, applied at the next `compose` | tool-result deltas, held and applied in call order; returns the deltas as `boundTaskResultDeltas` bounded them, which the composed request's tool results take (SPEC §3.1 "Tool output in composed requests") |
| `IngestModelResponse` | turn close (see "Close ordering") | tag strip (from the body the service keeps for in-run history; not built: stripping it from the text opencode stores and shows, SPEC §5.1.1; whether the tag stays is U3, see "Topic-tag mechanics"), response journal, ceiling check from the provider's prompt-token count, the `model.inference-telemetry` line from the usage it is passed, the `system.empty-response` line, `model.response` delta, in the in-process order; no re-prompt fires (SPEC §3.3) |
| `CloseTurn` | turn close, after `IngestModelResponse` | engagement, turn-close recall, the `recall_fires` increments of the turn's accepted candidates, closing scan (the decay check for threads due to close), `CommitTurn`, working-set persist, transcript tail; idempotent |
| `AbortTurn` | an `ended` event with outcome `failed` or `interrupted`, or a phase error | pre-authoritative rollback (before any authoritative write has landed) to the pre-turn snapshot, which undoes the active-set changes of the turn's recall accepts |

Contents:

- [Close ordering](close-ordering.md)
- [Invariant for the production phase split](invariant-for-the-production-phase-split.md)
