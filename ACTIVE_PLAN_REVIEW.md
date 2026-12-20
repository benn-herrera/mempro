# Post-plan review — switchable SQLite memory-store backend

Reviewed: the diff `e1d3b0c..HEAD`, against the project documents and the design. Reviewers:
`devpro:go-coder`, `devpro:architect`, `devpro:python-coder`, `devpro:shell-dsl-coder`,
`devpro:tech-writer`, `devpro:prompt-engineer`. Their full reviews are in `.devpro-temp/p28-review-*.md`;
this document merges them, one finding per root cause, with every reviewer that raised it.

Sound, per the reviewers: the port is enforced by Go's internal rule and `internal/memops/backend`
is the only non-test importer of either adapter; shared rules are defined once outside both
adapters; one contract suite binds both backends; `CommitTurn`/`Reconcile` crash ordering and the
day seal as one transaction hold; the grader's exit-code contract and stdlib/3.9 constraints hold;
the staging script's key handling, quoting and bash 3.2 portability hold.

## Critical

**R1. SQLite `Verify` reports a restored thread as corrupt after the next day seal.**
`internal/memops/sqliteadapter/seal.go` `archivedRows` (≈:543-561) hashes a thread's latest
history rows, not the rows captured at archival; after `RecoverThread`, the next seal copies the
restored rows into history and `Verify` (≈:869-882) reports a hash mismatch on a healthy store.
Contradicts SPEC §3.8.1/§8.3 and ARCHITECTURE "SQLite backend" ("before its tombstones").
Untested: the contract suite never seals and verifies after a restore;
`sqliteadaptertest.CorruptArchivedBytes` corrupts exactly as restore-then-seal does. Fix: record
how far the archival's history capture reached and hash rows up to it; contract case archive →
restore → next seal → `Verify` clean. (go-coder C1, architect C1)

## Warnings — code

**R2. A missing `[store] backend` setting makes an existing SQLite store unopenable.**
`internal/memops/backend/backend.go` (≈:63-78) treats an absent setting as git and refuses a
SQLite store, against SPEC §8.2.2 ("a store directory keeps the backend it was created with";
refusal is for a setting naming another backend). (go-coder W1)

**R3. SQLite turn transaction lifecycle.** The turn transaction takes the first write's context
(`sqliteadapter.go:190`): cancelling it rolls back the whole turn, and the savepoint undo runs on
the same context; `CommitTurn`'s commit and disarm, and `ReleaseTurn`'s check-then-act, sit under
separate locks. Latent while `memservice` uses `context.WithoutCancel` and serializes calls.
(go-coder W2, W3; architect W4)

**R4. Failed first `init` under SQLite is not repairable.** A partial `mempro.db` without
`store_state` makes `HomeFormat` error, which blocks `init`. (go-coder W5)

**R5. Torn-only journal handled differently by backend.** SQLite writes a different artifact and
logs no recovery event. (go-coder W6, architect note)

**R6. Port surface still names git.** `internal/memops/memops.go` docs describe git deletion
commits, `thread.md`, `autogit.GC`, "a future SQLite adapter", "Folds in store.X";
`ArchiveResult.CommitHash` and `RecoveryReport.AdoptCommit` are on the port but not in
ARCHITECTURE's concession list (`CommitHash` has no reader outside the git adapter). (architect W1,
W2; go-coder note)

**R7. Crash points walked under one backend only.** `turn.postJournalPreCanonical` and
`turn.betweenCanonicalRenames` (in `internal/turn`) run only under git; SPEC §4.5.8 (9) says every
crash point is exercised under each backend. (architect W3)

**R8. Checkpoint after project creation is stated but not done** (SPEC §3.11, "Commit cadence");
neither backend takes it. (architect W5; ROADMAP B26 already records it for git)

**R9. SQLite permanent-history writes skip validation** SPEC §8.3 requires (seal, standalone
archival). (architect W6)

**R10. `Close` on the port is never called outside tests.** (go-coder W4)

## Warnings — tooling

**R11. Grader crashes on malformed `thread show` output.** `tools/test/recall_session.py:260`
`json.loads` on exit-0 output that is not one object raises and skips `report.md`/`evidence/`.
Parse and validate in `staged_session.thread_show`, raising `StageError`; return the raw line too.
The setup-check id is a local literal copied into four tests — make it a module constant.
(python W1, W2)

**R12. Staged opencode config loses owner-only permissions.** `tools/test/stage-integration-test.sh`
(≈:122-123) rewrites the key-bearing staged `opencode.jsonc` via redirect + `mv`, 0600 → 0644. Fix:
`umask 077` around the rewrite. (shell W1)

**R13. Staging uncomment step untested; failures surface late.** A malformed result shows only as
the 90 s model-list timeout; the awk runs inside `< <(...)` (exit masked). (shell W4, N4)

