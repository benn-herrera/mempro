// mempro's opencode plugin: translates opencode's hooks and session events into the memory service's
// (`mempro serve`) protocol calls and applies its answers. A call that fails, times out or is refused
// leaves the hook input as opencode built it.
//
// Written against the host's Effect plugin API: effects run on opencode's own fibers, so
// `Effect.log*` lands in opencode's log, which the Promise API offers no route to. `effect` and
// `@opencode/plugin` are the modules the host supplies to every plugin; nothing else is imported.
import { Cause, Deferred, Effect, Stream } from "effect"
import type { Plugin } from "@opencode/plugin/effect"
import type { SessionContext, SessionRequestMessage } from "@opencode/plugin/effect/session"
import type { ToolHooks } from "@opencode/plugin/effect/tool"

// The memory service's default address; a Go test of the service compares this literal with its own.
const DEFAULT_SERVICE_ADDR = "127.0.0.1:47820"

const RPC_TIMEOUT_MS = 10_000
// Waits before each re-post of an event that got no HTTP answer.
const EVENT_RETRY_WAITS_MS = [1_000, 2_000, 4_000] as const

// The service holds a long-poll for up to 25 s; the poll's own timeout must outlast that.
const POLL_TIMEOUT_MS = 35_000
const POLL_RETRY_MS = 1_000
// A connect that gets no answer is re-posted after a wait that starts at the first and doubles up to
// the last.
const CONNECT_RETRY_FIRST_MS = 1_000
const CONNECT_RETRY_MAX_MS = 30_000
const CHANNEL_REFUSED_WAIT_MS = 60_000
// A session event stream that fails is subscribed again after a wait that starts at the first and
// doubles up to the last.
const SUBSCRIBE_RETRY_FIRST_MS = 1_000
const SUBSCRIBE_RETRY_MAX_MS = 30_000
// Configured providers set up after this plugin, so the embedding model may be listed late.
const MODEL_WAIT_MS = 30_000
const MODEL_WAIT_STEP_MS = 1_000
// Ends an embed call that hangs, so its fiber does not run for the plugin's lifetime; the service has
// stopped waiting for the result by then.
const EMBED_TIMEOUT_MS = 120_000

// A session's checkpoint compaction is due once this many of its turns have closed since its last one.
export const CHECKPOINT_CADENCE = 8
// The summary every compaction stores, so none makes a model request. opencode replays the compaction's
// window in its place, so the model never sees it.
export const CHECKPOINT_SUMMARY = "mempro checkpoint compaction"

// Registered by opencode's cross-session tool plugin; removed so no request offers them.
const WITHHELD_TOOLS = ["opencode_session_create", "opencode_session_prompt"] as const

const FORWARDED_EVENTS = [
  "session.text.ended",
  "session.step.ended",
  "session.execution.succeeded",
  "session.execution.failed",
  "session.execution.interrupted",
  "session.compaction.ended",
] as const

// The fields of opencode's session events that the plugin reads.
export type ForwardedEvent =
  | {
      readonly type: "session.text.ended"
      readonly data: { readonly sessionID: string; readonly assistantMessageID: string; readonly text: string }
    }
  | {
      readonly type: "session.step.ended"
      readonly data: {
        readonly sessionID: string
        readonly assistantMessageID: string
        readonly tokens: {
          readonly input: number
          readonly output: number
          readonly cache: { readonly read: number; readonly write: number }
        }
      }
    }
  | {
      readonly type:
        | "session.execution.succeeded"
        | "session.execution.failed"
        | "session.execution.interrupted"
        | "session.compaction.ended"
      readonly data: { readonly sessionID: string }
    }

type SystemPart = SessionContext["system"][number]
type MessagePart = SessionRequestMessage["content"][number]
type ToolExecuteAfter = ToolHooks["execute.after"]

export interface TranscriptEntry {
  readonly id: string
  readonly role: "user" | "assistant" | "other"
  readonly text: string
  readonly toolCalls: readonly string[]
}

