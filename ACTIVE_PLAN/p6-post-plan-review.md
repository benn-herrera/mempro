# P6 Post-plan review

- **Lifetime:** persistent. **Rating:** expert.
- **User direction:** no `sim-fidelity` run. A finding about topic tagging, thread lifecycle or
  thread switching, or how the model makes memory choices, is out of scope: ROADMAP A13 replaces
  that system. The review document lists such findings under their own heading and drafts no item
  from them.
- **Scope:** the post-plan reviewers review the diff `c43caa0..HEAD` (`c43caa0` is the ROADMAP
  commit just before this plan's commits), given the project documents
  and the design, not this plan:
  - `devpro:go-coder`: `internal/`;
  - `devpro:python-coder`: `tools/test/*.py`;
  - `devpro:shell-dsl-coder`: `justfile` and `tools/test/stage-integration-test.sh`;
  - `devpro:architect`: structure, and the project documents' claims about the code;
  - `devpro:tech-writer`: `README.md`;
  - `devpro:prompt-engineer`: `AGENTS.md`, `tools/test/recall-session.md`,
    `internal/prompt/embedding-query-instructions.json`, the project documents and `ROADMAP.md`.

  Each reviewer writes its review to `.devpro-temp/post-plan-review-<seat>.md`. The session merges them into
  `ACTIVE_PLAN_REVIEW.md`.
- **Done-line:** `ACTIVE_PLAN_REVIEW.md` exists, and `just docs-check-links` passes.

