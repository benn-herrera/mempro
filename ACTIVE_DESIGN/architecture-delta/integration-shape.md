# [Integration shape](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/integration-shape.md)

**As it stands:**

```
  `system`, `messages`, `tools` and `options` are all mutable. The plugin sends the hook input to
  the service whole and applies the answer's `system`, `messages`, `tools` and
  `options.maxTokens` as given.
  - The answer's `system` is one part: opencode's own system parts joined unchanged, then the
    composed working set (SPEC §3.1) as `turn.ComposeRequest` builds it. opencode's parts are
    charged to no slot (not built: the instructions and tool-definition slots, ROADMAP A6, A7).
  - The answer's `messages` are the transcript tail (the newest messages of the service run's
    in-run history, bounded to 35% of the live-turn reserve; `boundHistoryTail`,
    `internal/turn/livebudget.go`) as text messages, then the turn's messages: the hook input's
    messages from the turn's user message on, less system-role messages and compaction parts.
    The service decodes only what it reads (message ids and roles, text parts, tool-call ids in
    order, compaction parts) and returns the turn's messages as it received them, rewriting only
    a tool result's output that its delta bounded (SPEC §3.1 "Tool output in composed requests"),
    so no field of opencode's message model is lost in transit. The plugin sends a media part's
    `media`, an object whose JSON form drops fields opencode reads, as a handle, and restores the
    original object from the answer; an answer media part without a handle the call issued fails
    the call open. A test pins that decoding against
    a `session.context` and a `tool.execute.after` input captured from opencode v2.6.3, never
    hand-authored. Tool-call/tool-result pairs in the returned `messages` stay intact
    (integration-options report §4, item 4).
  - The answer's `tools` are the hook input's, less `subagent` (SPEC §1.1). The cross-session
```

**Becomes:**

```
  `system`, `messages`, `tools` and `options` are all mutable. The plugin translates the hook
  input into a `compose` call (see "Service protocol"), then sets `system`, `messages`, `tools` and
  `options.maxTokens` from the answer and the hook input it still holds. It keeps nothing of
  either once the hook returns.
  - The request's `system` is one part: opencode's own system parts joined unchanged, then the
    answer's `workingSet` (SPEC §3.1), which `turn.ComposeRequest` builds. opencode's parts are
    charged to no slot (not built: the instructions and tool-definition slots, ROADMAP A6, A7).
  - The request's `messages` are the answer's `history` (the newest messages of the service run's
    in-run history, bounded to 35% of the live-turn reserve; `boundHistoryTail`,
    `internal/turn/livebudget.go`) as text messages, less any with no text, then the turn's
    messages: the hook input's messages from the answer's `from` on, less system-role messages and
    compaction parts, each as opencode built it except a tool result named in the answer's
    `bounded`, whose output becomes that text (SPEC §3.1 "Tool output in composed requests").
    The `compose` call carries only what the service reads of each message (its id, its role, an
    assistant message's text and its tool-call ids), so no field of opencode's message model
    crosses to the service, and none is lost in transit. A test pins the plugin's translation and
    assembly against a `session.context` and a `tool.execute.after` input captured from opencode,
    never hand-authored. Tool-call/tool-result pairs in the request's `messages` stay intact
    (integration-options report §4, item 4).
  - The request's `tools` are the hook input's, less `subagent`, which the plugin removes (SPEC
    §1.1). The cross-session
```

**As it stands:**

```
  Any other model call is kept off the provider: the `session.title` hook's `result` is the first
  line of the session's first user message, and the `session.compaction` hook supplies `result`;
  both skip the model call.
```

**Becomes:**

```
  Any other model call is kept off the provider: the plugin answers the `session.title` hook itself
  with the first line of the session's first user message, and the `session.compaction` hook with
  a fixed placeholder summary; both skip the model call.
```

**As it stands:**

```
  (pre-probe results §5; probe results §6, lesson 8). The hook also resets `options.maxTokens`, to
  the output reserve "Token ceiling and model context window" states: opencode fits it to its own
```

