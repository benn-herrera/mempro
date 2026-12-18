// mempro's opencode plugin: forwards opencode's hooks and session events to the memory service
// (`mempro serve`) and applies its answers. A call that fails, times out or is refused leaves the
// hook input as opencode built it.
//
// Written against the host's Effect plugin API: effects run on opencode's own fibers, so
// `Effect.log*` lands in opencode's log, which the Promise API offers no route to. `effect` and
// `@opencode/plugin` are the modules the host supplies to every plugin; nothing else is imported.
import { Cause, Effect, Stream } from "effect"
import type { Plugin } from "@opencode/plugin/effect"
import type { SessionContext, SessionRequestMessage } from "@opencode/plugin/effect/session"

// The memory service's default address; a Go test of the service compares this literal with its own.
const DEFAULT_SERVICE_ADDR = "127.0.0.1:47820"

const RPC_TIMEOUT_MS = 10_000
// Waits before each re-post of an event that got no HTTP answer.
const EVENT_RETRY_WAITS_MS = [1_000, 2_000, 4_000] as const

// The service holds a long-poll for up to 25 s; the poll's own timeout must outlast that.
const POLL_TIMEOUT_MS = 35_000
const POLL_RETRY_MS = 1_000
// A setup that gets no HTTP answer is re-posted after a wait that starts at the first and doubles up
// to the last.
const SETUP_RETRY_FIRST_MS = 1_000
const SETUP_RETRY_MAX_MS = 30_000
const CHANNEL_REFUSED_WAIT_MS = 60_000
// Configured providers set up after this plugin, so the embedding model may be listed late.
const MODEL_WAIT_MS = 30_000
const MODEL_WAIT_STEP_MS = 1_000
// Ends an embed call that hangs, so its fiber does not run for the plugin's lifetime; the service has
// stopped waiting for the result by then.
const EMBED_TIMEOUT_MS = 120_000

// Registered by opencode's cross-session tool plugin; removed so no request offers them.
const WITHHELD_TOOLS = ["opencode_session_create", "opencode_session_prompt"] as const

const FORWARDED_EVENTS = [
  "session.text.ended",
  "session.step.ended",
  "session.execution.succeeded",
  "session.execution.failed",
  "session.execution.interrupted",
] as const

const MESSAGE_ROLES: ReadonlySet<unknown> = new Set(["system", "user", "assistant", "tool"])

type SystemPart = SessionContext["system"][number]

type ContextAnswer =
  | { readonly composed: false }
  | {
      readonly composed: true
      readonly system: SystemPart[]
      readonly messages: SessionRequestMessage[]
      readonly tools: SessionContext["tools"]
      readonly maxTokens: number
    }

// `status` is absent where no answer arrived (a transport error or timeout).
export type PostResult =
  | { readonly ok: true; readonly status: number; readonly body: unknown }
  | { readonly ok: false; readonly status?: number; readonly error: string }

interface SetupAnswer {
  readonly embedding?: { readonly model: string; readonly vectorLength?: number }
}

type EmbedStatus = "ready" | "no-route" | "unknown-model"

interface HostRequest {
  readonly id: string
  readonly input: string[]
  readonly purpose: "query" | "document"
}

interface Envelope {
  readonly seq: number
  readonly version: string
  readonly directory?: string
  readonly limit?: { readonly context: number; readonly output: number }
  readonly input: unknown
}

function isRecord(value: unknown): value is Readonly<Record<string, unknown>> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

function errorText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

// Never rejects: every failure, a non-2xx answer included, comes back as `ok: false`. A 204 answer's
// body is undefined.
async function post(url: string, payload: unknown, timeoutMs: number, signal?: AbortSignal): Promise<PostResult> {
  try {
    const timeout = AbortSignal.timeout(timeoutMs)
    const res = await fetch(url, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify(payload),
      signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
    })
    const text = await res.text()
    if (!res.ok) return { ok: false, status: res.status, error: `HTTP ${res.status}: ${text.trim()}` }
    const body: unknown = res.status === 204 ? undefined : JSON.parse(text)
    return { ok: true, status: res.status, body }
  } catch (err) {
    return { ok: false, error: errorText(err) }
  }
}

