package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"mempro/internal/memops/backend"
	"mempro/internal/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "print version identity and the home's on-disk format",
	Long: `Print this binary's identity — memory service version, the
on-disk format it writes, the build stamp, the Go toolchain — plus the
resolved $MEMPRO_HOME and the format revision recorded there.

Deliberately ungated: this is the diagnostic you run precisely WHEN the
home is absent, unreadable, or written by a newer mempro. It never runs
the SPEC §9.1 format gate, never reconciles, and never fails on a broken
home — a home it cannot read is reported as such and the command still
exits 0.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print(version.Long())

		home, err := backend.ResolveHome(flagHome)
		if err != nil {
			// Even unresolvable paths are reportable rather than fatal — the
			// binary identity above is the half that always prints.
			fmt.Print(version.Row("home", "unresolved: "+err.Error()))
			return nil
		}
		fmt.Print(version.Row("home", home))

		// The store is opened through openStore rather than openHome: openHome
		// runs the gate, and a gated `version` would refuse exactly when it is
		// most needed. Nothing here writes or reconciles. A store that cannot
		// be opened is reported as an unreadable format revision.
		fmt.Print(version.Row("on disk", storeFormatLabel(home)))
		return nil
	},
	SilenceUsage: true,
}

// storeFormatLabel reads the format revision of the store in home through
// the port and renders it for the version report.
func storeFormatLabel(home string) string {
	s, err := readSettings()
	if err != nil {
		return version.HomeFormatLabel(false, 0, err)
	}
	ops, err := openStore(home, s)
	if err != nil {
		return version.HomeFormatLabel(false, 0, err)
	}
	found, format, err := ops.HomeFormat(context.Background())
	if cerr := ops.Close(context.Background()); cerr != nil {
		err = errors.Join(err, cerr)
	}
	return version.HomeFormatLabel(found, format, err)
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
