# [§4.1 CLI command surface](../../PROJECT_DOCS/SPEC/4-user-surface/4.1-cli-command-surface.md)

**CODE:** Add `cmd/store.go`: a `store` command with subcommands `days` and `dump [--day
<YYYY-MM-DD>]`, each opening the store through `openStore` and the read half of the format gate,
as `thread show` does (refusing a store the format check refuses, warning on `--allow-newer-home`), and
printing the JSON lines "SQLite backend", "Reading history", gives. `dump --day` parses the date
as a UTC day and converts it to the day index with `memops.DayIndexOf`. `ErrDayNotSealed` exits 2
after `log.Error` names the day, through `exitClosed`; any other failure exits 1. Add to
`memops.MemoryOps`: `ListSealedDays(ctx) ([]SealedDay, error)` and `DumpRecords(ctx, day *int,
yield func(StoreRecord) error) error` (nil day: the current state), with the port types
`SealedDay{Day int; Events []LifecycleEvent}`, `LifecycleEvent{Kind, ID, Event, At string}`,
`StoreRecord{Kind, Key string; Record json.RawMessage; Text string}` and the sentinel
`ErrDayNotSealed`. `sqliteadapter` implements both over its `days`, `lifecycle_events`,
current-state and history tables as "SQLite backend", "Reading history", states, under the adapter
mutex and with no write.

**TEST:**
- New, `internal/memops/memopstest/contract.go` case `SealedDaysAndDump`, run by `TestPortContract`.
  Behavior: SPEC §4.1 `store days` and `store dump` outcomes at the port: days ascending with
  their events; a dump of day N holds each record as written before N's seal, omits a thread
  archived after N's seal only from later days' dumps, and holds a later write only in the current
  dump; refusal of an unsealed day. Tier: unit for the port interface. Oracle: the values the case
  writes and the clock it pins (create two threads on day 1, seal; engage one and archive the
  other on day 2, seal), never the adapter's output. Setup: a fresh SQLite store, the timeline
  clock pinned. Fails on a dump that reads current rows for a past day, or keeps a tombstoned key,
  or on a day list out of order or missing its events.
- New, `cmd/store_test.go` `TestStoreDumpDiffsTwoDays`. Behavior: §4.1 dump lines are stable and
  ordered, so the dumps of two days differ exactly in the records changed between them. Tier:
  integration through the built binary (`runBuiltMempro`). Oracle: the seeded writes (one thread
  engaged between the two seals): the line sets of the two dumps differ only in that thread's
  registry and metadata lines and its new excerpt line, and each output's lines are sorted by
  (kind order, key). Setup: real binary and store, seeded through `memopstest`, clock pinned.
  Fails on unordered output, or on a dump that prints derived or tracked-file rows.
- New, `cmd/store_test.go` `TestStoreDumpUnsealedDay`. Behavior: an unsealed day exits 2, naming
  the day. Oracle: exit status 2 and the date in stderr, nothing on stdout. Fails on a verb that
  prints the current state for an unsealed day.
- New, `cmd/store_test.go` `TestStoreVerbsLeaveStoreUnchanged`. Behavior: both verbs are reads
  (§4.1). Oracle: the store directory listing before and after (the existing `storeListing`
  helper in `cmd/thread_test.go`) is identical, the event log included. Fails on a verb that
  reconciles, writes the format revision or logs.

