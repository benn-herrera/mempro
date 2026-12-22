# Plan: live-session stages beside the repository, a model-keyed recall cache, Qwen3-VL-Embedding-8B

Plan base: commit `8c10974`. Design: [ACTIVE_DESIGN.md](../ACTIVE_DESIGN.md), cited by entry; each
package implements the entries it links, and the entry is the requirement. Line numbers are at
`8c10974`; where an earlier package has edited a file, find the site by its quoted text.

Contents:

- [Kickoff decisions](kickoff-decisions.md)
- [Every package](every-package.md)
- [Sequence](sequence.md)
- [P1 Stages move to `../mempro-test/`](p1-stages-move-to-mempro-test.md)
- [P2 The recall cache records its embedding model and vector length](p2-the-recall-cache-records-its-embedding-model-and-vector-length.md)
- [P3 The query instruction lives in a data file; query-embed latency is readable from a stage](p3-the-query-instruction-lives-in-a-data-file-query-embed-latency-is-readable-from-a-stage.md)
- [P4 The embedding model becomes Qwen3-VL-Embedding-8B; the cosine bars are recalibrated](p4-the-embedding-model-becomes-qwen3-vl-embedding-8b-the-cosine-bars-are-recalibrated.md)
- [P5 The recall session passes on the new bars; query-embed latency is measured](p5-the-recall-session-passes-on-the-new-bars-query-embed-latency-is-measured.md)
- [P6 Post-plan review](p6-post-plan-review.md)
- [Post-plan burndown](post-plan-burndown/index.md)
  - [P7 Post-plan burndown: draft the items](post-plan-burndown/p7-post-plan-burndown-draft-the-items.md)
  - [P8 Stage teardown signals what it collected; staging refuses a root inside the repository](post-plan-burndown/p8-stage-teardown-signals-what-it-collected-staging-refuses-a-root-inside-the-repository.md)
  - [P9 The embedding query-instruction file is validated and read the same way in Go and Python](post-plan-burndown/p9-the-embedding-query-instruction-file-is-validated-and-read-the-same-way-in-go-and-python.md)
  - [P10 The cosine bars' comments state their rule, not their figures](post-plan-burndown/p10-the-cosine-bars-comments-state-their-rule-not-their-figures.md)
  - [P11 The recall cache refuses another model's manifest before Reconcile; its tests fail cleanly](post-plan-burndown/p11-the-recall-cache-refuses-another-model-s-manifest-before-reconcile-its-tests-fail-cleanly.md)
  - [P12 The live tests' HTTP embedder carries the query instruction itself](post-plan-burndown/p12-the-live-tests-http-embedder-carries-the-query-instruction-itself.md)
  - [P13 The query-embed latency verb classes by span and refuses an empty stage](post-plan-burndown/p13-the-query-embed-latency-verb-classes-by-span-and-refuses-an-empty-stage.md)
  - [P14 `stage_for` refuses a relative stage root](post-plan-burndown/p14-stage-for-refuses-a-relative-stage-root.md)
  - [P15 Live-run recipes pass the model, select only corpus tests, and require a chat model up front](post-plan-burndown/p15-live-run-recipes-pass-the-model-select-only-corpus-tests-and-require-a-chat-model-up-front.md)
  - [P16 README states staging's prerequisites and the live model settings; the plan lands](post-plan-burndown/p16-readme-states-staging-s-prerequisites-and-the-live-model-settings-the-plan-lands.md)
