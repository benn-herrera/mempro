#### Recall candidates

Recall runs at every composition of a request within a turn ([§3.1](../3.1-working-set-composition/index.md)), and again at turn
close. Each time, the merged candidates are logged per signal (`spine.match-fire` /
`spine.embed-match-fire` / `spine.intra-match-fire`), and the top 3 are taken forward. Each is
judged by its score against its OWN signal's threshold:

- **Auto-fetch band** — score ≥ `recall.symbolic-auto-threshold` (0.65) for a symbolic-scored
  candidate, or ≥ `recall.cosine-auto-threshold` (0.75) for an embedding-scored
  one ([§2.6.1](../../2-data-model/2.6-directive-file-format-directives-md/2.6.1-recognized-parameters.md)).
  The thread is fetched automatically through the fetch path every fetch into the active set ([§3.1](../3.1-working-set-composition/index.md)) takes, logged
  `recall.accept` ([§2.8](../../2-data-model/2.8-log-event-format-logs-yyyy-mm-dd-log/index.md)), and its
  `recall_fires` ([§2.2](../../2-data-model/2.2-thread-registry-record-schema-spine-jsonl/index.md)) is
  incremented.
- **Below the auto-fetch bar** — nothing beyond the match-fire record. Nothing about the candidate
  reaches the model.

A non-intra candidate already resident in the active set is skipped: it is already in context. An
intra-thread match is not fetched (in-context exclusion, below).

At a composition, the query is the turn's content so far: the prompt, and the newest model text
and tool results the request carries. A candidate fetched there takes that same fetch path before
the request is composed, so recalled content reaches the model in that request. The fetch engages
nothing: engagement and the active-set order
of engaged threads still update at turn close ([§3.0.4](../3.0-all-content-enters-through-one-pipeline-deltas/3.0.4-turn-boundaries-and-per-turn-engagement-coalescing.md)), and a turn that is
retracted leaves its fetches undone ([§4.3.3](../../4-user-surface/4.3.3-interrupted-turns/index.md)). Intra-thread matching runs at turn close
only, where the turn's owner thread is known.
