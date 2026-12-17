# [Tense](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/tense.md)

**As it stands:**

```
In every Plugin route leaf, present tense states the production
design. Facts about the prototype, the throwaway implementation built to test this route, are marked
"the prototype"; the production service and plugin are not built. The prototype lives on branch
`probe-path` and is not in the code these documents describe: every path, recipe and executor this document names as
the prototype's (`opencode-plugin/index.ts`, `internal/opencodehook/`,
`internal/turn/probe_phases.go`, `internal/scenarios/opencode/`, the `phases` and `opencode` sim
executors, `sim-opencode`, `probe-smoke`, `probe-resume`, `probe-deps`) resolves there (probe
results §§6–7). Rebuilding the prototype's turn phases, service and plugin is ROADMAP A3 and A5.
```

**Becomes:**

```
In every Plugin route leaf, present tense states the production design: the plugin in
`opencode-plugin/`, the memory service in `internal/opencodehook/`, run by `mempro serve`, and the
turn phases in `internal/turn`. A statement the code does not yet meet says "not built". Facts
about the prototype, the throwaway implementation built to test this route, are marked "the
prototype". The prototype lives on branch `probe-path` and is not in the code these documents
describe: every path, recipe and executor this document names as the prototype's
(`internal/turn/probe_phases.go`, `internal/scenarios/opencode/`, the `phases` and `opencode` sim
executors, `sim-opencode`, `probe-smoke`, `probe-resume`) resolves there (probe results §§6–7).
```

**As it stands:**

```
It keeps only transport counters, none of them memory: the sequence number it stamps on each forwarded event, because RPCs can reach the service out of order (see "Ordering and correlation"), and a fail-open count the opencode-in-loop harness reads (`oc_*` hook fail-open counts).
```

**Becomes:**

```
It keeps only transport counters, none of them memory: the sequence number it stamps on each forwarded event, because RPCs can reach the service out of order (see "Ordering and correlation"), and a fail-open count, logged to opencode's log with each fail-open, that the opencode-in-loop harness is to read (`oc_*` hook fail-open counts; not built, ROADMAP B17).
```

