# [§8.2.1 Model access through the host](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.1-model-access-through-the-host.md)

**As it stands:**

```
**Open:** A12a — how embeddings are requested through opencode.
```

**Becomes:**

```
Under an opencode that offers plugins no embedding route, embedding recall is unavailable and
recall runs symbolic-only ([§3.4](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.4-recall-matching/index.md)).

Not built (ROADMAP B16): requesting the summarizer's draft, the clusterer's grouping and model
judgment on recall candidates from opencode. Until it is, the memory service drafts no closing
summary, so no thread closes under it ([§3.5](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.5-closing-a-thread/index.md)); threads stay in the active and dormant sets and in
recall.
```
