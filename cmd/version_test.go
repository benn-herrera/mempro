package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mempro/internal/eventlog"
	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/memops/sqliteadapter/sqliteadaptertest"
	"mempro/internal/version"
)

// Versioning CLI surface: `--version` / `version`, and the
// un-bypassable home on-disk format gate with its --allow-newer-home
// override.

// writeHomeFormat writes a format revision into an existing home,
// standing in for "a home a newer mempro wrote".
func writeHomeFormat(t *testing.T, home string, format int) {
	t.Helper()
	if err := sqliteadaptertest.SetHomeFormat(home, format); err != nil {
		t.Fatal(err)
	}
}

// TestVersionFlagPrintsShortFormOnly: `mempro --version` prints
// version.Short() and nothing else — cobra's default template would wrap
// it in a second "mempro version X" line.
func TestVersionFlagPrintsShortFormOnly(t *testing.T) {
	out := runCLI(t, t.TempDir(), "--version")
	if out != version.Short()+"\n" {
		t.Errorf("--version = %q, want %q", out, version.Short()+"\n")
	}
}

// TestVersionSubcommandOnAbsentHome: `version` is the diagnostic you run
// when the home is missing — it reports the absence and still exits 0.
func TestVersionSubcommandOnAbsentHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "never-created")
	out := runCLI(t, home, "version")

	if !strings.Contains(out, version.Long()) {
		t.Errorf("version output missing the long form:\n%s", out)
	}
	if !strings.Contains(out, version.Row("home", home)) {
		t.Errorf("version output missing the resolved home path:\n%s", out)
	}
	if !strings.Contains(out, "absent") {
		t.Errorf("version output does not report an absent stamp:\n%s", out)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Errorf("version created something at %s (stat err=%v); it must never write", home, err)
	}
}

// TestVersionSubcommandNeverGates: a home newer than this binary REFUSES
// every gated verb, but `version` still reports it and exits 0 — that is
// the whole point of the diagnostic.
func TestVersionSubcommandNeverGates(t *testing.T) {
	home := t.TempDir()
	runCLI(t, home, "init", "--quiet")
	writeHomeFormat(t, home, 99)

	if err := execCLI(home, "archive", "list"); err == nil {
		t.Fatal("archive list on a newer home succeeded; the gate is bypassable")
	}
	out := runCLI(t, home, "version")
	if !strings.Contains(out, version.Row("on disk", "99")) {
		t.Errorf("version did not report the on-disk format 99:\n%s", out)
	}
}

// TestVersionSubcommandReportsUnreadableStamp: a store that cannot be read
// is text in the report, not a failure.
func TestVersionSubcommandReportsUnreadableStamp(t *testing.T) {
	home := t.TempDir()
	runCLI(t, home, "init", "--quiet")
	if err := sqliteadaptertest.CorruptDatabase(home); err != nil {
		t.Fatal(err)
	}
	out := runCLI(t, home, "version")
	if !strings.Contains(out, version.Long()) {
		t.Errorf("version output missing the long form:\n%s", out)
	}
	if !strings.Contains(out, "unreadable:") {
		t.Errorf("version did not report an unreadable stamp:\n%s", out)
	}
}

// TestGateRefusesNewerHome: every verb that opens the substrate goes
// through the shared helper, so none of them can be used to sidestep the
// refusal.
func TestGateRefusesNewerHome(t *testing.T) {
	home := t.TempDir()
	runCLI(t, home, "init", "--quiet")
	writeHomeFormat(t, home, 99)

	for _, args := range [][]string{
		{"verify", "--quiet"},
		{"index", "check"},
		{"archive", "list"},
		{"init", "--quiet"},
	} {
		err := execCLI(home, args...)
		if err == nil || !strings.Contains(err.Error(), "newer mempro") {
			t.Errorf("%v on a newer home = %v, want the newer-home refusal", args, err)
		}
	}

	// `init` refused BEFORE scaffolding, so it did not overwrite the stamp.
	if _, format, err := memopstest.Reopen(t, backend.Default, home).HomeFormat(context.Background()); err != nil || format != 99 {
		t.Errorf("stamp after refused init = (%d, %v), want 99", format, err)
	}
}

// TestGateRefusesOlderHome fails on an open that rewrites the stored
// revision instead of refusing the older store.
func TestGateRefusesOlderHome(t *testing.T) {
	home := t.TempDir()
	runCLI(t, home, "init", "--quiet")
	older := version.CurrentHomeFormat - 1
	writeHomeFormat(t, home, older)

	_, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "archive", "list")
	if err == nil {
		t.Fatal("archive list on an older home succeeded")
	}
	for _, want := range []string{strconv.Itoa(older), strconv.Itoa(version.CurrentHomeFormat)} {
		if !strings.Contains(stderr, want) {
			t.Errorf("refusal does not name revision %s:\n%s", want, stderr)
		}
	}
	if _, format, err := memopstest.Reopen(t, backend.Default, home).HomeFormat(context.Background()); err != nil || format != older {
		t.Errorf("stored revision after refusal = (%d, %v), want %d", format, err, older)
	}
}

// TestOpenOfNonStoreDirectoryWritesNothing fails on an open that writes a
// bootstrap log line, or creates logs/, in a directory holding no store
// before refusing.
func TestOpenOfNonStoreDirectoryWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
	}{
		{name: "empty directory"},
		{name: "unrelated file", files: []string{"notes.txt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			for _, f := range tc.files {
				if err := os.WriteFile(filepath.Join(home, f), []byte("not a store\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			before := storeListing(t, home)

			_, stderr, err := runBuiltMempro(t, t.TempDir(), "", "--home", home, "archive", "list")
			if err == nil {
				t.Fatal("archive list on a directory with no store succeeded")
			}
			if !strings.Contains(stderr, "no store database") {
				t.Errorf("refusal does not report the missing store:\n%s", stderr)
			}
			if after := storeListing(t, home); !maps.Equal(before, after) {
				t.Errorf("directory changed: before %v, after %v", before, after)
			}
		})
	}
}

// TestAllowNewerHomeOverrideLeavesATrace: the override works, and using it
// is recorded in the event log as well as on stderr — a knowingly-unsafe
// open must be reconstructable after the fact.
func TestAllowNewerHomeOverrideLeavesATrace(t *testing.T) {
	home := t.TempDir()
	runCLI(t, home, "init", "--quiet")
	writeHomeFormat(t, home, 99)

	if err := execCLI(home, "index", "rebuild", "--allow-newer-home"); err != nil {
		t.Fatalf("index rebuild --allow-newer-home: %v", err)
	}

	logs := readHomeLogs(t, home)
	wantOverride := fmt.Sprintf("system.home-format-override on-disk=99 binary=%d", version.CurrentHomeFormat)
	if !strings.Contains(logs, wantOverride) {
		t.Errorf("event log missing the override trace:\n%s", logs)
	}
	// system.bootstrap carries the EFFECTIVE revision the session ran
	// against, not the constant this binary writes.
	if !strings.Contains(logs, "home-format=99") {
		t.Errorf("event log bootstrap line does not carry the effective format:\n%s", logs)
	}
}

func readHomeLogs(t *testing.T, home string) string {
	t.Helper()
	entries, err := filepath.Glob(filepath.Join(eventlog.Dir(home), "*.log"))
	if err != nil {
		t.Fatalf("glob logs: %v", err)
	}
	var b strings.Builder
	for _, e := range entries {
		data, err := os.ReadFile(e)
		if err != nil {
			t.Fatalf("read %s: %v", e, err)
		}
		b.Write(data)
	}
	return b.String()
}
