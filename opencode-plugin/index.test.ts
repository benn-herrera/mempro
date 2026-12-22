import { describe, expect, test } from "bun:test"
import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"
import { Cause, Effect, Exit, Logger, Scope, Stream } from "effect"
import plugin, {
  assembleRequest,
  CHECKPOINT_SUMMARY,
  type ComposeAnswer,
  composeBody,
  composeLimit,
  connectBody,
  type ConnectionEnd,
  eventCall,
  type ForwardedEvent,
  type ModelLimits,
  parseComposeAnswer,
  parseSessionStatus,
  type PostResult as Result,
  promptBody,
  retryUnanswered,
  runConnectLoop,
  runEventSubscription,
  toolBody,
} from "./index.ts"

const CAPTURE_DIR = join(import.meta.dir, "testdata", "opencode-v2.6.4")
const WIRE_DIR = join(import.meta.dir, "testdata", "wire")

function captured(name: string) {
  return JSON.parse(readFileSync(join(CAPTURE_DIR, name), "utf8"))
}

// The capture session's directory and opencode release; the captured inputs do not record them.
const CAPTURE_DIRECTORY = "/Users/benn/projects/mempro/.devpro-temp/demo/capture-project"
const CAPTURE_VERSION = "2.6.4"
const CAPTURE_MODEL: { readonly model: { readonly id: string; readonly providerID: string }; readonly limit: ModelLimits } =
  captured("limits.json")
const CAPTURE_LIMITS = CAPTURE_MODEL.limit
const WIRE_LOAD = "wire-fixture-load"

// The compose answer's contract: each field of a `composed: true` answer and its JSON kind.
const COMPOSE_ANSWER_FIELDS: Readonly<Record<string, string>> = JSON.parse(
  readFileSync(join(WIRE_DIR, "compose-answer.fields.json"), "utf8"),
)

describe("captured opencode inputs translate to their wire fixtures", () => {
  const prompt = captured("0001-session.prompt.json")
  const compose = (name: string) => composeBody(captured(name), CAPTURE_DIRECTORY, composeLimit(CAPTURE_LIMITS))
  // No execution event was captured; this one carries the captured session's id.
  const ended: ForwardedEvent = { type: "session.execution.succeeded", data: { sessionID: prompt.sessionID } }
  const succeeded = eventCall(ended)
  if (succeeded === undefined) throw new Error("the execution event did not translate")
  // Fixture numbers follow the capture's: connect is 0, the synthetic execution event last.
  const translations: [string, object][] = [
    ["connect", connectBody(CAPTURE_VERSION)],
    ["prompt", promptBody(prompt, CAPTURE_DIRECTORY)],
    ["compose", compose("0002-session.context.json")],
    ["tool", toolBody(captured("0003-tool.execute.after.json"))],
    ["tool", toolBody(captured("0004-tool.execute.after.json"))],
    ["compose", compose("0005-session.context.json")],
    ["prompt", promptBody(captured("0006-session.prompt.json"), CAPTURE_DIRECTORY)],
    ["compose", compose("0007-session.context.json")],
    ["tool", toolBody(captured("0008-tool.execute.after.json"))],
    ["compose", compose("0009-session.context.json")],
    // The compaction hook's one call.
    ["session-status", { session: captured("0010-session.compaction.json").sessionID }],
    ["prompt", promptBody(captured("0011-session.prompt.json"), CAPTURE_DIRECTORY)],
    ["compose", compose("0012-session.context.json")],
    [succeeded.call, succeeded.body],
  ]
  // Fixture names sort in capture order: `<seq>-<call>.json`.
  const fixtures = readdirSync(WIRE_DIR).filter((name) => /^\d{4}-.*\.json$/.test(name)).sort()

  test("one fixture per translated input", () => {
    expect(fixtures).toHaveLength(translations.length)
  })

  translations.forEach(([call, body], seq) => {
    const name = `${String(seq).padStart(4, "0")}-${call}.json`
    test(name, () => {
      expect(fixtures[seq]).toBe(name)
      const fixture: unknown = JSON.parse(readFileSync(join(WIRE_DIR, name), "utf8"))
      expect({ load: WIRE_LOAD, seq, ...body }).toEqual(fixture)
    })
  })
})

