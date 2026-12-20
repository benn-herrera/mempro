# P27 Live recall session on the SQLite backend (acceptance gate)

- **Lifetime:** persistent. **Rating:** expert. **Driven by:** the main session, through tmux. No
  agent is dispatched: dispatched agents lack the tmux tools.
- **Design:** the TEST item "New — the live recall session" in
  [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md).
- **Precondition:**
  - P26a landed.
  - The chat endpoint (`MEMPRO_LIVE_URL`, reaper) is reachable and lists the chat model, and the
    embedding endpoint (`MEMPRO_LIVE_EMBEDDING_URL`, imp) is reachable and lists the embedding
    model `Qwen3-Embedding-8B`. The staging preflight checks both.
  - The embedding provider (`MEMPRO_LIVE_EMBEDDING_PROVIDER`) differs from the chat provider
    (`MEMPRO_LIVE_PROVIDER`). The
    staging script does not refuse equal providers, and equal providers would put the same JSON
    key in the opencode overlay twice. Otherwise stop: a setup failure.
- **Steps:**
  1. Drive [tools/test/recall-session.md](../tools/test/recall-session.md) end to end, with its step
     1.1 command run with `STORE_BACKEND=sqlite` added.
  2. Before step 1.2, confirm that
     `.devpro-temp/recall-test/user-home/.config/mempro/config.toml` holds the `[store]` setting
     and an `[embedding] model` of `<embedding provider>/<embedding model>` (P16). After step
     1.6's `session-wait-ready --run 1` passes, confirm that
     `.devpro-temp/recall-test/mempro-home/` holds `mempro.db` and neither `.git` nor
     `spine.jsonl`, and that the session log's `recall.embed-ready` line reads
     `model=<embedding provider>/<embedding model>`. Otherwise stop: a setup failure.
  3. `just session-grade-recall recall-test`.
- **Stop:** a failing grade criterion stops the plan. Report it to the user with the report's
  failing lines.
- **Done-line:** `just session-grade-recall recall-test` exits 0. The commit body records the
  grade's PASS line. Its commit carries its status row alone.

