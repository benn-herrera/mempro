package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memops/backend"
	"mempro/internal/version"
)

// threadNotFoundExit is the exit status of `thread show` for an id no
// thread has, distinct from the 1 every other failure exits with, so a
// caller can tell "no such thread" from "could not read the store".
const threadNotFoundExit = 2

var threadCmd = &cobra.Command{
	Use:   "thread",
	Short: "inspect threads",
}

var threadShowCmd = &cobra.Command{
	Use:   "show <thr_id>",
	Short: "print a thread's registry record as one JSONL line",
	Long: `Print the thread's registry record as one line of JSON, with the
field names and shape of a spine.jsonl line, under either backend.
Exits 2 when no thread has the id; any other failure exits 1.

A read: it never reconciles, stamps the format or writes the event log,
so it is safe while the memory service runs.`,
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: false,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		thrID := args[0]
		ctx := context.Background()
		s, err := readSettings()
		if err != nil {
			return err
		}
		home, err := backend.ResolveHome(flagHome)
		if err != nil {
			return err
		}
		// openStore, not openHome or reconciledOps: both write (stamp,
		// event log, Reconcile). The gate's decision is acted on here
		// without any of its writes.
		ops, err := openStore(home, s)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		decision, err := checkHomeFormat(ctx, ops)
		if err != nil {
			return err
		}
		if decision.StampFormat != 0 {
			return fmt.Errorf("home is at format %d and needs a write to open; open it with another mempro command first", decision.Format)
		}
		if decision.NewerAccepted {
			fmt.Fprintf(os.Stderr, "WARNING: --allow-newer-home read a home at format %d with a mempro that writes %d\n",
				decision.Format, version.CurrentHomeFormat)
		}
		rec, found, err := ops.FindThread(ctx, thrID)
		if err != nil {
			return err
		}
		if !found {
			log.Error("no thread %s", thrID)
			exitClosed(ops, threadNotFoundExit)
		}
		line, err := json.Marshal(rec)
		if err != nil {
			return fmt.Errorf("encode %s: %w", thrID, err)
		}
		fmt.Println(string(line))
		return nil
	},
}

func init() {
	threadCmd.AddCommand(threadShowCmd)
	rootCmd.AddCommand(threadCmd)
}
