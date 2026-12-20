# [Project identity](../../PROJECT_DOCS/ARCHITECTURE/project-identity.md)

**As it stands:**

```markdown
directory, never anything inside it. `store.ResolveActiveProject` returns the project whose
`current_root_path` is the cleaned directory (`StepPathMatch`), else creates a project rooted there
and named `filepath.Base` of it (`StepCreated`; `FileAdapter.ResolveActiveProject` logs
`project.created`), else, with no directory, `prj_default` (`StepDefault`). A directory not seen
```

**Becomes:**

```markdown
directory, never anything inside it. `MemoryOps.ResolveActiveProject` returns the project whose
`current_root_path` is the cleaned directory (`StepPathMatch`), else creates a project rooted there
and named `filepath.Base` of it (`StepCreated`; the adapter logs
`project.created`), else, with no directory, `prj_default` (`StepDefault`). A directory not seen
```

