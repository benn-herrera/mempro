# [§1.1 Sessions and service runs](../../PROJECT_DOCS/SPEC/1-operating-model/1.1-sessions-and-service-runs.md)

**As it stands:**

```
**Open:** fork and revert — how a branch's work is incorporated or discarded, decided together with
sub-mind split and re-merge (handing work to a child agent session that runs apart from the main
one, and folding its result back).
```

**Becomes:**

```
**Open:** fork and revert — how a branch's work is incorporated or discarded, decided together with
sub-mind split and re-merge (handing work to a child agent session that runs apart from the main
one, and folding its result back). Until it is decided (ROADMAP B6), composed requests do not
offer opencode's `subagent` tool, so the agent starts no child session through it.
```

**As it stands:**

```
**Open:** two concurrent opencode sessions against one memory.
```

**Becomes:**

```
**Open:** two concurrent opencode sessions against one memory. Until it is decided (ROADMAP B5),
composed requests do not offer opencode's cross-session tools (`opencode_session_create`,
`opencode_session_prompt`), so the agent neither starts nor prompts another session through them.
```

