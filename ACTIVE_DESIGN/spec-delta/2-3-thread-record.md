# [§2.3 Thread record](../../PROJECT_DOCS/SPEC/2-data-model/2.3-thread-file-format-threads-thr-id.md)

**As it stands:**

```
### 2.3 Thread file format (`threads/thr_<id>/`)

Format → ARCHITECTURE «Storage and record formats» (the directory layout). A person inspecting the
store finds each thread as one directory holding its metadata (YAML frontmatter, authoritative),
```

**Becomes:**

```
### 2.3 Thread record

Format → ARCHITECTURE «Storage and record formats» (the git backend's directory layout) and
«SQLite backend». Each thread holds its metadata (authoritative),
```

**As it stands:**

```
assistant read or wrote). Appending a turn writes one small file, so per-turn write cost does not
```

**Becomes:**

```
assistant read or wrote). Appending a turn adds one excerpt, so per-turn write cost does not
```

**As it stands:**

```
- The number of files in a thread's directory does not grow with its count of excerpts: the day rollover moves older excerpts out of individual files, and only an excerpt too large to move stays a file of its own. Excerpts are
  returned to readers byte-exact, whichever way they are stored; what a reader gets never depends on
```

**Becomes:**

```
- Excerpts are returned to readers byte-exact, however a backend stores them; what a reader gets never depends on
```

