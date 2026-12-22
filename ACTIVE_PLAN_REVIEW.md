# Post-plan review: stages beside the repository, a model-keyed recall cache, Qwen3-VL-Embedding-8B

Diff reviewed: `c43caa0..02508f9`. Seats: Go, Python, shell/justfile, architect, prompt-engineer,
tech-writer; each seat's full review is in `.devpro-temp/post-plan-review-<seat>.md`. No
`sim-fidelity` run. Findings about topic tagging, threads or the model's memory choices are out of
scope (ROADMAP A13 replaces that system) and get no burndown item.

## Result

No code bug in the memory service's behavior. One document bug (B21's unsupported cause) and four
document defects, fixed in commit `4a64b46`. The open findings below each get a burndown item:
defects, breaches of a written rule, second homes for a value or mechanism, and gaps in the
project documents or README. Five of them were filed in ROADMAP.md by `4a64b46`; the burndown item
that fixes one removes its ticket.

## Fixed in `4a64b46`

- `ROADMAP.md` B21 named background index batches as the cause of the query-embed failures; the
  run logged no index event. B21 now states the failures and that the cause is unknown.
- `AGENTS.md`: "Live-session stages" sat between the marker block and its "Must-see:" rules.
- `tools/test/recall-session.md` steps 1.1, 1.2 and 1.6 stopped with the stage running.
- `live-session-stage.md` said `stage-tmux-down` takes the stage root from `STAGE_ROOT`.
- `tools/test/stage-integration-test.sh`: a comment said stages sit in an enclosing repo.

## Open findings

### Stage teardown does not verify processes dead (justfile `stage-tmux-down`)

- It ends the tmux server and waits, relying on SIGHUP: a pane process that ignores SIGHUP or runs
  in its own session survives, and the recipe fails. ROADMAP ticket "`stage-tmux-down` relies on
  SIGHUP alone."
- `kill -0 <pid> 2>/dev/null` counts a live pid it may not signal (EPERM) as dead, and hides the
  error: CONVENTIONS "Spawned processes: verified dead".
- The pid collection's `2>&1` can feed tmux warning text into the pid list.
- `tools/test/stage-integration-test.sh` `stop_pid` (and its neighbours) hide `kill -0` errors with
  `2>/dev/null`, the same breach of "Spawned processes: verified dead".
- `stage-tmux-up` and `stage-tmux-down` bodies sit in the justfile, outside `just lint-shell`.
- `STAGE_ROOT` is the directory beside the checkout: a worktree nested in the repository stages
  inside it, and sibling worktrees share one stage root. (Same ticket.)

### The embedding query-instruction file is not validated (`internal/prompt`, `tools/test/embed_corpus.py`)

- `internal/prompt/embedquery.go`: an entry with a missing or misspelled `match` reads as empty
  and matches every model; an uppercase `match` matches none; both silently.
- The two entries of `embedding-query-instructions.json` repeat one prefix.
- `embed_corpus.py` `query_text()` reimplements the Go matching rule; nothing checks they agree.
- `embed_corpus.py` writes `"task_prefixes"` into its output even when no entry matches.
- The ARCHITECTURE leaf "Model access and inference telemetry" re-lists the file's model
  families in prose, a copy nothing checks; the module-map row for `internal/prompt/` omits the
  file.
- ROADMAP ticket "The embedding query-instruction file is not validated."

### Recall's cosine bars are not per-model calibration data (`internal/recall/scoring`, `internal/turn`)

- The floor (0.65) and the auto-fetch and clearly-related bars (0.75) are constants calibrated for
  one model, so an in-loop sim on a smaller embedding model runs against bars that are not its own.
- Comments in `descend.go`, `embedding.go` and `turn/recall.go` quote the calibration figures and
  the metrics file: a second home for measured values, and comments citing a document (AGENTS.md
  *Coding*). `descend.go` and `turn/recall.go` disagree on whether `ClearlyRelated` is tied to the
  auto-fetch bar.
- The ARCHITECTURE leaf "Isolating the model-family surface" calls recall scoring model-agnostic,
  no longer strictly true.
- ROADMAP ticket "Recall's cosine bars are not per-model calibration data."

### The recall cache's tests and comments (`internal/recall/measure`, `internal/memservice`)

- `veccache.go` `newVecCache` comment says the directory is created on first Write; `discard()`
  now creates it on the first `Prepare`.
- `memservice/service_test.go:52`: the recording test double's unchecked type assertion panics
  instead of failing; no memservice test exercises the no-cache path.
- `TestEmbeddingModelChange_Reembeds` stops its first service only on the passing path; a failing
  run leaves it running on a closed store.
- `treecache_service_test.go:100` keeps a review label in a comment (AGENTS.md *Coding*).
- Known, no current path: a `Write` or `Sweep` before `Reconcile` would stamp the new model key
  onto old vectors; `Prepare` reconciles before the indexer starts.

### Live-test duplication and stale text (`internal/turn`, `internal/scenarios`)

- `instructedQueryEmbedder` is defined in both `internal/turn/embed_recall_integration_test.go` and
  `internal/scenarios/sim/sim_live_test.go`.
- `internal/scenarios/recall_embed_corpus_test.go`'s header still names the old model.

### The query-embed latency verb (`tools/test/staged_session.py`)

- It classes an embed by the instant it finished, so an embed slowed by an overlapping chat
  exchange that ends after it counts as outside chat.
- With no chat captures or no `recall.query-embed` lines it exits 0 and writes a result.
- A chat exchange with no `.response.meta.json` is skipped without being reported.
- ROADMAP ticket "The query-embed latency verb misclasses and never refuses."

### Stage root handling in Python (`tools/test/staged_session.py`)

- `stage_for` accepts a relative `MEMPRO_STAGE_ROOT`, which `stage-integration-test.sh`
  `check_inputs` refuses.

### Live-run recipe defaults (justfile)

- `recall-embed-data` does not pass `--model`, so `MEMPRO_LIVE_EMBEDDING_MODEL` is ignored there
  and the model name lives in the justfile and in `embed_corpus.py`.
- `recall-corpus-test`'s `-run 'Corpus|Embed'` over `./internal/scenarios/...` also selects sim
  tests, under Go's 10-minute default timeout.
- `LIVE_CHAT_MODEL` defaults to empty, so a live run that needs chat fails late.
- ROADMAP ticket "Live-run recipe defaults."

### README gaps (`README.md`)

- The requirements note omits that `stage-tmux-up` is macOS-only and that staging fails on an
  unreachable endpoint.
- The stage text omits the embed-route opencode build (`OPENCODE_MEMPRO_BIN`) staging needs.
- The default live embedding model and its override (`MEMPRO_LIVE_EMBEDDING_MODEL`) are not
  described.

## Open question

- Whether Qwen3-VL-Embedding expects the `Instruct:` query prefix. The P4 calibration ran with it
  and `TestEmbeddingRecall_Live` passes with it; the post-plan check of Qwen3-VL-Embedding-2B
  measures with and without it.

## Nits, no item

- `latency_summary`'s `median_ms` is an int or a float by sample parity.
- `corpus_templates/el-ni-o.json`'s file name and template id keep the old slug; its topic is
  `wiki-el-nino` and matching works.
- AGENTS.md "Live-session stages" and the stage leaf give the stage location's reason in
  near-identical words.
- README.md:357 runs to about 118 columns.

## Out of scope: threading

- `integration-test`'s topic-tag prompt probes (`TestElicitationProbe_Live` and the two that need
  its baselines) cannot finish against a local chat model.
- The recall session's rollover failure: the chat model emitted no topic tag.
- The P3 work turn reported a file write it never made.
