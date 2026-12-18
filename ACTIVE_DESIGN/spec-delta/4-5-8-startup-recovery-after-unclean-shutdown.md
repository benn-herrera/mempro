# [§4.5.8 Startup recovery after unclean shutdown](../../PROJECT_DOCS/SPEC/4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md)

**As it stands:**

```
- **Reconcile at service start.** After startup recovery, memory is reconciled against opencode's
  stored messages. A turn that opencode kept and memory rolled back in crash recovery is
```

**Becomes:**

```
- **Reconcile when the plugin connects.** After startup recovery, when the plugin first connects and
  before any request on that connection is composed, memory is reconciled against the turns opencode
  stored, as the plugin reports them
  ([§1.9](../../1-operating-model/1.9-the-host-boundary.md)). A turn that opencode kept and memory
  rolled back in crash recovery is
```

