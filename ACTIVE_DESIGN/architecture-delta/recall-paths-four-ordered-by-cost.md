# [Recall paths (four, ordered by cost)](../../PROJECT_DOCS/ARCHITECTURE/mechanisms/recall-paths-four-ordered-by-cost/index.md)

**As it stands:**

```
a candidate in the auto-fetch band is fetched automatically through `acceptRecallCandidate` (SPEC §3.4).
```

**Becomes:**

```
a candidate in the auto-fetch band is fetched automatically through `acceptRecallCandidate` (SPEC §3.4), at every request composition (`turn.ComposeRequest`) and again at turn close (`turn.CloseTurn`). At a composition the query symbols are the turn's coalesced and staged symbols plus those extracted, for the query only, from the newest model text and tool results the request carries, and the query text is the prompt with that newest content; the turn's engaged threads are not yet known, so the exclusion set is the active set. An accepted thread goes through `fetchThroughChain` (a `thread.fetched` delta, then `promoteToLayerB`) before the working set is composed, so it is in that same request; its `recall_fires` increment is held and lands at turn close with the turn's other authoritative writes, so an aborted turn leaves none, and the pre-turn snapshot undoes its active-set change.
```

**As it stands:**

```
   Intra-thread matches are logged (`spine.intra-match-fire`) and not fetched: nothing yet
```

**Becomes:**

```
   Intra-thread recall runs at turn close only (SPEC §3.4, recall candidates). Intra-thread matches are logged (`spine.intra-match-fire`) and not fetched: nothing yet
```

