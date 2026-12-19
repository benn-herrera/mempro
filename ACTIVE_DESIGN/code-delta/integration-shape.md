# [Integration shape](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/integration-shape.md)

**CODE:** New behavior, in `opencode-plugin/index.ts`. The `session.compaction` hook stops answering with the
placeholder summary alone and answers so that the compaction leaves the turn's messages in place:

- It reads the session's stored messages with `ctx.session.context({ sessionID })`. Where they hold
  an assistant message with `time.completed` set after the message whose id is the input's last
  message's, the input is a background summary's: the hook fails with a defect and sets no
  `result`. Where that read fails, or the input's last id is not among the stored messages, it goes
  on as below.
- It calls `session-status` for the session. The window is the input's messages from the one whose
  id is the answer's `turnMessageID` on; none where `turnMessageID` is empty; all of them where no
  input message has that id, or the call fails, times out, is refused or its answer does not
  decode. The window holds the very message objects of the input.
- It sets `result` to `{ summary: CHECKPOINT_SUMMARY, native: { messages: window } }`.
- The `session-status` answer parser decodes `turnsSinceMark` and `turnMessageID` together, a
  string required; `experimental.idle` reads `turnsSinceMark` from it as before.
- The comment on `CHECKPOINT_SUMMARY` no longer says the plugin drops its compaction part on
  replay.

**TEST:**

Each test below is new in `opencode-plugin/index.test.ts`, under "plugin hooks", run through the
plugin's own `loadPlugin` stub with the service faked at its HTTP interface and
`ctx.session.context` faked at the host's interface. Tier: unit, since it pins the plugin's
interface to opencode's compaction hook, which no runner target drives with a live opencode. Each
shows the Integration shape statement "a replacement window holding the hook input's messages from
the session's unclosed turn on", or the sub-bullet named.

- **The window starts at the unclosed turn.** Input: the captured
  `testdata/opencode-v2.6.3/0006-session.context.json` input, given to the compaction hook as its
  input. The service answers `session-status` with `turnMessageID` set to the id of the input's
  second message. Oracle: the captured input's own message list, sliced at that id. Expect the
  window to hold the input's messages from that message on, each the very object (`toBe`), and the
  summary to be `CHECKPOINT_SUMMARY`. Fails on: a window that is the whole input, that starts at
  the input's last user message, or that holds copies of the messages.
- **No unclosed turn, an empty window.** Same input; `turnMessageID` is empty. Expect an empty
  window. Fails on: a checkpoint compaction that keeps closed turns' messages, so opencode's read
  never shrinks.
- **A failed status call keeps everything.** Same input; in turn, `turnMessageID` naming no input
  message, a `session-status` refused with 422, and one that never answers within the RPC timeout.
  Expect a window of the whole input and a `result` set each time. Fails on: failing the hook
  open, which leaves opencode to make a summary model request, or an empty window, which loses the
  turn.
- **A background summary is refused.** Same input; `ctx.session.context` returns the input's
  messages followed by an assistant message with `time.completed` set. Expect the hook's effect to
  die and no `result`. Fails on: a window answered for a background summary, which replaces the
  messages that arrive before it is applied. The counter-case, in the same test: the stored
  messages end with an assistant message without `time.completed`; expect a `result` with the
  window. Fails on: refusing a foreground compaction whose input left out an unsettled response.

Existing tests changed:

- "compaction and title are answered without a service call": its compaction half is deleted,
  since the compaction hook now calls `session-status`; the new tests above show it answers
  without a model request. Its title half stays as it is.
- "experimental.idle enqueues session.compact at 8 turns since the last mark, not at 7": its
  faked `session-status` answer gains `turnMessageID: ""`; its expectations stay.
- "system-role messages and compaction parts are dropped": its compaction part takes opencode's
  provider `CompactionPart` shape, `{ type: "compaction", provider, text }`, in place of the
  hand-made `{ type: "compaction", auto: false }`; its expectations stay. Fails on: a drop keyed on
  a field the real part does not carry.

No runner target shows opencode replaying the window as the turn's messages under their own ids;
that is opencode's behavior, read from its source, and a live session shows it.
