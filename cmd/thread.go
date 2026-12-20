package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"mempro/internal/log"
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
field names and shape of a thread registry record (SPEC §2.2).
Exits 2 when no thread has the id; any other failure exits 1.

A read: it never reconciles, stamps the format or writes the event log,
so it is safe while the memory service runs.`,
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: false,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		thrID := args[0]
		ctx := context.Background()
		ops, err := openStoreForRead(ctx)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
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