**Becomes:**

```
  (pre-probe results §5; probe results §6, lesson 8). The plugin also resets `options.maxTokens`, to
  the output reserve "Token ceiling and model context window" states: opencode fits it to its own
```

**As it stands:**

```
- **Compaction: requests composed below opencode's trigger, plus plugin-answered compactions.**
  mempro sets no opencode setting, so opencode's automatic compaction stays as the user has it.
  The composed request's token ceiling leaves opencode's compaction reserve free (see "Token
  ceiling and model context window"), so automatic compaction does not come due while requests
  stay within it. The plugin's `session.compaction` hook is the backstop. It answers every
  compaction opencode starts (automatic, background, checkpoint, or a user's `/compact`) with
  `result`, a fixed placeholder summary, so none makes a model request. The plugin answers the
  hook alone, with no call to the service. opencode reads stored message rows
  from the latest compaction onward on every step (integration-options report §2.4), so the plugin
  schedules checkpoint compactions at a turn cadence to keep that read bounded: a session's
  checkpoint compaction is due once 8 of its turns have closed since its last one, a count the
  plugin reads from the service (`session-status`). The plugin enqueues one with `session.compact`.
  It sends `session-mark` on each `session.compaction.ended` event, which opencode publishes when a
  compaction lands, so a user `/compact` restarts the count too. A background summary opencode is
  holding but has not applied does not. The checkpoint compaction's summary is a fixed placeholder
  whose compaction part the plugin drops on replay. A checkpoint compaction is a read bound,
  not a memory mechanism. `experimental.idle` (an opencode plugin hook, integration-options report §2.3) only decides whether a checkpoint compaction is due:
```

**Becomes:**

```
- **Compaction: plugin-answered compactions that leave the turn's messages in place.** mempro
  sets no opencode setting, so opencode's automatic compaction stays as the user has it, and the
  composed request is not fitted below opencode's trigger (see "Token ceiling and model context
  window"). Composition reads memory and the turn's own messages, so a compaction must leave the
  turn's messages in the transcript, each under its own id. The plugin's `session.compaction` hook
  answers every compaction opencode runs (automatic, overflow, checkpoint, or a user's
  `/compact`) with `result`: a fixed placeholder summary, and `native.messages`, a replacement
  window holding the hook input's messages from the session's unclosed turn on, as opencode built
  them. opencode stores a window a hook supplies as a native compaction of the session's model and
  replays it, in place of the messages before the compaction, as those messages themselves, ids
  included; the summary is not replayed. So no compaction makes a model request, the registered
  prompt and the turn's own messages are still in the next `compose` call's transcript, and the
  turn opens or continues as it would have without the compaction.
  - The window starts at the input message whose id is the `turnMessageID` that `session-status`
    answers (see "Service protocol"). It is empty where the session has no unclosed turn. It is
    the whole input where that id is not in the input or the call fails, which costs read size and
    never the turn.
  - A background summary is computed ahead of time over the messages before the session's latest
    response and applied later, so a window answered for one would replace the messages that
    arrived in between. The plugin recognizes one by `session.context`, the session's stored
    messages, holding a completed assistant message after the input's last message, and fails the
    hook for it (see "Failure handling"), so opencode discards it. The compaction that comes due
    runs the hook again in the foreground, which the plugin answers with the window, so no model
    request is made. opencode logs `background compaction failed` for each refusal.
  - While a request stays at or above opencode's trigger, a compaction comes due at every step.
    Each changes nothing the request carries and stores one more compaction (ROADMAP B3). An
    overflow compaction leaves the request as it was, so the provider refuses it again, as it
    refuses any request past the model's context limit (see "Token ceiling and model context
    window"): the compaction is not what fails the turn.

  opencode reads stored message rows
  from the latest compaction onward on every step (integration-options report §2.4), so the plugin
  schedules checkpoint compactions at a turn cadence to keep that read bounded: a session's
  checkpoint compaction is due once 8 of its turns have closed since its last one, a count the
  plugin reads from the service (`session-status`). The plugin enqueues one with `session.compact`.
  It sends `session-mark` on each `session.compaction.ended` event, which opencode publishes when a
  compaction lands, so a user `/compact` restarts the count too. A background summary opencode is
  holding but has not applied does not. A checkpoint compaction is a read bound,
  not a memory mechanism. `experimental.idle` (an opencode plugin hook, integration-options report §2.3) only decides whether a checkpoint compaction is due:
```

