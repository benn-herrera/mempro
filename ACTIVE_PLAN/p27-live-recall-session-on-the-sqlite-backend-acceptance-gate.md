# P27 Live recall session on the SQLite backend (acceptance gate)

- **Lifetime:** persistent. **Rating:** expert. **Driven by:** the main session, through tmux. No
  agent is dispatched: dispatched agents lack the tmux tools.
- **Design:** the TEST item "New — the live recall session" in
  [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md).
- **Precondition:**
  - P26a landed.
  - The inference endpoint is reachable.
- **Steps:**
  1. Drive [tools/test/recall-session.md](../tools/test/recall-session.md) end to end, with its step
     1.1 command run with `STORE_BACKEND=sqlite` added.
  2. Before step 1.2, confirm that
     `.devpro-temp/recall-test/user-home/.config/mempro/config.toml` holds the `[store]` setting
     and that `.devpro-temp/recall-test/mempro-home/` holds `mempro.db` and neither `.git` nor
     `spine.jsonl`. Otherwise stop: a setup failure.
  3. `just session-grade-recall recall-test`.
- **Stop:** a failing grade criterion stops the plan. Report it to the user with the report's
  failing lines.
- **Done-line:** `just session-grade-recall recall-test` exits 0. The commit body records the
  grade's PASS line. Its commit carries its status row alone.

