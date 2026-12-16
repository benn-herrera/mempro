### Two gates — do not conflate them

- edit gate: `just build` plus `just test-run <pkg> <regexp>` for only the touched tests
- checkpoint gate: `just test` (`fmt-check` and `go vet` across the Go packages; `go test` across
  every Go package except `internal/scenarios/sim`, whose runs "Sim harness gates" states)

Go's test cache scopes `just test`, so a package reruns only when its sources, dependencies, the
files its tests read, the env vars they read or the test flags change. The cache keys what tests
read by stat info (size, mode, mtime), not content, and covers every directory a test stats, opens
or path-resolves. So a generator that rewrites a file tests read leaves identical content
untouched; a test never creates or removes entries in a directory another package's tests read
(run memory stores under `test/rundata/` are emptied, never replaced); and a miss is diagnosed with
`just test-cache-why <pkg>`, which names the changed input. Probe plans gate as "Probe work" states.
