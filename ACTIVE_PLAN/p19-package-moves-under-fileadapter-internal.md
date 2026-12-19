# P19 Package moves under `fileadapter/internal/`

- **Lifetime:** shipped. **Rating:** expert. The path-taking wrappers that go to `derived` and
  `structcheck` take the names P11 leaves, so the plan cannot enumerate them.
- **Precondition:** P2–P18 landed. This command returns nothing, and a hit is a finding:
  `git grep -l -E '"mempro/internal/(store|recovery|autogit)"' -- '*.go' | grep -v -E '^internal/(store|recovery|autogit|index|verify|memops/fileadapter|opstate)/'`.
- **Design:** the [Module map](../ACTIVE_DESIGN/code-delta/module-map.md) code entry. Its TEST is
  none.
- **Scope:**
  - `git mv` these into `internal/memops/fileadapter/internal/`:
    - `internal/store`, `internal/autogit` and `internal/recovery`;
    - `index`'s derived-file read and write, as `derived`;
    - `verify`'s file-structure checks and path-taking `Verify`, as `structcheck`.
  - Update the imports. The `index` and `verify` tests that read files move with their code.
  - Point these at the new paths:
    - `justfile:278` and `:410` (F8);
    - the `ROADMAP.md` lines F7 quotes;
    - code comments that name the old paths.
- **Check:** `git grep -n -E '(^|[^/])internal/(store|autogit|recovery)\b' -- '*.go' justfile ROADMAP.md`
  → empty.
- **Done-line:** `just build`, `just test`, `just roadmap-check`, `just devpro-check-roadmap`
  pass.

