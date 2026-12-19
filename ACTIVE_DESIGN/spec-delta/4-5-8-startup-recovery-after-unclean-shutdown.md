# [§4.5.8 Startup recovery after unclean shutdown](../../PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)

**As it stands:**

```
files (`spine.jsonl`, thread files, logs). (This is distinct from the restore of an archived thread,
```

**Becomes:**

```
records (the thread registry, threads, logs). (This is distinct from the restore of an archived thread,
```

**As it stands:**

```
**reconciles derived state against the authoritative files**
```

**Becomes:**

```
**reconciles derived state against the authoritative records**
```

**As it stands:**

```
A hand-edit to an authoritative file is committed
```

**Becomes:**

```
Under the git backend, a hand-edit to an authoritative file is committed
```

**As it stands:**

```
Startup recovery classifies the on-disk state and repairs it idempotently: a hand-edit is never
reset outside a torn turn; a torn turn is reset to the last committed turn after its dirty bytes, a hand-edit's included, are quarantined; an
interrupted day rollover or archival is completed forward; a missing turn repository is normal,
never a sign of data loss; a crash during recovery converges on re-run; an archive entry that
```

**Becomes:**

```
Startup recovery classifies the on-disk state and repairs it idempotently: a torn turn is rolled
back to the last committed turn (under the git backend, after its dirty bytes, a hand-edit's
included, are quarantined, and a hand-edit is never reset outside a torn turn); an interrupted day
rollover or archival is completed forward; a crash during recovery converges on re-run; an archive entry that
```

**As it stands:**

```
Recovery never deletes authoritative bytes it cannot re-derive. The
```

**Becomes:**

```
Under the git backend, recovery never deletes authoritative bytes it cannot re-derive. The
```

**As it stands:**

```
##### (5) The two repositories and the day rollover

**The store working tree is the truth; the turn repository is disposable.** Every authoritative byte of a live thread
is a file under the store directory; an archived thread's bytes are in the history repository only ([§3.8.1](../../3-core-algorithms/3.8-cold-storage/3.8.1-mechanism.md)); git is a recovery-point index over those files. Two git
repositories track the one store working tree at two cadences:

| Repository | git-dir | cadence | role |
|---|---|---|---|
| **turn repository** | `.git-daily/` | per-turn | today's fine-grained recovery points; **deleted and recreated at each day rollover**; never career history |
| **history repository** | `.git/` | per-day | career history — one day-grain commit per day + permanent archive commits (~365 day-commits/year); irreplaceable |

Archival and the day rollover never reset the store working tree; only torn-turn recovery does, and
only to the last committed turn. A day is committed to the history repository at most once, however
often a crashed rollover re-runs. The turn repository is removed only after the day's content is in
the history repository. History repository HEAD always passes thread registry integrity validation:
every write to it is validated first. Neither repository sees the other's git directory as
untracked content.
```

**Becomes:**

```
##### (5) Permanent history and the day rollover

An archived thread's bytes are in permanent history only ([§3.8.1](../../3-core-algorithms/3.8-cold-storage/3.8.1-mechanism.md)). Archival and the day
rollover never roll back authoritative records; only torn-turn recovery does, and only to the last
committed turn. A day is sealed into permanent history at most once, however often a crashed rollover
re-runs. Every write to permanent history is validated first, so its latest state always passes
thread registry integrity validation. The git backend's two repositories: ARCHITECTURE "Commit
cadence"; the SQLite backend's tables: ARCHITECTURE "SQLite backend".
```

**As it stands:**

```
startup recovery. It archives under size pressure ([§3.8](../../3-core-algorithms/3.8-cold-storage/index.md)), settles excerpt storage ([§2.3](../../2-data-model/2.3-thread-file-format-threads-thr-id.md)), drops
tracked-file content composition no longer needs ([§3.9.1](../../3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)), commits the day (overnight hand-edits
included) to the history repository, rebuilds derived files and recreates the turn repository. It
loses no authoritative content except what archival moves to the history repository and what file
retention deletes on purpose; excerpt moves are lossless and every excerpt stays readable
throughout.

###### Lifecycle git tags

After the day's commit, the history repository gains a tag for each thread created, closed or
archived and each project created, named `<kind>/<id>/<event>_<stamp>` (e.g.
`thread/thr_42/created_2026-05-08T03-12-00Z`), so names sort chronologically;
`git show <tag>:spine.jsonl` reads the store as it stood then. A life event on an earlier day on which no rollover ran is not tagged. A tagging fault never fails the
day's commit.

###### Roll-forward completion (crash inside the day rollover)

A crash inside the day rollover is completed forward at the next open, never by resetting the store
working tree. The completion does everything an uninterrupted rollover would, archival included,
and never duplicates an archival commit.

###### Each day committed once

Each completed day is committed to the history repository at most once, whatever the crash and
re-run timing.
```

