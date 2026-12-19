# Commit cadence (`PROJECT_DOCS/ARCHITECTURE/mechanisms/crash-recovery-and-the-turn-and-history-repositories/commit-cadence.md`, new leaf)

```
#### Commit cadence

How the git backend realizes SPEC §3.11's commit points and permanent history, §3.8's cold storage
and §8.3's validation. Two git repositories track the one store working tree at two cadences:

| Repository | git-dir | cadence | role |
|---|---|---|---|
| **turn repository** | `.git-daily/` | per-turn | today's fine-grained recovery points; **deleted and recreated at each day rollover**; never career history; its loss is never content loss — it is recreated from the store working tree, and a corrupt one never prevents an open |
| **history repository** | `.git/` | per-day | permanent history — one day-commit per day + permanent archive commits (~365 day-commits/year); irreplaceable |

- **Per turn:** each turn commits its writes to the turn repository at turn close (SPEC §3.11
  "Per-turn" bounds its cost; see "Turn transaction and journal").
- **Per day:** the day rollover writes exactly one day-commit to the history repository (an empty
  day still yields one) plus the day's archival commits; an archival batch adds a bounded number of
  commits, not one per thread. The turn repository is removed only after the day's content is in
  the history repository, and recreating it costs in proportion to the live store, not to the
  length of career history (see "Day rollover").
- **Checkpoint:** a commit of the whole store working tree, hand-edits included, to the turn
  repository, at a clean service-run stop and after a project is created. A hand-edit is committed
  at the next checkpoint or day rollover, not with the next turn.
- **Log-only changes:** the event log under `logs/` is tracked, and a `store.*` line is written
  after the commit point it records, so a line records only what happened. A change confined to
  `logs/` does not make the store working tree dirty: a checkpoint, or any commit that a dirty tree
  gates, sees a clean tree and stays a no-op. The log bytes ride in the next real commit or the day
  commit. A torn turn's reset re-appends them (recovery case 4), so they survive a rollback.
- **Tracked-file content** is held in the store working tree and the turn repository only; the
  history repository never holds it.
- **Packing:** both repositories are packed automatically as they grow (see "Mechanism names").
- **Validation:** every day-commit and archival write to `.git/` is validated first
  (history-writer rule, see "Repository invariants"); turn-repository commits are checked neither
  by `mempro verify`'s checks nor by the derived-freshness check.
- **Ownership:** `mempro init` runs `git init`, and the memory service commits with no user ack and
  no model. No git pre-commit hook is installed: a human who runs `git commit` inside the store
  directory is operating outside the memory service and owns the consequences.
```

