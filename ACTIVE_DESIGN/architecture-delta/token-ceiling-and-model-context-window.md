# [Token ceiling and model context window](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/token-ceiling-and-model-context-window.md)

**As it stands:**

```
The default `context.token-budget` (200000, SPEC §2.6.1) is the token ceiling composition enforces.
256K is the model context window the simulation and working-set sizing assume, so the ceiling sits
below it.
```

**Becomes:**

```
The default `context.token-budget` (200000, SPEC §2.6.1) is the token ceiling composition enforces.
256K is the model context window the simulation and working-set sizing assume, so the ceiling sits
below it. The window figure affects active-threads slot byte budgets, the pressure to close threads,
recall query depth, and the mock client's need to simulate token counts for budget-exhaustion
testing.

Under the plugin route the model's limits come from opencode. For the model a `session.context`
input names, the plugin adds that model's `limit.context` and `limit.output` from its model domain
to the input it forwards. The service sets the request's output reserve, `options.maxTokens`, to
the smaller of `memops.DefaultResponseReserveTokens` and `limit.output`, and enforces as the token
ceiling the smaller of `context.token-budget` and `limit.context` less that reserve
(`memops.BudgetForCeiling`). The working-set slots take their byte budgets from that ceiling
(SPEC §3.1), and the transcript tail and the current turn's messages are bounded with the rest of
the request against that ceiling (SPEC §3.1), as follows.

What composition bounds before the request is sent: each slot, truncated to its byte budget; the
transcript tail (`boundHistoryTail`); each task-class tool result (`boundTaskResultDeltas`). What
it does not: the sum of the current turn's own messages, a file read's body (opencode's `read`
returns one page per call) and opencode's system text and tool definitions (not built, ROADMAP A6,
A7). A turn whose own messages push the request past the ceiling is sent as composed; the check
after the response logs `system.context-ceiling-breach` from the provider's prompt-token count, or
`system.context-ceiling-unenforceable` when no count arrived. A request past the model's context
limit fails at the provider, and the turn aborts (see "Hook-driven turn phases").
```

