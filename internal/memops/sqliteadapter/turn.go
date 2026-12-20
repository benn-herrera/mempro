package sqliteadapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"mempro/internal/atomicfile"
	"mempro/internal/crashpoint"
	"mempro/internal/eventlog"
	pnlog "mempro/internal/log"
	"mempro/internal/memops"
	"mempro/internal/opstate"
)

// The turn journal (internal/opstate) is the same file the git backend
// keeps: a non-empty journal is the in-flight-turn signal, and its first
// record names the turn.

func (a *Adapter) journal() string { return opstate.JournalPath(a.dir) }

var (
	cpJournalPreAppend = crashpoint.Register("sqliteadapter.JournalTurn.preAppend")
	cpCommitPostCommit = crashpoint.Register("sqliteadapter.CommitTurn.postCommitPreTruncate")
)

// checkTurnScope refuses a turn verb while the journal belongs to another
// turn.
func (a *Adapter) checkTurnScope(turnID string) error {
	owner, inFlight, err := opstate.JournalOwner(a.journal())
	if err != nil {
		return err
	}
	if inFlight && owner != turnID {
		return fmt.Errorf("%w op=turn turn=%s", memops.ErrConflictingMarker, owner)
	}
	return nil
}

// checkNoInFlightScope refuses a batch operation while any turn is in
// flight.
func (a *Adapter) checkNoInFlightScope() error {
	owner, inFlight, err := opstate.JournalOwner(a.journal())
	if err != nil {
		return err
	}
	if inFlight {
		return fmt.Errorf("%w op=turn turn=%s", memops.ErrConflictingMarker, owner)
	}
	return nil
}

// JournalTurn durably appends one record of the turn's content. From the
// first append on, the turn's writes join one transaction.
func (a *Adapter) JournalTurn(ctx context.Context, turnID string, kind memops.TurnContentKind, content []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if turnID == "" {
		return errors.New("sqliteadapter: JournalTurn: turnID is empty")
	}
	var journalKind opstate.JournalKind
	switch kind {
	case memops.TurnContentPrompt:
		journalKind = opstate.JournalPrompt
	case memops.TurnContentResponse:
		journalKind = opstate.JournalResponse
	default:
		return fmt.Errorf("sqliteadapter: unknown turn content kind %q", kind)
	}
	if err := a.checkTurnScope(turnID); err != nil {
		return fmt.Errorf("sqliteadapter: JournalTurn %s: %w", turnID, err)
	}
	crashpoint.At(cpJournalPreAppend)
	if err := opstate.AppendJournal(a.journal(), turnID, journalKind, content); err != nil {
		return fmt.Errorf("sqliteadapter: JournalTurn: %w", err)
	}
	a.mu.Lock()
	a.armed = turnID
	a.mu.Unlock()
	return nil
}

// CommitTurn records the turn as the last committed one inside its
// transaction, commits it, then truncates the journal. A turn that wrote
// nothing commits the record alone.
func (a *Adapter) CommitTurn(ctx context.Context, turnID, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if turnID == "" {
		return errors.New("sqliteadapter: CommitTurn: turnID is empty")
	}
	if err := a.checkTurnScope(turnID); err != nil {
		return fmt.Errorf("sqliteadapter: CommitTurn %s: %w", turnID, err)
	}
	a.mu.Lock()
	err := a.commitTx(ctx, turnID)
	a.mu.Unlock()
	if err != nil {
		return fmt.Errorf("sqliteadapter: CommitTurn %s: %w", turnID, err)
	}
	return a.finishCommit(turnID)
}

