# B1 Vocabulary: one term per meaning across SPEC, ARCHITECTURE and ROADMAP

- **Fixes:** PR-50 (its document variants), PR-28, PR-44 (R8-N1).
- **Agent:** `devpro:prompt-engineer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** the document sites the [vocabulary inventory](vocabulary-inventory.md) rows send to B1
  (last column "→ B1"), and `PROJECT_DOCS/SPEC/entry-point.md` and
  `PROJECT_DOCS/SPEC/3-core-algorithms/3.11-memory-store-commit-cadence/index.md` for the renamed
  leaf; `ROADMAP.md`.
- **Work.** Apply each variant's term. SPEC §3.11's `compaction.md` becomes a leaf titled for space
  reuse (file renamed with `command mv`, links updated), stating that later writes reuse the space
  removed and rewritten content frees; §3.8.2 says the same in S4's terms. ARCHITECTURE *Maintenance*
  drops its "Not built … compacting the store" marker and its reading of §3.11 as compaction; the
  ROADMAP ticket "The store file is never compacted." is removed (S4, PR-28).
- **Facts.**
  - `git grep -n -i compact -- PROJECT_DOCS ROADMAP.md` → the inventory's compaction sites, plus
    host-sense uses (SPEC §1, §1.1, §1.7, §4.2, §8.1; ARCHITECTURE `plugin-route/*`,
    `token-ceiling-and-model-context-window.md`), which stay.
  - `git grep -n -i reconcil -- PROJECT_DOCS ROADMAP.md` → the reconcile sites listed, plus
    startup-sense uses (THESIS; SPEC §4.5.8 opening; ARCHITECTURE `sqlite-backend.md:10,79,86`,
    `port-and-adapter-at-the-memory-store-boundary.md:18`, `acceptance-run-mechanics.md:50,54`),
    which stay.
  - `git grep -n -i checkpoint -- PROJECT_DOCS ROADMAP.md` → the commit-point sites listed, and
    "checkpoint compaction", "WAL checkpoint" and "checkpoint gate" uses, which stay.
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap` pass;
  `git grep -n -i -e 'store is compacted' -e 'career record' -e 'restored files' -e
  'projects/prj_' -e 'for reconcile' -- PROJECT_DOCS ROADMAP.md` → no output.

