# Decisions for the user at approval

Nothing written settled these; the user approved the plan with each proposed answer ("yes") and
named the cold-read directory.

- **Cold-read directory and reader model.** `cold-read.sh` needs `DEVPRO_COLD_READ_DIR`, an existing
  directory outside the project holding no instruction file; it is unset here
  (`echo $DEVPRO_COLD_READ_DIR` → empty). Proposed: the user names the directory, and the session
  sets it before cold read 1; `DEVPRO_COLD_READ_MODEL` stays unset, so the readers run on their
  agents' default model. **Answered:** `DEVPRO_COLD_READ_DIR=/Users/benn/projects/mempro-test`, the
  out-of-tree test directory (`../mempro-test/` from the repository), which opencode staging will
  share; no instruction file sits in it or above it.
- **Re-baselining the simulation (B21).** CONVENTIONS names no approver for a baseline change
  (`git grep -n -i baseline -- PROJECT_DOCS/CONVENTIONS` → no output). Proposed: B21 runs
  `just DURATION=1d sim-baseline` when `sim-fidelity` fails only on the metrics B21 lists for
  B7–B11, and records each moved metric, old → new,
  with the item that moved it, in its commit body (precedent: `3b7133d`, "sim baselines
  re-recorded"); any other difference blocks.
- **New read surfaces for the grader (B15, PR-54 R11-F4).** No existing surface gives either fact:
  no `mempro` verb prints the active set (`grep -n 'Use:' cmd/*.go` → `thread show` prints a
  registry record, which holds no active-set membership), and no event line records a completed
  embedding flush (`git grep -n LogCategoryRecall -- internal/recall/measure/measure.go` → error,
  backlog and diagnostic lines only). Proposed: the service logs `recall.indexed thr=<id>` on a
  completed flush, and ARCHITECTURE states `working-set.json`'s `active_threads` as the active
  set's read surface. Declined: B15 is dropped, and B16 leaves the grader's two reads as they are.

