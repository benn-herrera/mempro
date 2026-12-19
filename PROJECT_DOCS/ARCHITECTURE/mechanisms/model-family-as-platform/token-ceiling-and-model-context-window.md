#### Token ceiling and model context window

The token ceiling composition enforces is `memops.DefaultTokenCeiling` (200000). Not built (ROADMAP "Directive-file plumbing for the §2.6.1 parameters"): reading `context.token-budget` (SPEC §2.6.1) in its place.
256K is the model context window the simulation and working-set sizing assume, so the ceiling sits
below it. The window figure affects active-threads slot byte budgets, the pressure to close threads,
recall query depth, and the mock client's need to simulate token counts for budget-exhaustion
testing.

Under the plugin route the model's limits come from opencode. For the model a `session.context`
input names, the plugin sends a `limit` with the `compose` call, from that model's limits in
opencode's model domain. Its `output` is the model's `limit.output`. Its `context` is the model's
input window, the smaller of `limit.input` and `limit.context` where both are set. Nothing in it is
kept free for opencode's compaction, whose trigger the plugin does not read: a compaction changes
nothing a composed request carries (see "Integration shape", Compaction). The service sets the
request's output reserve, the answer's `maxTokens`, which the plugin applies as
`options.maxTokens`, to the smaller of `memops.DefaultResponseReserveTokens` and the `limit`'s
`output`. It enforces as the token ceiling the smaller of `memops.DefaultTokenCeiling` and the
`limit`'s `context` less that reserve (`memops.BudgetForCeiling`). A `context` at or below that
reserve leaves no room for a request: the service refuses the `compose` call, and the plugin fails
it open, so opencode's own request reaches the model (see "Failure handling"; U7). The working-set slots take their byte budgets from that ceiling
(SPEC §3.1), as follows.

What composition bounds before the request is sent: each slot, truncated to its byte budget; the
transcript tail (`boundHistoryTail`); each task-class tool result (`boundTaskResultDeltas`). What
it does not: the sum of the current turn's own messages, a file read's body (opencode's `read`
returns one page per call) and opencode's system text and tool definitions (not built, ROADMAP A6,
A7). A turn whose own messages push the request past the ceiling is sent as composed; the check
after the response reads the prompt-token count of the turn's largest request (the step with the
most prompt tokens) and logs `system.context-ceiling-breach` from it, or
`system.context-ceiling-unenforceable` when no count arrived. A request past the model's context
limit fails at the provider, and the turn aborts (see "Hook-driven turn phases").

