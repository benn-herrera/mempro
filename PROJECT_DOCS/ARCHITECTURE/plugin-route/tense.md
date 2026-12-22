### Tense

In every Plugin route leaf, present tense states the production design: the plugin in
`opencode-plugin/`, the memory service in `internal/memservice/`, run by `mempro serve`, and the
turn phases in `internal/turn`. A statement the code does not yet meet carries the "Not built" marker (CONVENTIONS "Document conventions"). Facts
about the prototype, the throwaway implementation built to test this route, are marked "the
prototype". The prototype lives on branch `probe-path` and is not in the code these documents
describe: every path, recipe and executor this document names as the prototype's
(`internal/scenarios/opencode/`, the `phases` and `opencode` sim
executors, `sim-opencode`, `probe-smoke`, `probe-resume`) resolves there (probe results §§6–7).

An **Open:** line marks a decision not yet made, and a tag such as U7 names it (CONVENTIONS "Document conventions"); ROADMAP "Pending decisions" lists the U-tags, and ids such as A3 or B9 are ROADMAP items.

mempro runs under unmodified opencode as two pieces:

- **Plugin** (`opencode-plugin/`). TypeScript, loaded by opencode in its own Bun process. An
  adapter that holds no memory state: it translates opencode's hooks and events into the service's
  calls (see "Service protocol") and applies the answers to opencode, and imports only what the
  host supplies, so all memory logic is in Go (integration-options report §2.1). Everything that
  depends on opencode is in `opencode-plugin/`: this plugin and the Go package that installs it
  (SPEC §1.9). The host side follows opencode v2.6.6, and `../opencode` is on its tag; the captured
  hook inputs the plugin's tests read are v2.6.4's, which v2.6.6 leaves unchanged. Not built
  (ROADMAP A12a): embedding through a released opencode — the plugin calls
  `experimental.generate.embed`, which v2.6.6 lacks. The plugin keeps only transport state, none of it memory: the `load` it draws once per plugin load and the `seq` it takes for each call (see "Service protocol"), because RPCs can reach the service out of order (see "Ordering and correlation"); whether a `connect` of this load is answered; and a fail-open count, logged to opencode's log with each fail-open, that the opencode-in-loop harness is to read (`oc_*` hook fail-open counts; not built, ROADMAP B17). The prototype also carries round-trip timings for the harness. All of it lives in the plugin process and starts at zero on a reload.
- **Memory service** (Go). The only writer mempro provides for memory state (see "Automatic vs
  model-controlled"); it composes every model request. The plugin reaches it over loopback HTTP +
  JSON with `fetch`, because Bun's `node:net` and child-process APIs are unverified from plugin
  code (integration-options report §5, item 6). Several opencode servers sharing one service: see
  "Concurrent sessions".

Data flow: opencode's session runner calls the plugin's hooks and emits events; the plugin
translates each into a call to the memory service over loopback HTTP + JSON; the handler drives an
`internal/turn` phase, which reaches storage through the `memops` port; the answer returns the
same way, and the plugin applies it to opencode.
