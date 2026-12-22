# Session preparation

Before the first seat is dispatched, the session makes the reading copies, each into an empty
directory under `.devpro-temp/periodic-review/`:

- **Current:** SPEC, ARCHITECTURE and CONVENTIONS undiced at `55c84bd` (the `devpro:docdicer`
  skill's `undice <tree> <dir>` on `PROJECT_DOCS/SPEC`, `PROJECT_DOCS/ARCHITECTURE`,
  `PROJECT_DOCS/CONVENTIONS`). `55c84bd`'s commit body records that these trees undice clean. An
  existing copy the session has confirmed matches `55c84bd` serves in place of a fresh one.
- **Baseline:** the same three, undiced from `315545b`'s trees
  (`git archive 315545b PROJECT_DOCS | command tar -x -C <empty dir>`, then `undice` each tree).
  The baseline SPEC undice exits 1, naming the three leaves `55c84bd` renamed (§3.5, §4.2, §4.3),
  and still writes the whole document; that copy is used as written. It is a diff source only:
  the extracted tree is never edited and the copy is never diced back.
- **Document change records:** `diff -u <baseline undiced> <current undiced>` per document, saved
  beside them. THESIS is one file in both trees, so its change record is
  `git diff 4c588aa^..55c84bd -- PROJECT_DOCS/entry-point.md`. A hunk whose only difference is a
  link target puts nothing in scope.

Each brief names the current copies and the per-document change records its seat reads. A code
change record is the `git diff` its package names.

