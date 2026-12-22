# B18 The checkpoint gate runs every suite

- **Fixes:** PR-20, PR-53 (the interpreter), PR-48.
- **Agent:** `devpro:shell-dsl-coder`. **Lifetime:** persistent. **Rating:** mechanical.
- **Scope:** `justfile` (`test`, `py-test`, the `add-dependency` comment at `justfile:109`);
  CONVENTIONS `build-test/two-gates-do-not-conflate-them.md`; `README.md` (the `just test` lines).
- **Work.** `test` depends on `plugin-test` and `py-test`; `test-nocache` is unchanged. `py-test`
  stops, naming the version found, under an interpreter below 3.12. CONVENTIONS "Two gates" and the
  README say the checkpoint gate runs the Go, plugin and Python suites. The `justfile:109` comment
  names the `devpro:go-coder` definition's vetting checklist and CONVENTIONS "Dependencies". The
  commit body records, for `modernc.org/sqlite` v1.64.0 as pinned in `6b5d6f7`, its release date, its
  pkg.go.dev "Imported by" count and its deprecation status, each read from the registry (no
  concurrent calls; 3 seconds between calls to one host).
- **Facts.** `sed -n 207,219p justfile` → `_test-body` runs Go only. `sed -n 697,699p justfile` →
  `py-test python="python3"`. `git grep -n 'checkpoint gate' -- README.md` → `:304`, `:343`.
- **Check:** `just py-test python=/usr/bin/python3` (`/usr/bin/python3 --version` → 3.9.6) runs the
  suite before the check lands and stops naming 3.9.6 after it.
- **Done-line:** `just test` passes and its output shows the plugin and Python suites ran.

