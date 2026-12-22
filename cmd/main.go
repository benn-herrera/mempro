package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"mempro/internal/eventlog"
	"mempro/internal/log"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	"mempro/internal/version"
)

// flagHome backs the shared --home persistent flag declared on rootCmd.
// All subcommands inherit it; backend.ResolveHome consults it before
// falling back to $MEMPRO_HOME / ~/.mempro resolution.
var flagHome string

// flagAllowNewerHome backs --allow-newer-home: the explicit override that
// opens a home whose on-disk format exceeds what this binary writes.
// Refusal is the default because this binary cannot know the newer
// layout; the override is a corruption risk taken knowingly, so every use
// leaves both a stderr warning and an event-log entry.
var flagAllowNewerHome bool

var rootCmd = &cobra.Command{
	Use:   "mempro",
	Short: "a persistent-context ai agent",
	Long: `mempro is a single-user agent runtime with persistent working
memory across projects. Subcommands handle scaffolding, indexing and
verification.`,
	SilenceUsage: true,
}

// openStore opens the store directory home through backend.Open with the
// [store] backend setting. It runs no gate.
func openStore(home string, s settings) (memops.MemoryOps, error) {
	name, err := s.storeBackend()
	if err != nil {
		return nil, err
	}
	return backend.Open(home, name)
}

// closeStore closes ops and joins Close's error into *err. A verb defers it
// right after opening the store.
func closeStore(ops memops.MemoryOps, err *error) {
	*err = errors.Join(*err, ops.Close(context.Background()))
}

// exitClosed closes ops, reports a Close failure, and exits with code. The
// verbs whose exit status carries their result use it because os.Exit skips
// deferred calls.
func exitClosed(ops memops.MemoryOps, code int) {
	if err := ops.Close(context.Background()); err != nil {
		log.Error("%v", err)
	}
	os.Exit(code)
}

// checkHomeFormat reads the home's on-disk format revision and runs the
// on-disk format gate over it. READ-ONLY: it never writes and never logs.
//
// It is the whole gate for `mempro init` — which must refuse to scaffold
// over a store at another revision, while Init records the revision of
// the store it creates — and the read half of openHome.
func checkHomeFormat(ctx context.Context, ops memops.MemoryOps) (memops.HomeFormatDecision, error) {
	found, format, err := ops.HomeFormat(ctx)
	if err != nil {
		return memops.HomeFormatDecision{}, fmt.Errorf("read home format: %w", err)
	}
	return memops.GateHomeFormat(found, format, version.CurrentHomeFormat, flagAllowNewerHome)
}

// openHome resolves the store directory, opens it through backend.Open,
// runs the on-disk format gate, and takes the store lock before its first
// write; reconciledOps adds Reconcile on top of it for the writers. Closing
// the returned ops releases the lock. The other open paths, `init` and
// openStoreForRead, run the gate's read half (checkHomeFormat).
//
// ORDERING INVARIANT (load-bearing): the gate runs BEFORE Reconcile.
// Reconcile is crash recovery — it rolls the store back to a recovery
// point. Running it against a layout this binary does not understand would
// rearrange bytes it cannot interpret. The lock, too, comes before
// Reconcile, which moves the turn journal of whichever process is running a
// turn.
func openHome(s settings) (memops.MemoryOps, error) {
	ctx := context.Background()
	home, err := backend.ResolveHome(flagHome)
	if err != nil {
		return nil, err
	}
	ops, err := openStore(home, s)
	if err != nil {
		return nil, err
	}
	decision, err := checkHomeFormat(ctx, ops)
	if err != nil {
		return nil, errors.Join(err, ops.Close(ctx))
	}

	// No store: the decision carries no revision. Nothing is written into
	// the directory, the lock file included — scaffolding belongs to
	// `mempro init` — and the first store read refuses.
	if decision.Format == 0 {
		return ops, nil
	}
	lock, err := lockStore(home)
	if err != nil {
		return nil, errors.Join(err, ops.Close(ctx))
	}
	ops = lockedOps{MemoryOps: ops, lock: lock}
	logsDir := eventlog.Dir(home)

	// LogBootstrap FIRST among the event writes: it carries the log-tail
	// heal that every pre-Reconcile append needs (see its doc comment), so
	// anything logged after it appends onto a sound tail. The format it
	// records is the EFFECTIVE revision this session runs against, not the
	// constant — on an allow-newer open the two differ, and which one was
	// actually opened is the forensic value of the line.
	if err := eventlog.LogBootstrap(home, logsDir, decision.Format); err != nil {
		fmt.Fprintf(os.Stderr, "warn: log system.bootstrap: %v\n", err)
	}
	if decision.NewerAccepted {
		warnNewerHomeAccepted(logsDir, decision.Format)
	}
	return ops, nil
}

