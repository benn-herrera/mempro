# Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is in doubt, and run the smallest test that could fail
  (`just test-run <pkg> <regexp>`). The done-line battery runs once, at the package's end. (P9
  runs it twice, as its Scope states.) Measured costs:
  - `just build`: a few seconds.
  - `just test` (the checkpoint gate): about 35 s before P17. From P17 on, `internal/recall/measure`
    alone takes about 48 s, up from 16–21 s, because its ~530-turn seeds are written one turn at
    a time through `EngageThread`. Packages run in parallel, so the whole gate's time is not
    simply 35 s plus that difference.
  - `just DURATION=1d sim-fidelity`: about 65 s.
  - `just DURATION=1w sim-fidelity` and `just DURATION=28d sim`: no duration is recorded for
    either. Run each in the background, once per package that names it.
  - `just py-test`: about 6 s.
  - `just STORE_BACKEND=sqlite DURATION=1d sim-fidelity`: about 25 s.
  - `just docs-check-links`, `just roadmap-check`, `just devpro-check-roadmap` and the
    `devpro-check-design*` recipes: seconds each.

  The `just test` and 1d `sim-fidelity` costs were measured for the plan that landed at
  `253f927`. The `just py-test` and SQLite 1d `sim-fidelity` costs were measured by the session at
  P29, at `f52f978`.
- No package edits `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` or `ACTIVE_DESIGN/`.
- Use the runner targets. The reference search is `git grep -l '<name>' -- '*.go'`
  ([Plan & Execute Process](../PROJECT_DOCS/CONVENTIONS/plan-execute-process/index.md)).
- A test that fails on behavior its package does not say it changes is reported as a finding.
  It is never edited to pass.
- Every clock read goes through `internal/clock`. Run stores under `test/rundata/` are emptied,
  never replaced ([Two gates](../PROJECT_DOCS/CONVENTIONS/build-test/two-gates-do-not-conflate-them.md)).
- `memopstest` imports `internal/memops/backend`, and `backend` imports the adapters. So an
  adapter's tests that use `memopstest` go in an external test package (`package fileadapter_test`,
  `package sqliteadapter_test`).
- Pre-release (`git tag` → no output): replace mechanisms outright, with no shim, flag or dual
  path.
- The closing commit carries a body. The body ends with the devpro attribution line and has no
  `Co-Authored-By`.

