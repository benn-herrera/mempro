### Model access and inference telemetry

Standard pattern: THESIS "The building blocks", row "Model access".

opencode makes the provider call, so the memory service sees no provider response and receives none
of the extended inference-timing block that `model.inference-telemetry` logs (`ttft_ms`,
`prefill_ms`, `gen_ms`, `total_ms`, tokens/second and token counts; see "Event log format"). Token
counts reach the memory service in the plugin's `usage` events, which it sends for opencode's
`session.step.ended`; no source for the timing fields is established. Each `usage` event in an
open turn logs
`model.request-usage`: the step's input, cache-read, cache-write and output counts, the turn's token
ceiling and the turn number.

**Open:** the source of the inference-timing block under opencode. Only the in-process turn emits `model.inference-telemetry` today (`internal/turn/phases.go`, `IngestModelResponse`), from its own provider response.

The local provider is **oMLX**, an OpenAI-compatible endpoint, configured in opencode's own
provider settings.

The memory service's model requests go through the host (SPEC §8.2.1), over one host-request
channel from the service through the plugin to opencode and back. The plugin holds one long-poll
request open to the service, held at most 25 seconds and renewed; the service answers it with the
next queued host request, the plugin runs that request through its plugin context and posts the
result back, and the waiting caller in the service takes it or gives up at its timeout. The
long-poll is not a hook RPC, so the plugin's per-RPC timeout (see "Failure handling") does not
apply to it.

Embeddings are the channel's first request kind. The service's embedder is a `model.Embedder`
over the channel, installed in the recall service (`measure.NewService`) when `[embedding] model`
is set (SPEC §8.2.2), so the recall service's indexing and query embedding run as SPEC §3.4
states. The service names the embedding reference, and `[embedding] vectorLength` where set, in
its answer to the plugin's `connect` call, as written: the service does not parse it. opencode's
model reference is `provider/model`, split on the **first** `/` (the model portion may itself
contain slashes, e.g. `openrouter/google/gemma-4-31b-it`); the plugin applies that grammar, and
reports a reference with no provider portion as `unknown-model`. The plugin calls
`experimental.generate.embed` with the provider and model, the request's texts, its purpose
(`query` or `document`), and `dimensions` where a vector length was named. The OpenAI-compatible
embeddings protocol drops the purpose, so a query to a model that wants a query instruction
carries mempro's instruction in its text; the instruction lives with the memory prompts in
`internal/prompt` (see "Isolating the model-family surface"), in
`embedding-query-instructions.json`: each entry lists lowercase texts and the prefix a query takes
when the model reference, lowercased, contains any of them; parsing the file panics on an unknown
field, an entry with no text, an empty or uppercase text, or an empty prefix. The first entry that
matches applies; a model no entry matches takes the query unchanged. The corpus calibration script
(`tools/test/embed_corpus.py`) reads the same file, so the calibration sweep embeds queries as
recall does.

- **Readiness.** opencode loads its configured providers after a plugin's setup, so the plugin
  attaches to the channel once its opencode offers `experimental.generate.embed`; it then waits up
  to 30 seconds for `model.list` to list the embedding model, and reports the model unknown if it
  does not. An opencode without the route attaches and reports `no-route`. The plugin retries a
  `connect` call that goes unanswered or gets an HTTP error, waiting 1 second and
  doubling to 30, and calls `connect` again whenever the channel
  ends: at once when a poll gets no answer, after 60 seconds when the service refuses it (404 or
  422). Each channel run attaches as a new instance, so a service started after opencode, or
  restarted with another embedding model, is picked up.
- **Attach.** A long-poll attaches the plugin when it comes from a new plugin instance, or when
  no long-poll is held and the last one ended with the plugin disconnecting or more than 5 seconds
  ago. An attach logs the detach it ends (`recall.embed-error reason=no-plugin`) where none was
  logged.
- **Index build and catch-up.** At each attach with embedding available, the service builds the
  recall index (`Prepare`) if none is built, and otherwise catches it up (`CatchUp`: an index job
  for each thread absent from the index or whose last index job failed); the index is never built
  at service start. A build in which threads fail to embed installs the index without them and
  logs `recall.index-degraded missed=<n>`; an unavailable embedder ends the build with the rest
  missed. Only a store error fails the build. While embedding stays available and the index is
  unbuilt or threads remain unindexed, the build or catch-up runs again on a backoff from 30
  seconds doubling to 10 minutes, until the service stops.
- **Unavailable.** While no plugin is attached, or the attached plugin reported no embedding route
  or the model unknown (SPEC §8.2.2), the embedder reports itself unavailable at once and the
  query runs symbolic-only with no log line of its own; the service logs each change into or out
  of that state once (`recall.embed-error reason=no-plugin|no-route|unknown-model`). The plugin
  reports an unknown model as its own error kind, which the service records against the
  attachment; a missing route it reports as `no-route`, which fails the request as unavailable
  and leaves the attachment unrecorded.
- **Timeouts.** A query waits at most 2 seconds for its vector, well inside the plugin's 10-second
  per-RPC timeout; a document batch waits at most 120 seconds, and the plugin ends an embed call
  at 120 seconds with a `failed` result. A query that fails or times out
  while embedding is available runs symbolic-only and logs `recall.embed-error`; a document batch
  that fails is the accepted residual (SPEC §3.4). The query text is cut to its last 8000 bytes,
  starting at a rune boundary, so the newest content is what embeds. Each query sent through the
  host logs `recall.query-embed ms=<n> outcome=ok|failed`: its time from hand-off to vector or
  failure.

Not built (ROADMAP B16): text generation for the summarizer, clusterer and recall judgment, which
takes the same channel through the plugin's `experimental.generate` (an opencode plugin hook,
integration-options report §2.3) over opencode's providers.

