# [Token ceiling and model context window](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/token-ceiling-and-model-context-window.md)

**As it stands:**

```
Under the plugin route the model's limits come from opencode. For the model a `session.context`
input names, the plugin sends a `limit` with the `compose` call, from that model's limits in
opencode's model domain. Its `output` is the model's `limit.output`. Its `context` is the most a
request may hold before opencode's automatic compaction comes due (see "Integration shape",
Compaction). That is the model's input window, the smaller of `limit.input` and `limit.context`
where both are set, less opencode's compaction reserve: 15% of that window, or 16000 tokens when
that is more. The plugin computes it. The service sets the
request's output reserve, the answer's `maxTokens`, which the plugin applies as
`options.maxTokens`, to the smaller of `memops.DefaultResponseReserveTokens` and the `limit`'s
`output`. It enforces as the token ceiling the smaller of `memops.DefaultTokenCeiling` and the
`limit`'s `context` less that reserve (`memops.BudgetForCeiling`), so the composed request leaves
opencode's compaction reserve free. A `context` at or below that reserve leaves no room for a
request: the service refuses the `compose` call (see "Failure handling"). The working-set slots take their byte budgets from that ceiling
```

**Becomes:**

```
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
```

