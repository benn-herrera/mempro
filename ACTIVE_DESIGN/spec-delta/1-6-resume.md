# [§1.6 Resume](../../PROJECT_DOCS/SPEC/1-operating-model/1.6-resume.md)

**As it stands:**

```
- At service-run start, memory is reconciled against opencode's stored messages: turns opencode
  kept that the memory service rolled back are re-ingested ([§4.5.8](../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md) (10)).
```

**Becomes:**

```
- When the plugin first connects in a service run, memory is reconciled against the turns opencode
  stored, as the plugin reports them ([§1.9](1.9-the-host-boundary.md)), before any request on that
  connection is composed: turns opencode kept that the memory service rolled back are re-ingested
  ([§4.5.8](../4-user-surface/4.5-project-identity-and-the-project-s-directory/4.5.8-startup-recovery-after-unclean-shutdown.md) (10)).
```

