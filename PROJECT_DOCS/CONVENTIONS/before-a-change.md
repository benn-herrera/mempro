## Before a change

Read ARCHITECTURE "Applying the thesis" before a non-trivial change to this repository, and
ARCHITECTURE "Storage non-negotiables" before touching storage, persistence or derived records.
Do not write the following changes; report them to whoever assigned the work, with the row or
clause they match, and continue only on that person's direction:

- a change that matches a row of ARCHITECTURE "Anti-patterns to push back on";
- a change that writes behavior or process memory other than through SPEC §1.8's single write
  path, or that hard-codes a routing SPEC §1.8 leaves to the user's policy (SPEC §1.8 "Feedback
  directive tuning");
- a backend concept added at the `memops` port without the user's approval;
- a change that inverts a recurring pattern (ARCHITECTURE "Recurring patterns").

New code's latencies and counts reach the simulation's metrics output or an event-log line in the
change that adds it.