**Becomes:**

```
startup recovery. It archives under size pressure ([§3.8](../../3-core-algorithms/3.8-cold-storage/index.md)), drops tracked-file content
composition no longer needs ([§3.9.1](../../3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)), seals the day into permanent history (under the git
backend, overnight hand-edits included) and rebuilds derived records. It loses no authoritative
content except what archival moves to permanent history and what file retention deletes on purpose;
every excerpt stays readable throughout. Each thread's and project's life events are recorded with
the sealed day ([§2.1](../../2-data-model/2.1-storage-layout/index.md)); a fault recording one never fails the seal.

###### Roll-forward completion (crash inside the day rollover)

A crash inside the day rollover is completed forward at the next open, never by rolling back
authoritative records. The completion does everything an uninterrupted rollover would, archival
included, and never archives a thread twice.

###### Each day sealed once

Each completed day is sealed into permanent history at most once, whatever the crash and re-run
timing.
```

**As it stands:**

```
###### Quarantine-and-proceed (persistent verify failure)

If the day's integrity checks still fail after one re-run, the offending paths are preserved
byte-exact under `recovery/quarantine/<stamp>/` and restored from the history repository, never by
resetting the whole store working tree. If the checks still fail, the memory service refuses to
open, and its report names the quarantine directory.

**Turn-repository init.** Recreating the turn repository costs in proportion to the live store, not
to the length of career history.
```

**Becomes:**

```
###### Persistent integrity failure at the day rollover

Under the git backend, if the day's integrity checks still fail after one re-run, the offending
paths are preserved byte-exact under `recovery/quarantine/<stamp>/` and restored from permanent
history, never by resetting the whole store; if the checks still fail, the memory service refuses to
open, and its report names the quarantine directory. Under the SQLite backend, whose records have
no hand-edit surface, a failed check leaves the day unsealed and the memory service refuses to open,
naming the failed check.
```

**As it stands:**

```
- **Turn-repository loss — never content loss.** Deleted, lost, corrupted, or absent, the turn
  repository is recreated from the store working tree, and a corrupt turn repository never
  prevents an open.
- **History-repository loss — unrecoverable.** A missing/corrupt **history repository** is
  **refuse-to-open + surface**, never auto-recreated.
```

**Becomes:**

```
- **Permanent-history loss — unrecoverable.** Missing or corrupt **permanent history** is
  **refuse-to-open + surface**, never auto-recreated.
```

**As it stands:**

```
  rollover leaves them fresh. A hand-edit reaches them after the next full commit of the store
  working tree.
```

**Becomes:**

```
  rollover leaves them fresh. Under the git backend, a hand-edit reaches them after the next full
  commit of the store working tree.
```

**As it stands:**

```
A store with no recovery history (new, or written before the turn repository existed) is adopted
into the history repository on first open, after structural validation.
```

**Becomes:**

```
A store with no permanent history (new, or written before permanent history existed) is adopted
into permanent history on first open, after structural validation.
```

**As it stands:**

```
Every point at which a crash can strike the turn, day rollover, archival, recovery and
turn-repository init sequences is exercised. After each crash: the full invariant suite holds; loss
is ≤1 turn versus a pre-crash oracle; journal bytes are recovered exactly; day-rollover and archival
paths do not reset the store working tree; exactly one day-commit exists per day; and a second
```

**Becomes:**

```
Every point at which a crash can strike the turn, day rollover, archival and recovery sequences,
under each backend, is exercised. After each crash: the full invariant suite holds; loss
is ≤1 turn versus a pre-crash oracle; journal bytes are recovered exactly; day-rollover and archival
paths roll back no authoritative record; exactly one sealed day exists per day; and a second
```

