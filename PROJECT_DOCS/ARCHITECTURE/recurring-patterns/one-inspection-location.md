### One inspection location

mempro's own state lives in two places, and it reads a third:

- The store directory — memory: the store database, directive files and the event log.
- `~/.config/mempro/` — mempro-only settings (`config.toml`, SPEC §8.2.2). Nothing here
  overlaps opencode's configuration.
- opencode's data home — never inside the store directory (see "Start order and resume"); no
  mempro state. Only the host side reads it (SPEC §1.9), for the database cleanup and reconcile.
