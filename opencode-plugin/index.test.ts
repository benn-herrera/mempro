import { describe, expect, test } from "bun:test"
import captured from "./testdata/opencode-v2.6.3/session.context-media.json" with { type: "json" }
import { encodeMessageMedia, parseContextAnswer } from "./index.ts"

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
