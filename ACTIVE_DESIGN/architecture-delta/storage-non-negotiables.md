# [Storage non-negotiables](../../PROJECT_DOCS/ARCHITECTURE/storage-non-negotiables/index.md)

**As it stands:**

```markdown
The Storage, Structured records, Thread bodies, Derived files and Git management rows are the git
backend's; the SQLite backend's are in "SQLite backend". The Configuration row holds for both.

| Decision | What | Why |
|---|---|---|
| Storage | text files in git | inspectability, history, recoverability, free `git log` / `diff` / `grep` |
| Structured records | JSONL, sorted by id | line-grain diffs, not record-grain reformat |
| Thread bodies | markdown + YAML frontmatter | hand-readable; standard tooling (Obsidian, Pandoc) |
| Configuration | TOML (`config.toml` under `~/.config/mempro/`) + markdown directives | hand-editable; no secret-bearing file (SPEC §2.1) |
| Derived files | regenerable from authoritative files | drift cannot accumulate; `autogit.CheckDerivedFresh` fails a day rollover or archival batch that leaves a derived file stale |
| Git management | automatic on the store directory, never on user's workspace | the service owns the store's git; the user owns the workspace's |
```

**Becomes:**

```markdown
| Decision | What | Why |
|---|---|---|
| Storage | one SQLite database in the store directory, with insert-only history tables | transactional turn commits, day-grain history that never loses data, one file to back up |
| Records | JSON text per record beside its key columns | one serialization for the port; `sqlite3` reads fields with `json_extract`; `mempro store dump` prints them as diffable lines |
| Configuration | TOML (`config.toml` under `~/.config/mempro/`) + markdown directives | hand-editable; no secret-bearing file (SPEC §2.1) |
| Derived records | regenerable from authoritative records | drift cannot accumulate; a day seal or archival that leaves one stale fails |
| Commits | automatic on the store, never on the user's workspace | the service owns the store's commits; the user owns the workspace's version control |
```

