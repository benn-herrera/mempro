# Live-session stages beside the repository, a model-keyed recall cache, and Qwen3-VL-Embedding-8B

Live, model-in-the-loop sessions stage their opencode and project in `mempro-test/` beside the
repository, so a session runs with the repository's own opencode configuration left in place.
The recall cache records the embedding model and vector length it was built with, and a cache built
with another discards itself and is rebuilt, so changing the embedding model never scores new
queries against old vectors. Recall's embedding model becomes Qwen3-VL-Embedding-8B, for text
only. Every existing vector is re-embedded, recall's cosine bars are recalibrated on the new model,
and query-embedding latency is measured against chat generation on the shared inference host. The
user and the agents running live sessions are the ones served.

The plan carries three changes that are not deltas here:

- AGENTS.md "Scratch space" names the stage directory `../mempro-test/` as the one exception to
  keeping all scratch in `.devpro-temp/`, in the same package as the stage move; the
  prompt-engineer's to write.
- `README.md`'s two lines naming `.devpro-temp/NAME/` name the stage under `../mempro-test/NAME/`,
  in the same package as the stage move; the tech-writer's to write.
- ROADMAP B21's sentence "Re-measure the 2-second bound from the `recall.query-embed` lines (`ms=`,
  `outcome=`) first." is replaced by the latency measurement's finding alone: whether queries
  embedded while a chat exchange was in flight exceed the 2-second bound.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The
summary text is not to be consistency checked. The design is authoritative.

## ARCHITECTURE delta

### [Store directory layout](PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/store-directory-layout.md)

**As it stands:**

```markdown
Instead each sidecar carries a content-staleness key, a stale or missing sidecar is rebuilt on load, and deleting the directory costs only re-embedding.
```

**Becomes:**

```markdown
Instead each sidecar carries a content-staleness key, a stale or missing sidecar is rebuilt on load, and deleting the directory costs only re-embedding. The cache as a whole records the embedding model reference and the vector length it was built with (`[embedding] model` and `[embedding] vectorLength`, SPEC §8.2.2; an unset length is recorded as 0, the model's own length): at load, a cache with no such record, or recording another model or length, is discarded whole, every sidecar with it, and rebuilt.
```

### [Model access and inference telemetry](PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md)

**As it stands:**

```markdown
embeddings protocol drops the purpose, so a query to a model that wants a query instruction
(Qwen3-Embedding) carries mempro's instruction in its text; the instruction lives with the memory
prompts in `internal/prompt` (see "Isolating the model-family surface").
```

**Becomes:**

```markdown
embeddings protocol drops the purpose, so a query to a model that wants a query instruction
(Qwen3-Embedding, Qwen3-VL-Embedding) carries mempro's instruction in its text; the instruction lives with the memory
prompts in `internal/prompt` (see "Isolating the model-family surface"), in
`embedding-query-instructions.json`: each entry names a text that a model reference, lowercased,
contains, and the prefix a query to that model takes. The first entry that matches applies; a
model no entry matches takes the query unchanged. The corpus calibration script
(`tools/test/embed_corpus.py`) reads the same file, so the calibration sweep embeds queries as
recall does.
```

### Live-session stage

New leaf `PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/live-session-stage.md`:

```markdown
### Live-session stage

`just stage-integration-test NAME` stages a contained opencode and mempro for a model-in-the-loop
session (`tools/test/stage-integration-test.sh`). The recall session
(`tools/test/recall-session.md`) runs on such a stage.
Stages sit in `mempro-test/` beside the repository, never inside it, so no instruction or opencode
configuration file of the repository's lies above a stage. The justfile names that directory once,
as `STAGE_ROOT`; the staging script, `stage-tmux-up`, `stage-tmux-down` and the `session-*`
recipes take it from there. The stage's preflight fails when opencode loads configuration from
outside the stage's `user-home/`. `stage-tmux-down` ends a stage's tmux server and every process
its panes started, and fails while any of them is still alive.
```

### [Testing as the measurement instrument](PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/index.md)

**As it stands:**

```markdown
- [opencode-in-loop harness](opencode-in-loop-harness.md)
```

**Becomes:**

```markdown
- [opencode-in-loop harness](opencode-in-loop-harness.md)
- [Live-session stage](live-session-stage.md)
```

### [ARCHITECTURE entry point](PROJECT_DOCS/ARCHITECTURE/entry-point.md)

