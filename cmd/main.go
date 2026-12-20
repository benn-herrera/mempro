package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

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
// on-disk format gate over it. READ-ONLY: it never stamps and never logs.
//
// It is the whole gate for `mempro init` — which must refuse to
// scaffold over a home written by a newer mempro, but must not stamp,
// because the home may not exist yet and store.Init already owns the
// write-if-missing of version.toml — and the read half of openHome.
func checkHomeFormat(ctx context.Context, ops memops.MemoryOps) (memops.HomeFormatDecision, error) {
	found, format, err := ops.HomeFormat(ctx)
	if err != nil {
		return memops.HomeFormatDecision{}, fmt.Errorf("read home format: %w", err)
	}
	return memops.GateHomeFormat(found, format, version.CurrentHomeFormat, flagAllowNewerHome)
}

// openHome resolves the store directory, opens it through backend.Open,
// and runs the on-disk format gate before returning it. It is the single
// process-boundary entry point for opening the substrate: reconciledOps
// adds Reconcile on top of it for the CLI verbs. A gate only some callers
// run is not a gate.
//
// ORDERING INVARIANT (load-bearing): the gate runs BEFORE Reconcile.
// Reconcile is crash recovery — it resets the worktree to a recovery
// point. Running it against a layout this binary does not understand would
// rearrange bytes it cannot interpret.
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

	// Greenfield: no home on disk yet. There is no layout to adopt forward
	// and no event log to append to — writing either here would scaffold,
	// and scaffolding belongs to `mempro init`. The gate above still ran; an absent stamp cannot be newer than this
	// binary, so nothing is waved through.
	if _, serr := os.Stat(home); errors.Is(serr, os.ErrNotExist) {
		return ops, nil
	}
	logsDir := eventlog.Dir(home)

	if decision.StampFormat != 0 {
		if err := ops.StampHomeFormat(ctx, decision.StampFormat); err != nil {
			return nil, errors.Join(fmt.Errorf("stamp home format: %w", err), ops.Close(ctx))
		}
	}
	// LogBootstrap FIRST among the event writes: it carries the log-tail
	// heal that every pre-Reconcile append needs (see its doc comment), so
	// anything logged after it appends onto a sound tail. The format it
	// records is the EFFECTIVE revision this session runs against, not the
	// constant — on an allow-newer open the two differ, and which one was
	// actually opened is the forensic value of the line.
	if err := eventlog.LogBootstrap(home, logsDir, decision.Format); err != nil {
		fmt.Fprintf(os.Stderr, "warn: log system.bootstrap: %v\n", err)
	}
	if decision.MigratedFrom != 0 {
		if err := eventlog.Log(logsDir, memops.LogCategorySystem, "home-format-migrated",
			fmt.Sprintf("from=%d to=%d", decision.MigratedFrom, decision.Format)); err != nil {
			fmt.Fprintf(os.Stderr, "warn: log system.home-format-migrated: %v\n", err)
		}
	}
	if decision.NewerAccepted {
		warnNewerHomeAccepted(logsDir, decision.Format)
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

// reconciledOps opens the home through openHome — which gates the on-disk
// format FIRST — and then runs the startup Reconcile before handing the
// adapter to a CLI verb. Every verb that READS or REBUILDS substrate state
// must open through here — except the diagnostics `version` and `thread
// show`, which promise to write nothing: operating on an unreconciled home would read
// torn canonical state back as truth (verify reporting phantom errors,
// index rebuild baking crash debris into derived files). A Reconcile
// failure refuses the verb; the recovery marker is left behind so a retry
// converges. On a home that was never initialized Reconcile fails to
// resolve HEAD — that refusal is honest too (nothing to operate on); verbs
// do NOT scaffold (`mempro init` owns that).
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
		err = fmt.Errorf("substrate reconcile failed — refusing to operate on an unreconciled home (rerun retries recovery): %w", err)
		return nil, errors.Join(err, ops.Close(context.Background()))
	}
	if !rep.Quiet() {
		fmt.Fprintf(os.Stderr, "recovery: unclean shutdown repaired before opening (cells: %s); see event log\n",
			strings.Join(rep.CellsHit, ", "))
	}
	return ops, nil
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
