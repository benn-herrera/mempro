## Storage non-negotiables

Standard pattern: THESIS "The building blocks", row "The memory store".

| Decision | What | Why |
|---|---|---|
| Storage | one SQLite database in the store directory, with insert-only history tables | transactional turn commits, day-grain history that never loses data, one file to back up |
| Records | JSON text per record beside its key columns | one serialization for the port; `sqlite3` reads fields with `json_extract`; `mempro store dump` prints them as diffable lines |
| Configuration | TOML (`config.toml` under `~/.config/mempro/`) + markdown directives | hand-editable; no secret-bearing file (SPEC §2.1) |
| Derived records | regenerable from authoritative records | drift cannot accumulate; a day seal or archival that leaves one stale fails |
| Commits | automatic on the store, never on the user's workspace | the service owns the store's commits; the user owns the workspace's version control |

Contents:

- [Port abstraction policy](port-abstraction-policy.md)
