# P17a `mempro thread show <thr_id>`

- **Lifetime:** shipped. **Rating:** expert.
- **Precondition:** P17 landed. Both packages edit `cmd/` tests.
- **Design:**
  - [§4.1](../ACTIVE_DESIGN/code-delta/4-1-cli-command-surface.md): CODE (the `thread show`
    item) and TEST (the "New — `mempro thread show`" item).
  - The verb's SPEC line is the third pair of
    [§4.1](../ACTIVE_DESIGN/spec-delta/4-1-cli-command-surface.md). P24 applies it.
- **Facts:**
  - `FindThread(ctx, threadID) (SpineRecord, bool, error)` is at
    `internal/memops/memops.go:190`.
  - `SpineRecord` is at `internal/memops/memops_model.go:72`. Its JSON tags give the
    `spine.jsonl` field names.
  - `openStore(home, s)` is at `cmd/main.go:42` and is `backend.Open` alone.
    `checkHomeFormat` (`:57`) is read-only: it never stamps and never logs.
  - `runBuiltMempro` (`cmd/store_backend_test.go:26`) runs the built binary.
  - The cobra pattern to follow: `cmd/archive.go:18` and `:52` (`Use:` strings) and `:116-118`
    (`AddCommand`).
  - The repo's cmd pattern spells each verb only in its `Use:` string, with no constants.
  - `HomeFormatDecision` (`internal/memops/homeformat.go:49`) carries `StampFormat` (nonzero
    means the caller must stamp before proceeding) and `NewerAccepted`.
  - The torn-journal setup to reuse: `cmd/reconcile_test.go:33` builds an orphaned journal record
    with `ops.JournalTurn(ctx, "t7", memops.TurnContentPrompt, …)`.
- **Scope:**
  - New `cmd/thread.go`, and its tests in a new `cmd/thread_test.go`.
  - `openHome` and `reconciledOps` are not used, because both run more than a read.
- **Done-line:** `just build`, `just test` pass.
