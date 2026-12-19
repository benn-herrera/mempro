# P13 Harness setup through the port (stopping gate)

- **Lifetime:** shipped (harness code). **Rating:** expert.
- **Precondition:** the test P1's commit added (`git show --stat` on P1's commit names its file)
  passes at this package's start (`just test-run ./internal/scenarios <its name>`). A failure is
  the stopping gate.
- **Design:** "Harness through the port" (the setup bullet) in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md);
  [Acceptance-run mechanics](../ACTIVE_DESIGN/code-delta/acceptance-run-mechanics.md) ("The sim
  opens the store through `memopstest`").
- **Facts:** `newHarness` is at `internal/scenarios/harness_setup.go:26`. Today it:
  - calls `store.PathsForHome(tmp)` (`:37`) and `store.Init` (`:39`);
  - writes the project literal at `:44-53` with `CurrentRootPath: tmp`, saved at `:54`;
  - calls `fileadapter.NewFileAdapter` (`:58`).
- **Scope:** `harness_setup.go`.
  - Open the store through `memopstest` in the run home.
  - Create the project with `ResolveActiveProject`, with the clock pinned to
    2026-05-01T12:00:00Z and `hints.Dir` set to `<run home>/harness-default`. Then pin the sim
    clock as setup does today.
  - `h.Paths` stays, derived from the store directory, until P15.
  - Delete P1's comparison test.
- **Stop:** a `sim-fidelity` failure after the switch is the stopping gate. Report it to the user,
  naming the key and both values; do not commit (Kickoff stopping gate).
- **Done-line:** `just build`, `just test`, `just DURATION=1d sim-fidelity`,
  `just DURATION=1w sim-fidelity` pass.

