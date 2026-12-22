# P4 The embedding model becomes Qwen3-VL-Embedding-8B; the cosine bars are recalibrated

- **Lifetime:** shipped. **Rating:** expert (measurement, stop rules, constants set from it).
  **Agent:** `devpro:go-coder`.
- **Implements:** [Code delta: Recall candidates](../ACTIVE_DESIGN.md#recall-candidates), all but its
  recall-session and `sim-fidelity` items (P5, P6). Test entry: its `**TEST:**` part.
- **Facts:**
  - The model names: `justfile:448` `LIVE_EMBEDDING_MODEL := env("MEMPRO_LIVE_EMBEDDING_MODEL", "Qwen3-Embedding-8B")`;
    `tools/test/embed_corpus.py:46` `DEFAULT_MODEL = "Qwen3-Embedding-8B"`; docstrings
    `embed_corpus.py:12`, `internal/scenarios/sim/sim_embed_test.go:12`.
  - The sweep: `internal/scenarios/recall_embed_corpus_test.go:35`
    `var embedThresholds = []float64{0.45, 0.50, 0.55, 0.60, 0.65}`; `justfile:181`
    `MEMPRO_CORPUS_TESTS=1 go test -run Corpus ./internal/scenarios/... --count=1`; the metrics file
    is written at `recall_embed_corpus_test.go:158` through `measurementBlobPath`.
  - The bars: `internal/recall/scoring/embedding.go:14` `const DefaultCosineThreshold = 0.55`;
    `internal/recall/scoring/descend.go:66` `ClearlyRelated = 0.75`;
    `internal/turn/recall.go:78` `recallAutoCosine = 0.75`.
  - The constants' comments, which state the old measurement and are rewritten: `embedding.go:8`-`:13`;
    `descend.go:52`-`:65`; `internal/turn/recall.go:38`-`:71` (the calibration block above the
    `const (` that holds `recallAutoCosine`).
  - SPEC states the auto-fetch bar, the floor nowhere:
    `git grep -n '0\.55\|0\.75' -- PROJECT_DOCS README.md` →
    `SPEC/2-data-model/2.6-directive-file-format-directives-md/2.6.1-recognized-parameters.md:14`,
    `SPEC/3-core-algorithms/3.4-recall-matching/recall-candidates.md:9`.
  - The values in the code and tests this package edits:
    `git grep -n -E '0\.55|0\.75' -- internal/recall/scoring/embedding.go internal/recall/scoring/descend.go internal/turn/recall.go internal/recall/scoring/descend_test.go internal/recall/scoring/scanchunks_test.go internal/recall/measure/exhaustive_internal_test.go`
    → `exhaustive_internal_test.go:24`, `:181`; `descend.go:55`, `:57`, `:60`, `:61`, `:66`;
    `descend_test.go:466`, `:471`; `embedding.go:11`, `:14`; `scanchunks_test.go:32`;
    `recall.go:55`, `:58`, `:78`.
  - Literal band magnitudes in tests: `internal/recall/scoring/scanchunks_test.go:32`
    `const off = 1.2`; `descend_test.go:466`-`:471`; `internal/recall/measure/exhaustive_internal_test.go:24`
    names 0.75.
- **Scope** (all `devpro:go-coder`'s, the two one-line default changes and their docstrings
  included): `justfile` (`LIVE_EMBEDDING_MODEL`, `recall-corpus-test`); `tools/test/embed_corpus.py`
  (`DEFAULT_MODEL`, docstring); `internal/scenarios/sim/sim_embed_test.go` (docstring);
  `internal/scenarios/recall_embed_corpus_test.go` (`embedThresholds`); the three constants and
  their comments; `internal/recall/scoring/descend_test.go`, `scanchunks_test.go`,
  `internal/recall/measure/exhaustive_internal_test.go`; new
  `internal/scenarios/testdata/recall_calibration/qwen3-vl-embedding-8b.metrics.json`.
- **Steps:**
  1. **Host check, first.** Two runs:
     - imp.local:
       `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B MEMPRO_LIVE_EMBEDDING_MODEL=Qwen3-VL-Embedding-8B just stage-integration-test embed-host-check`,
       into `.devpro-temp/embed-switch-host-check-imp.log`;
     - reaper.local: the same with `MEMPRO_LIVE_EMBEDDING_PROVIDER=reaper
       MEMPRO_LIVE_EMBEDDING_URL=http://reaper.local:4000/v1` added, into
       `.devpro-temp/embed-switch-host-check-reaper.log`.

     **Stop** if a run's log lacks the line
     `endpoint <url> reachable; lists Qwen3-VL-Embedding-8B` for its embedding URL; the report
     quotes the failing preflight line. Where the line is present, a later failure of the staging
     run is reported, not a stop.
  2. Switch the two defaults and the docstrings; widen `embedThresholds` and the recipe's `-run`
     as the entry directs.
  3. Run `just recall-embed-data`, then `just recall-corpus-test`. Apply the entry's three rules
     to the matrix. **Stop**, before any constant changes, where no cutoff meets the precision
     rule, where the auto-fetch bar is not above the floor, or where the auto-fetch bar is other
     than 0.75. The report gives the matrix and the measured values.
  4. Keep the evidence as the entry directs (commit the metrics file; copy `embeddings.json` to
     `.devpro-temp/calibration/qwen3-vl-embedding-8b/`). Set the three constants and their
     comments. Change `descend_test.go`, `scanchunks_test.go` and
     `exhaustive_internal_test.go` as the entry directs.
- **Failure before the change completes:** P4 adds no test; its new checks are the measurement and
  the existing live suites.
- **Done-line:** `just test` passes; then `just recall-returns-evicted-thread`,
  `just integration-test` and `just sim-completeness-rung`, each into its log. A non-zero exit from
  any is a stop.

