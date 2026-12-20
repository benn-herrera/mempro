# P34 One torn-journal rule for both backends

- **Lifetime:** shipped. **Rating:** expert.
- **Review:** R5.
- **Precondition:** P32 landed. Both edit `internal/memops/sqliteadapter/turn.go` and
  `internal/memops/memopstest/contract.go`.
- **Facts:**
  - SQLite: `preserveJournal` (`internal/memops/sqliteadapter/turn.go:247`) handles a journal with
    no well-formed record. It writes the raw bytes to `recovery/torn-journal-<sha8>.jsonl` (`:255`)
    and sets `PreservedContentPath`. It logs no event.
  - Git: `preserveJournalContent`
    (`internal/memops/fileadapter/internal/recovery/artifact.go:28`) handles the same journal by
    calling `quarantineTornJournal` (`:52`). That function snapshots the journal into
    `recovery/quarantine/<stamp>/` and logs `recovery.quarantined`. The comment at `:14` cites
    "(SOLUTION principle 7)".
  - [§4.5.8](../../PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)
    (3): "On a torn turn, the turn's prompt and response bytes are preserved and reported in the
    event log (`recovery.journal-recovered`)".
  - The existing helpers: `opstate.WriteRecoveredJournal(dir, turnID, records, write)`
    (`internal/opstate/artifact.go:24`) renders well-formed records only.
    `memops.JournalRecoveredDetails(turn, records, artifact)` (`internal/memops/event_log.go:89`)
    renders `turn=%s records=%d path=%s`. Neither takes raw bytes.
  - `git grep -n 'TornOnlyJournal' -- '*.go'` →
    `internal/memops/fileadapter/internal/recovery/recovery_test.go:488` and `:494`
    (`TestCell6_TornOnlyJournalQuarantined`). At `:508-511` it asserts the quarantine copy and the
    `recovery.quarantined` event.
  - `PROJECT_DOCS/ARCHITECTURE/mechanisms/sqlite-backend.md:75-76`: "A journal with no well-formed
    record is kept raw, as `recovery/torn-journal-<sha8>.jsonl`."
- **Scope:**
  - New `opstate.PreserveTornJournal(dir, journalPath string, write func(path string, data []byte) error) (string, error)`
    beside `WriteRecoveredJournal`. It copies the raw bytes of a non-empty journal to
    `<dir>/torn-journal-<sha8>.jsonl` and returns that path. For an absent or empty journal it
    returns `""`.
  - Both backends call it for a journal with no well-formed record:
    - each sets `PreservedContentPath`;
    - each logs `recovery.journal-recovered` with `memops.JournalRecoveredDetails("-", 0, <file name>)`.
  - SQLite's inline copy and git's `quarantineTornJournal` are deleted.
  - Under git, a journal with no well-formed record is no longer quarantined. Its bytes go to the
    `opstate` artifact, as under SQLite, and the quarantine keeps its other uses (torn-turn debris
    and dirty tracked bytes).
  - `preserveJournalContent` drops its `q *quarantine` parameter, which only
    `quarantineTornJournal` used. `git grep -n 'preserveJournalContent(' -- '*.go'` → the
    definition at `artifact.go:28` and its callers at
    `internal/memops/fileadapter/internal/recovery/recovery.go:399`, `:424`, `:444`, `:464`, which
    stop passing `q`.
  - Its doc comment says what it now does with a journal that has no well-formed record. The
    comment at `artifact.go:14` loses its "(SOLUTION principle 7)" citation.
  - `sqlite-backend.md:75-76` says the raw journal is reported as `recovery.journal-recovered`
    too, under both backends.
- **TEST:**
  - New contract case in `internal/memops/memopstest/contract.go`, run for both backends.
    - Steps: write bytes with no newline to `opstate.JournalPath(dir)`, then `Reconcile`. The
      file at `PreservedContentPath` holds exactly those bytes, the event log holds a
      `recovery.journal-recovered` line naming that file, and the journal is empty afterwards.
    - Behavior: SPEC §4.5.8 (3).
    - Tier: integration over the port.
    - Oracle: SPEC §4.5.8 (3): the bytes are preserved and reported.
    - Setup: real adapters through `memopstest.Open`.
    - Fails on: today's SQLite path, which logs no line, and today's git path, which logs
      `recovery.quarantined`.
  - Changed: `TestCell6_TornOnlyJournalQuarantined` keeps its cell and torn-record assertions. In
    place of the quarantine copy and `recovery.quarantined`, it expects `PreservedContentPath`
    holding the raw bytes and a `recovery.journal-recovered` line. It is renamed
    `TestCell6_TornOnlyJournalPreserved`.
- **Done-line:** `just build`, `just test` and `just docs-check-links` pass.
- **Close:** one commit.
