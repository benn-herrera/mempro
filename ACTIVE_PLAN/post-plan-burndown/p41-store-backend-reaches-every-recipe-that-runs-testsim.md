# P41 `STORE_BACKEND` reaches every recipe that runs `TestSim`

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:shell-dsl-coder`.
- **Review:** R14.
- **Facts** (`justfile`):
  - `:461-463` define `STORE_BACKEND` as "The memory store's backend for the sim and the staged
    session".
  - `grep -n 'store-backend' justfile` → `:492` (`sim`), `:498` (`_sim-baseline-run`) and `:529`
    (`sim-profile`).
  - `sim-completeness-rung` (`:542-544`) and `sim-tokenceiling-rung` (`:553-555`) also run
    `go test ./internal/scenarios/sim/ -run TestSim`, without `-sim.store-backend`.
  - `sim-shadow-slow-test` (`:199-202`) runs three other tests.
    `git grep -n 'simStoreBackend' -- 'internal/scenarios/sim/*.go'` →
    `sim_rung_test.go:186`, and `sim_test.go:200`, `:202`, `:321`. Those three tests do not read
    the flag.
- **Scope:** `sim-completeness-rung` and `sim-tokenceiling-rung` pass
  `-sim.store-backend={{ quote(STORE_BACKEND) }}`, as `sim` does. The comment at `:461-462` says
  that every recipe running `TestSim` honors it. `sim-shadow-slow-test` is unchanged.
- **TEST:** none. Both rungs need live endpoints. `just build` parses the whole justfile.
- **Done-line:** `just build` passes.
- **Close:** one commit.
