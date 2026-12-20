# P32 The SQLite turn transaction belongs to the turn

- **Lifetime:** shipped. **Rating:** expert.
- **Review:** R3, and the review note "a no-write crashed turn reports as torn".
- **Precondition:** P30 landed. Both edit `internal/memops/sqliteadapter/sqliteadapter.go` and
  `internal/memops/memopstest/contract.go`.
- **Facts:**
  - `write` (`internal/memops/sqliteadapter/sqliteadapter.go:137`) opens the turn transaction on
    the turn's first write as `a.begin(ctx, "turn:"+a.armed)`. `begin` (`:185`) calls
    `db.BeginTx(ctx, nil)` (`:190`) with that write's context. A failed write's savepoint undo
    (`:155`, `ROLLBACK TO write` and `RELEASE write`) runs on the same context. `database/sql`
    rolls a transaction back when the context passed to `BeginTx` is cancelled.
  - `internal/memservice/calls.go:67` wraps every call in `context.WithoutCancel`. The port doc
    (`internal/memops/memops.go:58-61`) says "Callers pass a real context".
  - `CommitTurn` (`internal/memops/sqliteadapter/turn.go:91`) does three steps under separate
    locks:
    - `commitTx` (`:113`) nils `a.tx` and commits under `a.mu`;
    - `crashpoint.At(cpCommitPostCommit)` (`:104`; the point is
      `"sqliteadapter.CommitTurn.postCommitPreTruncate"`, `:28`);
    - `release` (`:131`) truncates the journal and only then clears `a.armed`, under a second lock.

    In between, `a.armed` still holds the finished turn. A write in that window opens a new turn
    transaction that nothing commits.
  - `ReleaseTurn` (`turn.go:144`) reads `wrote := a.tx != nil` (`:155`) under the lock, releases
    the lock, and then calls `CommitTurn`.
  - `commitTx` returns at once when `a.tx == nil`, so a turn with no writes leaves
    `store_state.last_turn` unchanged. `Reconcile` (`:173`) preserves any journal whose owner is
    not `last_turn` (`:215`) and logs that turn as rolled back.
  - `internal/memops/sqliteadapter/` holds one test file, `contract_test.go`.
- **Scope** (`internal/memops/sqliteadapter/sqliteadapter.go`, `turn.go`):
  - The turn transaction is opened on `context.WithoutCancel(ctx)`. The savepoint's
    `ROLLBACK TO`/`RELEASE` run on `context.WithoutCancel(ctx)`. A comment at `begin` says the
    turn's lifetime is `CommitTurn`'s, `ReleaseTurn`'s and `Reconcile`'s, not one write's.
    Standalone writes keep the caller's context.
  - `commitTx` clears `a.armed` in the critical section that commits and nils `a.tx`, and only if
    `a.armed` still names the turn being committed. `release` only truncates the journal.
  - A turn with no open transaction still records `last_turn` and `commit_day`, as a turn with
    writes does.
  - `ReleaseTurn` decides whether the turn wrote under the same lock that commits it or, for a
    turn with no writes, clears `a.armed`. Every path that ends a turn clears `a.armed` exactly
    once.
  - The order is: commit and clear `a.armed` under one lock, then the crash point and the log
    line, then truncate the journal. This leaves no window in which the truncate can remove a
    later turn's records:
    - `JournalTurn` refuses a turn other than the journal's owner while the journal holds records
      (`checkTurnScope`, `turn.go:33-42`, runs before the append at `:79`). So no later turn can
      append before the truncate.
    - A write between the clear and the truncate commits on its own, which is the port's rule
      for a write outside a turn.

    Today's order (truncate, then clear `a.armed` under a second lock) has the opposite window. A
    later turn's `JournalTurn` can set `a.armed` between the two steps, and the earlier `release`
    then clears it, so the later turn's writes commit one by one.
- **TEST:**
  - New contract case in `internal/memops/memopstest/contract.go`, run for both backends.
    - Steps: `JournalTurn`, then `CreateThread` on a context that is cancelled once the call
      returns, then `CommitTurn` on a fresh context. Close and reopen; the thread is found.
    - Behavior: the port's context contract, and SPEC §4.5.8's durability bar (a committed turn is
      kept).
    - Tier: integration over the port.
    - Oracle: a turn whose `CommitTurn` succeeded keeps its writes.
    - Setup: real adapters through `memopstest.Open`.
    - Fails on: a turn transaction bound to its first write's context, which the cancel rolls back.
  - New in `internal/memops/sqliteadapter/turn_test.go` (external test package): the commit window.
    - Steps: `JournalTurn` and `CreateThread` A. Arm `sqliteadapter.CommitTurn.postCommitPreTruncate`
      and recover the `*crashpoint.Crash` that `CommitTurn` panics with. On the same adapter,
      `CreateThread` B. Close, reopen and `Reconcile`; A and B are both found.
    - Tier: unit (the adapter's turn-scope invariant).
    - Oracle: the port's rule that a write outside a turn commits on its own.
    - Fails on: today's split, where B joins a new, never-committed turn transaction that `Close`
      rolls back.
  - New in the same file: a turn with no writes.
    - Steps: `JournalTurn` with no writes. Arm the same point, then `CommitTurn` (recover the
      panic). Close, reopen and `Reconcile`. The report's `PreservedContentPath` is empty, and the
      `store.reconciled` line reads `rolled-back=-`.
    - Tier: unit.
    - Oracle: SPEC §4.5.8: only a torn turn is preserved and rolled back.
    - Fails on: today's `commitTx`, which leaves `last_turn` behind, so the completed turn is
      reported as rolled back.
  - Nothing tests the savepoint undo on a cancelled context, nor the single lock in `ReleaseTurn`.
    No existing seam reaches either window. Both changes follow from the transaction rule above.
- **Done-line:** `just build` and `just test` pass.
- **Close:** one commit.
