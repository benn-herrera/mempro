# B11 No identity text in the composed request; the grader keys on the topic-tag directive

- **Fixes:** PR-13 (S3), PR-14 (the service's half), PR-54 (R11-F3, the Go half), and the
  "compressed digests" header (inventory).
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/prompt/template.go`, `internal/prompt/template_test.go`,
  `internal/prompt/parser_test.go`, a new marker file and a new topic-tag case file under
  `internal/prompt/`; ARCHITECTURE `the-composed-request-and-its-slots/index.md`.
- **Work.** `systemPromptPreamble` goes, with no replacement text of any kind. `BuildSystemPrompt`
  then opens every composed system part with `TopicTagDirective`, whose first line is
  `TOPIC TAG REQUIREMENT` (`template.go:46`). That line moves, unchanged, into a file under
  `internal/prompt/` that the Go code embeds (`//go:embed`) as the directive's opening and the
  grader reads (B16): the marker the service already sends, with one home. No model-facing text
  is added or reworded. The A2 slot header becomes `OTHER PROJECTS (Layer A2 — digests)`
  (inventory, S4). The topic-tag parse cases move to one data file the Go parser test reads and the
  Python grader's test reads (B16).
- **Facts.** `git grep -n -e systemPromptPreamble -e 'You are mempro' -- . ':!ACTIVE_PLAN*'` →
  `template.go:24,27,137`, `template_test.go:101`, `tools/test/staged_session.py:42`,
  `tools/test/recall-session.md:159`, `tools/test/test_recall_session.py:112`,
  `tools/test/test_staged_session.py:36`.
- **Test entry.** Changes `template_test.go:101`: the prompt opens with the embedded marker (a
  contract the grader consumes), not "You are mempro". Changes the parser's tag-case tests
  (`parser_test.go`) to read their cases from the case file, adding `*topic: thr_1 [a] *` and an
  anchor list holding `[`, each with the parse `internal/prompt/parser.go:29,45` gives. Unit.
- **Breakage handed on:** the live grader keys on "You are mempro" until B16.
- **Done-line:** `just test` and `just docs-check-links` pass.