**As it stands:**

```markdown
  - [opencode-in-loop harness](testing-as-the-measurement-instrument/opencode-in-loop-harness.md)
```

**Becomes:**

```markdown
  - [opencode-in-loop harness](testing-as-the-measurement-instrument/opencode-in-loop-harness.md)
  - [Live-session stage](testing-as-the-measurement-instrument/live-session-stage.md)
```

## Code delta

### Live-session stage

**CODE:** The justfile gains one variable, `STAGE_ROOT`, the absolute path of `mempro-test/` in the
repository's parent directory, built with `parent_directory(justfile_directory())` so it holds no
`..` component (the preflight compares opencode's reported paths against the stage path as text).
`stage-integration-test` passes it to the staging script as `MEMPRO_STAGE_ROOT`; `stage-tmux-up`
builds its stage path from it in place of `.devpro-temp`; the `STAGED_SESSION` and `RECALL_SESSION`
command prefixes pass it as `MEMPRO_STAGE_ROOT`.

`tools/test/stage-integration-test.sh`: `check_inputs`, directly after its `NAME` check and before
any other, fails with a message naming `MEMPRO_STAGE_ROOT` when the variable is unset, empty or not
an absolute path; `main` stages at `${MEMPRO_STAGE_ROOT}/NAME`. `tools/test/staged_session.py`:
`stage_for` resolves `NAME` under `MEMPRO_STAGE_ROOT` and raises `StageError` naming the variable
when it is unset or empty.

A new recipe, `stage-tmux-down NAME`, ends a stage's session: it collects the pid of every pane on
tmux socket `NAME` and of each pane process's descendants, kills the tmux server, waits up to 10
seconds for every collected pid to exit, and fails listing any still alive; it does not silence
the kill's stderr. A socket with no server is not an error.

Every text naming the old stage location follows: the script's header comment, the justfile recipe
comments and `[doc]` lines, `staged_session.py`'s module docstring and its `name` argument help,
`tools/test/recall-session.md` (the stage, its `evidence/` and `report.md` now under
`../mempro-test/recall-test/`; the driver's own stage and grade logs stay in `.devpro-temp/`; the
run ends with `just stage-tmux-down recall-test`). `README.md` is the plan's, not this entry's
(see the intent). The scripts' own test scratch (`SCRATCH` in `tools/test/test_*.py`) stays in
`.devpro-temp/`. The repository's `.opencode/` stays where it is: no step renames it.

**TEST:**

- New unit test in `tools/test/test_staged_session.py`, a `TempStage` subclass that creates
  `self.stage.root`, with `MEMPRO_STAGE_ROOT` set or removed per case through
  `unittest.mock.patch.dict(os.environ)`: set to the fixture's temporary directory,
  `stage_for("stage").root == self.stage.root`; unset, and set to the empty string, each raises
  `StageError` whose message names `MEMPRO_STAGE_ROOT`. Unit tier: it is the interface the recipes
  and the grader share. Oracle: the leaf's statement that the recipes take the stage directory from
  `STAGE_ROOT`. Nothing is faked. Fails on a `stage_for` that still resolves under the repository's
  `.devpro-temp/`, and on one that treats an empty root as the current directory, which puts the
  stage back inside the repository.
- New unit test in `tools/test/test_stage_integration.py`, on `ScratchTest` and sourcing the script
  as `StageTreeTest` does: `check_inputs recall-test` with `MEMPRO_STAGE_ROOT` set to a relative
  path exits non-zero, and its stderr names `MEMPRO_STAGE_ROOT`. Oracle: the leaf's statement that
  stages never sit inside the repository, which a relative root resolved from the repository root
  would break. Fails on a `check_inputs` that accepts a relative root.
- Integration, live, run once by the plan, each command's output in
  `.devpro-temp/embed-switch-<recipe>.log`:
  1. `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B just stage-integration-test recall-test` (the chat
     model `tools/test/recall-session.md` section 1 step 1 names), with the repository's
     `.opencode/` in place, exits 0, and its log lists every config source under
     `/Users/benn/projects/mempro-test/recall-test/user-home/`.
  2. `just stage-tmux-up recall-test` exits 0, and `tmux -L recall-test has-session -t recall-test`
     succeeds.
  3. After `tools/test/recall-session.md` section 1 steps 3 to 5 (relay, `mempro-serve`,
     `opencode-mempro`),
     `just session-wait-ready recall-test --run 1` exits 0, which shows the `session-*` prefix
     carries `MEMPRO_STAGE_ROOT`.
  4. The run ends with `just stage-tmux-down recall-test`, which exits 0.

  A step that does not hold stops the plan, and the report quotes the step's failing log line.

  Oracle: the leaf's statements that no repository configuration lies above a stage, that the
  recipes take the stage from `STAGE_ROOT`, and that `stage-tmux-down` leaves no pane process alive.
  Fails on a stage still under the repository, where opencode reports the repository's `.opencode/`
  as a source, and on a recipe prefix that drops `MEMPRO_STAGE_ROOT`.
- No existing test becomes obsolete. The plan runs `just py-test` and `just lint-shell`, each into
  `.devpro-temp/embed-switch-<recipe>.log`; a non-zero exit stops the plan.

### [Store directory layout](PROJECT_DOCS/ARCHITECTURE/storage-and-record-formats/store-directory-layout.md)

**CODE:** `measure.NewService` receives, beside its embedder, the configured embedding model
reference and requested vector length; `internal/memservice/service.go` passes its `Embedding`'s
`Model` and `VectorLength`, and each live test passes the model it hands `model.NewHTTPEmbedder`
with length 0. The cache (`internal/recall/measure/veccache.go`) records the pair in
`manifest.json` on every manifest write. `Reconcile`, before it reads any sidecar, compares the
manifest's recorded pair with the configured one; where the manifest is absent, records no pair
(a manifest written before this change) or records a different model or length, it removes every
file under `threads/` (`.vec` and `.tree` alike) and starts from an empty manifest carrying the
configured pair, so every thread is a full miss and is re-embedded. A matching pair leaves the
cache as today.

**TEST:**

- New table test in `internal/recall/measure/veccache_test.go`, beside `TestVecCache_RoundTrip` and
  on its fixture (`newRecallHome`, `seedThread`, `countingEmbedder`), each case on its own
  `newRecallHome`. Each case is a sequence of service starts on one home, each start waiting for
  the indexer to go idle and closing before the next:
  - model change: `a/one`,0, then `a/two`,0, which re-embeds every one of the thread's texts (its
    chunks and its body) at startup, then `a/two`,0 again, which re-embeds none;
  - length change: `a/one`,0, then `a/one`,256, which re-embeds every text.

  Component tier, through `measure.Service`'s public surface. Oracle: SPEC §8.2.2, "changing it
  invalidates the embedding cache", and the leaf's statement that a cache recording another model
  or length is rebuilt. Setup: the real store adapter and cache directory; the embedder is the
  existing counting wrapper over `model.MockEmbedder`, a collaborator's public interface, and the
  count is the observation. Fails on a key that compares the model only (the length case reuses
  vectors), on a cache that ignores the pair, and on a reconcile that rebuilds but leaves the old
  pair in the manifest (the third start re-embeds again). `TestVecCache_RoundTrip` stays as the
  same-pair control.
