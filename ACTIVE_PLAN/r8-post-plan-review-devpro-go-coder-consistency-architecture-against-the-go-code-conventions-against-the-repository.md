# R8 Post-plan review: `devpro:go-coder` consistency — ARCHITECTURE against the Go code; CONVENTIONS against the repository

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:go-coder`.
- **Question:** for each ARCHITECTURE claim about the code other than the TypeScript plugin (R9's),
  what the code does instead, with file:line; for each CONVENTIONS rule, whether the repository
  behaves as it states (its recipes, its tests, its layout).
- **Subject and change record:** ARCHITECTURE and CONVENTIONS against `cmd/`, `internal/`,
  `opencode-plugin/*.go`, `tools/test/`, `justfile`; their document change records and
  `git diff 4c588aa^..55c84bd -- cmd internal 'opencode-plugin/*.go' tools justfile`. This includes
  the Python language line in `PROJECT_DOCS/ARCHITECTURE/languages.md`, checked by the imports under
  `tools/test/`.
- **Output:** `.devpro-temp/periodic-review/R8-go-coder-architecture-conventions.md`.

