# [§3.0.4 Turn boundaries and per-turn engagement coalescing](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.0-all-content-enters-through-one-pipeline-deltas/3.0.4-turn-boundaries-and-per-turn-engagement-coalescing.md)

**As it stands:**

```
A user message can arrive in the middle of a turn, after tool results (opencode's `steer`
delivery: a user message sent while a turn is still running). **Open:** mid-turn user-message handling — whether it opens a new turn or joins the turn in progress.
```

**Becomes:**

```
A user message sent while a turn is running does not enter that turn: it is held until the turn
ends and then opens its own turn, so every prompted turn holds exactly one user message, as the
§2.8 opening-line contract requires.
```

