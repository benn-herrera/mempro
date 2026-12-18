### Failure handling

Hooks have no timeout and run sequentially (integration-options report §2.2), so every plugin RPC
carries its own timeout. A Promise-API hook's rejection becomes an Effect defect (a rejected Promise-API hook surfaces as an unhandled failure in opencode's Effect runtime, integration-options report §2.2), so the plugin
catches every failure itself. The plugin fails open, the interim policy until U7 is
decided. Each hook RPC times out after 10 seconds. On timeout, error or a refusal from the service it leaves the hook input as opencode built
it, counts the fail-open and logs it to opencode's log. The service refuses input that fails its
boundary checks and logs the refusal.

**Open:** U7 — the production failure policy, fail open or fail closed (SPEC §1; ROADMAP U7). What opencode does when the `context` hook throws or the service refuses is unestablished (resume probe §6).

