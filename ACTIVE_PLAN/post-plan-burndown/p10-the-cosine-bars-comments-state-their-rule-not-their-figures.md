# P10 The cosine bars' comments state their rule, not their figures

- **Lifetime:** shipped. **Rating:** mechanical. **Agent:** `devpro:go-coder`. ROADMAP ticket
  "Recall's cosine bars are not per-model calibration data." stays.
- **Facts:**
  - `internal/recall/scoring/embedding.go:8`-`:13` (`DefaultCosineThreshold`) quotes
    `mean F1 0.729 at 0.65` and the path of `qwen3-vl-embedding-8b.metrics.json`.
  - `internal/recall/scoring/descend.go:52`-`:62` (`ClearlyRelated`) says
    `It takes the auto-fetch bar's value:`, then quotes figures and the metrics path.
  - `internal/turn/recall.go:42`-`:62`, `// The two bars are per TIER` up to
    `// Embedding and intra-thread share ONE bar`, quotes `re-measured 2026-08-05`, precision
    figures and the metrics path, and says `scoring.ClearlyRelated has the same value`.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-family-as-platform/isolating-the-model-family-surface.md:5`
    lists "recall scoring" as model-agnostic.
- **Scope:** the three comment blocks and the leaf; no constant's value changes.
- **Edits:**
  - `embedding.go`: the comment becomes:

    ```
    // DefaultCosineThreshold is the minimum cosine similarity for an
    // embedding-recall candidate to be surfaced (recall layer 2). It is
    // calibrated for one embedding model: the cutoff with the highest F1
    // averaged over synonym depths 1-4 in `just recall-corpus-test`'s sweep.
    ```
  - `descend.go`: from `It takes the auto-fetch bar's value:` to the metrics path becomes
    `It is calibrated for one embedding model by the auto-fetch bar's rule (recallAutoCosine in
    internal/turn), and set independently of that bar.`, wrapped as the block is.
  - `recall.go`: the span becomes:

    ```
    // The two bars are per TIER because the scales differ: layer 1 is a
    // Jaccard set overlap, layers 2/3 (embedding + intra-thread) are cosine
    // similarities. Both come from `just recall-corpus-test`'s sweep over
    // synonym depths 1-4:
    //
    //   - SYMBOLIC. An auto-accept needs the precision plateau, so the bar
    //     sits inside it, one step above the sweep's highest threshold rather
    //     than on it: an unasked promotion should not be calibrated at the
    //     edge of the measured range.
    //   - COSINE. The lowest cutoff whose precision is at least 0.95 at each
    //     synonym depth, for one embedding model. scoring.ClearlyRelated is
    //     deliberately not aliased to it: a within-thread relevance-net knob
    //     and the auto-fetch bar must be free to move apart.
    //
    ```
  - The leaf's paragraph becomes: "Keep the model-family surface narrow and isolated: the memory
    prompts (`internal/prompt`, `internal/curator`), output-stream interpretation and embedding
    model assumptions, among them recall's cosine bars, which are calibrated for one embedding
    model (`internal/recall/scoring`, `internal/turn`). Everything else (the memory store, port
    boundaries, the rest of recall scoring, dedup, automatic commits) is model-agnostic and survives
    a move to another storage backend cleanly."
- **Test entry:**
  **CODE:** comments and a leaf; behavior unchanged.
  **TEST:** none; no test is expected to break. No check is new, so no failure is observed first.
- **Done-line:** `just test` and `just docs-check-links` pass.

