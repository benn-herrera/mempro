# [Thread record](../../PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/thread-directory-threads-thr-id.md)

**As it stands:**

````markdown
### Thread directory (`threads/thr_<id>/`)

- **`thread.md`** — YAML frontmatter (authoritative for metadata except `anchors`, a stored projection) and a single `# <title>` line; no
  accumulating body, rewritten in full on every engagement.
- **`turns/`** — the loose tier of excerpt storage: one terse excerpt file per owner turn, named by
  the thread's turn number zero-padded to 7 digits (`turns/0000024.md`). Appending a turn writes
  one small loose file; the turn path never writes the excerpt bundle.
- **`folio.jsonl`** — the bundled tier of excerpt storage, the excerpt bundle: the thread's bundled
  excerpts, one JSONL line each (see "Excerpt storage tiers"). Absent when nothing is bundled.
- **`files.jsonl`, `files/`** — the tracked-file store (SPEC §3.9); see "Tracked-file store".

```markdown
---
id: thr_88
project: prj_3                       # internal handle; the display name is in meta.json
state: wip
created: 2026-05-06T14:23:00-07:00
last_engaged: 2026-05-08T03:12:00-07:00
state_changed: 2026-05-07T19:42:00-07:00
turn_count: 24
recall_fires: 3
description: how does the trefoil's body topology constrain electron shape?
anchors:
  - trefoil
  - unknot
history_symbols:
  - {raw: "trefoil", normalized: "trefoil", first_seen_turn: 142, count: 17, source: deterministic}
  - {raw: "(3,2)-torus knot", normalized: "32-torus-knot", first_seen_turn: 145, count: 4,
     source: model}
---

# Body topology — trefoil vs unknot
```

A turn-excerpt file (`turns/0000024.md`):
````

**Becomes:**

````markdown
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
````

**As it stands:**