function parseSetupAnswer(body: unknown): SetupAnswer | undefined {
  if (!isRecord(body)) return undefined
  const { embedding } = body
  if (embedding === undefined) return {}
  if (!isRecord(embedding) || typeof embedding.model !== "string") return undefined
  const { model, vectorLength } = embedding
  if (vectorLength === undefined) return { embedding: { model } }
  if (typeof vectorLength !== "number" || !Number.isInteger(vectorLength) || vectorLength <= 0) return undefined
  return { embedding: { model, vectorLength } }
}

function parseHostRequest(body: unknown): HostRequest | undefined {
  if (!isRecord(body) || typeof body.id !== "string" || body.kind !== "embed" || !isRecord(body.embed)) return undefined
  const { input, purpose } = body.embed
  if (!Array.isArray(input) || !input.every((text: unknown) => typeof text === "string")) return undefined
  if (purpose !== "query" && purpose !== "document") return undefined
  return { id: body.id, input, purpose }
}

// opencode's errors for a reference that names no embedding model it can serve.
const UNKNOWN_MODEL_ERRORS: ReadonlySet<unknown> = new Set([
  "Generate.UnsupportedModelError",
  "Generate.ModelNotFoundError",
])

function embedErrorKind(error: unknown): "unknown-model" | "failed" {
  return isRecord(error) && UNKNOWN_MODEL_ERRORS.has(error._tag) ? "unknown-model" : "failed"
}

function parsePromptAnswer(body: unknown): "steer" | "queue" | undefined {
  if (!isRecord(body)) return undefined
  return body.delivery === "queue" || body.delivery === "steer" ? body.delivery : undefined
}

function isSystemPart(value: unknown): value is SystemPart {
  return isRecord(value) && value.type === "text" && typeof value.text === "string"
}

// Checks the role and that every part names its type. The parts' other fields are opencode's own,
// which the service returns as it received them; the history messages it adds are text parts.
function isRequestMessage(value: unknown): value is SessionRequestMessage {
  return (
    isRecord(value) &&
    MESSAGE_ROLES.has(value.role) &&
    Array.isArray(value.content) &&
    value.content.every((part: unknown) => isRecord(part) && typeof part.type === "string")
  )
}

function isToolDefinitions(value: unknown): value is SessionContext["tools"] {
  return (
    isRecord(value) &&
    Object.values(value).every((def) => isRecord(def) && typeof def.description === "string" && isRecord(def.input))
  )
}

const MEDIA_HANDLE_KEY = "mempro.media"

// A media part holds opencode's `Media.Asset`, whose JSON form leaves out what opencode reads back
// from it (`mediaType`, `kind`, `inline()`). Each one therefore travels as a handle, an index into
// `media`, and the answer's media parts get the original object back.
export function encodeMessageMedia(messages: readonly SessionRequestMessage[]): {
  messages: unknown[]
  media: unknown[]
} {
  const media: unknown[] = []
  const encoded = messages.map((message) => {
    const parts: readonly SessionRequestMessage["content"][number][] = message.content
    if (!parts.some((part) => part.type === "media")) return message
    const content = parts.map((part) =>
      part.type === "media" ? { ...part, media: { [MEDIA_HANDLE_KEY]: media.push(part.media) - 1 } } : part,
    )
    return { ...message, content }
  })
  return { messages: encoded, media }
}

// A media part naming no handle from `media` becomes undefined, which no request message accepts.
function restoreMessageMedia(message: unknown, media: readonly unknown[]): unknown {
  if (!isRecord(message) || !Array.isArray(message.content)) return message
  const parts: readonly unknown[] = message.content
  const content = parts.map((part) => {
    if (!isRecord(part) || part.type !== "media") return part
    const handle = isRecord(part.media) ? part.media[MEDIA_HANDLE_KEY] : undefined
    if (typeof handle !== "number" || !Number.isInteger(handle) || handle < 0 || handle >= media.length) {
      return undefined
    }
    return { ...part, media: media[handle] }
  })
  return { ...message, content }
}

