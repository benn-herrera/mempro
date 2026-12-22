# P13 The query-embed latency verb classes by span and refuses an empty stage

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:python-coder`.
- **Facts:**
  - `tools/test/staged_session.py:624` `chat_windows`, skipping at `:631` an exchange with
    `not meta.is_file()`; `:639` `chat_in_flight`; `:661` `at = datetime.fromisoformat(...)`; `:765`
    `cmd_query_embed_latency` writes and returns 0; `:818` maps `StageError` to exit 2. Their
    references (`git grep -n 'chat_windows\|query_embed_latency\|chat_in_flight' -- tools`): this file.
  - `internal/eventlog/eventlog.go:56` `now.Format(time.RFC3339),` (whole seconds), written when the
    embed returns: the embed spans `[finish - ms, finish]`, finish in `[at, at + 1 s)`.
  - `tools/test/test_staged_session.py:244` `class QueryEmbedLatencyTest(TempStage):`, `:250`
    `write_capture`, `:256` `test_classes_lines_by_chat_exchange_in_flight`, asserting the whole
    written dict from `:271`.
- **Scope:** `staged_session.py` (`chat_windows`, `chat_in_flight`, `query_embed_latency`,
  `cmd_query_embed_latency`, the module docstring's `query-embed-latency` sentence, the verb's help);
  `test_staged_session.py`.
- **Test entry:**

  **CODE:** A line is `during_chat` when any chat window overlaps `at - ms` to `at + 1 s` (the 1 s
  covers the timestamp's truncation). `chat_windows` counts the chat exchanges it skips for having
  no `.response.meta.json`; the result gains `"chat_exchanges_without_response": <count>`. Before
  writing anything, the verb raises `StageError` (exit 2) when no chat window was found
  (`no chat exchange with a recorded response under <capture dir>`) or the log holds no
  `recall.query-embed` line (`no recall.query-embed line in <logs dir>`). Docstring and help say
  "overlapped" for "in flight at".

  **TEST:**
  - Changed, `test_classes_lines_by_chat_exchange_in_flight`: adds
    `2026-12-19T10:00:08-08:00 recall.query-embed ms=2100 outcome=ok`, started inside the
    18:00:04Z-18:00:07Z window and finished after it, and a chat capture `0002` at
    `2026-12-19T18:01:00.000000Z` with no meta (`write_capture` gains `meta=True`). Expected:
    `during_chat` `{"count": 2, "median_ms": 1500, "max_ms": 2100, "failed": 0}`, `outside_chat`
    unchanged, `"chat_exchanges_without_response": 1`. Oracle: spans worked by hand. Fails on:
    classing by the instant; a skipped exchange left unreported.
  - New, `test_refuses_a_stage_with_nothing_to_measure`, two subtests: query-embed lines and no
    chat capture; a chat capture with meta and no query-embed line. Each: `main` returns 2, stderr
    names what is missing, no `evidence/query-embed-latency.json`. Fails on: the verb at `4a64b46`.
- **Failure before the change completes:** with both tests written and classing still by instant,
  `just py-test` fails them: `during_chat` count 1, want 2; the refusal cases return 0.
- **Done-line:** `just py-test` passes.
- **Retires:** ROADMAP ticket "The query-embed latency verb misclasses and never refuses."