function composed(fields: Partial<Extract<ComposeAnswer, { composed: true }>> = {}) {
  return { composed: true as const, workingSet: "WORKING SET", history: [], from: 0, bounded: {}, maxTokens: 4096, ...fields }
}

function partsOf(messages: readonly { content: readonly { type: string }[] }[]) {
  return messages.flatMap((message) => message.content)
}

describe("request assembly", () => {
  test("the turn's messages are the very objects opencode built, media included", () => {
    // An image read: its tool result carries the image as a data-URI file item.
    const input = captured("0009-session.context.json")
    const request = assembleRequest(input, composed({ history: [{ role: "user", text: "earlier" }] }))
    expect(request.messages).toHaveLength(1 + input.messages.length)
    input.messages.forEach((message: unknown, i: number) => expect(request.messages[i + 1]).toBe(message))
  })

  test("history entries with text lead, as text messages", () => {
    const input = captured("0002-session.context.json")
    const history = [
      { role: "user", text: "earlier question" },
      { role: "assistant", text: "" },
      { role: "assistant", text: "earlier answer" },
    ]
    const request = assembleRequest(input, composed({ history }))
    expect(request.messages.slice(0, 2)).toEqual([
      { role: "user", content: [{ type: "text", text: "earlier question" }] },
      { role: "assistant", content: [{ type: "text", text: "earlier answer" }] },
    ])
  })

  test("messages ahead of `from` are left out", () => {
    const input = captured("0007-session.context.json")
    const request = assembleRequest(input, composed({ from: 3 }))
    expect(request.messages).toHaveLength(input.messages.length - 3)
    request.messages.forEach((message, i) => expect(message).toBe(input.messages[i + 3]))
  })

  test("a bounded tool result carries the bounded output; the others stay as opencode built them", () => {
    const input = captured("0007-session.context.json")
    const read = "call_e6c41ae388ce62154c34c9f55d1afe80_0"
    const request = assembleRequest(input, composed({ bounded: { [read]: "bounded read" } }))
    const results = partsOf(request.messages).filter(
      (part): part is { type: string; id: string; result: unknown } => part.type === "tool-result",
    )
    expect(results.find((part) => part.id === read)?.result).toEqual({ type: "text", value: "bounded read" })
    // The shell call's result.
    expect(request.messages[3]).toBe(input.messages[3])
  })

  test("a bounded error result stays an error", () => {
    const input = captured("0007-session.context.json")
    const shell = "call_e6c41ae388ce62154c34c9f55d1afe80_1"
    const message = input.messages[3]
    input.messages[3] = {
      ...message,
      content: [{ ...message.content[0], result: { type: "error", value: "exit status 1: no such file" } }],
    }
    const request = assembleRequest(input, composed({ bounded: { [shell]: "bounded failure" } }))
    const results = partsOf(request.messages).filter(
      (part): part is { type: string; id: string; result: unknown } => part.type === "tool-result",
    )
    expect(results.find((part) => part.id === shell)?.result).toEqual({ type: "error", value: "bounded failure" })
  })

  test("system-role messages and compaction parts are dropped", () => {
    const input = captured("0007-session.context.json")
    const user = input.messages[0]
    input.messages = [
      { role: "system", content: [{ type: "text", text: "an injected system message" }] },
      { ...user, content: [{ type: "compaction", provider: "openai", text: "an earlier summary" }, ...user.content] },
      { role: "user", content: [{ type: "compaction", provider: "openai", text: null }] },
      ...input.messages.slice(1),
    ]
    const request = assembleRequest(input, composed())
    expect(request.messages.map((message) => message.role)).not.toContain("system")
    expect(partsOf(request.messages).map((part) => part.type)).not.toContain("compaction")
    expect(request.messages[0]?.content).toEqual(user.content)
    expect(request.messages).toHaveLength(input.messages.length - 2)
  })

  test("subagent is not offered; the other tools are", () => {
    const input = captured("0007-session.context.json")
    const request = assembleRequest(input, composed())
    expect(Object.keys(request.tools)).toEqual(Object.keys(input.tools).filter((name) => name !== "subagent"))
  })

  test("system is one part: opencode's parts in order, then the working set", () => {
    const input = captured("0007-session.context.json")
    const request = assembleRequest(input, composed())
    expect(request.system).toHaveLength(1)
    const text = request.system[0]?.text ?? ""
    let at = 0
    for (const part of [...input.system.map((p: { text: string }) => p.text), "WORKING SET"]) {
      const found = text.indexOf(part, at)
      expect(found).toBeGreaterThanOrEqual(at)
      at = found + part.length
    }
    expect(at).toBe(text.length)
    expect(request.maxTokens).toBe(4096)
  })
})

