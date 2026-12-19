# P5 `internal/memops/backend`: setting names, home resolution, opening the git backend

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** [§8.2.2](../ACTIVE_DESIGN/code-delta/8-2-2-mempro-settings-config-mempro-config-toml.md)
  (constants, detection, refusals), and the `internal/memops/backend` item of the
  [Module map](../ACTIVE_DESIGN/code-delta/module-map.md) code entry.
- **Facts:**
  - Home resolution today is `store.ResolvePaths` (`internal/store/paths.go:94`) and
    `store.PathsForHome` (`:48`). The non-test callers are `cmd/main.go:45,47` and
    `internal/scenarios/harness_setup.go:37`.
  - `fileadapter.NewFileAdapter(paths store.MemproPaths)` is at
    `internal/memops/fileadapter/fileadapter.go:151`.
- **Scope:** new `internal/memops/backend`.
  - Named constants: the `[store]` table, the `backend` key, and the backend name `git`, which
    is the default.
  - Home resolution: `--home`, then `MEMPRO_HOME`, then `~/.mempro`, moved out of
    `store.ResolvePaths`.
  - Detection: `.git/` or `spine.jsonl` means git; a directory holding neither takes the
    setting.
  - Refusals: a detected backend that differs from the setting refuses, naming both. A setting
    value that is no backend's name refuses, naming the value.
  - `backend.Open` opens the git adapter.
  - `fileadapter` gains a constructor that takes the store directory. `store.MemproPaths` is
    unreachable from outside the adapter once P19 moves `store`.
  - `store.ResolvePaths` is deleted once nothing calls it, which is P6.
- **Not here:** the `sqlite` name, the `mempro.db` marker and the mixed-marker refusal land in
  P21. A name with no adapter to open does not land.
- **Done-line:** `just build`, `just test` pass.

