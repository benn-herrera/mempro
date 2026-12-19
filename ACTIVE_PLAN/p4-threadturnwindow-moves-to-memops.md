# P4 `ThreadTurnWindow` moves to `memops`

- **Lifetime:** shipped. **Rating:** mechanical.
- **Design:** "Port surface" and "Bypasses routed" in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:** `git grep -l 'store\.ThreadTurnWindow' -- '*.go'` → 10 files:
  - `internal/turn/engage.go`;
  - in `internal/scenarios/sim/`: `intra.go`, `sim_b1x4_test.go`, `sim_rung_test.go`,
    `sim_test.go`, `slowembed_test.go`;
  - `internal/memops/fileadapter/fileadapter_barrier_test.go`;
  - in `internal/recall/measure/`: `deadzone_inflight_internal_test.go`,
    `debt_window_internal_test.go`, `ranking_internal_test.go`.

  Uses inside `internal/store` are unqualified; re-run `git grep -n 'ThreadTurnWindow' -- internal/store`.
- **Scope:** define the constant once, in `memops`. Every reference becomes
  `memops.ThreadTurnWindow`. Drop any `store` import this leaves unused.
- **Done-line:** `just build`, `just test` pass.

