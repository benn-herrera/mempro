# [§5.5 Mid-turn thread fetch (system-injected)](../../PROJECT_DOCS/SPEC/5-model-interaction/5.5-mid-turn-thread-fetch-system-injected/index.md)

**As it stands:**

```
**Open:** U3 — under opencode the mechanism below does not fire; a recall tool the model invokes is
the alternative. Until decided, the text below binds.
```

**Becomes:**

```
**Open:** U3 — under opencode the mechanism below does not fire. There, recall at every
composition of a request (§3.4, recall candidates) brings a thread the turn's content points to
into the next request composed after that content arrives, with no tag and no tool. Whether the
tag-triggered fetch below stays is U3. Until decided, the text below binds.
```

