# P21 `backend` opens SQLite; the SQLite binary runs; the parity run

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [§8.2.2](../ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md): the
    `sqlite` name, the `mempro.db` marker, the mixed-marker refusal, and TEST cases 1 and 2.
  - [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): the SQLite run.
  - [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md): the parity
    run.
- **Scope:**
  - `backend` gains the `sqlite` name and the `mempro.db` marker. A directory holding
    `mempro.db` and either git marker refuses.
  - `backend.Open` opens `sqliteadapter`, and `init` creates the store with its `Init`.
  - The SQLite cases are added to the binary tests from P6 and P11.
- **Done-line:** `just build`, `just test`, `just STORE_BACKEND=sqlite DURATION=1w sim-fidelity`
  pass.

