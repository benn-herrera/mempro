## Anti-patterns to push back on

| Anti-pattern | Why it's wrong | Reach for instead |
|---|---|---|
| "Let the model decide where to put state" | Pushes authoritative state into the model | Deterministic code holds state; the model drafts, deterministic code validates and writes |
| "Re-implement something opencode owns" (tools, permissions, UI, session storage, providers) | Wheel re-invention; the project's one hard problem is context | Conform to opencode; take over only what enters the request, through a hook. Elsewhere, borrow existing designs and use well-maintained imports |
| "Put memory logic in the plugin" | Splits the single writer; the plugin cannot be tested with the sim | The plugin forwards and applies; all state and logic stay in Go |
| "Have the model write the memory store directly" | Mixes model-controlled with automatic commits | The service commits automatically; the model drafts, deterministic code writes |
| "Mock model is too narrow; let's use a real model in tests" | Adds non-determinism, network dependency, cost | Mock with scripted/generated responses as the default loop; a real model or embedder only in the opt-in live runs (`just integration-test`, the `sim` live toggles, `just sim-completeness-rung`, `just sim-tokenceiling-rung`) |
| "Speculatively prefetch threads we *might* need" | Violates "every loaded thread is needed" | Load what was recognized: the topic tag, or recall's auto-fetch band (see "No speculative prefetch") |
| "Shorten the topic-tag instruction to save tokens" | While the in-band tag stands (Open: U3), emission is the load-bearing recognition signal | The system prompt's topic-tag directive is non-optional |
| "Commit durability writes async / deferred (flush later)" | A commit lagging its authoritative writes reintroduces the torn-window ambiguity the journal and turn transaction exist to eliminate | Commit ordering is synchronous, always; cost comes from cheaper steps, never from widening the loss window |

---