// The model's limits as opencode's model domain lists them.
export interface ModelLimits {
  readonly context: number
  readonly input?: number
  readonly output: number
}

export interface ComposeLimit {
  readonly context?: number
  readonly output?: number
}

interface HistoryEntry {
  readonly role: "user" | "assistant"
  readonly text: string
}

function isHistoryEntry(value: unknown): value is HistoryEntry {
  return isRecord(value) && (value.role === "user" || value.role === "assistant") && typeof value.text === "string"
}

export type ComposeAnswer =
  | { readonly composed: false }
  | {
      readonly composed: true
      readonly workingSet: string
      readonly history: readonly HistoryEntry[]
      readonly from: number
      readonly bounded: Readonly<Record<string, string>>
      readonly maxTokens: number
    }

export interface ComposedRequest {
  readonly system: SystemPart[]
  readonly messages: SessionRequestMessage[]
  readonly tools: SessionContext["tools"]
  readonly maxTokens: number
}

// `status` is absent where no answer arrived (a transport error or timeout).
export type PostResult =
  | { readonly ok: true; readonly status: number; readonly body: unknown }
  | { readonly ok: false; readonly status?: number; readonly error: string }

interface ConnectAnswer {
  readonly embedding?: { readonly model: string; readonly vectorLength?: number }
}

type EmbedStatus = "ready" | "no-route" | "unknown-model"

