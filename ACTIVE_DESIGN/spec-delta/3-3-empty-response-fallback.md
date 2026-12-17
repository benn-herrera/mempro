# [§3.3 Empty-response fallback](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.3-symbol-extraction-two-passes/empty-response-fallback-any-turn.md)

**As it stands:**

```
   The empty cause **subsumes** the missing-tag cause: a persistent-empty response never also spends
   the missing-tag re-prompt.
```

**Becomes:**

```
   The empty cause **subsumes** the missing-tag cause: a persistent-empty response never also spends
   the missing-tag re-prompt.

**Open:** U3 — under opencode stage 1 does not fire, for the reason the missing-tag fallback
states: the turn proceeds with the empty response.
```

