package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memops"
)

var (
	indexFlagQuiet   bool
	indexFlagVerbose bool
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "manage derived records (the symbol index, project digests)",
	Long: `Operate on mempro's derived records (the symbol index and each
project's digest). Subcommands rebuild them from the authoritative
records or check for drift.`,
}

var indexRebuildCmd = &cobra.Command{
	Use:   "rebuild",
	Short: "regenerate derived records from the authoritative records",
	Long: `Regenerate the derived records (the symbol index and each
project's digest) from the authoritative records, atomically.
Idempotent: a rebuild after a clean rebuild produces no changes.
Refused while another process, such as ` + "`mempro serve`" + `, writes the store.`,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		// Reconcile-first: rebuilding derived records from a torn
		// turn would bake crash debris into the symbol index.
		ops, err := reconciledOps()
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		opts := memops.IndexBuildOptions{
			Quiet:  indexFlagQuiet,
			Logger: stderrLogger(),
		}
		return ops.RegenerateDerivedState(context.Background(), opts)
	},
}

var indexCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "report drift between derived records and what rebuild would produce",
	Long: `Compute what rebuild would produce and compare to what the
store holds. Prints any drift to stdout. Exits 0 when all derived records match
the rebuild output; exits 1 when drift is detected. Never writes
anything and runs no startup recovery, so it is safe while ` + "`mempro serve`" + `
runs.`,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()
		ops, err := openStoreForRead(ctx)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		opts := memops.IndexBuildOptions{
			Quiet:  indexFlagQuiet,
			Logger: stderrLogger(),
		}
		result, err := ops.CheckDerivedState(ctx, opts)
		if err != nil {
			return err
		}
		// Print drift to stdout regardless of --quiet (it's the
		// command's primary output, not informational chatter).
		for _, d := range result.Drifts {
			if d.Detail != "" {
				fmt.Printf("%s: %s (%s)\n", d.Path, d.Status, d.Detail)
			} else {
				fmt.Printf("%s: %s\n", d.Path, d.Status)
			}
		}
		if !result.OK() {
			// Exit non-zero without printing the cobra usage line —
			// drift is a normal outcome, not an invocation error.
			exitClosed(ops, 1)
		}
		if indexFlagVerbose && !indexFlagQuiet {
			log.Info("index: check ok")
		}
		return nil
	},
	SilenceUsage:  true,
	SilenceErrors: false,
}

func stderrLogger() func(format string, args ...any) {
	return func(format string, args ...any) {
		log.Info(format, args...)
	}
}

func init() {
	indexCmd.PersistentFlags().BoolVar(&indexFlagQuiet, "quiet", false, "suppress per-step output")
	indexCheckCmd.Flags().BoolVarP(&indexFlagVerbose, "verbose", "v", false, "print confirmation when no drift is detected")

	indexCmd.AddCommand(indexRebuildCmd)
	indexCmd.AddCommand(indexCheckCmd)
	rootCmd.AddCommand(indexCmd)
}