// openStoreForRead opens the store read-only for a read verb: the format
// gate's read half, with no Reconcile, no store lock and no event-log
// write, so it runs beside a writer.
func openStoreForRead(ctx context.Context) (memops.MemoryOps, error) {
	s, err := readSettings()
	if err != nil {
		return nil, err
	}
	home, err := backend.ResolveHome(flagHome)
	if err != nil {
		return nil, err
	}
	name, err := s.storeBackend()
	if err != nil {
		return nil, err
	}
	ops, err := backend.OpenReadOnly(home, name)
	if err != nil {
		return nil, err
	}
	decision, err := checkHomeFormat(ctx, ops)
	if err != nil {
		return nil, errors.Join(err, ops.Close(ctx))
	}
	if decision.NewerAccepted {
		fmt.Fprintf(os.Stderr, "WARNING: --allow-newer-home read a home at format %d with a mempro that writes %d\n",
			decision.Format, version.CurrentHomeFormat)
	}
	return ops, nil
}

// warnNewerHomeAccepted records a knowingly-unsafe open: --allow-newer-home
// waved through a home written by a newer mempro. It leaves a trace in
// both places someone reads afterward — the terminal now, and the event
// log later — because a silent override is indistinguishable from a
// normal open when the corruption surfaces days later.
func warnNewerHomeAccepted(logsDir string, onDisk int) {
	fmt.Fprintf(os.Stderr,
		"WARNING: --allow-newer-home opened a home at format %d with a mempro that writes %d.\n"+
			"         This binary does not understand the newer layout; writing to it can CORRUPT it.\n"+
			"         Upgrade mempro instead unless you know exactly why you are doing this.\n",
		onDisk, version.CurrentHomeFormat)
	if err := eventlog.Log(logsDir, memops.LogCategorySystem, "home-format-override",
		fmt.Sprintf("on-disk=%d binary=%d", onDisk, version.CurrentHomeFormat)); err != nil {
		fmt.Fprintf(os.Stderr, "warn: log system.home-format-override: %v\n", err)
	}
}

// reconciledOps opens the store for a writer — `serve`, `index rebuild`,
// `archive recover`: it opens the home through openHome — which gates the
// on-disk format FIRST, then takes the store lock — runs the startup
// Reconcile, then the day rollover, before the verb's own work, so the
// verb's writes never land in a pending day's seal. Closing the returned
// ops releases the lock.
//
// A Reconcile failure refuses the verb; the journal is left behind so a
// retry converges. A rollover failure — a record check the seal refuses —
// refuses the verb naming the check; the failed seal leaves nothing. On a home that was never initialized Reconcile finds no
// store database and refuses; verbs do NOT scaffold (`mempro init` owns
// that).
//
// A non-routine reconcile prints one terse stderr note; the full detail
// is in the event log.
func reconciledOps() (memops.MemoryOps, error) {
	s, err := readSettings()
	if err != nil {
		return nil, err
	}
	return reconciledOpsWith(s)
}

// reconciledOpsWith is reconciledOps over settings the caller already read.
func reconciledOpsWith(s settings) (memops.MemoryOps, error) {
	ops, err := openHome(s)
	if err != nil {
		return nil, err
	}
	rep, err := ops.Reconcile(context.Background())
	if err != nil {
		err = fmt.Errorf("memory store reconcile failed — refusing to operate on an unreconciled home (rerun retries recovery): %w", err)
		return nil, errors.Join(err, ops.Close(context.Background()))
	}
	if !rep.Quiet() {
		fmt.Fprintln(os.Stderr, "recovery: unclean shutdown repaired before opening; see event log")
	}
	if _, err := ops.MaybeDayBarrier(context.Background()); err != nil {
		err = fmt.Errorf("day rollover failed — refusing to open: %w", err)
		return nil, errors.Join(err, ops.Close(context.Background()))
	}
	return ops, nil
}

// storeLockFile is the file in the store directory a writer holds an
// exclusive advisory lock on for as long as it runs.
const storeLockFile = "writer.lock"

// lockStore takes the store lock on home without waiting, refusing, naming
// the store, when another process holds it. Closing the returned file
// releases the lock, as the process's exit does.
func lockStore(home string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(home, storeLockFile), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("lock store %s: %w", home, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = errors.New("another mempro process (a running `mempro serve`?) is writing it")
		}
		return nil, errors.Join(fmt.Errorf("lock store %s: %w", home, err), f.Close())
	}
	return f, nil
}

// lockedOps is a store opened under the store lock; Close releases the lock
// after the store closes.
type lockedOps struct {
	memops.MemoryOps
	lock *os.File
}

func (o lockedOps) Close(ctx context.Context) error {
	return errors.Join(o.MemoryOps.Close(ctx), o.lock.Close())
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagHome, "home", "", "override $MEMPRO_HOME for this invocation (testing)")
	rootCmd.PersistentFlags().BoolVar(&flagAllowNewerHome, "allow-newer-home", false,
		"open a home whose on-disk format is newer than this binary writes (SPEC §9.1); risks corrupting it")

	// `mempro --version` prints exactly version.Short() and nothing
	// else. Cobra's default template wraps it in its own "mempro version
	// X" line, which would render the string twice over.
	rootCmd.Version = version.Short()
	rootCmd.SetVersionTemplate("{{.Version}}\n")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Error("%v", err)
		os.Exit(1)
	}
}
