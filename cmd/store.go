package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memops"
)

// dayNotSealedExit is the exit status of `store dump --day` for a day that
// is not sealed, distinct from the 1 every other failure exits with.
const dayNotSealedExit = 2

// dayLayout is the --day flag's and the day lines' date form, a UTC day.
const dayLayout = "2006-01-02"

var flagStoreDumpDay string

var storeCmd = &cobra.Command{
	Use:   "store",
	Short: "read the store's permanent history",
}

var storeDaysCmd = &cobra.Command{
	Use:   "days",
	Short: "list the sealed days of permanent history, one JSONL line each",
	Long: `List the sealed days of permanent history, oldest first, one line of
JSON per day: its day index, its UTC date and the life events recorded
with it. A store with no sealed day prints nothing.

A read: it never reconciles or writes the event log,
so it is safe while the memory service runs.`,
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()
		ops, err := openStoreForRead(ctx)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		days, err := ops.ListSealedDays(ctx)
		if err != nil {
			return err
		}
		for _, d := range days {
			events := d.Events
			if events == nil {
				events = []memops.LifecycleEvent{}
			}
			if err := printJSONLine(struct {
				Day    int                     `json:"day"`
				Date   string                  `json:"date"`
				Events []memops.LifecycleEvent `json:"events"`
			}{d.Day, dayDate(d.Day), events}); err != nil {
				return err
			}
		}
		return nil
	},
}

var storeDumpCmd = &cobra.Command{
	Use:   "dump",
	Short: "print the store's authoritative records, one JSONL line each",
	Long: `Print the store's authoritative records — thread registry records,
thread metadata, excerpts, project metadata, archive entries and
directive files — one line of JSON per record naming its kind and key,
ordered by kind and then key. Without --day, the records as they stand;
with --day <YYYY-MM-DD>, as they stood after that UTC day's seal.
Exits 2 when the day is not sealed; any other failure exits 1.

A read: it never reconciles or writes the event log,
so it is safe while the memory service runs.`,
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		ctx := context.Background()
		var day *int
		if flagStoreDumpDay != "" {
			t, err := time.Parse(dayLayout, flagStoreDumpDay)
			if err != nil {
				return fmt.Errorf("--day: %w", err)
			}
			d := memops.DayIndexOf(t)
			day = &d
		}
		ops, err := openStoreForRead(ctx)
		if err != nil {
			return err
		}
		defer closeStore(ops, &err)
		err = ops.DumpRecords(ctx, day, func(r memops.StoreRecord) error {
			line := struct {
				Kind   string          `json:"kind"`
				Key    string          `json:"key"`
				Record json.RawMessage `json:"record,omitempty"`
				Text   *string         `json:"text,omitempty"`
			}{Kind: r.Kind, Key: r.Key, Record: r.Record}
			if r.Record == nil {
				line.Text = &r.Text
			}
			return printJSONLine(line)
		})
		if errors.Is(err, memops.ErrDayNotSealed) {
			log.Error("day %s is not sealed", flagStoreDumpDay)
			exitClosed(ops, dayNotSealedExit)
		}
		return err
	},
}

// dayDate is the UTC date of a memops.DayIndexOf day.
func dayDate(day int) string {
	return memops.DayStart(day).Format(dayLayout)
}

func printJSONLine(v any) error {
	line, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	_, err = fmt.Println(string(line))
	return err
}

func init() {
	storeDumpCmd.Flags().StringVar(&flagStoreDumpDay, "day", "", "print the records as they stood after this UTC day's seal (YYYY-MM-DD)")
	storeCmd.AddCommand(storeDaysCmd, storeDumpCmd)
	rootCmd.AddCommand(storeCmd)
}
