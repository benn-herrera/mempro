### 8.3 Memory store validation at commit

The memory service owns the memory store's commits: it initializes the store on first run and
commits authoritative changes itself, with no user ack and no model. Every write to permanent
history leaves the memory store structurally sound (what `mempro verify` checks), and every day
rollover and archival batch leaves its derived records fresh (what `mempro index check` checks). A
turn's commit point is checked by neither.
