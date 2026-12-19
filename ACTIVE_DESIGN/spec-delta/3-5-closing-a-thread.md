# [§3.5 Closing a thread](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.5-closing-a-thread/index.md)

**As it stands:**

```
close as `resolved` → frontmatter + thread registry
```

**Becomes:**

```
close as `resolved` → thread metadata + thread registry
```

**As it stands:**

```
`resolved`: the frontmatter + thread registry write
```

**Becomes:**

```
`resolved`: the thread metadata + thread registry write
```

