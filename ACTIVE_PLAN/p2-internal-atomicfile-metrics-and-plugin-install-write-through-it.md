# P2 `internal/atomicfile`; metrics and plugin install write through it

- **Lifetime:** shipped. **Rating:** mechanical.
- **Design:** the [Module map](../ACTIVE_DESIGN/code-delta/module-map.md) code entry ("`atomicfile`
  is write-temp-fsync-rename with no crash points"), and "Bypasses routed" in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Incumbent:** `store.WriteFileAtomic` (`internal/store/atomic.go:57`). It registers crash
  points and uses the `tmp-` naming that recovery's debris sweep depends on, so it stays for the
  git backend.
- **Scope:** new `internal/atomicfile`. `internal/metrics/metrics.go:140` and
  `opencode-plugin/install.go:25` call it, and drop the `store` import.
- **Check:** `git grep -l '"mempro/internal/store"' -- internal/metrics opencode-plugin` → empty.
- **Done-line:** `just build`, `just test` pass.

