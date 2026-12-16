### Sim harness gates

The simulation harness (`internal/scenarios/`, which includes `internal/scenarios/sim/`) is always
shipped code: it passes the checkpoint gate, the dispatchability review and the post-plan review,
and no plan exempts harness changes from them (probe plans: "Probe work").

A plan other than a probe plan whose work changes any file under `internal/` runs
`just DURATION=1d sim-fidelity` once, before its post-plan review; a failure is a finding of that
review. The sim package's other tests run through `just test-run ./internal/scenarios/sim` or the
`sim*` recipes; no gate requires them.
