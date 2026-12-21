### Sim harness gates

A plan gives lifetime shipped to every package that changes a file under `internal/scenarios/`
(`internal/scenarios/sim/` included), except in a probe plan ("Probe work").

A plan other than a probe plan whose work changes any file under `internal/` runs
`just DURATION=1d sim-fidelity` once: in its post-plan review package before the reviewers are
dispatched, where a failure is a finding of that review, or, in a plan with no post-plan review,
in its last package, where a failure blocks that package. The sim package's other tests run
through `just test-run ./internal/scenarios/sim` or the `sim*` recipes; no gate requires them.