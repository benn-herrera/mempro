# [§3.9.1 Persistent storage and retention](../../PROJECT_DOCS/SPEC/3-core-algorithms/3.9-working-set-content-dedup/3.9.1-persistent-storage-and-retention.md)

**CODE:** `internal/dedup/identifier.go` `ContentID` computes the git blob id with
`crypto/sha1` over `"blob " + decimal length + "\x00" + bytes`, hex-encoded, in place of go-git's
`plumbing.ComputeHash`. This is a refactor: the content id stays a git blob id, as §3.9.1 states.
It removes the last import of `github.com/go-git/go-git/v5` outside the deleted adapter
(`git grep -l 'go-git' -- '*.go' ':!internal/memops/fileadapter'` returns
`internal/dedup/identifier.go` alone), so `go.mod` drops `go-git`, `go-billy` and the indirect
modules only they required, through `just tidy-dependencies` once the adapter's deletion has
also landed (see the note under "Code delta").

**TEST:** none. The existing `internal/dedup/identifier_test.go` `TestContentID` pins the id
against `git hash-object` output for the empty blob and `"hello\n"`, an oracle independent of the
code, and is expected to pass unchanged.

