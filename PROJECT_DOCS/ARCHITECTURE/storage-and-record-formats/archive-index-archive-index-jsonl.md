### Archive entry

Standard pattern: THESIS "The building blocks", row "Cold storage".

[Authoritative] One entry per archived thread, keyed by its thread id; SPEC §3.8.1 states what it
must hold. The entry (`memops.ArchiveEntry`) carries the thread id, the archival instant, the
summary and anchors copied verbatim from the thread registry record at archival time, the owning
project, and the restore instant, empty until the thread is restored. Beside it the store keeps
the integrity hash and the capture positions a restore reads from (see "SQLite backend", "Cold
storage"); neither is part of the port's entry.

---

