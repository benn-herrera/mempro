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

// Registered by opencode's cross-session tool plugin; removed so no request offers them (SPEC §1.1).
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

type PostResult = { readonly ok: true; readonly body: unknown } | { readonly ok: false; readonly error: string }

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

// Never rejects: every failure, a non-2xx answer included, comes back as `ok: false`.
async function post(url: string, envelope: Envelope): Promise<PostResult> {
  try {
    const res = await fetch(url, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify(envelope),
      signal: AbortSignal.timeout(RPC_TIMEOUT_MS),
    })
    const text = await res.text()
    if (!res.ok) return { ok: false, error: `HTTP ${res.status}: ${text.trim()}` }
    const body: unknown = JSON.parse(text)
    return { ok: true, body }
  } catch (err) {
    return { ok: false, error: errorText(err) }
  }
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

function parseContextAnswer(body: unknown): ContextAnswer | undefined {
  if (!isRecord(body)) return undefined
  if (body.composed === false) return { composed: false }
  const { composed, system, messages, tools, maxTokens } = body
  if (
    composed !== true ||
    !Array.isArray(system) ||
    !system.every(isSystemPart) ||
    !Array.isArray(messages) ||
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

const plugin: Plugin.Plugin = {
  id: "mempro",
  effect: (ctx) =>
    Effect.gen(function* () {
      const address = process.env.MEMPRO_SERVICE_ADDR || DEFAULT_SERVICE_ADDR
      const base = `http://${address}`
      const directory = ctx.location.directory
      const version = ctx.app.version
      let seq = 0
      let failOpen = 0

      const failedOpen = (hook: string, error: string) =>
        Effect.suspend(() => {
          failOpen++
          return Effect.logWarning("mempro: fail-open", { hook, failOpen, error })
        }).pipe(Effect.as(undefined))

      // Resolves to the parsed answer, or to undefined once the failure is counted and logged.
      const call = <T>(
        path: string,
        envelope: Envelope,
        parse: (body: unknown) => T | undefined,
      ): Effect.Effect<T | undefined> =>
        Effect.promise(() => post(`${base}/${path}`, envelope)).pipe(
          Effect.flatMap((res) => {
            if (!res.ok) return failedOpen(path, res.error)
            const answer = parse(res.body)
            if (answer === undefined) return failedOpen(path, "answer does not match the wire shape")
            return Effect.succeed(answer)
          }),
        )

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

      yield* call("setup", { seq: seq++, version, input: { version } }, ignoreAnswer)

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
        return modelLimit(input.model).pipe(
          Effect.flatMap((limit) => call("context", { seq: s, version, directory, limit, input }, parseContextAnswer)),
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
        Stream.runForEach((event) => call("event", { seq: seq++, version, input: event }, ignoreAnswer)),
        Effect.catchCause((cause) =>
          Effect.logWarning("mempro: event subscription ended", { error: Cause.pretty(cause) }),
        ),
        Effect.forkScoped,
      )
    }),
}

export default plugin
