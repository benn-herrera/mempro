# P9 The embedding query-instruction file is validated and read the same way in Go and Python

- **Lifetime:** shipped. **Rating:** mechanical.
- **Facts:**
  - `internal/prompt/embedquery.go:17` `` Match  string `json:"match"` ``; `:28`
    `if err := json.Unmarshal(data, &entries); err != nil {`; `:41`
    `if strings.Contains(ref, e.Match) {`. `git grep -n 'embeddingQueryInstruction' -- ':!ACTIVE_*'`
    → `embedquery.go` only. `EmbeddingQuery`'s signature does not change.
  - `internal/prompt/embedding-query-instructions.json`: entries `"match": "qwen3-embedding"` and
    `"match": "qwen3-vl-embedding"`, with byte-identical `"prefix"` strings.
    `internal/prompt/embedquery_test.go:8` `func TestEmbeddingQuery(t *testing.T) {`.
  - `tools/test/embed_corpus.py:62` `if entry["match"] in ref:`; `:176`
    `"task_prefixes": not args.no_prefix,` (`git grep -n task_prefixes` → that line only).
    `tools/test/test_embed_corpus.py:13` `test_each_entry_prefixes_the_query`, `:19`
    `test_unmatched_model_leaves_the_query_unchanged`.
  - Incumbent for cases both languages run: `internal/prompt/testdata/topic-tag-cases.jsonl`, read
    by `internal/prompt/parser_test.go:49` and `tools/test/test_staged_session.py:129`. Followed.
- **Scope, by part, in order** (the Python part reads the file's new form):
  - `devpro:go-coder`: `embedquery.go`, `embedding-query-instructions.json`, `embedquery_test.go`,
    new `internal/prompt/testdata/embedding-query-cases.jsonl`, the leaf and module-map row below.
  - `devpro:python-coder`: `embed_corpus.py`, `test_embed_corpus.py`.
- **Test entry:**

  **CODE:** The file holds one entry, `{"match": ["qwen3-embedding", "qwen3-vl-embedding"],
  "prefix": <the present prefix>}`. `Match` becomes `[]string`; `EmbeddingQuery` applies the first
  entry for which the lowercased reference contains any of its texts. The parser decodes with
  `DisallowUnknownFields` and panics, naming the entry's index, on no `match` text, an empty text,
  a text not equal to its lowercase, or an empty `prefix`. Python `query_text` applies the same
  rule. Python does not validate the file; the Go parse, run by `just test`, is its one check.
  `main` writes `"query_prefix"` (the prefix the queries carried, `""` under `--no-prefix` or
  with no match) in place of `"task_prefixes"`.

  **TEST:**
  - New, `embedding-query-cases.jsonl`, one `{"name", "model", "match"}` per line; `match` is the
    text that must select the entry, or `null` for the query unchanged. `TestEmbeddingQuery`'s four
    rows move into it: `Lab/QWEN3-Embedding-8B` → `qwen3-embedding`; `lab/Qwen3-VL-Embedding-8B` →
    `qwen3-vl-embedding`; `nomic-embed-text`, `text-embedding-3-small` → `null`.
  - Changed, `TestEmbeddingQuery`: for each case, the query unchanged, or the prefix of the entry
    whose list holds `match` followed by the query. It also fails, naming the text, when a `match`
    text in the instruction file is no case's `match`. Unit tier. Oracle: the case file, the prefix
    read from the instruction file. Fails on: a case-sensitive rule; a matcher ignoring the list.
  - New, `TestParseEmbeddingQueryInstructions_RejectsMalformed`: each of five inputs must panic: an
    unknown field (`"mach"`), a missing `match`, `[""]`, `["Qwen3"]`, an empty `prefix`. Unit tier.
    Fails on: the parser at `4a64b46`.
  - Changed, `test_embed_corpus.py`: new `test_shared_cases` runs the case file through
    `query_text`, same expectation; `test_each_entry_prefixes_the_query` and
    `test_unmatched_model_leaves_the_query_unchanged` are deleted, covered by it. Fails on: a Python
    matcher testing the list as one string.
  - `"query_prefix"`: none; no program reads the field.
- **Leaf** `PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md`: at
  `:38` delete `(Qwen3-Embedding, Qwen3-VL-Embedding) `;
  replace "each entry names a text that a model reference, lowercased, contains, and the prefix a
  query to that model takes." with "each entry lists lowercase texts and the prefix a query takes
  when the model reference, lowercased, contains any of them; parsing the file panics on an unknown
  field, an entry with no text, an empty or uppercase text, or an empty prefix." Rewrap.
- **Module map** (`PROJECT_DOCS/ARCHITECTURE/module-map.md:24`): the `internal/prompt/` row's
  "system-prompt template, topic-tag parser, stream filter" gains ", embedding query instructions".
- **Failure before the change completes:** Go part: write
  `TestParseEmbeddingQueryInstructions_RejectsMalformed` alone first (it calls
  `parseEmbeddingQueryInstructions` on bytes and compiles against the old type); with the parser
  and JSON file unchanged, `just test-run ./internal/prompt TestParseEmbeddingQueryInstructions`
  fails (unknown-field and missing-`match` inputs do not panic). Then write the case file, the
  `TestEmbeddingQuery` change and the code. Python part, with
  `test_shared_cases` written over the Go part's file and `query_text` unchanged: `just py-test`
  fails it (`entry["match"] in ref` raises `TypeError` on the list).
- **Done-line** (once, after both parts): `just test` and `just docs-check-links` pass.
- **Retires:** ROADMAP ticket "The embedding query-instruction file is not validated."

