package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
)

// TestWritingVerbRefusedWhileServeRuns: while `mempro serve` runs on a
// store, a second `serve`, `index rebuild` and `archive recover` against the
// same store each exit non-zero naming the store and leave the database's
// bytes as they were. Fails on a lock taken after startup recovery, or one
// only `serve` checks.
func TestWritingVerbRefusedWhileServeRuns(t *testing.T) {
	home := t.TempDir()
	_, closeOps := memopstest.OpenInClosable(t, backend.Default, home)
	if err := closeOps(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	addr := freeLoopbackAddr(t)
	t.Setenv("MEMPRO_SERVICE_ADDR", addr)
	startBuiltServe(t, home, addr)

	dbPath := sqliteadaptertest.DBPath(home)
	before := readDatabaseFiles(t, dbPath)
	for _, args := range [][]string{
		{"serve"},
		{"index", "rebuild"},
		{"archive", "recover", "thr_1"},
	} {
		_, stderr, err := runBuiltMempro(t, t.TempDir(), "", append([]string{"--home", home}, args...)...)
		if err == nil {
			t.Errorf("%v while serve runs exited 0", args)
		}
		if !strings.Contains(stderr, home) {
			t.Errorf("%v refusal does not name the store %s:\n%s", args, home, stderr)
		}
		if after := readDatabaseFiles(t, dbPath); !bytes.Equal(after, before) {
			t.Errorf("%v changed the database while serve runs", args)
		}
	}
}

// freeLoopbackAddr returns a loopback address whose port was free a moment ago.
func freeLoopbackAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

// startBuiltServe runs the built binary's `serve` on home and returns once
// it accepts connections on addr. Cleanup stops it with SIGTERM and fails
// the test unless the process is reaped.
func startBuiltServe(t *testing.T, home, addr string) {
	t.Helper()
	bin, err := filepath.Abs(builtBinary)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	userHome := t.TempDir()
	cmd := exec.CommandContext(ctx, bin, "--home", home, "serve")
	cmd.Env = append(os.Environ(),
		"HOME="+userHome,
		"XDG_CONFIG_HOME="+filepath.Join(userHome, ".config"),
		backend.EnvHome+"=",
		"MEMPRO_SERVICE_ADDR="+addr,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start serve: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		defer cancel()
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Errorf("stop serve: %v", err)
		}
		select {
		case <-exited:
		case <-time.After(30 * time.Second):
			t.Errorf("serve pid %d did not stop on SIGTERM; killing", cmd.Process.Pid)
			cancel()
			<-exited
		}
		if cmd.ProcessState == nil {
			t.Errorf("serve pid %d not reaped", cmd.Process.Pid)
		}
	})

	giveUp := time.After(30 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err == nil {
			if err := conn.Close(); err != nil {
				t.Fatal(err)
			}
			return
		}
		select {
		case err := <-exited:
			exited <- err
			t.Fatalf("serve exited before listening: %v\n%s", err, stderr.String())
		case <-giveUp:
			t.Fatalf("serve not listening on %s after 30s", addr)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// readDatabaseFiles returns the database file's bytes followed by its
// write-ahead log's, an absent log read as empty: a write lands in the log
// first.
func readDatabaseFiles(t *testing.T, dbPath string) []byte {
	t.Helper()
	db, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	wal, err := os.ReadFile(dbPath + "-wal")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return append(db, wal...)
}
