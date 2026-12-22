# Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is genuinely in doubt, the smallest that could fail
  (`just test-run <pkg> <regexp>`; for Python, `just py-test`). The done-line runs once, at the
  package's end. Costs: `just test` about 74 s and `just DURATION=1d sim-fidelity` about 22 s (the
  plan at `7b524a0^` measured both); `just py-test`, `just lint-shell`, `just docs-check-links`
  and `just roadmap-check` seconds each. The live runs are unmeasured and take minutes; the recall
  session takes tens of minutes.
- Use the runner targets; never invoke the Go toolchain, `python3 -m unittest` or `shellcheck`
  directly.
- A delta entry is applied to its target verbatim. The entries' relative links are already written
  relative to their targets, so applying them verbatim keeps them resolving.
- A test failing on behaviour its package does not state it changes is reported as a finding,
  never edited to pass.
- Shell utilities run through `command`. Scratch goes in `.devpro-temp/`, the stages in
  `../mempro-test/`. No git command that rewrites the working tree. Files change only through the
  edit and write tools. Never read `~/.api_keys/*`. Ignore `.opencode/`. Write no memory store.
- A package whose scope includes `ROADMAP.md` or `README.md` starts that edit only once
  `git diff --quiet -- <that file>` exits 0.
- **Commits.** A dispatched agent does not commit and does not edit `ACTIVE_PLAN.md` or
  `ACTIVE_PLAN_STATUS.md`. Its report lists every path it changed, the output of its done-line run
  and the failure each new check gave before the change completed. After acceptance the session
  makes the package's one closing commit, with a body, ending with the attribution paragraph the
  development skill's *Commits and pull requests* gives. A ROADMAP ticket a package retires is
  removed — heading and text — by the session in that commit, then `just roadmap-check` runs.