describe("compose answer checks", () => {
  const transcriptLength = 5

  test("a well-formed answer decodes, `from` at the transcript's length included", () => {
    expect(parseComposeAnswer(composed({ from: transcriptLength }), transcriptLength)).toEqual(
      composed({ from: transcriptLength }),
    )
    expect(parseComposeAnswer({ composed: false }, transcriptLength)).toEqual({ composed: false })
  })

  test("an answer with each contract field decodes; one missing any of them fails open", () => {
    const sample: Readonly<Record<string, unknown>> = { boolean: true, string: "", array: [], number: 1, object: {} }
    const answer = Object.fromEntries(Object.entries(COMPOSE_ANSWER_FIELDS).map(([field, kind]) => [field, sample[kind]]))
    expect(parseComposeAnswer(answer, transcriptLength)).toEqual(answer)
    for (const field of Object.keys(COMPOSE_ANSWER_FIELDS)) {
      const missing = Object.fromEntries(Object.entries(answer).filter(([name]) => name !== field))
      expect({ field, answer: parseComposeAnswer(missing, transcriptLength) }).toEqual({ field, answer: undefined })
    }
  })

  const malformed: [string, Record<string, unknown>][] = [
    ["`from` below 0", { from: -1 }],
    ["`from` past the transcript", { from: transcriptLength + 1 }],
    ["`from` not an integer", { from: 1.5 }],
    ["`from` a string", { from: "0" }],
    ["a `history` entry with no role", { history: [{ text: "x" }] }],
    ["a `history` entry with no text", { history: [{ role: "user" }] }],
    ["a `history` entry with role `system`", { history: [{ role: "system", text: "x" }] }],
    ["a `bounded` value not a string", { bounded: { call_1: 7 } }],
    ["`maxTokens` of 0", { maxTokens: 0 }],
    ["`maxTokens` not an integer", { maxTokens: 10.5 }],
  ]
  for (const [what, fields] of malformed) {
    test(`fails open on ${what}`, () => {
      expect(parseComposeAnswer({ ...composed(), ...fields }, transcriptLength)).toBeUndefined()
    })
  }
})

describe("compose limit", () => {
  test("an input window below the context window is the limit", () => {
    expect(composeLimit({ context: 400_000, input: 300_000, output: 64_000 })).toEqual({ context: 300_000, output: 64_000 })
  })

  test("a model with no input limit sends its context window", () => {
    expect(composeLimit({ context: 16_000, output: 4_000 })).toEqual({ context: 16_000, output: 4_000 })
  })

  test("a model opencode does not list sends no limits", () => {
    expect(composeLimit(undefined)).toEqual({})
  })
})

describe("session-status answer checks", () => {
  test("a well-formed answer decodes", () => {
    expect(parseSessionStatus({ turnsSinceMark: 8, turnMessageID: "msg_1" })).toEqual({ turnsSinceMark: 8, turnMessageID: "msg_1" })
  })

  const malformed: [string, Record<string, unknown>][] = [
    ["`turnsSinceMark` a string", { turnsSinceMark: "8", turnMessageID: "" }],
    ["`turnsSinceMark` not an integer", { turnsSinceMark: 8.5, turnMessageID: "" }],
    ["no `turnMessageID`", { turnsSinceMark: 8 }],
  ]
  for (const [what, answer] of malformed) {
    test(`refuses ${what}`, () => expect(parseSessionStatus(answer)).toBeUndefined())
  }
})

