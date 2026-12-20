# [§2.1 Storage layout](../../PROJECT_DOCS/SPEC/2-data-model/2.1-storage-layout/index.md)

**As it stands:**

```markdown
overrides it is in [§8.2.3](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.3-environment-variables.md)), in one of two **backends** chosen when the
directory is created ([§8.2.2](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)): **git**, the default, or **SQLite**. The **memory
store** is that directory with its **permanent history**, the day-grain record of every completed
day ([§3.11](../../3-core-algorithms/3.11-memory-store-commit-cadence/index.md)). Under either backend the store holds the same records with the same fields
([§2.2](../2.2-thread-registry-record-schema-spine-jsonl/index.md)–[§2.5](../2.5-project-metadata-schema/index.md)), and every value reads back byte-identical to what was written.
```

**Becomes:**

```markdown
overrides it is in [§8.2.3](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.3-environment-variables.md)), in the **SQLite** backend ([§8.2.2](../../8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)). The **memory
store** is that directory with its **permanent history**, the day-grain record of every completed
day ([§3.11](../../3-core-algorithms/3.11-memory-store-commit-cadence/index.md)). The store holds the records
([§2.2](../2.2-thread-registry-record-schema-spine-jsonl/index.md)–[§2.5](../2.5-project-metadata-schema/index.md)), and every value reads back byte-identical to what was written.
```

**As it stands:**

```markdown
turn journal, the working-set record), neither authoritative nor derived. Under both backends,
directive files ([§2.6](../2.6-directive-file-format-directives-md/index.md)) and the event log ([§2.8](../2.8-log-event-format-logs-yyyy-mm-dd-log/index.md)) are plain-text files under the store
directory. Layout and formats: ARCHITECTURE "Storage and record formats" (git) and "SQLite
backend"; the storage commands are listed in [§4.1](../../4-user-surface/4.1-cli-command-surface.md).

**Inspecting the store**, by backend:

- **git**: every authoritative record is a plain-text file, readable with ordinary tools, and
  permanent history is a git repository: `git log` lists the days, and each thread's and project's
  life events (created, closed, archived) are git tags, so `git show <tag>:spine.jsonl` reads the
  store as it stood then. A user's direct edit to an authoritative file is never destroyed by crash
  recovery: it is absorbed ([§4.5.8](../../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)), or, where a torn turn's reset would revert it, preserved
  byte-exact in quarantine (a directory of recovered bytes) first.
- **SQLite**: the store is one database file, read with the `sqlite3` shell, whose `.schema` lists
  every table; the store as it stood after any sealed day, and each life event, are found by query.
  Records have no hand-edit surface.
```

**Becomes:**

```markdown
turn journal, the working-set record), neither authoritative nor derived. Directive files
([§2.6](../2.6-directive-file-format-directives-md/index.md)) and the event log ([§2.8](../2.8-log-event-format-logs-yyyy-mm-dd-log/index.md)) are plain-text files under the store
directory. Layout and formats: ARCHITECTURE "Storage and record formats" and "SQLite backend"; the
storage commands are listed in [§4.1](../../4-user-surface/4.1-cli-command-surface.md).

**Inspecting the store.** The store's records are in one database file, read with the `sqlite3`
shell, whose `.schema` lists every table. `mempro store days` lists the sealed days of permanent
history and the life events recorded with each (a thread created, closed or archived; a project
created). `mempro store dump` prints the store's authoritative records and directive files, as
they stand or as they stood after any sealed day, one per line in a stable order, so ordinary
`diff` compares two days ([§4.1](../../4-user-surface/4.1-cli-command-surface.md)). The records in the database have no hand-edit
surface; directive files are edited by hand ([§2.6](../2.6-directive-file-format-directives-md/index.md)).
```