**As it stands:**

```
- **Config.** The binary embeds the plugin's source. `mempro init` writes it as `index.ts` in
  the plugin directory `~/.config/mempro/opencode-plugin/`, and writes the settings opencode must
  hold (`compaction.auto: false`, and that directory's path in `plugins`; opencode drops a
  configured plugin path that names a file) into opencode's global config file:
  `opencode.json` or `opencode.jsonc` in `$OPENCODE_CONFIG_DIR`, else in `opencode/` under
  `$XDG_CONFIG_HOME`, else under `~/.config`, created as JSON where none exists. A file that does
  not parse as plain JSON (comments) is left as it is (SPEC §8.1). Re-running `init` rewrites the
  plugin file, so the plugin always matches the binary that serves it. mempro-only settings live
```

**Becomes:**

```
- **Config.** The binary embeds the plugin's source, and `mempro init` writes it as `index.ts` in
  `plugins/mempro/` under opencode's global config directory: `$OPENCODE_CONFIG_DIR`, else
  `opencode/` under `$XDG_CONFIG_HOME`, else `~/.config/opencode`. opencode loads every plugin it
  finds there with no config entry. `cmd/` holds no opencode knowledge: the code that finds that
  directory and writes the plugin is in the `opencode-plugin/` Go package with the embedded
  source, and `init` calls it. mempro reads and writes nothing in opencode's
  configuration files (SPEC §8.1). Re-running `init` rewrites the
  plugin file, so the plugin always matches the binary that serves it. mempro-only settings live
```

**As it stands:**

```
  Not built (ROADMAP A12): the `config.toml` template and editing an opencode config that holds
  comments. Starting the service ahead of opencode is the user's step (SPEC §4.1); running it as a
```

**Becomes:**

```
  Not built (ROADMAP A12): the `config.toml` template. Starting the service ahead of opencode is the
  user's step (SPEC §4.1); running it as a
```

**As it stands:**

```
  - A `session.context` call that no open turn of its session accounts for (a resumed turn, a
    prompt admitted without the prompt hook, a prompt the turn could not open on, or a turn whose
    user message is missing from the input) is composed the same way, without recall, with the
    turn's messages taken from the input's last user message on; no turn records it, and the
    service logs
    `session.uncaptured-request`. The service serves one session at a time: a call from another
    session while a turn is open passes through as opencode built it (not built: concurrent
```

**Becomes:**

```
  - A `compose` call that no open turn of its session accounts for (a resumed turn, a prompt the
    plugin did not register, a prompt the turn could not open on, or a turn whose user message is
    missing from the transcript) is composed the same way, without recall, with `from` at the
    transcript's last user message; no turn records it, and the
    service logs
    `session.uncaptured-request`. The service serves one session at a time: a call from another
    session while a turn is open is answered `composed: false` (not built: concurrent
```

**As it stands:**

```
- **`/compact` and `/clear`** (context-injections report §4). A user `/compact` cannot be refused;
  it is answered like a checkpoint compaction, and `session.compaction.started` carries a `reason`
  that separates the two. `/clear` is client-side only; it discards nothing because memory is not
```

**Becomes:**

```
- **`/compact` and `/clear`** (context-injections report §4). A user `/compact` cannot be refused
  (see Compaction above). `/clear` is client-side only; it discards nothing because memory is not
```

For the plan: ROADMAP A12 says "`mempro init` edits an opencode config that holds comments, keeping
them, where today it leaves the file as it is and fails (SPEC §8.1)". This design removes that
work, so the plan strikes the sentence.