describe("tool result sources", () => {
  const read = () => captured("0003-tool.execute.after.json")
  const path = "/project/src/main.go"

  test("a failed read is a tool result carrying the error", () => {
    const { result: _, ...failed } = read()
    const body = toolBody({ ...failed, input: { path }, status: "error", error: { message: "file not found" } })
    expect(body).toMatchObject({ source: "tool.result", text: "file not found" })
    expect(body).not.toHaveProperty("path")
  })

  for (const tool of ["edit", "write"]) {
    test(`${tool} is a file write of the path its input names`, () => {
      expect(toolBody({ ...read(), tool, input: { path } })).toMatchObject({ source: "fs.write", path })
    })
  }
})

describe("event translation", () => {
  const sessionID = "ses_1"
  const cases: [ForwardedEvent, unknown][] = [
    [
      { type: "session.execution.succeeded", data: { sessionID } },
      { call: "event", body: { kind: "ended", session: sessionID, outcome: "completed" } },
    ],
    [
      { type: "session.execution.failed", data: { sessionID } },
      { call: "event", body: { kind: "ended", session: sessionID, outcome: "failed" } },
    ],
    [
      { type: "session.execution.interrupted", data: { sessionID } },
      { call: "event", body: { kind: "ended", session: sessionID, outcome: "interrupted" } },
    ],
    [{ type: "session.compaction.ended", data: { sessionID } }, { call: "session-mark", body: { session: sessionID } }],
    [
      { type: "session.text.ended", data: { sessionID, assistantMessageID: "msg_a", text: "done" } },
      { call: "event", body: { kind: "response-text", session: sessionID, messageID: "msg_a", text: "done" } },
    ],
    [
      {
        type: "session.step.ended",
        data: {
          sessionID,
          assistantMessageID: "msg_a",
          tokens: { input: 100, output: 20, cache: { read: 300, write: 40 } },
        },
      },
      {
        call: "event",
        body: { kind: "usage", session: sessionID, messageID: "msg_a", input: 100, cacheRead: 300, cacheWrite: 40, output: 20 },
      },
    ],
  ]
  for (const [event, expected] of cases) {
    test(event.type, () => expect(eventCall(event)).toEqual(expected))
  }
})

describe("event forwarding retry", () => {
  function scripted(results: readonly Result[]) {
    let calls = 0
    const waits: number[] = []
    const attempt = Effect.sync(() => {
      const res = results[calls++]
      if (res === undefined) throw new Error("posted more often than scripted")
      return res
    })
    const wait = (ms: number) => Effect.sync(() => void waits.push(ms))
    return { run: () => Effect.runPromise(retryUnanswered(attempt, wait)), calls: () => calls, waits }
  }

  test("an event whose call got no answer is delivered by a retry", async () => {
    const delivered: Result = { ok: true, status: 200, body: {} }
    const s = scripted([{ ok: false, error: "connection refused" }, delivered])
    expect(await s.run()).toBe(delivered)
    expect(s.calls()).toBe(2)
    expect(s.waits).toEqual([1_000])
  })

  test("an event unanswered four times is posted four times, then fails open", async () => {
    const unanswered: Result = { ok: false, error: "connection refused" }
    const s = scripted(Array<Result>(4).fill(unanswered))
    expect(await s.run()).toBe(unanswered)
    expect(s.calls()).toBe(4)
    expect(s.waits).toEqual([1_000, 2_000, 4_000])
  })

  test("a refused event is not retried", async () => {
    const s = scripted([{ ok: false, status: 422, error: "HTTP 422: refused" }])
    const res = await s.run()
    expect(res.ok).toBe(false)
    expect(s.calls()).toBe(1)
    expect(s.waits).toEqual([])
  })
})

