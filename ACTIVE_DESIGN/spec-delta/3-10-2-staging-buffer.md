# [§3.10.2 Staging buffer](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.10-transient-data-lifecycle/3.10.2-staging-buffer.md)

**As it stands:**

```
  to `symbols.jsonl`.
```

**Becomes:**

```
  to the symbol index.
```

**As it stands:**

```
do not enter `history_symbols` or `symbols.jsonl`
```

**Becomes:**

```
do not enter `history_symbols` or the symbol index
```

