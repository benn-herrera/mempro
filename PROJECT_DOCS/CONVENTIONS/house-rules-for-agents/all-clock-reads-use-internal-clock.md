### All clock reads use `internal/clock`

Direct reads of the `time` package clock (`time.Now`, `time.Since`, `time.Until`) are forbidden
outside `internal/clock`, tests included; `just test` fails on one. Use `clock.Timeline()` for
simulated-world timestamps and `clock.Profiling()` / `clock.Since()` for real-time and latency
measurement.
