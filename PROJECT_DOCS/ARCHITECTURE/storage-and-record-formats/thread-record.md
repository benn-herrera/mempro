### Thread record

- **Thread metadata** — authoritative for the thread's fields except `anchors`, a stored
  projection: `id`, `project`, `anchors`, `summary`, `state`, `description`, `created`,
  `last_engaged`, `state_changed`, `turn_count`, `recall_fires`, `last_engaged_turn` and
  `history_symbols` (below). Rewritten in full on every engagement.
- **Excerpts** — one terse excerpt per owner turn, keyed by the thread's turn number. Appending a
  turn adds one excerpt.
- **Tracked-file store** — the tracked-file index and content (SPEC §3.9); see "Tracked-file
  store".

An excerpt (turn 24):

```markdown
## Turn 24 · 2026-05-08T03:12:00-07:00 · [trefoil, unknot, body-topology]

[file read #1a2b3c4d5e6f] src/a.go
[file write #9f8e7d6c5b4a] src/a.go
[file commit @abc1234] src/a.go

**user:** [terse prompt excerpt]

**agent:** [terse response excerpt, topic tag stripped]
```

- **Recent-excerpt window vs retention.** The working-set assembler reads at most 512 (default;
  calibratable) of a thread's most recent excerpts, the recent-excerpt window, sized so that at
  `b-top-k = 3` (SPEC §2.6.1 `layer.b-top-k`) each thread's window stays within `LayerB`/3 bytes (`LayerB` is the
  active-threads slot's budget); the body is read newest-first up to a byte budget, then joined
  oldest to newest. Excerpts are retained past the window, remain recall-indexed, and are the
  durable source the fine-level index embeds for intra-thread recall. An excerpt is
  decision-class content; raw task-class output (SPEC §3.0.1, §3.10.1) is never written as one (SPEC §3.10.6). Durable
  turn content lives only in excerpts, never the event log. Retention trimming is the deferred
  keep/toss stage (SPEC §3.10.8); all excerpts are kept.
- **Tracked-file store.** Standard pattern: THESIS "The building blocks", row "Content dedup". One
  index and its content per thread, written at turn close for the owner's file events and pruned
  by the day rollover's tracked-file retention (`dedup.Retain`). It never enters permanent history
  (SPEC §3.9.1).
  - *Index entry.* One per path (`memops.TrackedFileEntry`): the path as the event gave it, the
    content id of the current bytes (a git blob id, `dedup.ContentID`), their size in bytes, the
    owner excerpt number and timestamp of the latest read or write, and the last
    `dedup.live-diff-window` id transitions, oldest first, each saying whether its diff was kept
    and the diff's length (0 when not kept).
  - *Content.* The current bytes, keyed by content id, and each kept forward unified diff, keyed
    by its from and to ids.
  - *Write order.* A turn's content, diffs and index entries land in its one transaction, so the
    index never names absent content; the turn path never deletes.
  - *Retention.* The day rollover keeps entries with `turn > TurnCount − ThreadTurnWindow` and the
    content and kept diffs they name, and deletes the rest. The store per thread is bounded by the
    paths touched within the recent-excerpt window × (current size + the diff window).
  - *Identifier lines.* Each file event of a turn is one line in the owner's excerpt,
    between the header and `**user:**`. Composition never parses them; which positions
    expand comes from the index.
- **`description` vs `summary`.** `description` is a whitespace-collapsed copy of the spawning
  prompt, truncated to 120 bytes (`descriptionFromNewThread`), set deterministically (no model
  paraphrase). `summary` is the summarizer's closing summary, in the thread metadata and the thread
  registry record, never in an excerpt; before closing it is the provisional summary set at creation.
- **No parent thread.** No parent-thread field exists or is synthesized (the flat model, SPEC §3.2).
  Origin provenance is per symbol (`derived_from`); no thread-level provenance field exists.

```typescript
interface HistorySymbol {
  raw: string;                      // surface form as encountered
  normalized: string;               // normalized form (see "Symbol normalization")
  first_seen_turn: number;
  count: number;                    // total emissions across all turns
  source: SymbolSource;
  lifecycle?: SymbolLifecycle;      // authoritative supersession state; omitted ≡ "active"
  ever_central?: boolean;           // latched true on first entry to the projection; never cleared
  last_active_turn?: number;        // last turn in the active projection; omitted/0 ≡ never-active
  derived_from?: string[];          // origin thread ids ("Symbol source"); omitted/empty ≡ organic
}
type SymbolSource = "deterministic" | "model" | "user" | "curator";
type SymbolLifecycle = "active" | "superseded";  // "trimmed" is the absence of the entry
```

A record decoding without the lifecycle fields is well-formed (the zero values above);
`mempro index rebuild` regenerates the symbol index from them; the anchor projection is recomputed at the thread's next owner turn.

`history_symbols` is capped at `history.cap-per-thread` (default 40) over active and superseded
entries together. Over the cap, trimming operates on the **trimmable** partition only: a symbol is
trimmable iff it is not `ever_central` and not a high-specificity identifier (URL, file path, git
SHA). Within it, lowest `count` goes first, ties broken by lowest `first_seen_turn`. If the
protected set alone exceeds the cap, the lowest-`count` `superseded` entries go first.