describe("connect loop", () => {
  const unanswered: Result = { ok: false, error: "connection refused" }
  const answered: Result = { ok: true, status: 200, body: {} }

  // Each answered connect takes the next scripted end; the loop stops where the script runs out.
  function scripted(connects: readonly Result[], ends: readonly (ConnectionEnd | undefined)[]) {
    let connectCalls = 0
    let connections = 0
    const waits: number[] = []
    const connect = Effect.sync(() => {
      const res = connects[connectCalls++]
      if (res === undefined) throw new Error("connected more often than scripted")
      return res
    })
    const connected = () =>
      Effect.suspend(() => (connections < ends.length ? Effect.succeed(ends[connections++]) : Effect.fail("script ended")))
    const wait = (ms: number) => Effect.sync(() => void waits.push(ms))
    return {
      run: () => Effect.runPromise(Effect.flip(runConnectLoop(connect, connected, wait))),
      connectCalls: () => connectCalls,
      waits,
    }
  }

  test("a connect the service does not answer is retried after 1 s, doubling to 30 s", async () => {
    const s = scripted([...Array<Result>(7).fill(unanswered), answered], [])
    await s.run()
    expect(s.connectCalls()).toBe(8)
    expect(s.waits).toEqual([1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000])
  })

  test("a connect answer that does not decode is retried like an unanswered one", async () => {
    const s = scripted([answered, answered], [undefined])
    await s.run()
    expect(s.connectCalls()).toBe(2)
    expect(s.waits).toEqual([1_000])
  })

  test("a connection that ends calls connect again: after 60 s where the channel was refused, at once after a 409", async () => {
    const s = scripted([answered, answered, unanswered, answered, answered], ["refused", "unanswered", "conflict"])
    await s.run()
    expect(s.connectCalls()).toBe(5)
    expect(s.waits).toEqual([60_000, 1_000])
  })
})

describe("event subscription", () => {
  test("a failed event stream is subscribed again", async () => {
    const event: ForwardedEvent = { type: "session.execution.succeeded", data: { sessionID: "ses_1" } }
    const streams = [Stream.fail(new Error("stream lost")), Stream.make(event)]
    const waits: number[] = []
    const forwarded: { event: ForwardedEvent; afterWaits: number }[] = []
    const subscribe = () => {
      const stream = streams.shift()
      if (stream === undefined) throw new Error("subscribed more often than scripted")
      return stream
    }
    await Effect.runPromise(
      runEventSubscription(
        subscribe,
        (e) => Effect.sync(() => void forwarded.push({ event: e, afterWaits: waits.length })),
        (ms) => Effect.sync(() => void waits.push(ms)),
      ),
    )
    expect(waits).toEqual([1_000])
    expect(forwarded).toEqual([{ event, afterWaits: 1 }])
  })

  test("a stream that delivered an event before failing is subscribed again after 1 s", async () => {
    const event: ForwardedEvent = { type: "session.execution.succeeded", data: { sessionID: "ses_1" } }
    const lost = new Error("stream lost")
    const streams = [Stream.fail(lost), Stream.concat(Stream.make(event), Stream.fail(lost)), Stream.empty]
    const waits: number[] = []
    const subscribe = () => {
      const stream = streams.shift()
      if (stream === undefined) throw new Error("subscribed more often than scripted")
      return stream
    }
    await Effect.runPromise(
      runEventSubscription(
        subscribe,
        () => Effect.void,
        (ms) => Effect.sync(() => void waits.push(ms)),
      ),
    )
    expect(waits).toEqual([1_000, 1_000])
  })
})

interface ServiceCall {
  readonly call: string
  readonly body: unknown
}

// A memory service on a loopback port that records every call and answers each with `answer`.
function fakeService(answer: (call: string, body: unknown) => Response | Promise<Response>) {
  const calls: ServiceCall[] = []
  const server = Bun.serve({
    hostname: "127.0.0.1",
    port: 0,
    async fetch(req) {
      const call = new URL(req.url).pathname.slice(1)
      const body: unknown = await req.json()
      calls.push({ call, body })
      return answer(call, body)
    },
  })
  return { calls, address: `127.0.0.1:${server.port}`, stop: () => server.stop(true) }
}

// Polls `done` once per event-loop turn. Its clock counts polls, not milliseconds: it waits out no timer.
async function until(done: () => boolean, what: string, polls = 1_000_000) {
  for (let polled = 0; !done(); polled++) {
    if (polled >= polls) throw new Error(`no ${what} after ${polls} polls`)
    await new Promise((resolve) => setImmediate(resolve))
  }
}

interface HostStandIn {
  // The session's stored messages.
  readonly stored?: () => Effect.Effect<readonly unknown[], Error>
  // The models opencode's model domain lists.
  readonly models?: readonly unknown[]
  // The session event stream.
  readonly events?: Stream.Stream<ForwardedEvent>
}