// `media` is the table `encodeMessageMedia` returned for the same call.
export function parseContextAnswer(body: unknown, media: readonly unknown[]): ContextAnswer | undefined {
  if (!isRecord(body)) return undefined
  if (body.composed === false) return { composed: false }
  const { composed, system, tools, maxTokens } = body
  const messages = Array.isArray(body.messages)
    ? body.messages.map((message: unknown) => restoreMessageMedia(message, media))
    : undefined
  if (
    composed !== true ||
    !Array.isArray(system) ||
    !system.every(isSystemPart) ||
    messages === undefined ||
    !messages.every(isRequestMessage) ||
    !isToolDefinitions(tools) ||
    typeof maxTokens !== "number" ||
    !Number.isInteger(maxTokens) ||
    maxTokens <= 0
  ) {
    return undefined
  }
  return { composed, system, messages, tools, maxTokens }
}

// Re-runs `attempt` after each wait while it gets no HTTP answer; an answer of any status ends it.
// The service drops a re-post it already applied, so `attempt` must post the same envelope each time.
export function retryUnanswered<E, R>(
  attempt: Effect.Effect<PostResult, E, R>,
  wait: (ms: number) => Effect.Effect<void> = (ms) => Effect.sleep(ms),
): Effect.Effect<PostResult, E, R> {
  return Effect.gen(function* () {
    let res = yield* attempt
    for (const ms of EVENT_RETRY_WAITS_MS) {
      if (res.ok || res.status !== undefined) return res
      yield* wait(ms)
      res = yield* attempt
    }
    return res
  })
}

// How a run of the host channel ended: the service stopped answering, or refused the poll (404 or 422).
export type ChannelEnd = "unanswered" | "refused"

// Posts setup until the service answers and hands the answer to `answered`, which runs the host channel
// where the answer names an embedding model. A channel that ends sends the loop back to setup, so a
// restarted service is set up afresh; the loop ends when an answer starts no channel.
export function runSetupLoop<E, R>(
  setup: Effect.Effect<PostResult, E, R>,
  answered: (res: PostResult) => Effect.Effect<ChannelEnd | undefined, E, R>,
  wait: (ms: number) => Effect.Effect<void> = (ms) => Effect.sleep(ms),
): Effect.Effect<void, E, R> {
  return Effect.gen(function* () {
    let retryMs = SETUP_RETRY_FIRST_MS
    for (;;) {
      const res = yield* setup
      if (!res.ok && res.status === undefined) {
        if (retryMs === SETUP_RETRY_FIRST_MS) yield* Effect.logWarning("mempro: setup unanswered", { error: res.error })
        yield* wait(retryMs)
        retryMs = Math.min(retryMs * 2, SETUP_RETRY_MAX_MS)
        continue
      }
      retryMs = SETUP_RETRY_FIRST_MS
      const end = yield* answered(res)
      if (end === undefined) return
      if (end === "refused") yield* wait(CHANNEL_REFUSED_WAIT_MS)
    }
  })
}