- Changed: `TestTreeCache_Service_LoadNotRebuild` (`internal/recall/measure/treecache_service_test.go`)
  becomes a table of two cases on its fixture: session 2 under the same model as session 1 has
  `RebuildTrees` return 0, as today; session 2 under another model has it return 1. Oracle: the
  leaf's "discarded whole, every sidecar with it". Fails on an implementation that keys the `.vec`
  sidecars and the manifest but leaves `.tree` sidecars, whose leaf hashes still match and whose
  node vectors are the old model's.
- New test in `internal/memservice/hostchannel_test.go`, on `newChannelHarness`: a thread is seeded
  with `h.turn` and indexed under `lab/embed-a` through an attached fake plugin (`attachPlugin`),
  the index built and caught up; that service stops and its store closes; a second service under
  `lab/embed-b` opens the same store directory, and its attached fake plugin's `requests()` comes
  to hold purpose-`document` requests for the thread's texts. `newEmbeddingHarness` opens a fresh
  store directory per call, so the test reaches one directory twice through a store-directory
  variant of the harness constructor, built on `memopstest.OpenInClosable` for the first service
  and `memopstest.Reopen` for the second. Integration tier, through the service's HTTP surface.
  Oracle: SPEC §8.2.2, "changing it invalidates the embedding cache". Fails on a `service.go`
  that passes `measure.NewService` a constant in place of the configured model.