// Loads the plugin against an opencode stand-in that records the hooks it registers, the compactions it
// enqueues and what it logs.
async function loadPlugin(
  address: string,
  { stored = () => Effect.succeed([]), models = [], events = Stream.never }: HostStandIn = {},
) {
  process.env.MEMPRO_SERVICE_ADDR = address
  const hooks = new Map<string, (input: unknown) => Effect.Effect<void>>()
  const compacted: string[] = []
  const logs: unknown[] = []
  const register = (name: string, hook: (input: unknown) => Effect.Effect<void>) =>
    Effect.sync(() => void hooks.set(name, hook))
  const ctx = {
    location: { directory: CAPTURE_DIRECTORY },
    app: { version: CAPTURE_VERSION },
    model: { list: () => Effect.succeed({ data: models }) },
    experimental: { generate: {} },
    tool: { transform: () => Effect.void, list: () => Effect.succeed([]), hook: register },
    session: {
      hook: register,
      compact: ({ sessionID }: { sessionID: string }) => Effect.sync(() => void compacted.push(sessionID)),
      context: stored,
    },
    event: { subscribe: () => events },
  }
  const recorder = Logger.make(({ message }) => void logs.push(Array.isArray(message) ? message[0] : message))
  const scope = await Effect.runPromise(Scope.make())
  await Effect.runPromise(plugin.effect(ctx).pipe(Scope.provide(scope), Effect.provide(Logger.layer([recorder]))))
  const connects = () => logs.filter((message) => message === "mempro: connected").length
  const exit = (name: string, input: unknown) => {
    const hook = hooks.get(name)
    if (hook === undefined) throw new Error(`no ${name} hook registered`)
    return Effect.runPromiseExit(hook(input))
  }
  return {
    run: async (name: string, input: unknown) => {
      const result = await exit(name, input)
      if (Exit.isFailure(result)) throw Cause.squash(result.cause)
    },
    exit,
    compacted,
    connected: (times = 1) => until(() => connects() >= times, "connect"),
    close: () => Effect.runPromise(Scope.close(scope, Exit.void)),
  }
}