const plugin: Plugin.Plugin = {
  id: "mempro",
  effect: (ctx) =>
    Effect.gen(function* () {
      const address = process.env.MEMPRO_SERVICE_ADDR || DEFAULT_SERVICE_ADDR
      const base = `http://${address}`
      const directory = ctx.location.directory
      const version = ctx.app.version
      const load = crypto.randomUUID()
      let seq = 0
      let failOpen = 0

      const failedOpen = (hook: string, error: string) =>
        Effect.suspend(() => {
          failOpen++
          return Effect.logWarning("mempro: fail-open", { hook, failOpen, error })
        }).pipe(Effect.as(undefined))

      const send = (path: string, envelope: Envelope) =>
        Effect.promise((signal) => post(`${base}/${path}`, { ...envelope, load }, RPC_TIMEOUT_MS, signal))

      // Resolves to the parsed answer, or to undefined once the failure is counted and logged.
      const settle =
        <T>(path: string, parse: (body: unknown) => T | undefined) =>
        (res: PostResult): Effect.Effect<T | undefined> => {
          if (!res.ok) return failedOpen(path, res.error)
          const answer = parse(res.body)
          if (answer === undefined) return failedOpen(path, "answer does not match the wire shape")
          return Effect.succeed(answer)
        }

      const call = <T>(path: string, envelope: Envelope, parse: (body: unknown) => T | undefined) =>
        send(path, envelope).pipe(Effect.flatMap(settle(path, parse)))

      const ignoreAnswer = (): true => true

      const modelLimit = (model: SessionContext["model"]) =>
        ctx.model.list({ location: { directory } }).pipe(
          Effect.map(({ data }) => {
            const info = data.find((m) => m.providerID === model.providerID && m.id === model.id)
            return info && { context: info.limit.context, output: info.limit.output }
          }),
          Effect.catchCause((cause) =>
            Effect.logWarning("mempro: model limits unavailable", { error: Cause.pretty(cause) }).pipe(
              Effect.as(undefined),
            ),
          ),
        )

      // The embedding model as opencode lists it, waiting for configured providers to register it.
      const listedEmbeddingModel = (providerID: string, id: string) =>
        Effect.gen(function* () {
          for (let waited = 0; ; waited += MODEL_WAIT_STEP_MS) {
            const info = yield* ctx.model.list({ location: { directory }, types: ["embedding"] }).pipe(
              Effect.map(({ data }) =>
                data.find((m) => m.type === "embedding" && m.providerID === providerID && m.id === id),
              ),
              Effect.catchCause(() => Effect.succeed(undefined)),
            )
            if (info !== undefined || waited >= MODEL_WAIT_MS) return info
            yield* Effect.sleep(MODEL_WAIT_STEP_MS)
          }
        })

      const postResult = (payload: unknown) =>
        Effect.promise((signal) => post(`${base}/host/result`, payload, RPC_TIMEOUT_MS, signal)).pipe(
          Effect.flatMap((res) =>
            res.ok ? Effect.void : Effect.logWarning("mempro: embed result not delivered", { error: res.error }),
          ),
        )

      // Takes the service's embed requests by long-poll and posts each one's vectors or error. Never fails;
      // it ends when a poll gets no HTTP answer, the service refuses the poll or has no embedding model,
      // or the plugin's scope closes. Each run is a new `instance`, which the service takes as an attach.
      const hostChannel = (embedding: NonNullable<SetupAnswer["embedding"]>) =>
        Effect.gen(function* () {
          const slash = embedding.model.indexOf("/")
          const providerID = embedding.model.slice(0, slash)
          const id = embedding.model.slice(slash + 1)
          const generate: Partial<typeof ctx.experimental.generate> = ctx.experimental.generate
          const embed = generate.embed
          const info = embed === undefined || slash <= 0 ? undefined : yield* listedEmbeddingModel(providerID, id)
          const status: EmbedStatus = embed === undefined ? "no-route" : info === undefined ? "unknown-model" : "ready"
          yield* Effect.logInfo("mempro: embedding", { model: embedding.model, status })
          const instance = crypto.randomUUID()

          const run = (req: HostRequest) =>
            embed === undefined || info === undefined
              ? postResult({
                  id: req.id,
                  instance,
                  error: { kind: status, message: `embed status ${status}` },
                })
              : embed({
                  model: { providerID: info.providerID, id: info.id },
                  input: req.input,
                  purpose: req.purpose,
                  ...(embedding.vectorLength === undefined ? {} : { dimensions: embedding.vectorLength }),
                }).pipe(
                  Effect.map(({ embeddings }) => ({ id: req.id, instance, embeddings })),
                  Effect.timeoutOrElse({
                    duration: EMBED_TIMEOUT_MS,
                    orElse: () =>
                      Effect.succeed({
                        id: req.id,
                        instance,
                        error: { kind: "failed", message: `embed timed out after ${EMBED_TIMEOUT_MS} ms` },
                      }),
                  }),
                  Effect.catchCause((cause) => {
                    const error = Cause.squash(cause)
                    return Effect.succeed({
                      id: req.id,
                      instance,
                      error: { kind: embedErrorKind(error), message: errorText(error) },
                    })
                  }),
                  Effect.flatMap(postResult),
                )

          let failing = false
          for (;;) {
            const res = yield* Effect.promise((signal) =>
              post(`${base}/host/poll`, { instance, embed: status }, POLL_TIMEOUT_MS, signal),
            )
            if (res.ok) {
              if (failing) yield* Effect.logInfo("mempro: embed poll recovered")
              failing = false
              if (res.status === 204) continue
              const req = parseHostRequest(res.body)
              if (req === undefined) {
                yield* Effect.logWarning("mempro: embed request does not match the wire shape")
                continue
              }
              yield* Effect.forkChild(run(req))
              continue
            }
            if (res.status === undefined) {
              yield* Effect.logWarning("mempro: embed channel lost the service", { error: res.error })
              return "unanswered" as const
            }
            if (res.status === 404 || res.status === 422) {
              yield* Effect.logWarning("mempro: embed channel stopped", { error: res.error })
              return "refused" as const
            }
            if (!failing) yield* Effect.logWarning("mempro: embed poll failed", { error: res.error })
            failing = true
            yield* Effect.sleep(POLL_RETRY_MS)
          }
        })

      yield* Effect.forkScoped(
        runSetupLoop(
          Effect.suspend(() => send("setup", { seq: seq++, version, input: { version } })),
          (res) =>
            settle("setup", parseSetupAnswer)(res).pipe(
              Effect.flatMap((answer) =>
                answer?.embedding === undefined ? Effect.succeed(undefined) : hostChannel(answer.embedding),
              ),
            ),
        ),
      )

      yield* ctx.tool.transform((editor) => {
        for (const id of WITHHELD_TOOLS) editor.remove(id)
      })
      const ids = (yield* ctx.tool.list()).map((tool) => tool.id)
      const remaining = WITHHELD_TOOLS.filter((id) => ids.includes(id))
      yield* Effect.logInfo("mempro: setup", {
        service: base,
        withheldRemaining: remaining.length === 0 ? "none" : remaining.join(","),
        tools: ids.join(","),
      })

      yield* ctx.session.hook("prompt", (input) => {
        const s = seq++
        return call("prompt", { seq: s, version, directory, input }, parsePromptAnswer).pipe(
          Effect.map((delivery) => {
            if (delivery !== undefined) input.delivery = delivery
          }),
        )
      })

      yield* ctx.session.hook("context", (input) => {
        const s = seq++
        const { messages, media } = encodeMessageMedia(input.messages)
        return modelLimit(input.model).pipe(
          Effect.flatMap((limit) =>
            call("context", { seq: s, version, directory, limit, input: { ...input, messages } }, (body) =>
              parseContextAnswer(body, media),
            ),
          ),
          Effect.map((answer) => {
            if (answer === undefined || !answer.composed) return
            input.system = answer.system
            input.messages = answer.messages
            input.tools = answer.tools
            input.options.maxTokens = answer.maxTokens
          }),
        )
      })

      yield* ctx.tool.hook("execute.after", (input) =>
        call("tool", { seq: seq++, version, input }, ignoreAnswer).pipe(Effect.asVoid),
      )

      yield* ctx.session.hook("experimental.idle", (input) => {
        const s = seq++
        return call("idle", { seq: s, version, input }, (body) =>
          isRecord(body) && typeof body.checkpoint === "boolean" ? body.checkpoint : undefined,
        ).pipe(
          Effect.flatMap((checkpoint) =>
            checkpoint === true
              ? ctx.session.compact({ sessionID: input.sessionID }).pipe(
                  Effect.asVoid,
                  Effect.catchCause((cause) => failedOpen("idle", `compact: ${Cause.pretty(cause)}`)),
                )
              : Effect.void,
          ),
          Effect.asVoid,
        )
      })

      yield* ctx.session.hook("compaction", (input) => {
        const s = seq++
        return call("compaction", { seq: s, version, input }, (body) =>
          isRecord(body) && isRecord(body.result) && typeof body.result.summary === "string"
            ? body.result.summary
            : undefined,
        ).pipe(
          Effect.map((summary) => {
            if (summary !== undefined) input.result = { summary }
          }),
        )
      })

      yield* ctx.session.hook("title", (input) => {
        const s = seq++
        return call("title", { seq: s, version, input }, (body) =>
          isRecord(body) && typeof body.result === "string" ? body.result : undefined,
        ).pipe(
          Effect.map((result) => {
            if (result !== undefined) input.result = result
          }),
        )
      })

      // Each event takes its sequence number as it is delivered; forwarding is sequential, so the
      // service sees a turn's text and step events before its execution event.
      yield* ctx.event.subscribe({ types: FORWARDED_EVENTS }).pipe(
        Stream.runForEach((event) =>
          retryUnanswered(send("event", { seq: seq++, version, input: event })).pipe(
            Effect.flatMap(settle("event", ignoreAnswer)),
          ),
        ),
        Effect.catchCause((cause) =>
          Effect.logWarning("mempro: event subscription ended", { error: Cause.pretty(cause) }),
        ),
        Effect.forkScoped,
      )
    }),
}

export default plugin
