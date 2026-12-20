# [Event log format](../../PROJECT_DOCS/ARCHITECTURE/testing-as-the-measurement-instrument/event-log-format.md)

**As it stands:**

```markdown
| `recovery` | (startup recovery, see "Crash recovery and the turn and history repositories"; forensic) `begin`, `complete` (`cells=` lists the recovery cases hit; `reset=`, `stamped=`, `unrepairable=`), `pending` (`op=`, `day=` — a rollover or archival completion left pending), `rollback` (torn-turn reset — `turn=`, `reverted=`, `debris=`), `journal-recovered` (preserved in-flight bytes — `turn=`, `records=`, `path=` the artifact's file name), `morning-init` (`baseline=`, `rebuilt=`), `adopt` (case 12 greenfield/legacy), `stamp-repaired` (case 9), `unrepairable` (archive entry stays refused — `thr=`, `reason=`), `quarantined` (byte-exact preserved path), `log-tail-repaired` |
| `barrier` | (day rollover steps, see "Day rollover"; forensic) `begin` (`day=`), `archived` (archival step — `day=`, `count=`), `folio-settled` (excerpt-storage step, once per rollover — `day=`, `threads=`, `bound=`, `unbound=`: excerpts moved into / out of bundles), `folio-skip` (excerpt-storage step left an excerpt where it was — `thr=`, `name=`, `reason=too-large\|conflict\|unreadable`; for `unreadable` the name is `folio.jsonl` and nothing in the thread moved), `day-committed` (day-commit step — `day=`, optional `repaired=true`), `reborn` (turn-repository re-init step — `day=`, `baseline=`), `complete` (`day=`), `re-mint` (defensive day-commit step re-mint on a non-day-shape HEAD), `quarantined` (quarantine-and-proceed — `paths=`, `dir=`, `restored=`), `tag-error` (forensic; a lifecycle-tag derivation read/parse/tag fault — never fatal to the seal) |
| `consolidate` | `sleep-cycle` |
| `store` | (the memory store's commit points, the same names and fields under both backends, `backend=` last on the line with the backend's configured name, so two runs on different backends compare line for line; the `barrier` lines, and the `recovery` lines other than `journal-recovered` and `unrepairable`, are the git backend's own detail) `reconciled` (once per `Reconcile` — `outcome=clean\|repaired`, `rolled-back=` the torn turn's id or `-`, `completed=day-seal\|archival\|-`), `turn-committed` (`turn=`), `turn-released` (`turn=`), `day-sealed` (`day=`, `archived=`), `consolidated` (a `Consolidate` pass — `reason=`), `checkpoint` (`reason=`) |
```

**Becomes:**

```markdown
| `recovery` | (startup recovery, see "SQLite backend"; forensic) `journal-recovered` (preserved in-flight bytes — `turn=`, `records=`, `path=` the artifact's file name) |
| `store` | (the memory store's commit points, `backend=` last on the line with the backend's configured name, so runs on a replacement backend compare line for line) `reconciled` (once per `Reconcile` — `outcome=clean\|repaired`, `rolled-back=` the torn turn's id or `-`, `completed=day-seal\|archival\|-`), `turn-committed` (`turn=`), `turn-released` (`turn=`), `day-sealed` (`day=`, `archived=`), `consolidated` (a `Consolidate` pass — `reason=`), `checkpoint` (`reason=`) |
```

**As it stands:**

```markdown
`home-format-override` (a `--allow-newer-home` open waved a newer store directory through the §9.1 refusal — `on-disk=`, `binary=`; always paired with a stderr warning), `home-format-migrated` (an older store directory was migrated forward at open by the §9.1 format check — `from=`, `to=`), `context-ceiling-breach`,
```

**Becomes:**

```markdown
`home-format-override` (a `--allow-newer-home` open waved a newer store directory through the §9.1 refusal — `on-disk=`, `binary=`; always paired with a stderr warning), `context-ceiling-breach`,
```

