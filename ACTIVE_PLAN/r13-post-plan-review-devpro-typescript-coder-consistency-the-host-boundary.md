# R13 Post-plan review: `devpro:typescript-coder` consistency — the host boundary

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:typescript-coder`.
- **Question:** the host boundary as THESIS's plugin row and SPEC §1.9
  (`PROJECT_DOCS/SPEC/1-operating-model/1.9-the-host-boundary.md`) state it, against the host side —
  the plugin and the Go code that installs it — and the service and command-line code. A finding is
  plugin code doing more than adapting opencode's hooks and applying the service's answers, or
  opencode-specific behavior on the service side or in a `mempro` command: something the plugin
  sends in opencode's terms rather than SPEC's, traced into the code that receives it, or service or
  command code that depends on opencode where no plugin call leads.
- **Subject and change record:** THESIS and SPEC against `opencode-plugin/` (TypeScript, its tests,
  `testdata/` and the Go installer `opencode-plugin/*.go`), `cmd/`, and `internal/` as far as the
  starting points lead; the THESIS and SPEC change records,
  `git diff 4c588aa^..55c84bd -- opencode-plugin cmd`, and
  `git diff 4c588aa^..55c84bd -- internal/memservice` as the starting change record for the trace.
  A second starting point: `git grep -n -i opencode -- cmd internal ':!*_test.go'` → 10 lines, in
  `cmd/init.go` and `cmd/serve.go`.
- **Output:** `.devpro-temp/periodic-review/R13-typescript-coder-host-boundary.md`.