- Changed: every other call of `measure.NewService` in `internal/recall/measure`, `internal/turn`,
  `internal/memservice` and `internal/scenarios/sim` tests gains the model and length arguments; no
  expectation changes.

### [Model access and inference telemetry](PROJECT_DOCS/ARCHITECTURE/mechanisms/model-access-and-inference-telemetry.md)

**CODE:** The query instruction moves out of `internal/prompt/embedquery.go` into
`internal/prompt/embedding-query-instructions.json`, embedded with `//go:embed` as
`topic-tag-marker.txt` is. The file is a JSON array of `{"match": <lowercase text>, "prefix":
<text>}` objects; the first entry whose `match` the lowercased model reference contains wins, and
a reference no entry matches leaves the query unchanged. It holds two entries, `match`
`qwen3-embedding` and `match` `qwen3-vl-embedding`, each with the prefix `Instruct: ` followed by
the present `qwen3EmbeddingQueryTask` text followed by `\nQuery:`, with no trailing space; the
constant `qwen3EmbeddingQueryTask` goes. `prompt.EmbeddingQuery` applies the rule over the file.
`tools/test/embed_corpus.py` drops its own `QUERY_INSTRUCTION` and reads the file, applying the
same rule for the model it embeds with (`--model`), so its query texts are the ones
`prompt.EmbeddingQuery` forms for that model. Its `--no-prefix` flag stays, its help text naming
no model: it skips the query prefix the file gives.

