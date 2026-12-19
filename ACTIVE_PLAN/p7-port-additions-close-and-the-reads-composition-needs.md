# P7 Port additions: `Close` and the reads composition needs

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** "Port surface" (the additions only; the removals and trims are P9 and P18), and the
  directive-reader item of "Shared logic", in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **Facts:**
  - `MemoryOps` is in `internal/memops/memops.go`; its methods start at line 114.
  - The embedded doubles (F4) keep compiling when methods are added.
  - `store.ExcerptsNewestFirst` is used at `internal/memops/fileadapter/workset_compose.go:302`.
  - `loadDirectiveSections` and `readDirectiveBody` appear only in `workset_compose.go`.
  - `git grep -l 'dedup.FileEntry' -- '*.go'` → `internal/scenarios/crash_matrix_test.go`,
    `invariants_test.go`, `internal/store/trackedfiles.go`, `trackedfiles_test.go`,
    `internal/turn/turn_test.go`.
- **Scope:**
  - `internal/memops` gains:
    - `Close(ctx)`;
    - a thread's excerpts newest first, with early stop;
    - a thread's tracked-file index, as `memops.TrackedFileEntry`;
    - a tracked content blob by id, and a tracked diff by id;
    - one project's digest;
    - the directive sections for a project, as `memops.DirectiveSection`.
  - Types move, never copied:
    - `dedup.FileEntry` and `dedup.FileChange` become `memops.TrackedFileEntry` and
      `memops.TrackedFileChange`, and `dedup` imports `memops` for them. `memops` keeps importing
      only `internal/version`.
    - `workset.DirectiveSection` becomes `memops.DirectiveSection`.
    - Every referencing file (the `dedup.FileEntry` fact above, plus `internal/dedup`,
      `internal/workset` and their tests) uses the moved names.
  - New `internal/frontmatter` (`Split`, `Delimiter`), moved out of `internal/store`'s
    `thread_io.go`, which now calls it. The shared directive reader needs the splitter, and it
    cannot import `store`: that import would fail P19's precondition, and `store` becomes
    unimportable once it moves under `fileadapter/internal/`.
  - New `internal/directive`: the one shared directive reader, outside both adapters. It holds
    `Sections(dir, project)`, the directive file-name constants, and the lenient frontmatter strip
    that `loadDirectiveSections` and `readDirectiveBody` did. `fileadapter` calls it.
  - `fileadapter` implements each new method. Its `Close` does nothing.
- **Tests:** none here. P8's contract suite covers these methods.
- **Done-line:** `just build`, `just test` pass.

