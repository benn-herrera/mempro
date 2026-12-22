package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/memservice"
)

// shutdownGrace bounds how long a stop waits for calls in flight.
const shutdownGrace = 15 * time.Second

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "run the memory service for the opencode plugin until stopped",
	Long: `Take the store lock, refusing while another process holds it, open the
store directory (the format check, startup recovery, then the day rollover,
refusing to open when a record check fails it), listen on MEMPRO_SERVICE_ADDR (default ` + memservice.DefaultAddr + `, loopback
only) and serve the opencode plugin in the foreground. Start it before
opencode. SIGINT or SIGTERM stops it cleanly with a checkpoint.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		addr := os.Getenv("MEMPRO_SERVICE_ADDR")
		if addr == "" {
			addr = memservice.DefaultAddr
		}
		if err := memservice.CheckLoopback(addr); err != nil {
			return err
		}
		s, err := readSettings()
		if err != nil {
			return err
		}
		embedding, err := s.embedding()
		if err != nil {
			return err
		}
		ops, err := reconciledOpsWith(s)
		if err != nil {
			return err
		}
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return errors.Join(fmt.Errorf("serve: %w", err), ops.Close(context.WithoutCancel(cmd.Context())))
		}
		svc := memservice.New(ops, embedding, addr)
		srv := &http.Server{Handler: svc.Handler(), ReadHeaderTimeout: 10 * time.Second}
		srv.RegisterOnShutdown(svc.CloseHostChannel)

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		served := make(chan error, 1)
		go func() { served <- srv.Serve(ln) }()
		log.Info("mempro serve: listening on %s", ln.Addr())

		var serveErr error
		select {
		case <-ctx.Done():
		case serveErr = <-served:
		}
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGrace)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			serveErr = errors.Join(serveErr, fmt.Errorf("serve: shutdown: %w", err))
		}
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		stopErr := svc.Stop(context.WithoutCancel(ctx))
		return errors.Join(serveErr, stopErr, ops.Close(context.WithoutCancel(ctx)))
	},
}

// embedding reads and validates the [embedding] table. A missing file or
// table names no model, and recall runs symbolic-only.
func (s settings) embedding() (memservice.Embedding, error) {
	var table struct {
		Model        string `toml:"model"`
		VectorLength int    `toml:"vectorLength"`
	}
	if err := s.decodeTable("embedding", &table); err != nil {
		return memservice.Embedding{}, fmt.Errorf("serve: %w", err)
	}
	e := memservice.Embedding{Model: table.Model, VectorLength: table.VectorLength}
	if provider, id, _ := strings.Cut(e.Model, "/"); e.Model != "" && (provider == "" || id == "") {
		return memservice.Embedding{}, fmt.Errorf("serve: %s: [embedding] model %q is not \"provider/model\"", s.path, e.Model)
	}
	if e.VectorLength < 0 {
		return memservice.Embedding{}, fmt.Errorf("serve: %s: [embedding] vectorLength %d is negative", s.path, e.VectorLength)
	}
	return e, nil
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
