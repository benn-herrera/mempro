# [Module map](../../PROJECT_DOCS/ARCHITECTURE/module-map.md)

**CODE:**
- Move `internal/store`, `internal/autogit` and `internal/recovery`, less what goes to
  `internal/opstate`, to `internal/memops/fileadapter/internal/`.
- Move the derived-file read/write out of `internal/index` to
  `internal/memops/fileadapter/internal/derived`, and the file-structure checks out of
  `internal/verify` to `internal/memops/fileadapter/internal/structcheck`.
- These moves follow every bypass routing (see the order in the "Port-and-adapter" entry).
- Create:
  - `internal/memops/backend`: the setting's names, home resolution (from
    `store.ResolvePaths`/`PathsForHome`), detection and opening;
  - `internal/memops/memopstest`;
  - `internal/memops/fileadapter/fileadaptertest`: footprint probes and the archived-bytes
    corruption hook;
  - `internal/compose`, `internal/opstate` and `internal/atomicfile`. `atomicfile` is
    write-temp-fsync-rename with no crash points. The git backend's `WriteFileAtomic` keeps its
    crash points and its `tmp-` naming, on which recovery's debris sweep depends.

**TEST:** none. The moved packages' tests move with them unchanged. Tests outside them change as
the "Port-and-adapter" entry states, and the done-line `just test` run confirms nothing else
breaks.

