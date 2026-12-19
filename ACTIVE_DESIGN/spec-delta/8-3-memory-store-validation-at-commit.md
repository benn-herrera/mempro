# [§8.3 Memory store validation at commit](../../PROJECT_DOCS/SPEC/8-bootstrap-and-lifecycle/8.3-memory-store-validation-in-automatic-git-operations/index.md)

**As it stands:**

```
### 8.3 Memory store validation in automatic git operations

The memory service owns the store directory's git repositories: it initializes them on first run
and commits authoritative changes itself, with no user ack and no model. Every day-commit and
archival write to `<store-dir>/.git/` leaves the memory store structurally sound (what
`mempro verify` checks), and every day rollover and archival batch leaves its derived files fresh (what `mempro index check` checks).
Turn-repository commits are checked by neither.

Contents:

- [§8.3 No git pre-commit hook is installed](no-git-pre-commit-hook-is-installed.md)
```

**Becomes:**

```
### 8.3 Memory store validation at commit

The memory service owns the memory store's commits: it initializes the store on first run and
commits authoritative changes itself, with no user ack and no model. Every write to permanent
history leaves the memory store structurally sound (what `mempro verify` checks), and every day
rollover and archival batch leaves its derived records fresh (what `mempro index check` checks). A
turn's commit point is checked by neither.
```

