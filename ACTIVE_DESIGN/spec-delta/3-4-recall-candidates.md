# [§3.4 Recall candidates](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.4-recall-matching/recall-candidates.md)

**As it stands:**

```
At turn close the merged candidates are logged per signal (`spine.match-fire` /
```

**Becomes:**

```
Recall runs at every composition of a request within a turn ([§3.1](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.1-working-set-composition/index.md)), and again at turn
close. Each time, the merged candidates are logged per signal (`spine.match-fire` /
```

**As it stands:**

```
intra-thread match is not fetched (in-context exclusion, below).
```

**Becomes:**

```
intra-thread match is not fetched (in-context exclusion, below).

At a composition, the query is the turn's content so far: the prompt, and the newest model text
and tool results the request carries. A candidate fetched there takes that same fetch path before
the request is composed, so recalled content reaches the model in that request. The fetch engages
nothing: engagement and the active-set order
of engaged threads still update at turn close ([§3.0.4](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.0-all-content-enters-through-one-pipeline-deltas/3.0.4-turn-boundaries-and-per-turn-engagement-coalescing.md)), and a turn that is
retracted leaves its fetches undone ([§4.3.3](../../PROJECT_DOCS/SPEC/4-user-surface/4.3.3-interrupted-turns/index.md)). Intra-thread matching runs at turn close
only, where the turn's owner thread is known.
```

