# P43 Project documents and ROADMAP match the two backends

- **Lifetime:** persistent. **Rating:** mechanical.
- **Review:** R17 and R18. Also the two document claims under R8, which ROADMAP B26 already
  records as not built.
- **Precondition:** P30, P34 and P37 landed. Each edits
  `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`.
- **Facts and scope:** each line gives the text as it stands at `f52f978` and its replacement.
  - `ROADMAP.md`:
    - `git grep -n 'internal/verify/verify.go' -- ROADMAP.md` → `:553`, `:566`, `:573`.
      `command ls internal/verify` → `records.go`. Each citation becomes
      `` (`internal/verify/records.go`) ``.
    - `:629-631`, the ticket "`store.ThreadTurnWindow` imported directly by
      `internal/turn/engage.go`, bypassing the `MemoryOps` port." is deleted. It is accomplished:
      `git grep -n 'ThreadTurnWindow' -- internal/turn/engage.go` →
      `:654 if owner && mergeTurn > memops.ThreadTurnWindow {`.
    - B27, `:506`: the sentence "Taken up once the SQLite backend passes the live recall session
      (`tools/test/recall-session.md`)." is deleted. The session passed at `0721cb2` ("P27: live
      recall session on the SQLite backend (acceptance gate): PASS").
    - The ticket "Embedding model: Qwen3-VL-Embedding-8B.", `:532-534`: "Taken up after "The
      recall cache does not record its embedding model." lands and after the SQLite plan's live
      recall session, which runs on the current model so that only the backend differs from the
      git run." becomes "Taken up after "The recall cache does not record its embedding model."
      lands."
    - The ticket "Tracked-file content in the history repository.", `:545-546`: "SPEC §3.9.1
      requires the store to live only in the store working tree and the turn repository." becomes
      "SPEC §3.9.1 requires that permanent history never hold it."
    - B26, `:503`: "(ARCHITECTURE "Turn transaction and journal".)" becomes "(ARCHITECTURE "Turn
      transaction and journal", "Commit cadence".)"
  - `PROJECT_DOCS/SPEC/9-measurement-and-validation-regime/9.1-the-four-month-simulation-the-v0-5-0-acceptance-criterion/version-lines.md`.
    `git grep -n -E 'version.toml|working tree' -- <that path>` → `:13`, `:18`, `:26`, `:28`.
    ARCHITECTURE "SQLite backend" `:144`: "The home-format revision is stored in the database".
    - `:13-14`: "`<store-dir>/version.toml` (ARCHITECTURE "Store directory layout"; its
      authoritative class, §2.1) carries it as one integer, `format = N`, recording the layout the
      store was written in" becomes "The store records it as one integer, the layout the store was
      written in (where each backend keeps it: ARCHITECTURE "Store directory layout" for git,
      "SQLite backend" for SQLite; its authoritative class, §2.1)". The §2.1 link is kept.
    - `:17-18`: "recovery resets the store working tree to a recovery point" becomes "recovery
      rolls authoritative records back to a recovery point".
    - `:26`: "its `version.toml` rewritten" becomes "its recorded format revision rewritten".
    - `:28`: "writes `version.toml` at the current format revision" becomes "records the current
      format revision".
  - `PROJECT_DOCS/ARCHITECTURE/key-abstractions.md`:
    - `:15`: "One adapter (`fileadapter`, JSONL + markdown + go-git); callers depend only on the
      interface." becomes "One adapter per backend (`fileadapter`, git; `sqliteadapter`, SQLite);
      callers depend only on the interface."
    - `:5`: "one line of `spine.jsonl`; authoritative thread bookkeeping" becomes "authoritative
      thread bookkeeping … (under the git backend, one line of `spine.jsonl`)".
    - `:6`: "a directory holding `thread.md` (YAML frontmatter), serial turn excerpts and a
      tracked-file store" becomes "its metadata, serial turn excerpts and a tracked-file store
      (under the git backend, a directory holding `thread.md` with YAML frontmatter)".
  - `PROJECT_DOCS/ARCHITECTURE/module-map.md`:
    - `:5`, the `cmd/` row:
      - the subcommand list gains `thread`;
      - "Every verb that opens the memory store goes through the one `openHome` helper (format
        check, then Reconcile); `version` is exempt from the format check." becomes "Every verb
        that reads or rebuilds the store opens it through `reconciledOps` (`openHome`'s format
        check, then Reconcile). `init`, `version` and `thread show` open through `openStore`,
        which runs no Reconcile; `version` also skips the format check."
      - Facts: `cmd/main.go:156` `reconciledOps`; `git grep -n 'openStore(' -- cmd/init.go cmd/thread.go cmd/version.go`
        → `init.go:36`, `thread.go:52`, `version.go:54`.
    - `:13`, the `internal/atomicfile/` row: "write-temp-fsync-rename for files outside the memory
      store (metrics blobs, the installed plugin)" becomes "write-temp-fsync-rename and directory
      sync, for files no backend's own atomic writer covers". Fact: its callers include
      `internal/opstate/journal.go:104` and `internal/memops/sqliteadapter/threads.go:421`.
  - SPEC
    [§3.9.1](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)
    `:37`: "reach `symbols.jsonl` only if" becomes "reach the symbol index only if".
  - The SPEC format pointers. `git grep -n 'Format →' -- PROJECT_DOCS/SPEC/2-data-model` shows that
    §2.2's index (`:3`) names «Storage and record formats» and «SQLite backend». In each of the
    following, «Storage and record formats» gains "and «SQLite backend»":
    - `2.4-symbol-index-schema-symbols-jsonl.md:3`;
    - `2.5-project-metadata-schema/2.5.1-authoritative-projects-prj-n-meta-json.md:3`;
    - `2.5-project-metadata-schema/2.5.2-derived-projects-prj-n-digest-json.md:3`.
  - SPEC §4.5.8 (1),
    `PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md:21-22`:
    "ARCHITECTURE "Crash recovery and the turn and history repositories"." becomes "ARCHITECTURE
    "Crash recovery and the turn and history repositories" (git) and "SQLite backend" (SQLite)."
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/commit-cadence.md`:
    - `:18-19`: "…at a clean service-run stop and after a project is created." becomes "…at a clean
      service-run stop and after a project is created (not built, ROADMAP B26)." This matches
      `turn-transaction-and-journal.md:17`.
    - `:26-27`: "**Tracked-file content** is held in the store working tree and the turn repository
      only; the history repository never holds it." becomes "**Tracked-file content** is meant to
      stay in the store working tree and the turn repository. Not built (ROADMAP "Tracked-file
      content in the history repository."): the day commit and archival capture still put it in
      the history repository." Fact:
      `storage-and-record-formats/thread-directory-threads-thr-id.md:93` marks the same text
      "Out of date — SPEC §3.9.1 governs."
    - The Validation bullet (`:29-31`) becomes "- **Validation:** SPEC §8.3; the checks run as
      `GitCheckFlags` on history-repository writes only (history-writer rule, see "Repository
      invariants"; "Automatic vs model-controlled")." Fact: the same rule is stated in SPEC §8.3
      ("A turn's commit point is checked by neither.") and in
      `recurring-patterns/automatic-vs-model-controlled.md:11`.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md`:
    - `:92-93`: "(a project created by `ResolveActiveProject`, for one) does not move it, just as
      such a write never lands in the git turn repository;" becomes "(a project created by
      `ResolveActiveProject`, for one) does not move it;". Fact: under git, project creation joins
      the turn's scope and lands with the next `CommitTurn`
      (`internal/memops/fileadapter/fileadapter.go:726`, `a.touchTurnScope(store.ProjectMetaRel(res.Project.ID))`).
    - "Maintenance" (`:139-140`) gains a bullet: "SPEC §3.11 "gc cadence" under SQLite: the
      history tables only grow, as permanent history does under git. Nothing accumulates beside
      the content for compaction to remove. Rows are stored in place, and later writes reuse the
      pages that rewrites and deletes in the current tables free. With no `auto_vacuum` and no
      `VACUUM`, the file never shrinks. SQLite's automatic checkpoint folds the write-ahead log
      into the database as it grows. `Consolidate` truncates the log only when a caller asks;
      under SQLite, production never does."
      - Facts: `git grep -n -i -E 'vacuum|wal_autocheckpoint' -- internal/memops/sqliteadapter` →
        no output, so SQLite's defaults apply (`auto_vacuum=NONE`, freed pages reused; automatic
        checkpoint at the default `wal_autocheckpoint`).
      - `git grep -n '\.Consolidate(' -- '*.go' | grep -v _test` →
        `internal/memops/fileadapter/fileadapter_recovery.go:322` (git's own collection),
        `internal/memops/memopstest/contract.go:659` and `internal/scenarios/harness_run.go:862`.
        `sqliteadapter.MaybeGC` does nothing (`internal/memops/sqliteadapter/turn.go:311`).
      - This reads SPEC §3.11's compaction as "no garbage grows beside the content", which
        SQLite meets by page reuse. The file size at 28 days is one of B27's comparisons.
- **TEST:** none.
- **Done-line:** `just docs-check-links`, `just roadmap-check` and `just devpro-check-roadmap` pass.
- **Close:** one commit.
