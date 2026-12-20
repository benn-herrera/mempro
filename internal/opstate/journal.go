// Package opstate owns the operational files kept beside the memory store
// under either backend: the turn journal, recovered-journal artifacts and
// the working-set record. It takes file and directory paths; file names
// belong to the caller.
package opstate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"mempro/internal/atomicfile"
	"mempro/internal/clock"
)

// JournalKind distinguishes the two content journal record kinds.
type JournalKind string

const (
	JournalPrompt   JournalKind = "prompt"   // the user prompt, journaled before the model call
	JournalResponse JournalKind = "response" // the model response, journaled before canonical writes
)

var validJournalKinds = map[JournalKind]struct{}{
	JournalPrompt:   {},
	JournalResponse: {},
}

// JournalRecord is one line of the turn journal. Bytes carries the raw
// journaled content (marshalled as base64 by encoding/json); it is the
// prompt-onward content recovered after a mid-turn crash. At is a
// Timeline (simulated-world) timestamp — every clock read goes through
// internal/clock.
type JournalRecord struct {
	Turn  string      `json:"turn"`
	Kind  JournalKind `json:"kind"`
	At    time.Time   `json:"at"`
	Bytes []byte      `json:"bytes"`
}

// AppendJournal appends one record to the journal at path with a
// per-append file fsync, so the appended content bytes are durable before
// the caller proceeds (the at-most-one-turn loss bound on unclean shutdown
// depends on this).
//
// Durability honesty (dir-fsync gap): the file's data is fsynced on every
// append. The parent directory is fsynced ONCE, when this append creates
// the file, so the journal's directory entry is itself durable;
// subsequent appends do not re-fsync the directory (the inode already has
// a durable name, and append changes file data, not the directory). This
// is strictly stronger than the git backend's atomic-write path
// (store.WriteFileAtomic), which fsyncs the temp's data but does NOT fsync
// the parent directory after its rename, so under power loss the *rename*
// is not guaranteed durable (a known rename-durability gap). The journal
// avoids rename entirely (pure append), so its content-durability
// guarantee does not inherit that gap.
func AppendJournal(path, turnID string, kind JournalKind, content []byte) error {
	if path == "" {
		return errors.New("opstate: AppendJournal: journal path is empty")
	}
	if turnID == "" {
		return errors.New("opstate: AppendJournal: turnID is empty")
	}
	if _, ok := validJournalKinds[kind]; !ok {
		return fmt.Errorf("opstate: AppendJournal: unknown kind %q", kind)
	}

	rec := JournalRecord{Turn: turnID, Kind: kind, At: clock.Timeline(), Bytes: content}
	line, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("opstate: AppendJournal: marshal: %w", err)
	}
	line = append(line, '\n')

	// Detect whether this append creates the file, so the parent-directory
	// fsync happens exactly once (on creation). Single-writer substrate, so
	// the stat→open window carries no concurrent-writer hazard.
	_, statErr := os.Stat(path)
	created := errors.Is(statErr, os.ErrNotExist)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opstate: AppendJournal: open: %w", err)
	}
	if _, err := f.Write(line); err != nil {
		f.Close()
		return fmt.Errorf("opstate: AppendJournal: write: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("opstate: AppendJournal: fsync: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("opstate: AppendJournal: close: %w", err)
	}

	if created {
		if err := atomicfile.SyncDir(filepath.Dir(path)); err != nil {
			return fmt.Errorf("opstate: AppendJournal: dir fsync: %w", err)
		}
	}
	return nil
}