interface HostRequest {
  readonly id: string
  readonly input: string[]
  readonly purpose: "query" | "document"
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

function parseConnectAnswer(body: unknown): ConnectAnswer | undefined {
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

// `turnMessageID` is the user message id of the session's earliest turn not yet closed; empty where it has none.
interface SessionStatus {
  readonly turnsSinceMark: number
  readonly turnMessageID: string
}

export function parseSessionStatus(body: unknown): SessionStatus | undefined {
  if (!isRecord(body)) return undefined
  const { turnsSinceMark, turnMessageID } = body
  if (typeof turnsSinceMark !== "number" || !Number.isInteger(turnsSinceMark) || turnsSinceMark < 0) return undefined
  if (typeof turnMessageID !== "string") return undefined
  return { turnsSinceMark, turnMessageID }
}

// opencode's errors for a reference that names no embedding model it can serve.
const UNKNOWN_MODEL_ERRORS: ReadonlySet<unknown> = new Set([
  "Generate.UnsupportedModelError",
  "Generate.ModelNotFoundError",
])

function embedErrorKind(error: unknown): "unknown-model" | "failed" {
  return isRecord(error) && UNKNOWN_MODEL_ERRORS.has(error._tag) ? "unknown-model" : "failed"
}

export function connectBody(hostVersion: string) {
  return { hostVersion }
}

export function promptBody(input: { readonly sessionID: string; readonly messageID: string; readonly prompt: { readonly text: string } }, directory: string) {
  return { session: input.sessionID, directory, messageID: input.messageID, text: input.prompt.text }
}

function messageID(message: SessionRequestMessage): string {
  return "id" in message && typeof message.id === "string" ? message.id : ""
}

export function transcriptOf(messages: readonly SessionRequestMessage[]): TranscriptEntry[] {
  return messages.map((message) => {
    const parts: readonly MessagePart[] = message.content
    const role = message.role === "user" || message.role === "assistant" ? message.role : "other"
    const text =
      role === "assistant"
        ? parts.flatMap((part) => (part.type === "text" ? [part.text] : [])).join("")
        : ""
    const toolCalls = parts.flatMap((part) => (part.type === "tool-call" ? [part.id] : []))
    return { id: messageID(message), role, text, toolCalls }
  })
}

// `context` is the model's input window: the smaller of `input` and `context` where both are set.
// A limit opencode reports as 0 is unknown and is left out.
export function composeLimit(limits: ModelLimits | undefined): ComposeLimit {
  if (limits === undefined) return {}
  const { input = 0, context, output } = limits
  const window = input > 0 && context > 0 ? Math.min(input, context) : Math.max(input, context)
  return {
    ...(window > 0 ? { context: window } : {}),
    ...(output > 0 ? { output } : {}),
  }
}

export function composeBody(input: SessionContext, directory: string, limit: ComposeLimit) {
  return { session: input.sessionID, directory, limit, transcript: transcriptOf(input.messages) }
}

// `transcriptLength` is the length of the transcript the `compose` call carried.
export function parseComposeAnswer(body: unknown, transcriptLength: number): ComposeAnswer | undefined {
  if (!isRecord(body)) return undefined
  if (body.composed === false) return { composed: false }
  const { composed, workingSet, history, from, bounded, maxTokens } = body
  if (
    composed !== true ||
    typeof workingSet !== "string" ||
    !Array.isArray(history) ||
    !history.every(isHistoryEntry) ||
    typeof from !== "number" ||
    !Number.isInteger(from) ||
    from < 0 ||
    from > transcriptLength ||
    !isRecord(bounded) ||
    !Object.values(bounded).every((out) => typeof out === "string") ||
    typeof maxTokens !== "number" ||
    !Number.isInteger(maxTokens) ||
    maxTokens <= 0
  ) {
    return undefined
  }
  return { composed, workingSet, history, from, bounded, maxTokens }
}

// The turn's message as the request carries it: the very object opencode built, or a copy that drops
// its compaction parts and carries a bounded tool result's output in place of its own, as an error where
// the result was one and as text otherwise. A message left with no parts is dropped.
function turnMessage(message: SessionRequestMessage, bounded: Readonly<Record<string, string>>): SessionRequestMessage[] {
  const parts: readonly MessagePart[] = message.content
  const isBounded = (part: MessagePart) => part.type === "tool-result" && Object.hasOwn(bounded, part.id)
  if (!parts.some((part) => part.type === "compaction" || isBounded(part))) return [message]
  const content = parts.flatMap((part): MessagePart[] => {
    if (part.type === "compaction") return []
    if (part.type === "tool-result" && Object.hasOwn(bounded, part.id)) {
      const value = bounded[part.id]
      return [{ ...part, result: part.result.type === "error" ? { type: "error", value } : { type: "text", value } }]
    }
    return [part]
  })
  return content.length === 0 ? [] : [{ ...message, content }]
}

export function assembleRequest(
  input: SessionContext,
  answer: Extract<ComposeAnswer, { composed: true }>,
): ComposedRequest {
  const system: SystemPart[] = [
    { type: "text", text: [...input.system.map((part) => part.text), answer.workingSet].join("\n\n") },
  ]
  const history = answer.history.flatMap((h): SessionRequestMessage[] =>
    h.text === "" ? [] : [{ role: h.role, content: [{ type: "text", text: h.text }] }],
  )
  const turn = input.messages
    .slice(answer.from)
    .flatMap((message) => (message.role === "system" ? [] : turnMessage(message, answer.bounded)))
  const tools = Object.fromEntries(Object.entries(input.tools).filter(([name]) => name !== "subagent"))
  return { system, messages: [...history, ...turn], tools, maxTokens: answer.maxTokens }
}

const FILE_SOURCES: Readonly<Record<string, "fs.read" | "fs.write">> = {
  read: "fs.read",
  write: "fs.write",
  edit: "fs.write",
}

function toolText(input: ToolExecuteAfter): string {
  if (input.status !== "completed") return input.error.message
  const content = input.result.content
  if (typeof content === "string") return content
  return (content ?? []).flatMap((item) => (item.type === "text" ? [item.text] : [])).join("\n")
}

// A file source names the path the tool input names; a result whose input names none is a tool result.
export function toolBody(input: ToolExecuteAfter) {
  const source = input.status === "completed" && Object.hasOwn(FILE_SOURCES, input.tool) ? FILE_SOURCES[input.tool] : undefined
  const path = isRecord(input.input) && typeof input.input.path === "string" ? input.input.path : ""
  const head = { session: input.sessionID, callID: input.id, text: toolText(input) }
  return source === undefined || path === ""
    ? { ...head, source: "tool.result" as const }
    : { ...head, source, path }
}

export type EventCall =
  | { readonly call: "event"; readonly body: Readonly<Record<string, unknown>> }
  | { readonly call: "session-mark"; readonly body: { readonly session: string } }

export function eventCall(event: ForwardedEvent): EventCall {
  const session = event.data.sessionID
  switch (event.type) {
    case "session.text.ended":
      return {
        call: "event",
        body: { kind: "response-text", session, messageID: event.data.assistantMessageID, text: event.data.text },
      }
    case "session.step.ended": {
      const tokens = event.data.tokens
      return {
        call: "event",
        body: {
          kind: "usage",
          session,
          messageID: event.data.assistantMessageID,
          input: tokens.input,
          cacheRead: tokens.cache.read,
          cacheWrite: tokens.cache.write,
          output: tokens.output,
        },
      }
    }
    case "session.execution.succeeded":
      return { call: "event", body: { kind: "ended", session, outcome: "completed" } }
    case "session.execution.failed":
      return { call: "event", body: { kind: "ended", session, outcome: "failed" } }
    case "session.execution.interrupted":
      return { call: "event", body: { kind: "ended", session, outcome: "interrupted" } }
    case "session.compaction.ended":
      return { call: "session-mark", body: { session } }
    default: {
      const unreachable: never = event
      throw new Error(`unforwarded event ${JSON.stringify(unreachable)}`)
    }
  }
}

// The session title: the first line of the first user message's first text part.
export function firstUserLine(messages: readonly SessionRequestMessage[]): string {
  for (const message of messages) {
    if (message.role !== "user") continue
    const parts: readonly MessagePart[] = message.content
    for (const part of parts) {
      if (part.type === "text") return part.text.trim().split("\n", 1)[0] ?? ""
    }
  }
  return ""
}

// Re-runs `attempt` after each wait while it gets no HTTP answer; an answer of any status ends it.
// The service drops a re-post it already applied, so `attempt` must post the same body each time.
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

// How a connection ended: the host channel's poll got no answer, the service refused the poll (404 or
// 422), or a call was refused with 409 because the service holds no connect of this load.
export type ConnectionEnd = "unanswered" | "refused" | "conflict"

// Posts `connect` until it is answered and hands the answer to `connected`, which runs for as long as
// the connection holds. A connect that gets no answer, is refused, or gets an answer that does not decode
// is re-posted after a wait that doubles; a connection that ends sends the loop back to `connect`, after 60 s where
// the service refused the host channel.
export function runConnectLoop<E, R>(
  connect: Effect.Effect<PostResult, E, R>,
  connected: (res: PostResult) => Effect.Effect<ConnectionEnd | undefined, E, R>,
  wait: (ms: number) => Effect.Effect<void> = (ms) => Effect.sleep(ms),
): Effect.Effect<never, E, R> {
  return Effect.gen(function* () {
    let retryMs = CONNECT_RETRY_FIRST_MS
    for (;;) {
      const res = yield* connect
      const end = res.ok ? yield* connected(res) : undefined
      if (end === undefined) {
        if (retryMs === CONNECT_RETRY_FIRST_MS) {
          yield* Effect.logWarning("mempro: connect failed", {
            error: res.ok ? "answer does not match the wire shape" : res.error,
          })
        }
        yield* wait(retryMs)
        retryMs = Math.min(retryMs * 2, CONNECT_RETRY_MAX_MS)
        continue
      }
      retryMs = CONNECT_RETRY_FIRST_MS
      if (end === "refused") yield* wait(CHANNEL_REFUSED_WAIT_MS)
    }
  })
}

// Runs each event of the stream `subscribe` opens through `forward`. A stream that fails is logged and
// opened again after a wait that doubles, back from the first once a stream has delivered an event; one
// that ends without failing ends the subscription.
export function runEventSubscription<A, E, R>(
  subscribe: () => Stream.Stream<A, E, R>,
  forward: (event: A) => Effect.Effect<void, never, R>,
  wait: (ms: number) => Effect.Effect<void> = (ms) => Effect.sleep(ms),
): Effect.Effect<void, never, R> {
  return Effect.gen(function* () {
    for (let retryMs = SUBSCRIBE_RETRY_FIRST_MS; ; retryMs = Math.min(retryMs * 2, SUBSCRIBE_RETRY_MAX_MS)) {
      const failed = yield* subscribe().pipe(
        Stream.runForEach((event) => {
          retryMs = SUBSCRIBE_RETRY_FIRST_MS
          return forward(event)
        }),
        Effect.as(false),
        Effect.catchCause((cause) =>
          Effect.logWarning("mempro: event subscription failed", { error: Cause.pretty(cause), retryMs }).pipe(
            Effect.as(true),
          ),
        ),
      )
      if (!failed) return
      yield* wait(retryMs)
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
      const hostVersion = ctx.app.version
      const load = crypto.randomUUID()
      let seq = 0
      let failOpen = 0
      // Set while a `connect` of this load is answered and its connection holds; `lost` completes when a
      // call is refused with 409.
      let connected = false
      let lost = Deferred.makeUnsafe<void>()

      const failedOpen = (call: string, error: string) =>
        Effect.suspend(() => {
          failOpen++
          return Effect.logWarning("mempro: fail-open", { call, failOpen, error })
        }).pipe(Effect.as(undefined))

      const send = (call: string, body: { readonly seq: number }) =>
        Effect.promise((signal) => post(`${base}/${call}`, { ...body, load }, RPC_TIMEOUT_MS, signal))

      // Resolves to the parsed answer, or to undefined once the failure is counted and logged. A 409
      // ends the connection, so the connect loop calls `connect` again.
      const settle =
        <T>(call: string, parse: (body: unknown) => T | undefined) =>
        (res: PostResult): Effect.Effect<T | undefined> => {
          if (!res.ok) {
            if (res.status === 409 && connected) {
              connected = false
              Deferred.doneUnsafe(lost, Effect.void)
            }
            return failedOpen(call, res.error)
          }
          const answer = parse(res.body)
          if (answer === undefined) return failedOpen(call, "answer does not match the wire shape")
          return Effect.succeed(answer)
        }

      // Sends nothing, and fails open, until a `connect` of this load is answered.
      const call = <T>(name: string, body: { readonly seq: number }, parse: (body: unknown) => T | undefined) =>
        Effect.suspend(() =>
          connected ? send(name, body).pipe(Effect.flatMap(settle(name, parse))) : failedOpen(name, "not connected"),
        )

      const ignoreAnswer = (): true => true

      const modelLimits = (model: SessionContext["model"]) =>
        ctx.model.list({ location: { directory } }).pipe(
          Effect.map(({ data }): ModelLimits | undefined =>
            data.find((m) => m.providerID === model.providerID && m.id === model.id)?.limit,
          ),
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
      const hostChannel = (embedding: NonNullable<ConnectAnswer["embedding"]>) =>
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

      // Holds the connection until a call is refused with 409 or the host channel, where the answer names
      // an embedding model, ends.
      const holdConnection = (answer: ConnectAnswer) =>
        Effect.gen(function* () {
          lost = Deferred.makeUnsafe<void>()
          connected = true
          yield* Effect.logInfo("mempro: connected", { hostVersion })
          const conflict = Deferred.await(lost).pipe(Effect.as("conflict" as const))
          const end = yield* answer.embedding === undefined
            ? conflict
            : Effect.race(hostChannel(answer.embedding), conflict)
          connected = false
          return end
        })

      yield* Effect.forkScoped(
        runConnectLoop(
          Effect.suspend(() => send("connect", { seq: seq++, ...connectBody(hostVersion) })),
          (res) => {
            const answer = res.ok ? parseConnectAnswer(res.body) : undefined
            return answer === undefined ? Effect.succeed(undefined) : holdConnection(answer)
          },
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

      yield* ctx.session.hook("prompt", (input) =>
        call("prompt", { seq: seq++, ...promptBody(input, directory) }, ignoreAnswer).pipe(
          Effect.map((accepted) => {
            if (accepted) input.delivery = "queue"
          }),
        ),
      )

      yield* ctx.session.hook("context", (input) => {
        const s = seq++
        return modelLimits(input.model).pipe(
          Effect.flatMap((limits) => {
            const body = composeBody(input, directory, composeLimit(limits))
            return call("compose", { seq: s, ...body }, (answer) => parseComposeAnswer(answer, body.transcript.length))
          }),
          Effect.map((answer) => {
            if (answer === undefined || !answer.composed) return
            const request = assembleRequest(input, answer)
            input.system = request.system
            input.messages = request.messages
            input.tools = request.tools
            input.options.maxTokens = request.maxTokens
          }),
        )
      })

      yield* ctx.tool.hook("execute.after", (input) =>
        call("tool", { seq: seq++, ...toolBody(input) }, ignoreAnswer).pipe(Effect.asVoid),
      )

      yield* ctx.session.hook("experimental.idle", (input) =>
        call("session-status", { seq: seq++, session: input.sessionID }, parseSessionStatus).pipe(
          Effect.flatMap((status) =>
            status !== undefined && status.turnsSinceMark >= CHECKPOINT_CADENCE
              ? ctx.session.compact({ sessionID: input.sessionID }).pipe(
                  Effect.asVoid,
                  Effect.catchCause((cause) =>
                    Effect.logWarning("mempro: checkpoint compaction not enqueued", { error: Cause.pretty(cause) }),
                  ),
                )
              : Effect.void,
          ),
          Effect.asVoid,
        ),
      )

      // Every compaction keeps the session's unclosed turn: its window, which opencode replays as those
      // messages under their own ids, holds the input's messages from the turn's user message on. Where the
      // turn is not known, the window is the whole input, which costs read size and never the turn.
      yield* ctx.session.hook("compaction", (input) =>
        Effect.gen(function* () {
          const ids = input.messages.map(messageID)
          // A background summary's input stops before the session's latest settled response, and a window
          // answered for it would replace whatever arrives before it is applied. Dying refuses it; opencode
          // then compacts in the foreground, asking this hook again.
          const lastID = ids.findLast((id) => id !== "")
          const stored = yield* ctx.session.context({ sessionID: input.sessionID }).pipe(
            Effect.catchCause((cause) =>
              Effect.logWarning("mempro: stored messages unavailable", { error: Cause.pretty(cause) }).pipe(
                Effect.as([]),
              ),
            ),
          )
          const at = stored.findIndex((message) => message.id === lastID)
          const settledAfter = stored
            .slice(at + 1)
            .some((message) => message.type === "assistant" && message.time.completed !== undefined)
          if (at >= 0 && settledAfter) {
            return yield* Effect.die(new Error(`mempro: background summary refused for session ${input.sessionID}`))
          }
          const status = yield* call("session-status", { seq: seq++, session: input.sessionID }, parseSessionStatus)
          const turnAt = status === undefined ? -1 : status.turnMessageID === "" ? ids.length : ids.indexOf(status.turnMessageID)
          const window = input.messages.slice(Math.max(turnAt, 0))
          input.result = { summary: CHECKPOINT_SUMMARY, native: { messages: window } }
        }),
      )

      yield* ctx.session.hook("title", (input) =>
        Effect.sync(() => {
          input.result = firstUserLine(input.messages)
        }),
      )

      // Each event takes its sequence number as it is delivered; forwarding is sequential, so the
      // service sees a turn's text and step events before its execution event.
      yield* runEventSubscription(
        () => ctx.event.subscribe({ types: FORWARDED_EVENTS }),
        (event) => {
          const translated = eventCall(event)
          const body = { seq: seq++, ...translated.body }
          return Effect.suspend(() =>
            connected
              ? retryUnanswered(send(translated.call, body)).pipe(Effect.flatMap(settle(translated.call, ignoreAnswer)))
              : failedOpen(translated.call, "not connected"),
          ).pipe(Effect.asVoid)
        },
      ).pipe(Effect.forkScoped)
    }),
}

export default plugin