// commitTx commits the turn's transaction, opening one if the turn wrote
// nothing, with turnID as the last committed turn, and disarms the turn.
// The caller holds a.mu, so no write lands between the commit and the
// disarm: a write after it commits on its own, and the journal truncate
// that follows can drop no later turn's records, since JournalTurn refuses
// a new turn until then.
func (a *Adapter) commitTx(ctx context.Context, turnID string) error {
	tx := a.tx
	a.tx = nil
	if tx == nil {
		var err error
		if tx, err = a.begin(ctx, "turn:"+turnID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE store_state SET last_turn = ?, commit_day = ?", turnID, today()); err != nil {
		return errors.Join(fmt.Errorf("record turn: %w", err), rollback(tx))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	if a.armed == turnID {
		a.armed = ""
	}
	return nil
}

// finishCommit logs a committed turn and truncates its journal.
func (a *Adapter) finishCommit(turnID string) error {
	crashpoint.At(cpCommitPostCommit)
	if err := a.logStore(memops.StoreTurnCommitted, "turn="+turnID); err != nil {
		return fmt.Errorf("sqliteadapter: CommitTurn %s: log: %w", turnID, err)
	}
	return a.release(turnID, "CommitTurn")
}

// release truncates the journal.
func (a *Adapter) release(turnID, verb string) error {
	if err := opstate.TruncateJournal(a.journal()); err != nil {
		return fmt.Errorf("sqliteadapter: %s %s: truncate journal: %w", verb, turnID, err)
	}
	return nil
}

// ReleaseTurn ends an aborted turn: a transaction holding writes is
// committed as CommitTurn commits it, as the git backend falls back to
// CommitTurn; otherwise the turn is disarmed and the journal truncated.
func (a *Adapter) ReleaseTurn(ctx context.Context, turnID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if turnID == "" {
		return errors.New("sqliteadapter: ReleaseTurn: turnID is empty")
	}
	if err := a.checkTurnScope(turnID); err != nil {
		return fmt.Errorf("sqliteadapter: ReleaseTurn %s: %w", turnID, err)
	}
	a.mu.Lock()
	wrote := a.tx != nil
	var err error
	if wrote {
		err = a.commitTx(ctx, turnID)
	} else if a.armed == turnID {
		a.armed = ""
	}
	a.mu.Unlock()
	if wrote {
		if err != nil {
			return fmt.Errorf("sqliteadapter: CommitTurn %s: %w", turnID, err)
		}
		return a.finishCommit(turnID)
	}
	if err := a.logStore(memops.StoreTurnReleased, "turn="+turnID); err != nil {
		return fmt.Errorf("sqliteadapter: ReleaseTurn %s: log: %w", turnID, err)
	}
	return a.release(turnID, "ReleaseTurn")
}

// Reconcile abandons an open turn's transaction — SQLite itself discards
// one a crash left — completes a torn final event-log line, then reads the
// journal: a journal of the last
// committed turn is redundant, and any other non-empty journal is a torn
// turn whose bytes are preserved as a recovery artifact. Either is
// truncated. Derived tables are rebuilt when a write has landed since the
// last rebuild.
func (a *Adapter) Reconcile(ctx context.Context) (memops.RecoveryReport, error) {
	var rep memops.RecoveryReport
	if err := ctx.Err(); err != nil {
		return rep, err
	}
	a.mu.Lock()
	var rbErr error
	if a.tx != nil {
		rbErr = rollback(a.tx)
		a.tx = nil
	}
	a.armed = ""
	a.mu.Unlock()
	if rbErr != nil {
		return rep, fmt.Errorf("sqliteadapter: reconcile: %w", rbErr)
	}
	// Before any line is written, so a torn final line is completed and
	// never merged into.
	healed, err := eventlog.HealTails(a.logsDir())
	if err != nil {
		return rep, fmt.Errorf("sqliteadapter: reconcile: heal log tails: %w", err)
	}
	rep.LogTailsHealed = healed

	records, torn, err := opstate.ScanJournal(a.journal())
	if err != nil {
		return rep, fmt.Errorf("sqliteadapter: reconcile: %w", err)
	}
	rep.TornJournalRecords = torn
	rolledBack := "-"
	if len(records) > 0 || torn > 0 {
		owner := ""
		if len(records) > 0 {
			owner = records[0].Turn
		}
		var last string
		if err := a.read(ctx, func(q querier) error {
			return q.QueryRowContext(ctx, "SELECT coalesce(last_turn, '') FROM store_state").Scan(&last)
		}); err != nil {
			return rep, fmt.Errorf("sqliteadapter: reconcile: %w", err)
		}
		rep.ClearedOp, rep.ClearedTurn = memops.ClearedOpTurn, owner
		if owner == "" || owner != last {
			if err := a.preserveJournal(ctx, &rep, owner, records); err != nil {
				return rep, fmt.Errorf("sqliteadapter: reconcile: %w", err)
			}
			if owner != "" {
				rolledBack = owner
			}
		}
		if err := opstate.TruncateJournal(a.journal()); err != nil {
			return rep, fmt.Errorf("sqliteadapter: reconcile: %w", err)
		}
	}

	rebuilt, err := a.rebuildIfStale(ctx)
	if err != nil {
		return rep, fmt.Errorf("sqliteadapter: reconcile: %w", err)
	}
	rep.DerivedRebuilt = rebuilt

	outcome := "repaired"
	if rep.Quiet() {
		outcome = "clean"
	}
	if err := a.logStore(memops.StoreReconciled, "outcome="+outcome, "rolled-back="+rolledBack, "completed=-"); err != nil {
		return rep, fmt.Errorf("sqliteadapter: reconcile: log: %w", err)
	}
	return rep, nil
}

// preserveJournal writes a torn turn's journal records as the recovered-
// journal artifact and logs it. A journal with no well-formed record keeps
// its raw bytes instead, so nothing journaled is lost.
func (a *Adapter) preserveJournal(ctx context.Context, rep *memops.RecoveryReport, turnID string, records []opstate.JournalRecord) error {
	dir := opstate.RecoveryDir(a.dir)
	if len(records) == 0 {
		raw, err := os.ReadFile(a.journal())
		if err != nil {
			return fmt.Errorf("read torn journal: %w", err)
		}
		sum := sha256.Sum256(raw)
		dst := filepath.Join(dir, "torn-journal-"+hex.EncodeToString(sum[:4])+".jsonl")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := atomicfile.Write(dst, raw); err != nil {
			return fmt.Errorf("preserve torn journal: %w", err)
		}
		rep.PreservedContentPath = dst
		return nil
	}
	dst, err := opstate.WriteRecoveredJournal(dir, turnID, records, atomicfile.Write)
	if err != nil {
		return err
	}
	rep.PreservedContentPath, rep.PreservedTurn = dst, turnID
	return a.Log(ctx, memops.LogCategoryRecovery, memops.RecoveryJournalRecovered,
		memops.JournalRecoveredDetails(turnID, len(records), filepath.Base(dst)))
}

// Checkpoint has nothing to capture: outside a turn every write has
// committed.
func (a *Adapter) Checkpoint(ctx context.Context, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := a.checkNoInFlightScope(); err != nil {
		return fmt.Errorf("sqliteadapter: checkpoint: %w", err)
	}
	if err := a.logStore(memops.StoreCheckpoint, "reason="+reason); err != nil {
		return fmt.Errorf("sqliteadapter: checkpoint: log: %w", err)
	}
	return nil
}

// Consolidate checkpoints the write-ahead log into the database. A failed
// checkpoint is logged and not returned: consolidation is an optimization.
func (a *Adapter) Consolidate(ctx context.Context, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := a.checkNoInFlightScope(); err != nil {
		return fmt.Errorf("sqliteadapter: consolidate: %w", err)
	}
	if err := a.read(ctx, func(q querier) error {
		_, err := q.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
		return err
	}); err != nil {
		pnlog.Warn("sqliteadapter: consolidate: WAL checkpoint failed (non-fatal): %v", err)
	}
	if err := a.logStore(memops.StoreConsolidated, "reason="+reason); err != nil {
		return fmt.Errorf("sqliteadapter: consolidate: log: %w", err)
	}
	return nil
}

// MaybeGC does nothing: the database needs no per-turn collection.
func (a *Adapter) MaybeGC(ctx context.Context) {}
