# P1 Harness project-creation comparison; the before measurement

- **Lifetime:** shipped (harness code). **Rating:** mechanical.
- **Design:** the "Harness through the port" bullet and the comparison test entry in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md).
- **First, before any edit:** run `just DURATION=28d sim` and keep its wall time for the commit
  body.
- **Scope:** one new test file in `internal/scenarios` (package `scenarios`; the executor names
  it). It works in two fresh git-backend stores, with the clock pinned through
  `clock.SetTimeline` to 2026-05-01T12:00:00Z. `root` is one directory named `harness-default`
  under a third temp directory; both stores use it.
  - Store one, in temp directory `dir1`: `store.Init(store.PathsForHome(dir1),
    store.InitOptions{Quiet: true})`, then `store.SaveProjectMeta` of the literal at
    `internal/scenarios/harness_setup.go:44-53`, with `CurrentRootPath` set to `root`.
  - Store two, in temp directory `dir2`: `store.Init(store.PathsForHome(dir2),
    store.InitOptions{Quiet: true})`, then `fileadapter.NewFileAdapter(store.PathsForHome(dir2))`
    and its `ResolveActiveProject` with `memops.BootstrapHints{Dir: root}`.
  - Reopen: for each store, a new `fileadapter.NewFileAdapter(store.PathsForHome(dirN))`, then
    `ListProjects`.

  The test compares every field of the one `memops.ProjectMeta` each store returns. No field is
  excluded.
- **Stop:** a difference is the stopping gate (Kickoff): report it to the user and do not commit.
- **Done-line:** `just build`, `just test` pass.

