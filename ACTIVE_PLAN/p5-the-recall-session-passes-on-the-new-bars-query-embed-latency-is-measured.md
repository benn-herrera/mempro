# P5 The recall session passes on the new bars; query-embed latency is measured

- **Lifetime:** persistent. **Rating:** expert (driving a live session).
- **Implements:** the recall-session item of [Recall candidates](../ACTIVE_DESIGN.md#recall-candidates)
  and the measurement item of [Model access and inference telemetry](../ACTIVE_DESIGN.md#model-access-and-inference-telemetry-1).
- **Facts:** the B21 sentence to replace, in ROADMAP ticket "B21. The embedding query runs on the
  composition's critical path.": "Re-measure the 2-second bound from the `recall.query-embed` lines
  (`ms=`, `outcome=`) first." `git grep -n -F 'Re-measure the' -- ROADMAP.md` → one line,
  ending `wording. Re-measure the` (`ROADMAP.md:479` while this plan was drafted; the file is
  being edited, so find it by the search); the sentence runs onto the next line.
- **Scope:** `ROADMAP.md` (the B21 sentence; the retired ticket). The stage `../mempro-test/recall-test/`
  is outside the repository and is not committed.
- **User direction:** step 1's recall session ran and graded FAIL (rollover): the chat model
  emitted no topic tag, so `thr_1` never left the active set. Topic tagging is replaced by ROADMAP
  A13, so the run is not repeated and does not gate P5. Step 2 reads that run's stage as it stands.
- **Parts, in order:**
  1. The session runs `tools/test/recall-session.md` itself, end to end on stage `recall-test`.
     Its grade step, `just session-grade-recall recall-test`, must exit 0. **Stop** on a FAIL or a
     setup failure; the report gives the report's first failing check and its class. The guide's
     run ends with `just stage-tmux-down recall-test`, which must exit 0.
  2. The session runs `just session-query-embed-latency recall-test`, into its log; it must exit 0.
  3. `devpro:prompt-engineer`, after step 2 exits 0, given
     `../mempro-test/recall-test/evidence/query-embed-latency.json`: replace the B21 sentence with
     the measurement's finding alone — whether queries embedded while a chat exchange was in flight
     exceed the 2-second bound. It runs only its own edit; the runs above are not repeated.
- **Failure before the change completes:** none new; the checks are the grader and the latency
  verb, which P1 and P3 tested.
- **Retires:** ROADMAP ticket "Embedding model: Qwen3-VL-Embedding-8B."
- **Done-line** (the session, after step 3 returns): `just roadmap-check` passes. The exits of
  steps 1 and 2, recorded in their logs, stand for the grader and the latency verb; neither is run
  a second time. The commit body carries `evidence/query-embed-latency.json`'s figures against the
  2-second bound.

