# [§4.5.8 Startup recovery after unclean shutdown](../../PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)

**As it stands:**

```markdown
The on-disk signals recovery reads and how it classifies them: ARCHITECTURE "Crash recovery and the
turn and history repositories" (git) and "SQLite backend" (SQLite).
```

**Becomes:**

```markdown
The on-disk signals recovery reads and how it classifies them: ARCHITECTURE "SQLite backend".
```

**As it stands:**

```markdown
Under the git backend, a hand-edit to an authoritative file is committed at the next checkpoint ([§3.11](../../3-core-algorithms/3.11-memory-store-commit-cadence/index.md)) or day
rollover, not with the next turn. Recovery never reverts it, except where a torn turn's reset covers its file; its bytes are then preserved in quarantine first ((4), [§2.1](../../2-data-model/2.1-storage-layout/index.md)). Recovery never re-drives the model.
```

**Becomes:**

```markdown
A turn's writes reach a commit point together or not at all ([§3.11](../../3-core-algorithms/3.11-memory-store-commit-cadence/index.md)). Recovery never re-drives the model.
```

**As it stands:**

```markdown
Startup recovery classifies the on-disk state and repairs it idempotently: a torn turn is rolled
back to the last committed turn (under the git backend, after its dirty bytes, a hand-edit's
included, are quarantined, and a hand-edit is never reset outside a torn turn); an interrupted day
rollover or archival is completed forward; a crash during recovery converges on re-run; an archive entry that
```

**Becomes:**

```markdown
Startup recovery classifies the on-disk state and repairs it idempotently: a torn turn is rolled
back to the last committed turn; an interrupted day
rollover or archival is completed forward; a crash during recovery converges on re-run; an archive entry that
```

**As it stands:**

```markdown
**Startup recovery reports once**: the repairs made, any paths quarantined-and-restored (empty on
the normal path), and any completion left pending.

###### Quarantine-never-delete

Under the git backend, recovery never deletes authoritative bytes it cannot re-derive. The
torn-turn debris removal and the persistent-verify-failure posture of (5) both **quarantine byte-exact
under `recovery/quarantine/<stamp>/`** before any removal or scoped restore, and report the moved
paths. An offending path absent from the restore source is quarantined and removed.
```

**Becomes:**

```markdown
**Startup recovery reports once**: the repairs made and any completion left pending.
```

**As it stands:**

```markdown
thread registry integrity validation. The git backend's two repositories: ARCHITECTURE "Commit
cadence"; the SQLite backend's tables: ARCHITECTURE "SQLite backend".
```

**Becomes:**

```markdown
thread registry integrity validation. The store's tables: ARCHITECTURE "SQLite backend".
```

**As it stands:**

```markdown
composition no longer needs ([§3.9.1](../../3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)), seals the day into permanent history (under the git
backend, overnight hand-edits included) and rebuilds derived records. It loses no authoritative
```

**Becomes:**

```markdown
composition no longer needs ([§3.9.1](../../3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)), seals the day into permanent history
and rebuilds derived records. It loses no authoritative
```

**As it stands:**

```markdown
Under the git backend, if the day's integrity checks still fail after one re-run, the offending
paths are preserved byte-exact under `recovery/quarantine/<stamp>/` and restored from permanent
history, never by resetting the whole store; if the checks still fail, the memory service refuses to
open, and its report names the quarantine directory. Under the SQLite backend, whose records have
no hand-edit surface, a failed check leaves the day unsealed and the memory service refuses to open,
naming the failed check.
```

**Becomes:**

```markdown
A failed integrity check leaves the day unsealed, and the memory service refuses to open, naming
the failed check.
```

**As it stands:**

```markdown
- **Intra-day derived staleness — by design.** Derived files may lag between day rollovers; the
  rollover leaves them fresh. Under the git backend, a hand-edit reaches them after the next full
  commit of the store working tree.
```

**Becomes:**

```markdown
- **Intra-day derived staleness — by design.** Derived records may lag between day rollovers;
  the rollover leaves them fresh.
```

**As it stands:**

```markdown
Every point at which a crash can strike the turn, day rollover, archival and recovery sequences,
under each backend, is exercised. After each crash: the full invariant suite holds; loss
```

**Becomes:**

```markdown
Every point at which a crash can strike the turn, day rollover, archival and recovery sequences
is exercised. After each crash: the full invariant suite holds; loss
```

