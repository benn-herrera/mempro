### Dependencies

- **A dependency lands with its first consumer, never before**; no hand-built complex substitute
  for one that would just work. `go.mod` is the catalog.
- **The vetting record** the coder definitions require goes in the message of the commit that
  pins the module with `just add-dependency` (a tool: `just add-tool`), and is written before
  that recipe runs.