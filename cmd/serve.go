package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"

	"mempro/internal/log"
	"mempro/internal/opencodehook"
)

// shutdownGrace bounds how long a stop waits for calls in flight.
const shutdownGrace = 15 * time.Second

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "run the memory service for the opencode plugin until stopped",
	Long: `Open the store directory (the format check, then startup recovery),
listen on MEMPRO_SERVICE_ADDR (default ` + opencodehook.DefaultAddr + `, loopback
only) and serve the opencode plugin in the foreground. Start it before
opencode. SIGINT or SIGTERM stops it cleanly with a checkpoint.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		addr := os.Getenv("MEMPRO_SERVICE_ADDR")
		if addr == "" {
			addr = opencodehook.DefaultAddr
		}
		if err := opencodehook.CheckLoopback(addr); err != nil {
			return err
		}
		embedding, err := embeddingSettings()
		if err != nil {
			return err
		}
		ops, err := reconciledOps()
		if err != nil {
			return err
		}
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		svc := opencodehook.New(ops, embedding)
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
		return errors.Join(serveErr, svc.Stop(context.WithoutCancel(ctx)))
	},
}

// embeddingSettings reads the [embedding] table of
// ~/.config/mempro/config.toml. A missing file or table names no model,
// and recall runs symbolic-only.
func embeddingSettings() (opencodehook.Embedding, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return opencodehook.Embedding{}, fmt.Errorf("serve: mempro settings: %w", err)
	}
	path := filepath.Join(home, ".config", "mempro", "config.toml")
	var settings struct {
		Embedding struct {
			Model        string `toml:"model"`
			VectorLength int    `toml:"vectorLength"`
		} `toml:"embedding"`
	}
	if _, err := toml.DecodeFile(path, &settings); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return opencodehook.Embedding{}, nil
		}
		return opencodehook.Embedding{}, fmt.Errorf("serve: %s: %w", path, err)
	}
	e := opencodehook.Embedding{Model: settings.Embedding.Model, VectorLength: settings.Embedding.VectorLength}
	if provider, id, _ := strings.Cut(e.Model, "/"); e.Model != "" && (provider == "" || id == "") {
		return opencodehook.Embedding{}, fmt.Errorf("serve: %s: [embedding] model %q is not \"provider/model\"", path, e.Model)
	}
	if e.VectorLength < 0 {
		return opencodehook.Embedding{}, fmt.Errorf("serve: %s: [embedding] vectorLength %d is negative", path, e.VectorLength)
	}
	return e, nil
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
