## Languages

- **Go:** the memory service and the CLI (`cmd/`, `internal/`), and the package in
  `opencode-plugin/` that installs the plugin.
- **TypeScript:** the plugin, in `opencode-plugin/` and nowhere else.
- **Python, standard library only:** the auxiliary scripts under `tools/`, run through runner
  targets. No `pip`, no virtualenvs, no lockfiles, and no exception for one small dependency.
  Python 3.9 is the floor (macOS command-line tools). The shipped Go binary never depends on
  Python; Python may generate committed or derived fixtures.