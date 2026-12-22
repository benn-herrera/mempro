## Languages

- **Go:** the memory service and the CLI (`cmd/`, `internal/`), and the package in
  `opencode-plugin/` that installs the plugin.
- **TypeScript:** the plugin, in `opencode-plugin/` and nowhere else.
- **Python, standard library only:** the auxiliary scripts under `tools/`, run through runner
  targets or through shell functions those targets generate (the capture relay starts from a
  stage's `env.sh`). No `pip`, no virtualenvs, no lockfiles, and no exception for one small
  dependency. Python 3.12 is the floor: annotations use built-in generics and `X | None`, with no
  `from __future__ import annotations`, and every text file opens with `encoding="utf-8"`. The
  shipped Go binary never depends on Python; Python may generate committed or derived fixtures.