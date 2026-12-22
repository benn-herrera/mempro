### Failure handling

Hooks have no timeout and run sequentially (integration-options report §2.2), so every plugin RPC
carries its own timeout. opencode's session hooks have no failure channel: a failure in one is a
defect that fails the work the hook runs for, so the plugin catches every failure itself. It
raises one on purpose: the `session.compaction` hook fails for a background summary, so that
opencode discards it (see "Integration shape", Compaction). Where the session's stored messages
cannot be read, or the input's last message is not among them, the plugin cannot tell a background
summary from a foreground compaction, and answers either with the window: a failed hook fails a
foreground compaction's turn, since opencode ends the execution as failed. That is the accepted
residual. Its cost falls on a background summary answered so: the messages that arrived between its
computation and its application leave opencode's transcript, so the next `compose` call's
transcript lacks them. The plugin fails open, the interim
policy until U7 is decided, except at the `session.compaction` hook, which answers with a window
of its whole input where its `session-status` call fails, rather than leave opencode to summarize. Each hook RPC times out after 10 seconds. On timeout, error or a refusal from the service it leaves the hook input as opencode built
it, counts the fail-open and logs it to opencode's log. The service refuses input that fails its
boundary checks and logs the refusal.

**Open:** U7 — the production failure policy, fail open or fail closed (SPEC §1; ROADMAP U7). What opencode does when the `context` hook throws or the service refuses is unestablished (resume probe §6).

