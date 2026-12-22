### Automatic vs model-controlled

The service performs many operations the model cannot. Most notably the memory store's
**commits**:

- The service commits the store itself, at the turn and day-seal cadence of "SQLite backend",
  with no user acknowledgement and no model. Every write to permanent history runs the record
  checks `mempro verify` runs first (SPEC §8.3); a turn's commit runs none.
- The service reads a workspace file only where a tool result names it inside the session
  directory, symlinks followed; any other tool result is stored as its text.
- The memory service exposes no tool for the store directory. The agent has opencode's shell,
  which can reach it, and nothing blocks it. The service is the only writer of the store directory
  by design; enforcing it is ROADMAP B12.
