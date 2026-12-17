# [§3.4 Recall matching](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.4-recall-matching/index.md)

**As it stands:**

```
embedding call per turn. Intra-thread recall searches the engaged thread's own content that has
```

**Becomes:**

```
embedding call per recall query. Intra-thread recall searches the engaged thread's own content that has
```

**As it stands:**

```
With no embedding model configured, recall runs symbolic-only — never a
hard failure.
```

**Becomes:**

```
With no embedding model configured, recall runs symbolic-only — never a
hard failure. Likewise, a recall query whose embedding opencode cannot supply in time (no
embedding route, an unknown model, a failed or slow request; [§8.2.1](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.1-model-access-through-the-host.md)) runs
symbolic-only, and the miss is logged; failed document embedding is the accepted residual
([§3.4 Embedding index](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.4-recall-matching/embedding-index-granularity-maintenance-persistence.md)).
```
