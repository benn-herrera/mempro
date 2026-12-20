package derived

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"mempro/internal/index"
	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter/internal/store"
)

// hasGit skips the test if git isn't on PATH (Init's git step requires it).
func hasGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not in PATH: %v", err)
	}
}

// initFreshHome scaffolds a mempro home with store.Init and returns
// the resulting paths.
func initFreshHome(t *testing.T) store.MemproPaths {
	t.Helper()
	hasGit(t)
	home := t.TempDir()
	paths := store.PathsForHome(home)
	if err := store.Init(paths, store.InitOptions{Quiet: true}); err != nil {
		t.Fatalf("store.Init: %v", err)
	}
	return paths
}

// writeSpine writes the given spine records via store.WriteSpine.
func writeSpine(t *testing.T, paths store.MemproPaths, recs []memops.SpineRecord) {
	t.Helper()
	if err := store.WriteSpine(paths.Spine, recs); err != nil {
		t.Fatalf("WriteSpine: %v", err)
	}
}

func TestRebuildEndToEnd(t *testing.T) {
	paths := initFreshHome(t)
	writeSpine(t, paths, []memops.SpineRecord{
		{
			ID: "thr_1", Project: "prj_default",
			Anchors: []string{"alpha", "beta", "gamma", "delta"},
			Summary: "first thread", State: memops.ThreadWIP,
			Created: "2026-05-09T04:00:00-07:00", LastEngaged: "2026-05-09T04:00:00-07:00", StateChanged: "2026-05-09T04:00:00-07:00",
			TurnCount: 3, RecallFires: 0,
		},
		{
			ID: "thr_2", Project: "prj_default",
			Anchors: []string{"alpha", "epsilon", "zeta", "eta"},
			Summary: "second thread sharing alpha", State: memops.ThreadResolved,
			Created: "2026-05-09T04:01:00-07:00", LastEngaged: "2026-05-09T04:01:00-07:00", StateChanged: "2026-05-09T04:01:00-07:00",
			TurnCount: 2, RecallFires: 2,
		},
	})

	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}

	syms, err := ReadSymbols(paths.Symbols)
	if err != nil {
		t.Fatalf("ReadSymbols: %v", err)
	}
	if len(syms) != 7 {
		t.Errorf("got %d symbols, want 7: %#v", len(syms), syms)
	}
	bySym := make(map[string]index.SymbolRecord, len(syms))
	for _, s := range syms {
		bySym[s.Symbol] = s
	}
	alpha, ok := bySym["alpha"]
	if !ok {
		t.Fatal("missing symbol alpha")
	}
	// thr_2 has higher recall_fires (2 vs 0) so it must lead alpha.threads.
	if len(alpha.Threads) != 2 || alpha.Threads[0] != "thr_2" || alpha.Threads[1] != "thr_1" {
		t.Errorf("alpha.threads = %v, want [thr_2 thr_1]", alpha.Threads)
	}

	digestPath := filepath.Join(paths.ProjectsDir, "prj_default", store.ProjectDigestFileName)
	if _, err := os.Stat(digestPath); err != nil {
		t.Fatalf("digest missing: %v", err)
	}
}

func TestCheckCleanAfterRebuild(t *testing.T) {
	paths := initFreshHome(t)
	writeSpine(t, paths, []memops.SpineRecord{
		{
			ID: "thr_1", Project: "prj_default",
			Anchors: []string{"alpha", "beta", "gamma", "delta"},
			Summary: "x", State: memops.ThreadActive,
			Created: "2026-05-09T04:00:00-07:00", LastEngaged: "2026-05-09T04:00:00-07:00", StateChanged: "2026-05-09T04:00:00-07:00",
		},
	})
	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}
	res, err := Check(paths, Options{Quiet: true})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !res.OK() {
		t.Errorf("Check after Rebuild reported drift: %+v", res.Drifts)
	}
}

func TestCheckCleanOnEmptyHome(t *testing.T) {
	// Init only — no rebuild, no spine writes. Spine and symbols are
	// both empty files. Check should be clean.
	paths := initFreshHome(t)
	res, err := Check(paths, Options{Quiet: true})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !res.OK() {
		t.Errorf("Check on fresh init reported drift: %+v", res.Drifts)
	}
}

