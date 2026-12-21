## Storage and record formats

Standard pattern: THESIS "The building blocks", row "Indexes".

SPEC §2 states the records and their outcomes. This section holds the store directory's layout
and each record's fields; how the store keeps them is in "SQLite backend".
`mempro verify` enforces the constraints marked below; `mempro index rebuild` regenerates
derived records.

Contents:

- [Store directory layout](store-directory-layout.md)
- [Thread registry record](thread-registry-record/index.md)
- [Thread record](thread-record.md)
- [Symbol index](symbol-index.md)
- [Project metadata](project-metadata.md)
- [Symbol normalization](symbol-normalization.md)
- [Symbol source](symbol-source.md)
- [Symbol lifecycle and anchor projection](symbol-lifecycle-and-anchor-projection/index.md)
- [Archive entry](archive-entry.md)
