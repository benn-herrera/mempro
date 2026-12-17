# First runnable demo: mempro composes every request under unmodified opencode

A developer runs `mempro init`, starts `mempro serve`, and opens unmodified opencode v2.6.3 in a
project directory. Every model request of the session they work in is composed by mempro's memory
service: the system part is opencode's own system text followed by the working set, the messages
are mempro's history tail followed by the current turn's own messages, and nothing of opencode's
stored transcript is replayed. Across one long line of tasking the composed request's size does
not grow with the length of the work: the working-set slots keep their byte budgets, the history
tail and tool results are bounded, and the current turn's own messages use what is left, against a
ceiling derived from the model's context limit as opencode reports it; a turn that overruns it is
logged, not cut. Each turn is
recorded in mempro's store as the in-process runtime records it, and recall runs at every request
composition, so stored content the turn's latest work points to is brought back into the request
that needs it. Where `config.toml` names an embedding model and opencode offers an embedding
route (as a local build of v2.6.3 adding one provides), recall also matches by embedding, requested
through opencode; elsewhere it runs symbolic-only. The in-process simulation reproduces its baselines across the phase split.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The summary text is not to be consistency checked. The design is authoritative.

Contents:

- [SPEC delta](spec-delta/index.md)
  - [§3.0.4 Turn boundaries and per-turn engagement coalescing](spec-delta/3-0-4-turn-boundaries-and-per-turn-engagement-coalescing.md)
  - [§4.1 CLI command surface](spec-delta/4-1-cli-command-surface.md)
  - [§8.2.3 Environment variables](spec-delta/8-2-3-environment-variables.md)
  - [§8.1 opencode settings](spec-delta/8-1-opencode-settings.md)
  - [§3.3 A response without a topic tag never aborts the turn](spec-delta/3-3-a-response-without-a-topic-tag-never-aborts-the-turn.md)
  - [§3.3 Empty-response fallback](spec-delta/3-3-empty-response-fallback.md)
  - [§8.2.1 Model access through the host](spec-delta/8-2-1-model-access-through-the-host.md)
  - [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](spec-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  - [§1.6 Resume](spec-delta/1-6-resume.md)
  - [§1.1 Sessions and service runs](spec-delta/1-1-sessions-and-service-runs.md)
  - [§3.4 Recall matching](spec-delta/3-4-recall-matching.md)
  - [§3.4 Recall candidates](spec-delta/3-4-recall-candidates.md)
  - [§5.5 Mid-turn thread fetch (system-injected)](spec-delta/5-5-mid-turn-thread-fetch-system-injected.md)
  - [§1 Operating model](spec-delta/1-operating-model.md)
  - [§1.3 opencode content in composed requests](spec-delta/1-3-opencode-content-in-composed-requests.md)
  - [§3.1 Slots for opencode content](spec-delta/3-1-slots-for-opencode-content.md)
  - [§1.4 Evicted content](spec-delta/1-4-evicted-content.md)
- [ARCHITECTURE delta](architecture-delta/index.md)
  - [Plugin route](architecture-delta/plugin-route.md)
  - [Tense](architecture-delta/tense.md)
  - [Pinned release](architecture-delta/pinned-release.md)
  - [Failure handling](architecture-delta/failure-handling.md)
  - [Integration shape](architecture-delta/integration-shape.md)
  - [Event observation](architecture-delta/event-observation.md)
  - [Ordering and correlation](architecture-delta/ordering-and-correlation.md)
  - [Injection handling](architecture-delta/injection-handling.md)
  - [Start order and resume](architecture-delta/start-order-and-resume.md)
  - [Hook-driven turn phases](architecture-delta/hook-driven-turn-phases.md)
  - [Close ordering](architecture-delta/close-ordering.md)
  - [Closing a thread](architecture-delta/closing-a-thread.md)
  - [Event log format](architecture-delta/event-log-format.md)
  - [Token ceiling and model context window](architecture-delta/token-ceiling-and-model-context-window.md)
  - [Recall paths (four, ordered by cost)](architecture-delta/recall-paths-four-ordered-by-cost.md)
  - [Model access and inference telemetry](architecture-delta/model-access-and-inference-telemetry.md)
  - [Module map](architecture-delta/module-map.md)
- [Code delta](code-delta/index.md)
  - [Invariant for the production phase split](code-delta/invariant-for-the-production-phase-split.md)
