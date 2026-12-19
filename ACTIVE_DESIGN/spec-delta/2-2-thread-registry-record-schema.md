# [§2.2 Thread registry record schema](../../PROJECT_DOCS/SPEC/2-data-model/2.2-thread-registry-record-schema-spine-jsonl/index.md)

**As it stands:**

```
### 2.2 Thread registry record schema (`spine.jsonl`)

Format → ARCHITECTURE «Storage and record formats» (the record layout and field names). A person
inspecting the store finds every thread as one record in the **thread registry**, a single file
sorted by id, so a change to one thread shows as a one-line diff. A record carries the thread's
```

**Becomes:**

```
### 2.2 Thread registry record schema

Format → ARCHITECTURE «Storage and record formats» and «SQLite backend» (the record layout and
field names). Every thread is one record in the **thread registry**. A record carries the thread's
```

**As it stands:**

```
Names beginning `spine` (`spine.jsonl`, `spine.entry-max-chars`, the `spine.*`
```

**Becomes:**

```
Names beginning `spine` (`spine.entry-max-chars`, the `spine.*`
```

