# P9 `internal/compose` takes over composition; `ComposeWorkingSet` leaves the port

- **Lifetime:** shipped. **Rating:** expert.
- **Design:** in
  [Port-and-adapter](../ACTIVE_DESIGN/code-delta/port-and-adapter-at-the-memory-store-boundary.md):
  - "Shared logic", the `internal/compose` item;
  - "Port surface", "Remove `ComposeWorkingSet`";
  - the TEST item "Changed — `fileadapter/workset_compose_test.go` moves to `internal/compose`".
- **Facts:** `git grep -l 'ComposeWorkingSet' -- '*.go'` →
  - `internal/memops/fileadapter/fileadapter.go`, `fileadapter_test.go`, `workset_compose.go`,
    `workset_compose_test.go`;
  - `internal/memops/memops.go`, `memops_types.go`;
  - `internal/scenarios/invariants.go` (line 507);
  - `internal/turn/budget_acceptance_test.go` (line 300), `internal/turn/phases.go` (line 179);
  - `internal/workset/workset.go` (line 13, a comment).
- **Scope:**
  1. Create `internal/compose` from `fileadapter/workset_compose.go`:
     - it reads through P7's port methods and reads the active project's conventions files
       itself;
     - it calls `workset.Compose`.

     Point `turn/phases.go`, `scenarios/invariants.go` and `budget_acceptance_test.go` at it. Run
     the done-line.
  2. Delete `ComposeWorkingSet` from the port, from `fileadapter`, and from `memops_types.go`
     where it is port-only. Delete `workset_compose.go`. Move `workset_compose_test.go` to
     `internal/compose`; it runs against a port opened by `memopstest` and keeps its
     expectations. Fix the comment at `workset/workset.go:13`. Run the done-line again.
- **Done-line (both points):** `just build`, `just test` pass.

