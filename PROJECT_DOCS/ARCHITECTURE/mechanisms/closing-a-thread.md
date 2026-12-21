### Closing a thread

Trigger:

- Engagement decay: no engagement for `engagement.decay-turns` OR `engagement.decay-time`
  wall-clock (either threshold; OR semantics). The turn count is `TurnNumber − last_engaged_turn`, both in the service run's turn counter, which starts again at 0 on every relaunch (see "Start order and resume", U9). The stored `last_engaged_turn` therefore means nothing to a later run. A stored value above the current counter skips the turn threshold; a lower one is compared as if it came from the same run (`decayEligible`, `internal/turn/closure.go`). Across a relaunch, only the wall-clock threshold is a durable decay timer. Idle time is measured from `systemReference`, the newest `last_engaged` across the project's threads.

Flow (SPEC §3.5): `surfaceClosureCandidates` (`internal/turn/closure.go`) runs at turn close,
gated on `State.Curator` alone. The memory service installs no curator until judgments through the
host are built (SPEC §8.2.1; ROADMAP B16), so no thread closes under it. For each decayed thread of the active project, in thread-ID order,
it logs `retire.prompt`, asks the summarizer for a draft, and hands a non-empty draft to
`closeThreadResolved`, the single close write: state `resolved`, the draft summary, anchors from
the final projection of `history_symbols`, the thread metadata and thread registry record written
together, demotion out of the active and dormant sets, and `retire.complete`. A failed or empty
draft logs `retire.curator-error` and writes nothing; the thread stays decay-eligible, so the next
scan retries it. The close rides the turn transaction already open around turn close and adds no
commit path of its own.

Cold storage archival (`internal/memops/sqliteadapter`; `cmd/archive.go` `archive list`/`archive
recover`): when thread registry size pressure builds, the day rollover archives the oldest closed
threads into cold storage, out of the thread registry, capturing their records into permanent
history and recording an archive entry, all in the seal's one transaction (SPEC §3.8). The capture,
the integrity hash and restore are in "SQLite backend", "Cold storage".

Archived threads are off live recall because the §3.4 scan covers the thread registry and
per-thread metadata, and an archived thread has neither. `RecoverThread` and `ArchiveThreads`
are public port operations; no product path calls `ArchiveThreads` outside the day rollover (tests
do), and such a call runs in its own transaction.
