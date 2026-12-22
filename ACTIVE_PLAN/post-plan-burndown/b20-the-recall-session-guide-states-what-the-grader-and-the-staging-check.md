# B20 The recall-session guide states what the grader and the staging check

- **Fixes:** PR-56 (R3-W3, R5-08, R3-N3, R3-N4).
- **Agent:** `devpro:prompt-engineer`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** `tools/test/recall-session.md`.
- **Work.** Before step 1, every prerequisite staging and `stage-tmux-up` enforce: macOS Terminal,
  `tmux`, the embed-route opencode build and `OPENCODE_MEMPRO_BIN`, `~/.config/opencode`; "checks
  all three" goes. Steps 1–2 become one `just session-recall-send` call (B17). CARRIES "yes" means
  the first composed request's working set holds the text; C0 reads the last control turn; every
  check id the report prints (`SID`, the `setup:` checks) is defined; composed requests are found
  by the topic-tag directive's first line, `TOPIC TAG REQUIREMENT` (B11).
- **Facts.** `git grep -n -e 'checks all three' -e 'You are mempro' -e 'Send exactly' --
  tools/test/recall-session.md` → the sites to change.
- **Done-line:** `just docs-check-links` passes.