// JournalOwner reads the in-flight-turn signal: a NON-EMPTY journal IS
// the op=turn marker. The first record of a turn's journal carries the
// turn id, and the first append's fsync is what makes the signal durable
// — marker-set durability rides the append the pipeline already pays
// for, so opening a turn's crash-recovery scope costs no extra sync. The
// git backend's marker FILE (op-in-progress.json) is batch ops only
// (archival/sleep/recovery).
//
// Returns:
//   - ("", false, nil)  — absent or empty journal: no turn in flight.
//   - (id, true, nil)   — first line parses: turn id owns the scope.
//   - ("", true, nil)   — first line torn (no newline) or corrupt: a
//     turn IS in flight but its id is unrecoverable. Callers must treat
//     an unknown owner as a conflicting scope (never adopt it); recovery
//     classifies the same state via ScanJournal's torn tolerance.
//
// Only the first line is read — the journal can carry a whole model
// response, and the conflict checks that call this run on every turn.
func JournalOwner(path string) (turnID string, inFlight bool, err error) {
	if path == "" {
		return "", false, errors.New("opstate: JournalOwner: journal path is empty")
	}
	f, oerr := os.Open(path)
	if oerr != nil {
		if errors.Is(oerr, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("opstate: JournalOwner: %w", oerr)
	}
	defer f.Close()
	line, rerr := bufio.NewReader(f).ReadBytes('\n')
	if rerr != nil && rerr != io.EOF {
		return "", false, fmt.Errorf("opstate: JournalOwner: read first line: %w", rerr)
	}
	if len(line) == 0 {
		return "", false, nil // empty file: clean steady state
	}
	if line[len(line)-1] != '\n' {
		return "", true, nil // torn first append: in flight, id unknown
	}
	var rec JournalRecord
	if uerr := json.Unmarshal(line, &rec); uerr != nil {
		return "", true, nil // corrupt first record: in flight, id unknown
	}
	return rec.Turn, true, nil
}

// ScanJournal reads the journal at path and returns its well-formed
// records. It is a tolerant reader: any line that fails to unmarshal, and
// a final line lacking a trailing newline (a torn append interrupted
// mid-write), are skipped rather than fatal — torn counts how many lines
// were dropped, which the recovery caller reports. An absent file yields
// (nil, 0, nil): no journal is the clean-shutdown steady state.
func ScanJournal(path string) (records []JournalRecord, torn int, err error) {
	if path == "" {
		return nil, 0, errors.New("opstate: ScanJournal: journal path is empty")
	}
	data, rerr := os.ReadFile(path)
	if rerr != nil {
		if errors.Is(rerr, os.ErrNotExist) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("opstate: ScanJournal: %w", rerr)
	}
	if len(data) == 0 {
		return nil, 0, nil
	}

	// A trailing byte that is not '\n' means the final line was never
	// newline-terminated: it is a torn append. Drop that trailing fragment
	// and count it. Everything up to the last '\n' is complete lines.
	if data[len(data)-1] != '\n' {
		if nl := bytes.LastIndexByte(data, '\n'); nl >= 0 {
			data = data[:nl+1]
		} else {
			data = nil // single unterminated line: whole buffer is torn
		}
		torn++
	}

	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(line) == 0 {
			continue // trailing empty element after the final '\n'
		}
		var rec JournalRecord
		if uerr := json.Unmarshal(line, &rec); uerr != nil {
			torn++ // corrupt/partial interior line — tolerated, counted
			continue
		}
		records = append(records, rec)
	}
	return records, torn, nil
}

// TruncateJournal truncates the journal at path to empty — the CommitTurn
// post-condition (the turn's content is now durably in the commit, so
// the journal's job is done) and, under the R3-addendum fold, the
// in-flight-turn scope release. An absent file is a no-op — the empty
// post-condition already holds.
//
// NO fsync (R3-addendum item 2) — deliberately. The truncate needs no
// durability guarantee of its own because every resurrection of a
// stale-but-truncated journal after power loss lands in an
// already-handled recovery cell:
//
//   - The truncate belongs to turn T's CommitTurn, which runs AFTER T's
//     commit. If power loss resurrects the pre-truncate bytes, the
//     journal's first record carries T and HEADTURN==T — exactly cell
//     5's redundant-journal case: truncate again, zero loss (proof test:
//     TestCell5_ResurrectedTruncatedJournal in internal/memops/fileadapter/internal/recovery).
//   - The truncate cannot stay unsynced past the NEXT turn's first
//     canonical write: turn T+1's prompt append (AppendJournal) fsyncs
//     the file, which makes the truncate AND the new first record
//     durable together — so by the time any T+1 canonical dirt can
//     exist, the journal durably names T+1, never a stale turn.
//   - The residual corner (an older committed turn's journal resurfacing
//     with a clean tree, e.g. after multiple unsynced truncates on an
//     idle session) classifies as cell 6: preserved to an artifact
//     (redundant but never lost) and truncated.
//
// The converse direction, stated honestly: if the truncate IS durable
// but turn T's earlier (also un-fsynced) commit is the write that power
// loss dropped, the substrate opens with an empty journal, HEAD at T-1,
// and T's canonical writes dirty in the worktree — cell 3 (markerless
// dirty), which absorbs the dirt forward with NO content backstop, since
// the journal that would have held it is already empty. This is the exact
// window the pre-fold per-turn marker-clear also left open, not a
// regression: it is a power-loss-tier residual accepted in the SOLUTION
// honest-coverage table (mad-design/crash-stability/SOLUTION.md) — the
// ≤1-turn durability bar covers fsync-acked content, and a commit lost
// before its own fsync is below that bar by construction.
func TruncateJournal(path string) error {
	if path == "" {
		return errors.New("opstate: TruncateJournal: journal path is empty")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("opstate: TruncateJournal: open: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("opstate: TruncateJournal: close: %w", err)
	}
	return nil
}
