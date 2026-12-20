package memops

import (
	"errors"
	"fmt"
)

// Home on-disk format gating.
//
// The home's format revision is a plain integer: the layout on disk is
// either one this binary understands or it is not. GateHomeFormat is the
// pure decision function over that comparison — no I/O, no side effects.
// The caller reads the revision (MemoryOps.HomeFormat), asks this function
// what to do, and refuses to open the home on error. There is no migration:
// a store at any other revision is refused.
//
// ORDERING INVARIANT (load-bearing): the gate runs BEFORE Reconcile.
// Reconcile is crash recovery — it rolls back a torn turn and rebuilds
// derived records. Running it against a home whose layout this binary does not
// understand is exactly the wrong move: recovery would rearrange bytes it
// cannot interpret. Read the revision, gate, then reconcile.

var (
	// ErrHomeFormatNewer reports a home written by a NEWER mempro than
	// this binary. Refusal is the default; `allowNewer` overrides it.
	ErrHomeFormatNewer = errors.New("home format is newer than this binary understands")

	// ErrHomeFormatOlder reports a home written by an OLDER mempro than
	// this binary. It is always refused.
	ErrHomeFormatOlder = errors.New("home format is older than this binary understands")

	// ErrHomeFormatInvalid reports a nonsense revision (zero or negative).
	ErrHomeFormatInvalid = errors.New("home format is not a valid revision")
)

// HomeFormatDecision is what the caller does next after a successful gate.
// A non-nil error from GateHomeFormat means REFUSE; a nil error means
// proceed, subject to the fields below.
type HomeFormatDecision struct {
	// Format is the home's on-disk revision; 0 when there is no store.
	// Callers log this (system.bootstrap), not the constant.
	Format int

	// NewerAccepted reports that the home was written by a NEWER mempro
	// and `allowNewer` let it through. The caller must emit a loud warning
	// and an event-log entry — this is a knowingly-unsafe open, not a
	// normal one.
	NewerAccepted bool
}

// GateHomeFormat decides whether a home whose revision reads (found, onDisk)
// may be opened by a binary at revision `current`.
//
//   - No store → zero decision, no error: there is nothing to gate, and
//     Init records the revision when it creates the store.
//   - Nonsense (onDisk <= 0) → refuse (ErrHomeFormatInvalid).
//   - Equal → proceed.
//   - Newer on disk → refuse (ErrHomeFormatNewer) unless allowNewer, in
//     which case proceed with NewerAccepted set.
//   - Older on disk → refuse (ErrHomeFormatOlder), whatever allowNewer says.
func GateHomeFormat(found bool, onDisk, current int, allowNewer bool) (HomeFormatDecision, error) {
	if current <= 0 {
		return HomeFormatDecision{}, fmt.Errorf("memops: current home format %d: %w", current, ErrHomeFormatInvalid)
	}
	if !found {
		return HomeFormatDecision{}, nil
	}
	if onDisk <= 0 {
		return HomeFormatDecision{}, fmt.Errorf("memops: home format %d on disk: %w", onDisk, ErrHomeFormatInvalid)
	}

	switch {
	case onDisk == current:
		return HomeFormatDecision{Format: onDisk}, nil
	case onDisk > current:
		if !allowNewer {
			return HomeFormatDecision{}, fmt.Errorf(
				"memops: home format %d, this mempro understands %d: the home was written by a newer mempro — upgrade mempro, or re-run with the allow-newer override to open it anyway (at your own risk): %w",
				onDisk, current, ErrHomeFormatNewer)
		}
		return HomeFormatDecision{Format: onDisk, NewerAccepted: true}, nil
	default:
		return HomeFormatDecision{}, fmt.Errorf(
			"memops: home format %d, this mempro understands %d: the home was written by an older mempro and is not migrated: %w",
			onDisk, current, ErrHomeFormatOlder)
	}
}
