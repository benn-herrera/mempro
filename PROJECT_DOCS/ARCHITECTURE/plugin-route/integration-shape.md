### Integration shape

Each element names the opencode mechanism it rides on (integration-options report §2.3 unless
noted).

- **Composition: the `session.context` hook.** It fires on every primary step (a step of the main agent's model loop, not opencode's title or compaction call) and every retry;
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
    tools, `opencode_session_create` and `opencode_session_prompt`, are withheld at the source
    instead (SPEC §1.1): opencode offers them inside Code Mode's `execute` tool unless a
    permission rule denies `execute`, so no key of the hook's `tools` names them. At setup the
    plugin removes both from opencode's tool registry (`tool.transform`, `remove`), which takes
    them out of every request, Code Mode included.
  - A `compose` call that no open turn of its session accounts for (a resumed turn, a prompt the
    plugin did not register, a prompt the turn could not open on, or a turn whose user message is
    missing from the transcript) is composed the same way, without recall, with `from` at the
    transcript's last user message; no turn records it, and the
    service logs
    `session.uncaptured-request`. The service serves one session at a time: a call from another
    session while a turn is open is answered `composed: false` (not built: concurrent
    sessions, see "Concurrent sessions"); it logs `session.uncaptured-request reason=other-session
    composed=no`.

  Any other model call is kept off the provider: the plugin answers the `session.title` hook itself
  with the first line of the session's first user message, and the `session.compaction` hook with
  a fixed placeholder summary; both skip the model call. So no model request of the session reaches the provider uncomposed
  while the plugin answers its hooks (SPEC §1), except a `session.generate` request (opencode's
  `/goal` judge; not built, ROADMAP B18); on a hook failure the plugin fails open (see "Failure
  handling", U7).
- **Wire shape.** A composed request carries one non-empty system part, no empty parts and no
  mid-conversation system messages. Under that shape prompt text reaches the model byte-exact
  (pre-probe results §5; probe results §6, lesson 8). The plugin also resets `options.maxTokens`, to
  the output reserve "Token ceiling and model context window" states: opencode fits it to its own
  estimate of its own message history, not to the composed request (context-injections report
  §3).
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
  it fires before the turn's final step event and again after one, so it never closes a turn
  (probe results §6, lessons 1–2).
- **`/compact` and `/clear`** (context-injections report §4). A user `/compact` cannot be refused
  (see Compaction above). `/clear` is client-side only; it discards nothing because memory is not
  keyed on the session. This is how SPEC §1.1 holds. **Open:** what the two commands eventually map
  to, and whether a TUI plugin can replace or disable them (context-injections report §6).
- **Tools.** If U3 adds a recall tool, it registers through `tool.transform`; a tool invented inside the
  `context` hook is dropped.
- **No commands.** The plugin registers no command and asks the user nothing; memory work
  runs automatically (SPEC §4).
- **Config.** The binary embeds the plugin's source, and `mempro init` writes it as `index.ts` in
  `plugins/mempro/` under opencode's global config directory: `$OPENCODE_CONFIG_DIR`, else
  `opencode/` under `$XDG_CONFIG_HOME`, else `~/.config/opencode`. opencode loads every plugin it
  finds there with no config entry. `cmd/` holds no opencode knowledge: the code that finds that
  directory and writes the plugin is in the `opencode-plugin/` Go package with the embedded
  source, and `init` calls it. mempro reads and writes nothing in opencode's
  configuration files (SPEC §8.1). Re-running `init` rewrites the
  plugin file, so the plugin always matches the binary that serves it. mempro-only settings live
  in `~/.config/mempro/` and never overlap opencode's (see "One inspection location"); the service
  address is `MEMPRO_SERVICE_ADDR` (SPEC §8.2.3), which both pieces read; its default is one value
  in two languages, and a Go test checks that the embedded plugin source carries the service's.
  Not built (ROADMAP A12): the `config.toml` template. Starting the service ahead of opencode is the
  user's step (SPEC §4.1); running it as a
  managed background process is ROADMAP A8 (see "Start order and resume").
- **Code Mode and plugins.** opencode's own server runs, so its JavaScript plugins and Code Mode (SPEC §1)
  work unchanged.
- **Sessions and projects.** The project resolves from opencode's session directory alone (see
  "Project identity"). A session reads and writes the one memory; turns
  are assigned to threads, never to sessions; deleting a session does not touch memory
  (SPEC §1.1).