describe("plugin hooks", () => {
  const sessionID = "ses_1"
  const promptInput = () => ({
    sessionID,
    messageID: "msg_1",
    prompt: { text: "hello", files: [] },
    delivery: "steer",
  })

  test("a hook that fires before connect is answered fails open and sends nothing", async () => {
    let answerConnect = (_: Response) => {}
    const held = new Promise<Response>((resolve) => (answerConnect = resolve))
    const service = fakeService((call) => (call === "connect" ? held : Response.json({})))
    const host = await loadPlugin(service.address)
    try {
      await until(() => service.calls.length > 0, "the connect call")
      const prompt = promptInput()
      await host.run("prompt", prompt)
      const context = captured("0002-session.context.json")
      const messages = context.messages
      await host.run("context", context)
      await host.run("execute.after", captured("0003-tool.execute.after.json"))
      await host.run("experimental.idle", { sessionID, background: [] })
      expect(service.calls.map((c) => c.call)).toEqual(["connect"])
      expect(prompt.delivery).toBe("steer")
      expect(context.messages).toBe(messages)
    } finally {
      answerConnect(Response.json({}))
      await host.close()
      service.stop()
    }
  })

  test("experimental.idle enqueues session.compact at 8 turns since the last mark, not at 7", async () => {
    const turns = [7, 8]
    const service = fakeService((call) =>
      Response.json(call === "session-status" ? { turnsSinceMark: turns.shift(), turnMessageID: "" } : {}),
    )
    const host = await loadPlugin(service.address)
    try {
      await host.connected()
      await host.run("experimental.idle", { sessionID, background: [] })
      expect(host.compacted).toEqual([])
      await host.run("experimental.idle", { sessionID, background: [] })
      expect(host.compacted).toEqual([sessionID])
    } finally {
      await host.close()
      service.stop()
    }
  })

  test("title is answered without a service call", async () => {
    const service = fakeService(() => Response.json({}))
    const host = await loadPlugin(service.address)
    try {
      await host.connected()
      const title: { messages: unknown[]; result?: string } = {
        messages: [
          { role: "assistant", content: [{ type: "text", text: "not this" }] },
          { role: "user", content: [{ type: "text", text: "  Fix the parser\nIt drops quotes" }] },
        ],
      }
      await host.run("title", title)
      expect(title.result).toBe("Fix the parser")
      expect(service.calls.map((c) => c.call)).toEqual(["connect"])
    } finally {
      await host.close()
      service.stop()
    }
  })

  test("the context hook sends the named model's limits and sets system, messages, tools and maxTokens from the answer", async () => {
    const input = captured("0007-session.context.json")
    const limit = { context: 120_000, output: 8_000 }
    const answer = composed({ history: [{ role: "user", text: "earlier question" }], from: 5, maxTokens: 4_096 })
    const service = fakeService((call) => Response.json(call === "compose" ? answer : {}))
    const host = await loadPlugin(service.address, {
      models: [{ id: input.model.id, providerID: input.model.providerID, limit }],
    })
    try {
      await host.connected()
      const expected = assembleRequest(input, answer)
      await host.run("context", input)
      expect(service.calls.find((c) => c.call === "compose")?.body).toMatchObject({ limit })
      expect(input.system).toEqual(expected.system)
      expect(input.messages).toEqual(expected.messages)
      expect(input.tools).toEqual(expected.tools)
      expect(input.options.maxTokens).toBe(expected.maxTokens)
    } finally {
      await host.close()
      service.stop()
    }
  })

  test("each forwarded event is posted to its call with the plugin's seq", async () => {
    const assistantMessageID = "msg_a"
    // Each event with the data fields opencode's session-event schema declares for it.
    const forwarded: (ForwardedEvent & { readonly data: Readonly<Record<string, unknown>> })[] = [
      { type: "session.text.ended", data: { sessionID, assistantMessageID, ordinal: 0, text: "done" } },
      {
        type: "session.step.ended",
        data: {
          sessionID,
          assistantMessageID,
          finish: "stop",
          cost: 0,
          tokens: { input: 100, output: 20, reasoning: 5, cache: { read: 300, write: 40 } },
        },
      },
      { type: "session.execution.succeeded", data: { sessionID } },
      { type: "session.execution.failed", data: { sessionID, error: { type: "provider", message: "refused" } } },
      { type: "session.execution.interrupted", data: { sessionID, reason: "user" } },
      { type: "session.compaction.ended", data: { sessionID, reason: "manual", text: "" } },
    ]
    // The stream holds its events until the plugin is connected; an event before then fails open.
    let release = () => {}
    const gate = new Promise<void>((resolve) => (release = resolve))
    const events = Stream.fromEffect(Effect.promise(() => gate)).pipe(Stream.flatMap(() => Stream.fromIterable(forwarded)))
    const service = fakeService(() => Response.json({}))
    const host = await loadPlugin(service.address, { events })
    try {
      await host.connected()
      release()
      await until(() => service.calls.length > forwarded.length, "the forwarded events")
      const [connect, ...posted] = service.calls
      const load = (connect?.body as { load?: unknown } | undefined)?.load
      expect(typeof load).toBe("string")
      expect(posted).toEqual(
        forwarded.map((event, i) => {
          const translated = eventCall(event)
          if (translated === undefined) throw new Error(`${event.type} did not translate`)
          return { call: translated.call, body: { ...translated.body, load, seq: i + 1 } }
        }),
      )
    } finally {
      await host.close()
      service.stop()
    }
  })

  test("a call refused with 409 fails open and calls connect again", async () => {
    const service = fakeService((call) =>
      call === "prompt" ? new Response("load has no answered connect", { status: 409 }) : Response.json({}),
    )
    const host = await loadPlugin(service.address)
    try {
      await host.connected()
      const prompt = promptInput()
      await host.run("prompt", prompt)
      expect(prompt.delivery).toBe("steer")
      await host.connected(2)
      expect(service.calls.map((c) => c.call)).toEqual(["connect", "prompt", "connect"])
    } finally {
      await host.close()
      service.stop()
    }
  })

  interface CompactionInput {
    readonly messages: readonly { readonly id?: string; readonly role: string }[]
    result?: { summary: string; native?: { messages?: unknown } }
  }

  const compactionInput = (): CompactionInput => captured("0010-session.compaction.json")

  // The input's messages as opencode stores them, each settled response with `time.completed` set.
  const storedOf = (input: CompactionInput) =>
    input.messages.flatMap((m) =>
      m.id === undefined ? [] : [{ id: m.id, type: m.role, time: { created: 1, ...(m.role === "assistant" ? { completed: 2 } : {}) } }],
    )

  // Runs the compaction hook on `input` against a service answering `session-status` with `status`, or,
  // for "stopped", a service stopped once the plugin is connected, so the call gets no answer.
  async function compact(
    input: CompactionInput,
    status: ((body: unknown) => Response | Promise<Response>) | "stopped",
    stored: () => Effect.Effect<readonly unknown[], Error> = () => Effect.succeed(storedOf(input)),
  ) {
    const service = fakeService((call, body) =>
      call === "session-status" && status !== "stopped" ? status(body) : Response.json({}),
    )
    const host = await loadPlugin(service.address, { stored })
    try {
      await host.connected()
      if (status === "stopped") await service.stop()
      return await host.exit("compaction", input)
    } finally {
      await host.close()
      service.stop()
    }
  }

  const unclosedAt = (turnMessageID: string) => () => Response.json({ turnsSinceMark: 0, turnMessageID })

  test("the window starts at the unclosed turn", async () => {
    const input = compactionInput()
    const turnMessageID = input.messages[1]?.id ?? ""
    const from = input.messages.findIndex((m) => m.id === turnMessageID)
    const exit = await compact(input, unclosedAt(turnMessageID))
    expect(Exit.isSuccess(exit)).toBe(true)
    expect(input.result?.summary).toBe(CHECKPOINT_SUMMARY)
    const window = input.result?.native?.messages
    if (!Array.isArray(window)) throw new Error("no window in the compaction's result")
    const expected = input.messages.slice(from)
    expect(window).toHaveLength(expected.length)
    expected.forEach((message, i) => expect(window[i]).toBe(message))
  })

  test("no unclosed turn, an empty window", async () => {
    const input = compactionInput()
    await compact(input, unclosedAt(""))
    expect(input.result?.summary).toBe(CHECKPOINT_SUMMARY)
    expect(input.result?.native?.messages).toEqual([])
  })

  test("a failed status call keeps everything", async () => {
    const failures: [string, Parameters<typeof compact>[1]][] = [
      ["an id no input message has", unclosedAt("msg_not_in_the_input")],
      ["a refusal", () => new Response("refused", { status: 422 })],
      ["no answer", "stopped"],
    ]
    for (const [what, status] of failures) {
      const input = compactionInput()
      await compact(input, status)
      expect({ what, summary: input.result?.summary }).toEqual({ what, summary: CHECKPOINT_SUMMARY })
      const window = input.result?.native?.messages
      if (!Array.isArray(window)) throw new Error(`no window in the compaction's result on ${what}`)
      expect(window).toHaveLength(input.messages.length)
      input.messages.forEach((message, i) => expect(window[i]).toBe(message))
    }
  })

  // A refused foreground compaction fails the turn, so a background summary whose stored messages
  // cannot be read is answered like any other compaction.
  test("unreadable stored messages: the hook answers with the window", async () => {
    const input = compactionInput()
    const exit = await compact(input, unclosedAt(input.messages[0]?.id ?? ""), () =>
      Effect.fail(new Error("session store unavailable")),
    )
    expect(Exit.isSuccess(exit)).toBe(true)
    const window = input.result?.native?.messages
    if (!Array.isArray(window)) throw new Error("no window in the compaction's result")
    expect(window).toHaveLength(input.messages.length)
    input.messages.forEach((message, i) => expect(window[i]).toBe(message))
  })

  test("a background summary is refused", async () => {
    const input = compactionInput()
    const later = { id: "msg_later", type: "assistant", time: { created: 3, completed: 4 } }
    const exit = await compact(input, unclosedAt(""), () => Effect.succeed([...storedOf(input), later]))
    expect(Exit.isFailure(exit) && Cause.hasDies(exit.cause)).toBe(true)
    expect(input.result).toBeUndefined()

    const foreground = compactionInput()
    const unsettled = { id: "msg_later", type: "assistant", time: { created: 3 } }
    await compact(foreground, unclosedAt(""), () => Effect.succeed([...storedOf(foreground), unsettled]))
    expect(foreground.result?.native?.messages).toEqual([])
  })
})
