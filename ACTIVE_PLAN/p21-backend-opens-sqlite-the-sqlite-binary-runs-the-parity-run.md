# P21 `backend` opens SQLite; the SQLite binary runs; the parity run

- **Lifetime:** shipped. **Rating:** expert.
- **Design:**
  - [§8.2.2](../ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md): the
    `sqlite` name, the `mempro.db` marker, the mixed-marker refusal, and TEST cases 1 and 2.
  - [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): the SQLite run.
  - [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md): the parity
    run.
- **Scope:**
  - `backend` already has the `sqlite` name and the `backend.Open` branch (P20). It gains the
    `mempro.db` marker and detection: a directory holding `mempro.db` and either git marker
    refuses.
  - `init` creates a SQLite store with its `Init`.
  - A missing database (an empty store directory under the `sqlite` setting) is not an error for
    `HomeFormat`. It reads as "no store yet" (`found == false`), as under git. So `mempro version`,
    which never fails on a broken store (SPEC §4.1), and `mempro thread show` behave as they do
    on a git home with no store. A case in the P6 binary tests runs `version` on an empty
    directory under the `sqlite` setting and expects exit 0.
  - The SQLite cases are added to the binary tests from P6 and P11.
  - `cmd/thread_test.go`'s seeded-thread and unknown-id cases (P17a) also run under the SQLite
    backend. They fail on a verb that reads `spine.jsonl` directly.
  - **The sim under a non-default backend.** P16 left three places that assume git:
    - `internal/scenarios/sim/sim_barrier_test.go:129` reopens with `backend.Default`. It reopens
      with the run's backend, the value `-sim.store-backend` gives `runSimRung`.
    - `internal/scenarios/harness_run.go:129`, `:850-852` and `:891-893` read the
      `fileadaptertest` git gauges (loose objects, packed bytes, repo bytes) under every backend.
      They are recorded only when the run's backend is git. Under SQLite those keys are absent,
      and the backend-specific key set is compared only between matching labels (P16).
    - `just sim-baseline` writes `SIM_BASELINE`, a path that depends only on `DURATION`, so a
      SQLite run would overwrite the git baseline. The sim's baseline-write path
      (`-sim.baseline-write`, in `sim_test.go`) refuses a run whose backend is not the default,
      naming it. Committed baselines are the default backend's. The check sits in Go, not the
      justfile, so a direct `go test` is refused too, and the justfile still spells no backend
      name.
  - P21 never runs `just sim-baseline`. Its parity run is the check:
    `just STORE_BACKEND=sqlite DURATION=1w sim-fidelity`.
- **Done-line:** `just build`, `just test`, `just STORE_BACKEND=sqlite DURATION=1w sim-fidelity`
  pass.