`staged_session.py` gains a verb, `query-embed-latency NAME`, run by a new recipe
`session-query-embed-latency NAME`. It reads the stage's mempro log and `capture/`, classes each
`recall.query-embed ms=<n> outcome=<o>` line by whether a chat exchange was in flight at the line's
timestamp (from each capture's request `time` and its response `duration_ms`; the log's timestamps
carry a local offset and the captures' are UTC), and writes the count, median and maximum `ms` and
the count of `outcome=failed` for each class to `evidence/query-embed-latency.json` in the stage. It
reports and does not judge: it exits 0 whenever it can read the stage.

The query timeout and the rest of the leaf are unchanged.

**TEST:**

- New table test `internal/prompt/embedquery_test.go`: `Lab/QWEN3-Embedding-8B` and
  `lab/Qwen3-VL-Embedding-8B` give a result that differs from the query and ends with it;
  `nomic-embed-text` and `text-embedding-3-small` give the query unchanged. No instruction text is
  copied into the test. Unit tier: an interface. Oracle: the leaf's rule. Fails on the present
  substring match, under which the VL reference's query goes out bare, and on a match that is case
  sensitive.
- `TestQueryAndDocumentEmbedDifferently` stays unchanged as the plumbing test.
- New test file `tools/test/test_embed_corpus.py` (found by `just py-test`'s discovery): for each entry in
  `internal/prompt/embedding-query-instructions.json`, the script's query text for a model
  reference containing the entry's match is the entry's prefix followed by the query, and for
  `nomic-embed-text` it is the query alone. Oracle: the leaf's statement that the sweep embeds
  queries as recall does. Fails on a script that keeps an instruction of its own.
- New unit test in `tools/test/test_staged_session.py`, on `TempStage`: a stage whose log holds two
  `recall.query-embed` lines, one inside a capture's request window and one outside every window,
  and a third with `outcome=failed`, gives counts, median and maximum per class and a failed count
  equal to those of the lines as written. Oracle: the lines and captures the test writes. Fails on
  a classing that compares local and UTC timestamps as text, and on one that ignores
  `duration_ms`.
- Measurement, live, run once by the plan after the recall session (next entry), into
  `.devpro-temp/embed-switch-session-query-embed-latency.log`: `just session-query-embed-latency
  recall-test`, run only after the recall session passes. Its `evidence/query-embed-latency.json`
  goes to the plan's report and its commit, set against the leaf's 2-second query bound, and the
  finding goes to ROADMAP B21 (see the intent), which owns any change to that bound. No result of
  it stops the plan.

### [Recall candidates](PROJECT_DOCS/SPEC/3-core-algorithms/3.4-recall-matching/recall-candidates.md)

**CODE:** The live embedding model becomes `Qwen3-VL-Embedding-8B`: the justfile's
`LIVE_EMBEDDING_MODEL` default, and `DEFAULT_MODEL` in `tools/test/embed_corpus.py`, with the texts
naming the old model as the one in use (the docstrings of `embed_corpus.py` and
`internal/scenarios/sim/sim_embed_test.go`). Recorded fixtures that captured the old model's name
(`tools/test/testdata/staged_session/`) stay as recorded. The embedding calibration sweep's cutoffs
(`embedThresholds`, `internal/scenarios/recall_embed_corpus_test.go`) widen to 0.30 through 0.90 in
steps of 0.05, so the swept range brackets every cosine bar. The `recall-corpus-test` recipe's
`-run` pattern widens from `Corpus` to `Corpus|Embed`, so it runs
`TestRecallMadlibs_EmbedCalibration` and `TestRecallMadlibs_EmbedRanking`, which `Corpus` does not
select; the calibration test is the one that writes the sweep's metrics file.

The three cosine bars are then set from `just recall-embed-data` followed by `just
recall-corpus-test` on the new model, by these rules:

- the relevance floor `scoring.DefaultCosineThreshold` is the cutoff with the highest F1 averaged
  over synonym depths 1 to 4, the higher cutoff on a tie;
- the auto-fetch bar `recallAutoCosine` (`internal/turn/recall.go`) is the lowest cutoff whose
  precision is at least 0.95 at each of synonym depths 1 to 4;
- `scoring.ClearlyRelated` takes the auto-fetch bar's value.

The plan stops after the sweep and before any constant changes when no cutoff meets the precision
rule, when the auto-fetch bar is not above the floor, or when the auto-fetch bar is other than
0.75; its report gives the sweep's matrix and the measured values. The sweep's evidence is kept: its
`test/rundata/recall-fidelity-embedding.metrics.json` is committed as
`internal/scenarios/testdata/recall_calibration/qwen3-vl-embedding-8b.metrics.json`, and
`internal/scenarios/testdata/recall_madlibs/embeddings.json` (written by `just recall-embed-data`,
gitignored) is copied to `.devpro-temp/calibration/qwen3-vl-embedding-8b/embeddings.json`,
untracked for its size and regenerable by `just recall-embed-data`. Each constant's comment states
the new measurement in place of the old and cites the committed metrics file.

An auto-fetch bar other than 0.75 changes `recall.cosine-auto-threshold` in this leaf and in SPEC
§2.6.1, so two SPEC delta entries carrying the measured value are entered in this design once the
user accepts them, and the constants change only after that.

**TEST:**

- Measurement, live, run once by the plan, into `.devpro-temp/embed-switch-recall-embed-data.log`
  and `.devpro-temp/embed-switch-recall-corpus-test.log`: the sweep above, whose matrix the plan
  reports.
- Integration, live, run once by the plan on the moved stage: the recall session
  (`tools/test/recall-session.md`) with the new bars, graded by `just session-grade-recall
  recall-test`. Oracle: this leaf's statement that a candidate at or above the cosine auto-fetch
  bar is fetched into the request. Passing is exit 0; a failure is reported with the report's first
  failing check and its class. A FAIL or a setup failure stops the plan before the latency
  measurement.
- Integration, live, run once by the plan: `just recall-returns-evicted-thread`, `just
  integration-test` and `just sim-completeness-rung`, each against the new model, each into
  `.devpro-temp/embed-switch-<recipe>.log`. A non-zero exit from any of them stops the plan.
- The committed simulation baselines (`internal/scenarios/testdata/baselines/sim-1d.json`,
  `sim-1w.json`) are recorded with embedding off (`_sim-baseline-run` passes
  `-sim.live-embedding=false`), so no baseline is re-recorded. The plan runs `just DURATION=1d
  sim-fidelity` into `.devpro-temp/embed-switch-sim-fidelity.log`; a non-zero exit stops the plan.
- Changed: the unit tests whose vectors are built to score inside a band between the bars
  (`internal/recall/scoring/descend_test.go`, `internal/recall/scoring/scanchunks_test.go`) build
  them from `scoring.DefaultCosineThreshold` and `scoring.ClearlyRelated`, aiming at the band's
  midpoint, in place of their literal magnitudes; `internal/recall/measure/exhaustive_internal_test.go`
  builds its vectors to score below `scoring.ClearlyRelated` read from the constant, and its
  comment stops naming 0.75.
