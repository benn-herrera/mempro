# R5 Post-plan review: `devpro:prompt-engineer` conformance

- **Lifetime:** transient. **Rating:** expert. **Agent:** `devpro:prompt-engineer`.
- **Question:** the agent's own review criteria over the model-facing text, reporting the
  departures from THESIS, SPEC, ARCHITECTURE or CONVENTIONS they surface. Owns no consistency pair.
- **First step:** search `cmd/`, `internal/` and `opencode-plugin/` for every prompt, template or
  other text that reaches a model's context and that the memory service or the plugin authors,
  whoever transmits it, wherever it lives; record in the review each
  search command and its answer, and the list of sites found.
- **Subject and change record:** the four documents, `ROADMAP.md`, `tools/test/recall-session.md`,
  and the sites the first step found; the document change records and
  `git diff 4c588aa^..55c84bd -- ROADMAP.md tools/test/recall-session.md cmd internal opencode-plugin`
  (for the code, only the hunks touching the sites found).
- **Output:** `.devpro-temp/periodic-review/R5-prompt-engineer-conformance.md`.

