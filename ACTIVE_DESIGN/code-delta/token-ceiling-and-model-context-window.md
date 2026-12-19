# [Token ceiling and model context window](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/token-ceiling-and-model-context-window.md)

**CODE:** Fix, in `opencode-plugin/index.ts`. `composeLimit` sends as `context` the model's input
window, the smaller of `limit.input` and `limit.context` where both are positive, else the one that
is, with no compaction reserve taken off. `COMPACTION_RESERVE_SHARE`, `COMPACTION_RESERVE_MIN` and
the comments that describe opencode's reserve go. `output` is unchanged.

**TEST:**

Both tests are changed existing tests in `opencode-plugin/index.test.ts` under "compose limit".
Tier: unit, since `composeLimit` is the plugin's arithmetic over opencode's model limits. Oracle: the
model limits each test states, read as the leaf states them.

- "an input window below the context window sets the limit; 15% of it is kept free" becomes "an
  input window below the context window is the limit": the same limits, expecting `context` equal
  to `limit.input`. Fails on: a limit with a compaction reserve still taken off, which fits the
  composed request to opencode's trigger.
- "a small window keeps 16000 free" becomes "a window of 16000 or less is sent whole": a model
  whose `limit.context` is 16000, expecting `context` 16000. Fails on: a `context` of zero or
  below, which the service refuses, failing every `compose` open.

"a model opencode does not list sends no limits" stays as it is.

The wire fixtures `opencode-plugin/testdata/wire/0002-compose.json`, `0004-compose.json` and
`0006-compose.json` carry `"limit": { "context": 170000, "output": 32000 }`, the plugin's
translation under `CAPTURE_LIMITS` (`{ context: 200_000, output: 32_000 }`) with the reserve taken
off. Each `context` becomes 200000, that window whole; "captured opencode inputs translate to
their wire fixtures" and `TestPluginWireFixtures` then stay as they are.
