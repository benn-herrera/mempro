import { describe, expect, test } from "bun:test"
import captured from "./testdata/opencode-v2.6.3/session.context-media.json" with { type: "json" }
import { Effect } from "effect"
import {
  type ChannelEnd,
  encodeMessageMedia,
  parseContextAnswer,
  type PostResult as Result,
  retryUnanswered,
  runSetupLoop,
} from "./index.ts"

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

function hostMessages() {
  return captured.messages.map((message) => ({
    ...message,
    content: message.content.map((part) => (part.type === "media" ? { ...part, media: new AssetLike(part.media) } : part)),
  }))
}

function mediaOf(messages: readonly { content: readonly unknown[] }[]): unknown[] {
  return messages.flatMap((message) =>
    message.content.flatMap((part) =>
      typeof part === "object" && part !== null && "type" in part && part.type === "media" && "media" in part
        ? [part.media]
        : [],
    ),
  )
}

// The service answers with the turn's messages as it received them, over JSON.
function answerReturning(messages: unknown[]): unknown {
  return JSON.parse(
    JSON.stringify({
      composed: true,
      system: captured.system,
      messages,
      tools: captured.tools,
      maxTokens: captured.options.maxTokens,
    }),
  )
}

describe("context call media", () => {
  test("each media part comes back holding the very object opencode built", () => {
    const messages = hostMessages()
    const originals = mediaOf(messages)
    expect(originals.length).toBeGreaterThan(0)

    const { messages: sent, media } = encodeMessageMedia(messages)
    const answer = parseContextAnswer(answerReturning(sent), media)

    if (answer === undefined || !answer.composed) throw new Error("the answer did not decode as composed")
    const restored = mediaOf(answer.messages)
    expect(restored).toHaveLength(originals.length)
    restored.forEach((asset, i) => expect(asset).toBe(originals[i]))
  })

  test("a media part naming a handle the call did not issue fails the call open", () => {
    const { messages: sent, media } = encodeMessageMedia(hostMessages())
    const answer = parseContextAnswer(answerReturning(sent), media.slice(0, -1))
    expect(answer).toBeUndefined()
  })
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

describe("setup and host channel recovery", () => {
  const unanswered: Result = { ok: false, error: "connection refused" }
  const answered: Result = { ok: true, status: 200, body: {} }

  // Each setup answer is followed by the next scripted channel end; undefined starts no channel.
  function scripted(setups: readonly Result[], channelEnds: readonly (ChannelEnd | undefined)[]) {
    let setupCalls = 0
    let channelRuns = 0
    const waits: number[] = []
    const setup = Effect.sync(() => {
      const res = setups[setupCalls++]
      if (res === undefined) throw new Error("set up more often than scripted")
      return res
    })
    const channel = () => Effect.sync(() => channelEnds[channelRuns++])
    const wait = (ms: number) => Effect.sync(() => void waits.push(ms))
    return {
      run: () => Effect.runPromise(runSetupLoop(setup, channel, wait)),
      setupCalls: () => setupCalls,
      waits,
    }
  }

  test("a setup the service does not answer is retried after 1 s, doubling to 30 s", async () => {
    const s = scripted([...Array<Result>(7).fill(unanswered), answered], [undefined])
    await s.run()
    expect(s.setupCalls()).toBe(8)
    expect(s.waits).toEqual([1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000])
  })

  test("a channel that ends runs setup again, after 60 s where the service refused it", async () => {
    const s = scripted([answered, answered, unanswered, answered], ["refused", "unanswered", undefined])
    await s.run()
    expect(s.setupCalls()).toBe(4)
    expect(s.waits).toEqual([60_000, 1_000])
  })
})
