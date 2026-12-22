### Store directory layout

```
$MEMPRO_HOME/                    # default ~/.mempro; configurable
  mempro.db                         # the store: authoritative and derived records, and permanent history (see "SQLite backend")
  mempro.db-wal, mempro.db-shm      # SQLite's write-ahead log and its shared-memory index
  directives/
    defaults.md                     # baked-in defaults; rewritten from the binary by every `mempro init`
    user.md                         # user-wide overrides, including feedback directive tuning
    prj_<n>/project.md              # project-scoped directives
  logs/YYYY-MM-DD.log               # plain-text, append-only, one file per day
  turn-journal.jsonl                # operational; in-flight-turn journal (SPEC §4.5.8)
  working-set.json                  # operational; active-set order + dormant set
  .recall-cache/                    # operational; derived recall indexes
  recovery/                         # operational; journal bytes preserved by recovery
  writer.lock                       # operational; the store lock a writer holds (see "SQLite backend")
```

| Type | Examples | Drift policy |
|---|---|---|
| Authoritative | the thread registry, thread metadata and excerpts, project metadata and archive entries in `mempro.db`; `directives/*.md` | Source of truth. Directives are hand-editable (`directives/defaults.md` is rewritten by every `mempro init`); the records in `mempro.db` have no hand-edit surface. |
| Forensic | `logs/*.log` | The append-only turn-grain forensic record. |
| Derived | the symbol index and project digests in `mempro.db` | Regenerable from the authoritative records; a day rollover or archival fails if it leaves one stale; a turn's commit is not checked; never hand-edited. |
| Operational | `turn-journal.jsonl`, `working-set.json`, `.recall-cache/`, `recovery/`, `writer.lock` | System-managed and not drift-checked. |

`.recall-cache/` and `working-set.json` are kept beside the database, filed operational for different reasons. `.recall-cache/` (`opstate.RecallCacheDir`, written by `internal/recall/measure`) holds derived vectors and summary trees (SPEC §3.4 *Persistence*), but regenerating it costs embedding calls, so it cannot be kept fresh at every day rollover and archival as the derived records in `mempro.db` are. Instead each sidecar carries a content-staleness key, a stale or missing sidecar is rebuilt on load, and deleting the directory costs only re-embedding. The cache as a whole records the embedding model reference and the vector length it was built with (`[embedding] model` and `[embedding] vectorLength`, SPEC §8.2.2; an unset length is recorded as 0, the model's own length): at load, a cache with no such record, or recording another model or length, is discarded whole, every sidecar with it, and rebuilt. `working-set.json` (`opstate.WorkingSetPath`, written through `MemoryOps.SaveWorkingSet`) holds the active-set order and the dormant set, which no authoritative record holds and nothing rebuilds. Its `active_threads` list is the active set's read surface: a reader outside the service learns the active set from it. Losing it costs only recency: the next service run starts with both sets empty (`turn.LoadSession`); a malformed file fails the load.