**R14. `STORE_BACKEND` silently ignored by some sim recipes** (`sim-completeness-rung`,
`sim-tokenceiling-rung`, the slow-sim recipe). (shell W3)

**R15. Staging header comment stale** (`:8-10`: only `mempro serve` gets the stage HOME; `init`
does too now). (shell W2)

## Warnings — documents

**R16. README omits the new user surface.** No `[store] backend` setting (behaviour, refusal),
no `mempro thread show`, no `STORE_BACKEND` / `MEMPRO_LIVE_EMBEDDING_*` / key-file convention in
the build and sim tables; "Memory is plain text in git" (`README.md:388`) and the `.git-daily`
demo check (`:219-221`) are git-only; `tools/test/recall-session.md` lacks the new prerequisites
(second embedding endpoint and key, the provider block, `STORE_BACKEND=sqlite`). (tech-writer
W1–W6)

**R17. Project documents left stale by the change.**
- ROADMAP tickets cite `internal/verify/verify.go` (`ROADMAP.md:553`, `:565`, `:572`), now
  `internal/verify/records.go`. (docs C1)
- SPEC §9.1 version-lines (13, 18, 26, 28) name `version.toml` and "resets the store working
  tree"; SQLite keeps the format in the database. (docs C2)
- ARCHITECTURE `key-abstractions.md:15` says "One adapter"; rows 5-6 describe git storage
  unlabelled. (docs C3)
- Module map `cmd/` row omits `thread` and says every opening verb goes through `openHome`
  (`thread show` uses `openStore`, no recovery); `internal/atomicfile` row stale. (docs C4,
  architect note)
- SPEC §3.9.1:37 still names `symbols.jsonl`. (docs W1; session)
- "Commit cadence" states tracked-file content never enters history as current, while the
  thread-directory leaf marks it out of date. (docs W4)
- SPEC §2.4/§2.5.1/§2.5.2 format pointers lack "SQLite backend"; §4.5.8 (1) points only to git
  recovery. (docs W6, W7)
- One validation rule stated three times (SPEC §8.3, "Commit cadence", "Automatic vs
  model-controlled"). (docs W5)
- SPEC §3.11 "compacted automatically as it grows" is unsettled under SQLite (`MaybeGC` no-op, no
  `VACUUM`). (docs, for architect)

**R18. ROADMAP tickets the work accomplished or whose gate has passed.** The
`store.ThreadTurnWindow` ticket is done (P4); B27 and the Qwen3-VL ticket wait on the SQLite live
recall session, which passed at `0721cb2`. (docs W2, W3)

## Measurement

**R19. `Verify` cost grows with the archive.** The 28-day sim (git backend, `TestSim` 3382.84 s,
was 3449.00 s before the plan) recorded `verify_ms` per invariant sweep rising roughly linearly from
20.7 ms to 2791.4 ms by day 28, because `Verify` re-hashes every archived thread's bytes. Linear
extrapolation puts it near 12 s at four months. The design deferred a depth option until a
measurement showed `Verify` slow; this is that measurement, for the user to weigh.

## Notes (no burndown item proposed unless grouped above)

- Digest project-selection fallback written in both backends, differently. (go-coder, architect)
- Two atomic-write helpers; a second git-adapter constructor; discarded returns at `seal.go:219`,
  `compose.go:31`; comments citing history ("SOLUTION principle 7", "TODO(phase-2-yaml)").
  (go-coder)
- `cmd/store_backend_test.go:18` imports `sqliteadapter` directly. (architect)
- A no-write crashed turn reports as torn; newest-first walk can see a write between pages
  (latent under serialized calls). (go-coder)
- Python: redundant `text=True`; untested timeout path; weak `assertNotEqual`. Shell: preflight
  key vs config `apiKey` may diverge; `LIVE_ENV` hard-codes `reaper.key`; no shellcheck recipe.
  README: pinned sqlite version in the acknowledgments rots.

## Process observations from execution (for the burndown to weigh)

- Plan text should say which package adds a name when one package's tests need it (P20 added
  `backend.SQLite` before P21).
- CONVENTIONS "Dependencies": `just add-dependency` must run after the first import exists; the
  recipe's tidy step drops a module nothing imports.
- A plan Check regex must use only ERE that `git grep -E` supports (no `\b`) and be shown to
  return lines against `HEAD` (P19's Check could not fail).
- The staged `mempro init` ran with the caller's HOME (fixed in P27); P16's staging change was
  unexercised until P27 by design.
- Live staged sessions need a tmux server started from Terminal; an existing server on the default
  socket (here one from Dec 18) is reused by `tmux-up.command` and lacks the Local Network
  permission. The run used a separate socket (`tmux -L recall`).
- Query embeds on imp still hit the 2 s cap three times during 1a's long tool loop (all other
  embeds 0.2–1.1 s).
