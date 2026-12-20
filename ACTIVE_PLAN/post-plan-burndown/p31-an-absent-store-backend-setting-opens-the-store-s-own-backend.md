# P31 An absent `[store] backend` setting opens the store's own backend

- **Lifetime:** shipped. **Rating:** mechanical.
- **Review:** R2, and the review note "`cmd/store_backend_test.go:18` imports `sqliteadapter`".
- **Precondition:** P30 landed. Both edit `sqliteadaptertest`.
- **Facts:**
  - `backend.Open` (`internal/memops/backend/backend.go:61-79`) runs
    `want := setting; if want == "" { want = Default }` and then refuses when
    `found != "" && found != want`. Its doc (`:56-60`) says it opens "with the backend dir already
    holds".
  - [§8.2.2](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)
    `:21-26`: "a store directory keeps the backend it was created with. When it names a backend
    other than the one the store directory holds, … refuse". An absent setting names no backend.
  - `git grep -l '"mempro/internal/memops/sqliteadapter"' -- '*.go' | grep -v '^internal/memops/'`
    → `cmd/store_backend_test.go`. ARCHITECTURE "Port-and-adapter at the memory store boundary" and
    `module-map.md:9` state the rule this breaks: outside the adapters, their test-support packages
    and `internal/memops/backend`, no package imports an adapter.
  - `git grep -n 'sqliteadapter\.' -- cmd/store_backend_test.go` → `:74`, `:75`, `:98`, `:99`,
    `:115`, `:116`, each `sqliteadapter.DBFile`.
  - The existing helper for the other backend is `fileadaptertest.RepoPresent(dir string) (bool, error)`
    (`internal/memops/fileadapter/fileadaptertest/fileadaptertest.go:402`). `sqliteadaptertest`
    exports only `CorruptArchivedBytes`.
  - `internal/memops/backend` has one test file, `crossbackend_test.go`. No test pins the refusal of
    an absent setting.
- **Scope:**
  - `backend.Open`:
    - checks that a non-empty setting names a backend;
    - opens the directory's own backend when it holds a store;
    - applies the setting, or `Default` when the setting is empty, only when the directory holds
      no store;
    - refuses a store whose backend differs from a non-empty setting.
  - Its doc comment says the same.
  - New `sqliteadaptertest.DBPresent(dir string) (bool, error)`, which mirrors `RepoPresent`.
  - `cmd/store_backend_test.go` checks for the database through `DBPresent` at `:74`, `:98` and
    `:115`, names it in messages as "the SQLite database", and drops the `sqliteadapter` import.
- **TEST:**
  - New in `cmd/store_backend_test.go`:
    - Steps: `init` through the built binary under `backendConfig(backend.SQLite)`, then `verify`
      with an empty config → exit 0. After both, `DBPresent` is true and `RepoPresent` is false.
    - Behavior: SPEC §8.2.2, "a store directory keeps the backend it was created with".
    - Tier: integration through the built binary (`runBuiltMempro`).
    - Oracle: SPEC §8.2.2.
    - Fails on: today's `Open`, which reads the absent setting as git and refuses the SQLite store.
  - Changed: `TestInitUnderSQLiteSettingCreatesSQLiteStore`,
    `TestVerifyRefusesGitStoreUnderSQLiteSetting` and `TestVersionOnEmptyDirUnderSQLiteSetting`
    check for the database through `DBPresent`. Their expectations are unchanged.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
