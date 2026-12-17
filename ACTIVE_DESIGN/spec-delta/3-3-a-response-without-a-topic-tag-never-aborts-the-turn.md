# [§3.3 A response without a topic tag never aborts the turn](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.3-symbol-extraction-two-passes/a-response-without-a-topic-tag-never-aborts-the-turn-missing-tag-fallback.md)

**As it stands:**

```
  A turn that read a file is binding-required, like one that wrote one.
```

**Becomes:**

```
  A turn that read a file is binding-required, like one that wrote one.

**Open:** U3 — under opencode stage 1 does not fire: the memory service sees a response only after
opencode has shown it, so a binding-required turn without a valid tag goes straight to the
owner-default.
```

