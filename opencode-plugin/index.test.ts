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
  parseComposeAnswer,
  type PostResult as Result,
  promptBody,
  retryUnanswered,
  runConnectLoop,
  toolBody,
} from "./index.ts"

const CAPTURE_DIR = join(import.meta.dir, "testdata", "opencode-v2.6.3")
const WIRE_DIR = join(import.meta.dir, "testdata", "wire")

function captured(name: string) {
  return JSON.parse(readFileSync(join(CAPTURE_DIR, name), "utf8"))
}

// The capture session's directory and opencode release; the captured inputs do not record them.
const CAPTURE_DIRECTORY = "/Users/benn/projects/mempro/.devpro-temp/oc-capture/project"
const CAPTURE_VERSION = "2.6.3"
// The capture did not record the model's limits; these are opencode's model-schema example.
const CAPTURE_LIMITS = { context: 200_000, output: 32_000 }
const WIRE_LOAD = "wire-fixture-load"

describe("captured opencode inputs translate to their wire fixtures", () => {
  const prompt = captured("0001-session.prompt.json")
  // No execution event was captured; this one carries the captured session's id.
  const ended: ForwardedEvent = { type: "session.execution.succeeded", data: { sessionID: prompt.sessionID } }
  const succeeded = eventCall(ended)
  if (succeeded === undefined) throw new Error("the execution event did not translate")
  const translations: [string, object][] = [
    ["connect", connectBody(CAPTURE_VERSION)],
    ["prompt", promptBody(prompt, CAPTURE_DIRECTORY)],
    ["compose", composeBody(captured("0002-session.context.json"), CAPTURE_DIRECTORY, composeLimit(CAPTURE_LIMITS))],
    ["tool", toolBody(captured("0003-tool.execute.after.json"))],
    ["compose", composeBody(captured("0004-session.context.json"), CAPTURE_DIRECTORY, composeLimit(CAPTURE_LIMITS))],
    ["tool", toolBody(captured("0005-tool.execute.after.json"))],
    ["compose", composeBody(captured("0006-session.context.json"), CAPTURE_DIRECTORY, composeLimit(CAPTURE_LIMITS))],
    [succeeded.call, succeeded.body],
  ]
  // Fixture names sort in capture order: `<seq>-<call>.json`.
  const fixtures = readdirSync(WIRE_DIR).filter((name) => name.endsWith(".json")).sort()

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

interface MediaSource {
  readonly type: string
  readonly mediaType?: string
}

// Mirrors opencode v2.6.3's `Media.Asset`: `mediaType` is an instance field the constructor derives,
// and `toJSON()` leaves it out.
class AssetLike {
  readonly source: MediaSource
  readonly mediaType: string

  constructor(input: { source: MediaSource }) {
    this.source = input.source
    this.mediaType = input.source.mediaType ?? "application/octet-stream"
  }

  toJSON() {
    return { source: this.source }
  }
}

function composed(fields: Partial<Extract<ComposeAnswer, { composed: true }>> = {}) {
  return { composed: true as const, workingSet: "WORKING SET", history: [], from: 0, bounded: {}, maxTokens: 4096, ...fields }
}

function partsOf(messages: readonly { content: readonly { type: string }[] }[]) {
  return messages.flatMap((message) => message.content)
}

describe("request assembly", () => {
  test("the turn's messages are the very objects opencode built, media included", () => {
    const input = captured("session.context-media.json")
    input.messages = input.messages.map((message: { content: { type: string; media?: unknown }[] }) => ({
      ...message,
      content: message.content.map((part) =>
        part.type === "media" ? { ...part, media: new AssetLike(part.media as { source: MediaSource }) } : part,
      ),
    }))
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
    const input = captured("0006-session.context.json")
    const request = assembleRequest(input, composed({ from: 3 }))
    expect(request.messages).toHaveLength(input.messages.length - 3)
    request.messages.forEach((message, i) => expect(message).toBe(input.messages[i + 3]))
  })

  test("a bounded tool result carries the bounded output; the others stay as opencode built them", () => {
    const input = captured("0006-session.context.json")
    const request = assembleRequest(input, composed({ bounded: { call_1b28b03f: "bounded read" } }))
    const results = partsOf(request.messages).filter(
      (part): part is { type: string; id: string; result: unknown } => part.type === "tool-result",
    )
    expect(results.find((part) => part.id === "call_1b28b03f")?.result).toEqual({ type: "text", value: "bounded read" })
    expect(request.messages[4]).toBe(input.messages[4])
  })

  test("system-role messages and compaction parts are dropped", () => {
    const input = captured("0006-session.context.json")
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
    const input = captured("0006-session.context.json")
    const request = assembleRequest(input, composed())
    expect(Object.keys(request.tools)).toEqual(Object.keys(input.tools).filter((name) => name !== "subagent"))
  })

  test("system is one part: opencode's parts in order, then the working set", () => {
    const input = captured("0006-session.context.json")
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

  const malformed: [string, Record<string, unknown>][] = [
    ["`from` below 0", { from: -1 }],
    ["`from` past the transcript", { from: transcriptLength + 1 }],
    ["`from` not an integer", { from: 1.5 }],
    ["`from` a string", { from: "0" }],
    ["a `history` entry with no role", { history: [{ text: "x" }] }],
    ["a `history` entry with no text", { history: [{ role: "user" }] }],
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

  test("a window of 16000 or less is sent whole", () => {
    expect(composeLimit({ context: 16_000, output: 4_000 })).toEqual({ context: 16_000, output: 4_000 })
  })

  test("a model opencode does not list sends no limits", () => {
    expect(composeLimit(undefined)).toEqual({})
  })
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

async function until(done: () => boolean, what: string) {
  for (let waited = 0; !done(); waited += 5) {
    if (waited >= 2_000) throw new Error(`timed out waiting for ${what}`)
    await new Promise((resolve) => setTimeout(resolve, 5))
  }
}

// Loads the plugin against an opencode stand-in that records the hooks it registers, the compactions it
// enqueues and what it logs. `stored` stands in for the session's stored messages.
async function loadPlugin(address: string, stored: () => Effect.Effect<readonly unknown[], Error> = () => Effect.succeed([])) {
  process.env.MEMPRO_SERVICE_ADDR = address
  const hooks = new Map<string, (input: unknown) => Effect.Effect<void>>()
  const compacted: string[] = []
  const logs: unknown[] = []
  const register = (name: string, hook: (input: unknown) => Effect.Effect<void>) =>
    Effect.sync(() => void hooks.set(name, hook))
  const ctx = {
    location: { directory: CAPTURE_DIRECTORY },
    app: { version: CAPTURE_VERSION },
    model: { list: () => Effect.succeed({ data: [] }) },
    experimental: { generate: {} },
    tool: { transform: () => Effect.void, list: () => Effect.succeed([]), hook: register },
    session: {
      hook: register,
      compact: ({ sessionID }: { sessionID: string }) => Effect.sync(() => void compacted.push(sessionID)),
      context: stored,
    },
    event: { subscribe: () => Stream.never },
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

  const compactionInput = (): CompactionInput => captured("0006-session.context.json")

  // The input's messages as opencode stores them, each settled response with `time.completed` set.
  const storedOf = (input: CompactionInput) =>
    input.messages.flatMap((m) =>
      m.id === undefined ? [] : [{ id: m.id, type: m.role, time: { created: 1, ...(m.role === "assistant" ? { completed: 2 } : {}) } }],
    )

  // Runs the compaction hook on `input` against a service answering `session-status` with `status`.
  async function compact(
    input: CompactionInput,
    status: (body: unknown) => Response | Promise<Response>,
    stored: () => Effect.Effect<readonly unknown[], Error> = () => Effect.succeed(storedOf(input)),
  ) {
    const service = fakeService((call, body) => (call === "session-status" ? status(body) : Response.json({})))
    const host = await loadPlugin(service.address, stored)
    try {
      await host.connected()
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

  test(
    "a failed status call keeps everything",
    async () => {
      const failures: [string, () => Response | Promise<Response>][] = [
        ["an id no input message has", unclosedAt("msg_not_in_the_input")],
        ["a refusal", () => new Response("refused", { status: 422 })],
        ["no answer", () => new Promise<Response>(() => {})],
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
    },
    // The no-answer case waits out the plugin's 10 s call timeout.
    20_000,
  )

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
