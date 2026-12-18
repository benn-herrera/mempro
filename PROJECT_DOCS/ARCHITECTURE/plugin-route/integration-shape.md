### Integration shape

Each element names the opencode mechanism it rides on (integration-options report §2.3 unless
noted).

- **Composition: the `session.context` hook.** It fires on every primary step (a step of the main agent's model loop, not opencode's title or compaction call) and every retry;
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
    tools, `opencode_session_create` and `opencode_session_prompt`, are withheld at the source
    instead (SPEC §1.1): opencode offers them inside Code Mode's `execute` tool unless a
    permission rule denies `execute`, so no key of the hook's `tools` names them. At setup the
    plugin removes both from opencode's tool registry (`tool.transform`, `remove`), which takes
    them out of every request, Code Mode included.
  - A `session.context` call that no open turn of its session accounts for (a resumed turn, a
    prompt admitted without the prompt hook, a prompt the turn could not open on, or a turn whose
    user message is missing from the input) is composed the same way, without recall, with the
    turn's messages taken from the input's last user message on; no turn records it, and the
    service logs
    `session.uncaptured-request`. The service serves one session at a time: a call from another
    session while a turn is open passes through as opencode built it (not built: concurrent
    sessions, see "Concurrent sessions"); it logs `session.uncaptured-request reason=other-session
    composed=no`.

  Any other model call is kept off the provider: the `session.title` hook's `result` is the first
  line of the session's first user message, and the `session.compaction` hook supplies `result`;
  both skip the model call. So no model request of the session reaches the provider uncomposed
  while the plugin answers its hooks (SPEC §1), except a `session.generate` request (opencode's
  `/goal` judge; not built, ROADMAP B18); on a hook failure the plugin fails open (see "Failure
  handling", U7).
- **Wire shape.** A composed request carries one non-empty system part, no empty parts and no
  mid-conversation system messages. Under that shape prompt text reaches the model byte-exact
  (pre-probe results §5; probe results §6, lesson 8). The hook also resets `options.maxTokens`, to
  the output reserve "Token ceiling and model context window" states: opencode fits it to its own
  estimate of its own message history, not to the composed request (context-injections report
  §3).
- **Compaction: `compaction.auto: false` plus plugin-answered checkpoint compactions.** With auto
  compaction off only manual compaction runs, overflow included. opencode reads stored message rows
  from the latest compaction onward on every step (integration-options report §2.4), so the service
  schedules checkpoint compactions at a turn cadence to keep that read bounded: a session's
  checkpoint compaction is due once 8 of its turns have closed since its last one. The plugin enqueues one with `session.compact` and the
  `session.compaction` hook answers with `result`. The checkpoint compaction's summary is a fixed
  placeholder that the `context` hook discards on replay. A checkpoint compaction is a read bound,
  not a memory mechanism. `experimental.idle` (an opencode plugin hook, integration-options report §2.3) only decides whether a checkpoint compaction is due:
  it fires before the turn's final step event and again after one, so it never closes a turn
  (probe results §6, lessons 1–2).
- **`/compact` and `/clear`** (context-injections report §4). A user `/compact` cannot be refused;
  it is answered like a checkpoint compaction, and `session.compaction.started` carries a `reason`
  that separates the two. `/clear` is client-side only; it discards nothing because memory is not
  keyed on the session. This is how SPEC §1.1 holds. **Open:** what the two commands eventually map
  to, and whether a TUI plugin can replace or disable them (context-injections report §6).
- **Tools.** If U3 adds a recall tool, it registers through `tool.transform`; a tool invented inside the
  `context` hook is dropped.
- **No commands.** The plugin registers no command and asks the user nothing; memory work
  runs automatically (SPEC §4).
- **Config.** The binary embeds the plugin's source. `mempro init` writes it as `index.ts` in
  the plugin directory `~/.config/mempro/opencode-plugin/`, and writes the settings opencode must
  hold (`compaction.auto: false`, and that directory's path in `plugins`; opencode drops a
  configured plugin path that names a file) into opencode's global config file:
  `opencode.json` or `opencode.jsonc` in `$OPENCODE_CONFIG_DIR`, else in `opencode/` under
  `$XDG_CONFIG_HOME`, else under `~/.config`, created as JSON where none exists. A file that does
  not parse as plain JSON (comments) is left as it is (SPEC §8.1). Re-running `init` rewrites the
  plugin file, so the plugin always matches the binary that serves it. mempro-only settings live
  in `~/.config/mempro/` and never overlap opencode's (see "One inspection location"); the service
  address is `MEMPRO_SERVICE_ADDR` (SPEC §8.2.3), which both pieces read; its default is one value
  in two languages, and a Go test checks that the embedded plugin source carries the service's.
  Not built (ROADMAP A12): the `config.toml` template and editing an opencode config that holds
  comments. Starting the service ahead of opencode is the user's step (SPEC §4.1); running it as a
  managed background process is ROADMAP A8 (see "Start order and resume").
- **Code Mode and plugins.** opencode's own server runs, so its JavaScript plugins and Code Mode (SPEC §1)
  work unchanged.
- **Sessions and projects.** The project resolves from opencode's session directory alone (see
  "Project identity"). A session reads and writes the one memory; turns
  are assigned to threads, never to sessions; deleting a session does not touch memory
  (SPEC §1.1).
