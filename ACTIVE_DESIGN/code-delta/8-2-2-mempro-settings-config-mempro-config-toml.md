# [§8.2.2 mempro settings: `~/.config/mempro/config.toml`](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.2-configuration-sources-and-precedence/8.2.2-mempro-settings-config-mempro-config-toml.md)

**CODE:** `internal/memops/backend/backend.go` keeps `Table`, `Key`, `SQLite`, `EnvHome`,
`DefaultHomeName` and `ResolveHome`; deletes `Git`, `detect` and `holds`; sets `Default = SQLite`.
`Open(dir, setting)` opens `sqliteadapter.New(dir, SQLite)` when `setting` is empty or `SQLite`,
and otherwise returns an error naming the setting's table, key and value and the backend this
mempro has, e.g. `[store] backend = "git" names no backend; this mempro has "sqlite"`. It no longer
inspects `dir`. A directory with no `mempro.db` holds no store, whatever else it holds: `mempro
init` creates the store there and leaves every other file alone, and every other verb fails at its
first store read with the adapter's existing `no store database` error ("SQLite backend",
"Maintenance"). No test pins either outcome for a directory holding other files.
`cmd/settings.go` is unchanged. `cmd/init.go`'s `Long` text drops its git-tree clause and
describes the SQLite store.

Reference search, `git grep -l -w 'backend.Git' -- '*.go' ':!internal/memops/fileadapter'`:
`cmd/store_backend_test.go`, `cmd/thread_test.go`, `cmd/verify_test.go`,
`internal/compose/compose_test.go`, `internal/memops/backend/crossbackend_test.go`,
`internal/scenarios/harness_run.go`, `internal/scenarios/sim/sim_test.go`. Each reference goes, or
names `backend.SQLite`, under the entries below.

*Packaging, for the plan.* This entry deletes `backend.Git`; the "Port-and-adapter at the memory
store boundary" and "Acceptance-run mechanics" entries remove five of its seven references. The
plan keeps these three entries in one package, so that no commit between them leaves the build
broken. The §3.9.1 entry's `just tidy-dependencies` runs after the adapter's deletion, whichever
package carries it. The ROADMAP ticket "Store format migration and adoption", which the "SQLite
backend" leaf's "Not built" item cites, is added in the same package that applies that leaf.

*Documentation, for the plan to route to `devpro:tech-writer`; no coder edits these.* The changes
in this design's code entries make these passages false:
- `README.md`, "Storage Layout" and "Backend": one backend, the setting's one value, and the refusal
  of any other value; the "Crash Recovery" link names ARCHITECTURE "SQLite backend".
- `README.md`, the dependency table: drop the `go-git` and `go-billy` rows; the `modernc.org/sqlite`
  row no longer says a setting selects the driver.
- `README.md`, "Other Commands": list `mempro store days` and `mempro store dump`; drop the
  git-only note on `.git-daily`.
- `README.md` and `tools/test/recall-session.md`: drop the `STORE_BACKEND` text.
- `tools/test/recall-session.md`: drop the sentence saying `spine.jsonl` and the git history exist
  only under the git backend.

**TEST:**
- Changed: `cmd/store_backend_test.go` `TestInitRefusesUnknownBackendSetting` becomes a table over
  `"git"` and one unknown name. Behavior: any value other than `"sqlite"` refuses to open, naming
  the value (§8.2.2). Tier: integration, through the built binary (`runBuiltMempro`). Oracle: the
  value written into `config.toml` must appear in stderr, with a non-zero exit and no `mempro.db`
  created. Setup: the real binary, a temporary home and config. Fails on a selector that still
  accepts `"git"`, or that falls back to SQLite for an unknown name.
- Changed: `TestInitWithoutBackendSettingCreatesGitStore` becomes
  `TestInitWithoutBackendSettingCreatesSQLiteStore`. Behavior: an absent setting creates a SQLite
  store (§8.2.2 default). Oracle: `sqliteadaptertest.DBPresent` reports the database. Fails on a
  default that names no backend.
- Deleted: `TestVerifyRefusesGitStoreUnderSQLiteSetting` (it pins backend detection, which is
  gone) and `TestVerifyWithoutBackendSettingKeepsSQLiteStore` (the changed test above covers an
  absent setting). Kept as is: `TestInitUnderSQLiteSettingCreatesSQLiteStore` and
  `TestVersionOnEmptyDirUnderSQLiteSetting`.
- Deleted: `internal/memops/backend/crossbackend_test.go` (`TestBackendsAnswerAlike` compares
  two backends).

