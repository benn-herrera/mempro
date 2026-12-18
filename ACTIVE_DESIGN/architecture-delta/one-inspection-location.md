# [One inspection location](../../PROJECT_DOCS/ARCHITECTURE/recurring-patterns/one-inspection-location.md)

**As it stands:**

```
- opencode's data home — never inside the store directory (see "Start order and resume"); no
  mempro state, read by the database cleanup and reconcile.
```

**Becomes:**

```
- opencode's data home — never inside the store directory (see "Start order and resume"); no
  mempro state. Only the host side reads it (SPEC §1.9), for the database cleanup and reconcile.
```