```markdown
- **Excerpt storage tiers.** A thread's excerpts are split between loose files (`turns/`, the loose
  tier) and its excerpt bundle (`folio.jsonl`, the bundled tier) so the number of files git tracks in
  the store does not grow with thread length. Excerpts change tier only in the day
  rollover's excerpt-storage step, which settles each thread's excerpts
  (`store.SettleExcerptTiers`, see "Crash recovery and the turn and history repositories").
  - *Bundle format.* JSONL, one line per bundled excerpt, keys in the order
    `{"name":"0000024.md","content":"<the file's exact bytes>"}`, sorted ascending by (turn number,
    name) with no repeated name, written and read through the generic `store.WriteJSONL` /
    `store.ReadJSONL` (atomic write). Like every JSONL file in the store directory, bundle lines keep `encoding/json`'s default escaping: `<`, `>` and `&` are written as `\u003c`, `\u003e` and `\u0026`, and a newline as `\n`, so an excerpt cannot be read in place; any JSON reader (`jq -r .content`) returns its exact bytes. That legibility cost against SPEC §2.1's plain-text inspection is accepted so that one JSONL writer serves the whole store. A line is malformed if it fails to decode, its `name` is not an excerpt name, or
    `content` is absent.
  - *Placement rule.* A pure function of authoritative state: the thread registry record's state
    and the thread's excerpt names. A closed thread (`memops.IsRetiredState`) bundles every
    excerpt; any other thread keeps its newest `store.HotExcerptTail` (= `ThreadTurnWindow` +
    `memops.EmbeddingDebtCap` = 528, the recent-excerpt window plus the steady-state unembedded
    backlog limit) loose and bundles the rest. An excerpt whose bundle line would exceed
    `ReadJSONL`'s 1 MiB line cap stays loose, and a name in both tiers with different bytes (a hand
    edit) moves in neither direction. Loose files can therefore sit permanently below bundle
    entries, as can a hand-made one: nothing assumes the excerpt bundle is a strict prefix of the
    loose files. Idleness and membership of the active or dormant set are not placement signals.
  - *Tier-transparent readers.* `ReadThreadBody`, `ReadDebtWindowExcerpts` and
    `ReadThreadExcerpts` return the union of both tiers, each name once, the loose copy winning
    for a name in both, byte-identical whichever tier holds it. A reader decodes the excerpt bundle
    only when it needs more than min(loose count, `HotExcerptTail`) of the newest excerpts, so a
    non-closed thread after a day rollover never opens it; `ReadThreadExcerpts` reads it whenever
    one exists. A read never moves an excerpt: a re-engaged closed thread reads its bundled
    excerpts from the excerpt bundle until the next day rollover unbundles its newest
    `HotExcerptTail` excerpts. `store.ListExcerptEntries` and `store.ReadFolio` serve
    `mempro verify`'s bundle checks.
  - *UTF-8.* Excerpt content is valid UTF-8 (it arrives through JSON decoding). Bundling asserts it
    before writing anything for the thread, since Go's JSON encoder would silently replace invalid
    bytes; a violation fails the day rollover with `store.ErrExcerptNotUTF8` naming the file, never
    a skip or a repair.
- **Tracked-file store.** Standard pattern: THESIS "The building blocks", row "Content dedup". One index and its content files per thread, written at turn close
  for the owner's file events (`store.ApplyFileEvents`) and pruned in the day rollover's
  file-retention step (`store.PruneTrackedFiles`).
  - **Out of date — SPEC §3.9.1 governs.** Everything here that relies on the tracked-file store
    being in the history repository (the day-commit step, the archival capture commit, and restoring `files.jsonl` and `files/`
    from history-repository HEAD in day-rollover completion) describes the current code, not the
    intended design: the history repository never holds the tracked-file store (ROADMAP
    "Tracked-file content in the history repository").
  - *Index format.* `files.jsonl`, one line per path, sorted by `path`, keys in the order
    `{"path","id","size","turn","at","changes":[{"turn","at","from","to","diff","size"}]}`,
    written through `store.WriteJSONL`. `path` is the event's path as given. `id` is the git
    blob id of the current bytes, `size` their length in bytes. `turn` and `at` are the owner
    excerpt number and timestamp of the latest read or write. `changes` holds the last
    `dedup.live-diff-window` id transitions, oldest first; `diff` says whether the diff was
    kept, and the change's `size` is the diff's length (0 when not kept).
  - *Content files.* `files/<id>` holds the current bytes; `files/<from>-<to>.diff` a kept
    forward unified diff.
  - *Write order.* Blob and diff files are written (`WriteFileAtomic`) before the index that
    names them, so the index never names an absent file; the turn path never deletes.
  - *Retention.* The file-retention step keeps entries with `turn > TurnCount − ThreadTurnWindow`
    and the blob and `diff:true` files they name. It deletes every other file under `files/` and a
    legacy `files.json`, rewriting the index before deleting. The store per thread is bounded by
    the paths touched within the recent-excerpt window × (current size + the diff window).
```

**Becomes:**

```markdown
- **Tracked-file store.** Standard pattern: THESIS "The building blocks", row "Content dedup". One
  index and its content per thread, written at turn close for the owner's file events and pruned
  by the day seal's tracked-file retention (`dedup.Retain`). It never enters permanent history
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
  - *Retention.* The day seal keeps entries with `turn > TurnCount − ThreadTurnWindow` and the
    content and kept diffs they name, and deletes the rest. The store per thread is bounded by the
    paths touched within the recent-excerpt window × (current size + the diff window).
```

**As it stands:**

```markdown
- **`description` vs `summary`.** `description` is a whitespace-collapsed copy of the spawning
  prompt, truncated to 120 bytes (`descriptionFromNewThread`), set deterministically (no model
  paraphrase). `summary` is the summarizer's closing summary, in frontmatter and the thread registry record, never in a turn
  file; before closing it is the provisional summary set at creation.
```

**Becomes:**

```markdown
- **`description` vs `summary`.** `description` is a whitespace-collapsed copy of the spawning
  prompt, truncated to 120 bytes (`descriptionFromNewThread`), set deterministically (no model
  paraphrase). `summary` is the summarizer's closing summary, in the thread metadata and the thread
  registry record, never in an excerpt; before closing it is the provisional summary set at creation.
```

