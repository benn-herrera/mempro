# P28 Post-plan review

- **Lifetime:** persistent. **Rating:** expert.
- **Steps, before the reviewers start:**
  1. Run `just DURATION=28d sim` in the background. Keep its wall time, and copy the `verify_ms`
     histogram from `<run home>/<scenario>.metrics.json` before any other sim run overwrites it.
  2. Run `just DURATION=1d sim-fidelity`. A failure is a finding of this review.
  3. This package's commit body records P1's wall time (from P1's commit, with `git log`), step
     1's wall time, and the step 1 `verify_ms` histogram.
- **Scope:** the post-plan reviewers review the diff `e1d3b0c..HEAD`, given the project documents
  and the design:
  - `devpro:go-coder`: `cmd/`, `internal/`, `opencode-plugin/install.go`;
  - `devpro:python-coder`: `tools/test/*.py`;
  - `devpro:shell-dsl-coder`: `tools/test/stage-integration-test.sh` and the `justfile` changes;
  - `devpro:architect`: structure, and the project documents' claims about the code;
  - `devpro:tech-writer`: `README.md`;
  - `devpro:prompt-engineer`: the project documents and `ROADMAP.md`.

  Each reviewer writes a review in `.devpro-temp/`. The session merges them into
  `ACTIVE_PLAN_REVIEW.md`.
- **Done-line:** `ACTIVE_PLAN_REVIEW.md` exists, and `just docs-check-links` passes.

