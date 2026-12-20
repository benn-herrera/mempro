package main

import (
	"context"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memops"
	"mempro/internal/memops/backend"
	opencodeplugin "mempro/opencode-plugin"
)

var initFlagQuiet bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "scaffold $MEMPRO_HOME and install the opencode plugin (idempotent)",
	Long: `Initialize the mempro home directory with the canonical layout
(spec §2.1) of the backend the [store] backend setting selects: seed
directives and the logs directory, plus the git backend's tree, empty
spine.jsonl/symbols.jsonl, README, .gitignore, git init and initial
commit, or the SQLite backend's database. Then install the opencode plugin as plugins/mempro/index.ts
in opencode's global config directory, where opencode loads it with no
config entry. Init writes no opencode setting. Re-running over an existing
home is a near no-op; the plugin is rewritten to match this binary.`,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		s, err := readSettings()
		if err != nil {
			return err
		}
		home, err := backend.ResolveHome(flagHome)
		if err != nil {
			return err
		}
		ops, err := openStore(home, s)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		// The READ-ONLY home-format gate variant. `init` must refuse to scaffold
		// over a home written by a newer mempro, but must NOT stamp: the
		// home may not exist yet, and Init already owns the
		// write-if-missing of the format stamp.
		if _, err := checkHomeFormat(context.Background(), ops); err != nil {
			return err
		}
		opts := memops.InitOptions{
			Quiet: initFlagQuiet,
			Logger: func(format string, args ...any) {
				log.Info(format, args...)
			},
		}
		if err := ops.Init(context.Background(), opts); err != nil {
			return err
		}
		pluginPath, err := opencodeplugin.Install()
		if err != nil {
			return err
		}
		if !initFlagQuiet {
			log.Info("opencode plugin installed as %s", pluginPath)
		}
		return nil
	},
}

func init() {
	initCmd.Flags().BoolVar(&initFlagQuiet, "quiet", false, "suppress per-step output")
	rootCmd.AddCommand(initCmd)
}
