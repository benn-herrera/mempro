### Spawned processes: verified dead

Binding on any background process an agent starts — load generators, watchers, servers, opencode
servers, children of stress harnesses:

1. **Kill by collected PIDs, never `$(jobs -p)`.** Record `$!` at spawn and kill that list. In
   zsh, `$(jobs -p)` expands in a subshell whose job table is empty, so `kill $(jobs -p)` is a
   silent no-op.
2. **Verify the kill.** A post-cleanup count probe (`ps ... | wc -l`) returning 0 is part of the
   task's definition of done. Nonzero is a failed gate, not a warning.
3. **Never silence cleanup stderr.** A cleanup command's stderr is the only witness when it
   breaks; `kill ... 2>/dev/null` hides the error that exposes a no-op.
4. **Prefer in-process contention.** `go test -cpu 8,8,...` and `-count` create scheduler
   pressure inside the test process and leak nothing; external burners are a last resort, carry
   the rules above, and bound their own lifetime with a `timeout N` wrapper or an iteration cap.