func TestCheckDetectsCorruptSymbols(t *testing.T) {
	paths := initFreshHome(t)
	writeSpine(t, paths, []memops.SpineRecord{
		{
			ID: "thr_1", Project: "prj_default",
			Anchors: []string{"alpha", "beta", "gamma", "delta"},
			Summary: "x", State: memops.ThreadActive,
			Created: "2026-05-09T04:00:00-07:00", LastEngaged: "2026-05-09T04:00:00-07:00", StateChanged: "2026-05-09T04:00:00-07:00",
		},
	})
	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}
	// Append a bogus line to symbols.jsonl.
	f, err := os.OpenFile(paths.Symbols, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open symbols: %v", err)
	}
	if _, err := f.WriteString(`{"symbol":"BOGUS"}` + "\n"); err != nil {
		t.Fatalf("append: %v", err)
	}
	f.Close()

	res, err := Check(paths, Options{Quiet: true})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.OK() {
		t.Fatal("expected drift, got clean")
	}
	found := false
	for _, d := range res.Drifts {
		if strings.HasSuffix(d.Path, "symbols.jsonl") && d.Status == "stale" {
			found = true
		}
	}
	if !found {
		t.Errorf("did not see symbols.jsonl stale drift; got: %+v", res.Drifts)
	}
}

func TestCheckDetectsMissingDigest(t *testing.T) {
	paths := initFreshHome(t)
	writeSpine(t, paths, []memops.SpineRecord{
		{
			ID: "thr_1", Project: "prj_default",
			Anchors: []string{"alpha", "beta", "gamma", "delta"},
			Summary: "x", State: memops.ThreadActive,
			Created: "2026-05-09T04:00:00-07:00", LastEngaged: "2026-05-09T04:00:00-07:00", StateChanged: "2026-05-09T04:00:00-07:00",
		},
	})
	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("Rebuild: %v", err)
	}
	digestPath := filepath.Join(paths.ProjectsDir, "prj_default", store.ProjectDigestFileName)
	if err := os.Remove(digestPath); err != nil {
		t.Fatalf("remove digest: %v", err)
	}
	res, err := Check(paths, Options{Quiet: true})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if res.OK() {
		t.Fatal("expected drift, got clean")
	}
	found := false
	for _, d := range res.Drifts {
		if d.Path == digestPath && d.Status == "missing" {
			found = true
		}
	}
	if !found {
		t.Errorf("did not see missing digest drift; got: %+v", res.Drifts)
	}
}

func TestRebuildIsIdempotent(t *testing.T) {
	paths := initFreshHome(t)
	writeSpine(t, paths, []memops.SpineRecord{
		{
			ID: "thr_1", Project: "prj_default",
			Anchors: []string{"alpha", "beta", "gamma", "delta"},
			Summary: "x", State: memops.ThreadActive,
			Created: "2026-05-09T04:00:00-07:00", LastEngaged: "2026-05-09T04:00:00-07:00", StateChanged: "2026-05-09T04:00:00-07:00",
		},
	})
	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("first Rebuild: %v", err)
	}
	symBytes1, err := os.ReadFile(paths.Symbols)
	if err != nil {
		t.Fatalf("read symbols: %v", err)
	}
	digestPath := filepath.Join(paths.ProjectsDir, "prj_default", store.ProjectDigestFileName)
	digBytes1, err := os.ReadFile(digestPath)
	if err != nil {
		t.Fatalf("read digest: %v", err)
	}

	if err := Rebuild(paths, Options{Quiet: true}); err != nil {
		t.Fatalf("second Rebuild: %v", err)
	}
	symBytes2, _ := os.ReadFile(paths.Symbols)
	digBytes2, _ := os.ReadFile(digestPath)
	if string(symBytes1) != string(symBytes2) {
		t.Errorf("symbols.jsonl changed between rebuilds")
	}
	if string(digBytes1) != string(digBytes2) {
		t.Errorf("digest.json changed between rebuilds")
	}
}

// TestSymbolRecordRoundTrip exercises symbols.jsonl write/read with the
// Increment-3 superseded_in field, including an empty (non-superseded)
// record.
func TestSymbolRecordRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "symbols.jsonl")

	in := []index.SymbolRecord{
		{
			Symbol:         "abandoned",
			Threads:        []string{"thr_1", "thr_2"},
			AnchorIn:       []string{},
			SupersededIn:   []string{"thr_1", "thr_2"},
			SourceDominant: memops.SourceModel,
		},
		{
			Symbol:         "alpha",
			Threads:        []string{"thr_1"},
			AnchorIn:       []string{"thr_1"},
			SupersededIn:   []string{},
			SourceDominant: memops.SourceCurator,
		},
	}
	if err := writeSymbols(path, in); err != nil {
		t.Fatalf("writeSymbols: %v", err)
	}
	got, err := ReadSymbols(path)
	if err != nil {
		t.Fatalf("ReadSymbols: %v", err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("symbols round-trip mismatch:\n got: %#v\nwant: %#v", got, in)
	}
}

func TestWriteDigestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	digest := memops.ProjectDigest{
		Project: "prj_1", DisplayName: "demo", ThreadCount: 2,
		RecentAnchors: []string{"alpha", "beta"}, OneLineSummary: "alpha, beta", ByteSize: 0,
	}
	if err := WriteDigest(dir, "prj_1", digest); err != nil {
		t.Fatalf("WriteDigest: %v", err)
	}
	path := filepath.Join(dir, "prj_1", store.ProjectDigestFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var got memops.ProjectDigest
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(got, digest) {
		t.Errorf("round-trip mismatch:\n got: %#v\nwant: %#v", got, digest)
	}
	// Confirm the file ends with a newline (line-grain diffs).
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Errorf("digest file missing trailing newline")
	}
	// Confirm pretty-printing (indent) — first content character should be `{`,
	// followed by newline.
	if !strings.HasPrefix(string(data), "{\n") {
		t.Errorf("digest file not pretty-printed: %q", string(data[:20]))
	}
}

// --- store helpers (LoadAllThreadFrontmatter, ListThreadIDs) -----------
// Tests for these live alongside thread_io_test.go but are exercised
// here through the index path; the dedicated unit tests for the helpers
// themselves are in store.

func TestLoadAllThreadFrontmatterTolerantOnParseError(t *testing.T) {
	tmp := t.TempDir()
	paths := store.PathsForHome(tmp)
	if err := os.MkdirAll(paths.ThreadsDir, 0o755); err != nil {
		t.Fatalf("mkdir threads: %v", err)
	}

	// Two well-formed threads.
	for _, id := range []string{"thr_1", "thr_2"} {
		th := memops.Thread{
			Meta: memops.ThreadMeta{
				ID: id, Project: "prj_1",
				Summary: "s", State: memops.ThreadActive,
				Created: "2026-05-01T00:00:00Z", LastEngaged: "2026-05-01T00:00:00Z", StateChanged: "2026-05-01T00:00:00Z",
			},
			Body: "b\n",
		}
		if err := store.SeedThread(paths, th); err != nil {
			t.Fatalf("save %s: %v", id, err)
		}
	}
	// One malformed thread — thread.md missing the closing delimiter.
	badDir := filepath.Join(paths.ThreadsDir, "thr_3")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("mkdir bad: %v", err)
	}
	bad := filepath.Join(badDir, "thread.md")
	if err := os.WriteFile(bad, []byte("---\nid: thr_3\nproject: prj_1\nno-close\n"), 0o644); err != nil {
		t.Fatalf("write bad: %v", err)
	}

	var skipMessages []string
	logf := func(format string, args ...any) {
		skipMessages = append(skipMessages, format)
	}
	got, err := store.LoadAllThreadFrontmatter(paths, logf)
	if err != nil {
		t.Fatalf("LoadAllThreadFrontmatter: %v (must tolerate parse errors)", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d frontmatter entries, want 2 (the two well-formed)", len(got))
	}
	if len(skipMessages) != 1 {
		t.Errorf("got %d skip messages, want 1: %v", len(skipMessages), skipMessages)
	}
}

func TestLoadAllThreadFrontmatterMissingDir(t *testing.T) {
	tmp := t.TempDir()
	paths := store.PathsForHome(tmp)
	// Note: do NOT mkdir ThreadsDir — fresh init state.

	got, err := store.LoadAllThreadFrontmatter(paths, nil)
	if err != nil {
		t.Fatalf("LoadAllThreadFrontmatter: %v (missing dir is fresh-init, not error)", err)
	}
	if got != nil {
		t.Errorf("got %v, want nil slice on missing ThreadsDir", got)
	}
}

func TestListThreadIDsSortedAndFiltered(t *testing.T) {
	tmp := t.TempDir()
	paths := store.PathsForHome(tmp)
	if err := os.MkdirAll(paths.ThreadsDir, 0o755); err != nil {
		t.Fatalf("mkdir threads: %v", err)
	}

	// Create a mix of canonical thread directories and noise.
	for _, name := range []string{"thr_3", "thr_1", "thr_10", "notes", "thr_abc"} {
		p := filepath.Join(paths.ThreadsDir, name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
	}
	// A stray loose file under threads/ must be ignored (only dirs count).
	if err := os.WriteFile(filepath.Join(paths.ThreadsDir, "stray.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatalf("write stray: %v", err)
	}

	got, err := store.ListThreadIDs(paths)
	if err != nil {
		t.Fatalf("ListThreadIDs: %v", err)
	}
	want := []string{"thr_1", "thr_10", "thr_3"} // lexical, ignores non-canonical
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// Also verify the result is in fact sorted (defensive — exercises
	// the documented contract independently of the want-comparison).
	if !sort.StringsAreSorted(got) {
		t.Errorf("ListThreadIDs not sorted: %v", got)
	}
}

func TestListThreadIDsMissingDir(t *testing.T) {
	tmp := t.TempDir()
	paths := store.PathsForHome(tmp)
	got, err := store.ListThreadIDs(paths)
	if err != nil {
		t.Fatalf("ListThreadIDs missing dir: %v", err)
	}
	if got != nil {
		t.Errorf("got %v, want nil on missing dir", got)
	}
}
