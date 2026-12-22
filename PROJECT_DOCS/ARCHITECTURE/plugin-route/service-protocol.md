### Service protocol

The plugin and the memory service speak in SPEC terms only (SPEC §1.9). Each call is an HTTP
`POST` of a JSON body to `/<call>` at the service address. The answer is a JSON body, or HTTP 422
with the refusal's text where the body fails the service's checks (see "Failure handling"). Every
body of the seven calls below carries `load`, drawn once per plugin load, and `seq`, taken in the
plugin as the call is made (see "Ordering and correlation"). Every body field is required except
`limit`'s two fields, and `path` outside a file source. Session, message and tool-call ids and the host version are
opaque strings to the service; a directory or a path is a filesystem path. No body carries an
opencode hook input, event or message, and the service decodes nothing beyond the fields below.

| Call | Body | Answer |
|---|---|---|
| `connect` | `hostVersion` | `embedding`, with `model` and `vectorLength` where set, when `[embedding] model` is set (SPEC §8.2.2); else empty |
| `prompt` | `session`, `directory`, `messageID`, `text` | empty |
| `compose` | `session`, `directory`, `limit` (`context`, the most a request may hold, and `output`, the model's output limit; each absent where the host reports none), `transcript` | `composed: false`; or `composed: true` with `workingSet`, `history`, `from`, `bounded` and `maxTokens` |
| `tool` | `session`, `callID`, `source` (`fs.read`, `fs.write` or `tool.result`), `path` for a file source, `text` | empty |
| `event` | `kind` and its fields, below | empty |
| `session-status` | `session` | `turnsSinceMark`: the session's turns closed since its last `session-mark`; `turnMessageID`: the user message id of the session's earliest turn not yet closed, its open turn's where it has one, else its earliest registered prompt's that opened no turn, a refused one included; empty where it has neither |
| `session-mark` | `session` | empty |

- **`connect`.** The service logs `session.plugin-connected` with the version, and answers with the
  embedding model the plugin embeds with (see "Model access and inference telemetry"). Not built
  (ROADMAP A8): a service run's first `connect` body also carries the turns opencode stored, and
  the service re-ingests from them before it answers (see "Start order and resume"); A8 defines
  that field.
- **Order.** `connect` is the first call of a plugin load. The plugin makes no other call until a
  `connect` of its `load` is answered; a hook that fires before then fails open. The service
  refuses with HTTP 409 any other call whose `load` has no `connect` answered in this service
  run, as after a service restart, or whose `connect` a newer `load`'s `connect` followed. The
  plugin fails that call open and calls `connect` again, retrying until it is answered.
- **`transcript`.** One entry per message of the request opencode built, in order: `id` (empty
  where the message has none), `role` (`user`, `assistant` or `other`), `text` (an assistant
  message's text parts joined in order; empty for other roles) and `toolCalls` (the ids of the
  message's tool calls, in order).
- **The `compose` answer.** `workingSet` is the composed working set (SPEC §3.1). `history` is the
  transcript tail, a list of `role` and `text`, oldest first. `from` is the index in `transcript`
  of the first message of the turn the request carries; the request carries the transcript's
  messages from there on, and an index equal to the transcript's length carries none. `bounded`
  maps a tool-call id to the output the request carries in place of that tool result's own (SPEC
  §3.1 "Tool output in composed requests"). `maxTokens` is the output reserve (see "Token ceiling
  and model context window"). `composed: false` leaves the request as opencode built it. Not
  built (ROADMAP A6): the slot content for opencode's injections, which `compose` is to carry (see
  "Injection handling").
- **`tool`.** A file source names the path the tool input names; `text` is the result's text in
  every case (see "Event observation").
- **`event` kinds.** `response-text`: `session`, `messageID` (the assistant message's), `text`.
  `usage`: `session`, `messageID`, `input`, `cacheRead`, `cacheWrite`, `output`. `ended`:
  `session`, `outcome` (`completed`, `failed` or `interrupted`) — the session's run of work ended.
- **Host channel.** `/host/poll` and `/host/result` carry the service's host requests (see
  "Model access and inference telemetry"). A poll body is `instance` (drawn once per channel run,
  so a plugin load can have several) and `embed` (`ready`, `no-route` or `unknown-model`). Its
  answer is a host request: `id`, `kind` (`embed`) and `embed` (`input`, a list of texts, and
  `purpose`, `query` or `document`). A result body is `id`, `instance`, and either `embeddings`
  (one vector per input) or `error` (`kind`: `unknown-model`, `no-route` or `failed`; `message`).
  Neither body carries `load` or `seq`.
