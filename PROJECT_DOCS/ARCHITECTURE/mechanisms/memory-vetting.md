### Memory vetting

Standard pattern: THESIS "The building blocks", row "Memory vetting".

Not built; outcomes and open items: SPEC §1.8.

Mechanism: behavior- and process-memory writes go through one `MemoryOps` operation, where the
review stage sits; no such operation exists yet (no port operation reads or writes directive memory).
Threads are protected (SPEC §1.8) by the slots and the turn transaction, and permanent history
records them as they stood at each sealed day. Not built: reversing a change through permanent history, and
consolidation's content review (see "Memory consolidation", "The composed request and its slots",
"SQLite backend").

**Open:** which package holds the review stage and its provenance record.

