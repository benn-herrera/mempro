# B19 README: what it promises matches SPEC and ARCHITECTURE

- **Fixes:** PR-40, PR-56 (R3-W1, R4-F2, R3-W2, R3-N2), PR-55 (R12-W6).
- **Agent:** `devpro:tech-writer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** `README.md`.
- **Work.** PR-40: the README states what a service restart loses — the in-run history and the turn
  counter — in place of "loses the current thread", matching ARCHITECTURE "Start order and resume",
  where only the working set reloads. Acknowledgments carry each package's use and list
  `honnef.co/go/tools` and `effect`. Requirements names opencode v2.6.6 and a development-only line
  for `curl`, GNU `timeout`, `tmux`, `bun` and `shellcheck`, each with the recipe needing it. "Gates"
  cites CONVENTIONS "Sim harness gates" and keeps its probe-plan exception.
- **Facts.** `sed -n 234p README.md` → "A service restart loses the current thread.".
  `git grep -n 'honnef\|effect' -- README.md` → absent from Acknowledgments.
- **Done-line:** `just docs-check-links` passes.

