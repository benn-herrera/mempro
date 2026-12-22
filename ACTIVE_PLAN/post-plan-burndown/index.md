# Post-plan burndown

The items B1–B21, B5a and B13a are drafted from `ACTIVE_PLAN_REVIEW.md` and cite its entry IDs (PR-nn);
its "Settled" section and each entry's "Settled" line are implemented as written and not reopened.
Facts in B1–B21 are at commit `2a64e0c`, whose code is `55c84bd`'s
(`git diff --stat 55c84bd..2a64e0c -- cmd internal opencode-plugin tools justfile` → no output);
B5a's are at `fb6a440`, B5's landing; B13a's at `3ac6549`.

Contents:

- [Every burndown item](every-burndown-item.md)
- [Sequence](sequence.md)
- [Vocabulary inventory](vocabulary-inventory.md)
- [Contradictions and "is not" questions, with proposed answers](contradictions-and-is-not-questions-with-proposed-answers.md)
- [Decisions for the user at approval](decisions-for-the-user-at-approval.md)
- [D1 Post-plan burndown: draft the items](d1-post-plan-burndown-draft-the-items.md)
- [B1 Vocabulary: one term per meaning across SPEC, ARCHITECTURE and ROADMAP](b1-vocabulary-one-term-per-meaning-across-spec-architecture-and-roadmap.md)
- [B2 SPEC contradictions and undefined terms](b2-spec-contradictions-and-undefined-terms.md)
- [B3 ARCHITECTURE, CONVENTIONS and ROADMAP against the repository](b3-architecture-conventions-and-roadmap-against-the-repository.md)
- [B4 SPEC states crash outcomes, not the mechanism that meets them](b4-spec-states-crash-outcomes-not-the-mechanism-that-meets-them.md)
- [B5 The memory service answers only its plugin](b5-the-memory-service-answers-only-its-plugin.md)
- [B5a The host-channel routes answer only the plugin](b5a-the-host-channel-routes-answer-only-the-plugin.md)
- [B6 One writer: a store lock for `serve` and the writing verbs; read verbs open read-only](b6-one-writer-a-store-lock-for-serve-and-the-writing-verbs-read-verbs-open-read-only.md)
- [B7 The day rollover runs at open; anchors and summaries are bounded where they are written](b7-the-day-rollover-runs-at-open-anchors-and-summaries-are-bounded-where-they-are-written.md)
- [B8 Life events come from committed store state, inside the seal](b8-life-events-come-from-committed-store-state-inside-the-seal.md)
- [B9 Thread ids are never reused](b9-thread-ids-are-never-reused.md)
- [B10 Directive files: no parameter read from them; seeded bodies hold only what the model acts on](b10-directive-files-no-parameter-read-from-them-seeded-bodies-hold-only-what-the-model-acts-on.md)
- [B11 No identity text in the composed request; the grader keys on the topic-tag directive](b11-no-identity-text-in-the-composed-request-the-grader-keys-on-the-topic-tag-directive.md)
- [B12 The embedding model reference is opaque to the memory service](b12-the-embedding-model-reference-is-opaque-to-the-memory-service.md)
- [B13 Go defects no other item fixes](b13-go-defects-no-other-item-fixes.md)
- [B13a Tests and wording the landed items left open](b13a-tests-and-wording-the-landed-items-left-open.md)
- [B14 Plugin defects and their tests](b14-plugin-defects-and-their-tests.md)
- [B15 Embedding flushes write a decision line](b15-embedding-flushes-write-a-decision-line.md)
- [B16 Python test tooling: the 3.12 floor, the grader's keys, and its defects](b16-python-test-tooling-the-3-12-floor-the-grader-s-keys-and-its-defects.md)
- [B17 Staging script and runner hazards](b17-staging-script-and-runner-hazards.md)
- [B18 The checkpoint gate runs every suite](b18-the-checkpoint-gate-runs-every-suite.md)
- [B19 README: what it promises matches SPEC and ARCHITECTURE](b19-readme-what-it-promises-matches-spec-and-architecture.md)
- [B20 The recall-session guide states what the grader and the staging check](b20-the-recall-session-guide-states-what-the-grader-and-the-staging-check.md)
- [B21 The store's engine and its one backend leave SPEC; the port boundary is checked](b21-the-store-s-engine-and-its-one-backend-leave-spec-the-port-boundary-is-checked.md)
