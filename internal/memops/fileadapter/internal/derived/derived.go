// Package derived reads and writes the git backend's derived files
// (symbols.jsonl and projects/prj_<n>/digest.json), regenerating them
// from canonical sources through internal/index.
//
// Top-level entry points for `mempro index rebuild` and
// `mempro index check`. The two share the same build pipeline; check
// is rebuild-with-no-writes plus a per-file comparison against what is
// currently on disk.
package derived

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"mempro/internal/index"
	"mempro/internal/memops"
	"mempro/internal/memops/fileadapter/internal/store"
)

// rebuildFaultInjector, when installed, is applied to the symbol set every
// Rebuild is about to write. It exists solely for the barrier's
// persistent-derived-break test: forcing a PERSISTENT derived drift — a
// Rebuild whose output never matches what Check recomputes from the
// (unchanged) spine — drives the day barrier's B6 quarantine-and-proceed
// posture, which no natural corruption can exercise because a plain
// rebuild always re-derives Check-clean output. Production never installs it; the nil check
// is one branch on the cold rebuild path. Kept in the always-compiled path
// (not build-tagged) for the crashpoint seam's bit-rot reason.
var (
	faultMu              sync.Mutex
	rebuildFaultInjector func([]index.SymbolRecord) []index.SymbolRecord
)

// SetRebuildFaultInjector installs fn as the test-only rebuild fault
// injector and returns a restore closure a test should defer. Passing nil
// clears it. Guarded so it is race-clean under -race even when other
// packages' tests drive Rebuild concurrently.
func SetRebuildFaultInjector(fn func([]index.SymbolRecord) []index.SymbolRecord) (restore func()) {
	faultMu.Lock()
	prev := rebuildFaultInjector
	rebuildFaultInjector = fn
	faultMu.Unlock()
	return func() {
		faultMu.Lock()
		rebuildFaultInjector = prev
		faultMu.Unlock()
	}
}

func currentFaultInjector() func([]index.SymbolRecord) []index.SymbolRecord {
	faultMu.Lock()
	defer faultMu.Unlock()
	return rebuildFaultInjector
}

// Options controls Rebuild and Check behavior.
//
// Logger receives one progress line per significant step (one per
// project digest written, one for symbols, one summary). Nil Logger is
// silent. Quiet, when true, suppresses logger calls regardless.
//
// Warner is invoked for recoverable issues (missing meta.json on a
// referenced project, etc.). Defaults to Logger if nil.
type Options struct {
	Quiet  bool
	Logger func(format string, args ...any)
	Warner func(format string, args ...any)
}

// Rebuild regenerates all derived files (symbols.jsonl + per-project
// digest.json) atomically from spine.jsonl. Returns the first error
// encountered. Successful return means every derived file is in sync
// with the canonical spine at the moment of return.
func Rebuild(paths store.MemproPaths, opts Options) error {
	logf, warnf := loggers(opts)

	plan, err := buildPlan(paths, warnf)
	if err != nil {
		return err
	}

	syms := plan.symbols
	if inject := currentFaultInjector(); inject != nil {
		syms = inject(syms)
	}
	if err := writeSymbols(paths.Symbols, syms); err != nil {
		return fmt.Errorf("rebuild: write symbols: %w", err)
	}
	logf("index: wrote %s (%d symbols)", paths.Symbols, len(syms))

	// Write digests in a deterministic order (lexical project id) for
	// readable progress output.
	ids := make([]string, 0, len(plan.digests))
	for id := range plan.digests {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := WriteDigest(paths.ProjectsDir, id, plan.digests[id]); err != nil {
			return fmt.Errorf("rebuild: write digest %s: %w", id, err)
		}
		logf("index: wrote projects/%s/%s", id, store.ProjectDigestFileName)
	}

	logf("index: rebuild ok (%d symbols, %d digests)", len(plan.symbols), len(plan.digests))
	return nil
}

// Check computes what Rebuild would write and compares to what is on
// disk. It never writes anything. The returned memops.CheckResult is
// non-nil even on success; callers should consult result.OK() and
// result.Drifts.
//
// Drift detection covers:
//   - symbols.jsonl: stale (content differs) or missing.
//   - projects/prj_<n>/digest.json: stale, missing.
//   - extra digest.json files for projects not present in spine: NOT
//     reported as drift, per the conservative removal policy. (The
//     directory exists; its digest is left in place.) [OPEN: revisit
//     once we have empirical evidence on stale-digest frequency.]
func Check(paths store.MemproPaths, opts Options) (memops.CheckResult, error) {
	_, warnf := loggers(opts)

	plan, err := buildPlan(paths, warnf)
	if err != nil {
		return memops.CheckResult{}, err
	}

	var drifts []memops.Drift

	// Symbols.
	wantSymbols, err := encodeSymbolsJSONL(plan.symbols)
	if err != nil {
		return memops.CheckResult{}, fmt.Errorf("check: encode symbols: %w", err)
	}
	gotSymbols, err := os.ReadFile(paths.Symbols)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			drifts = append(drifts, memops.Drift{Path: paths.Symbols, Status: "missing"})
		} else {
			return memops.CheckResult{}, fmt.Errorf("check: read %s: %w", paths.Symbols, err)
		}
	} else if !bytes.Equal(gotSymbols, wantSymbols) {
		drifts = append(drifts, memops.Drift{
			Path:   paths.Symbols,
			Status: "stale",
			Detail: fmt.Sprintf("got %d bytes, want %d bytes", len(gotSymbols), len(wantSymbols)),
		})
	}

	// Digests.
	ids := make([]string, 0, len(plan.digests))
	for id := range plan.digests {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		path := filepath.Join(paths.ProjectsDir, id, store.ProjectDigestFileName)
		wantBytes, err := encodeDigestJSON(plan.digests[id])
		if err != nil {
			return memops.CheckResult{}, fmt.Errorf("check: encode digest %s: %w", id, err)
		}
		gotBytes, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				drifts = append(drifts, memops.Drift{Path: path, Status: "missing"})
				continue
			}
			return memops.CheckResult{}, fmt.Errorf("check: read %s: %w", path, err)
		}
		if !bytes.Equal(gotBytes, wantBytes) {
			drifts = append(drifts, memops.Drift{
				Path:   path,
				Status: "stale",
				Detail: fmt.Sprintf("got %d bytes, want %d bytes", len(gotBytes), len(wantBytes)),
			})
		}
	}

	return memops.CheckResult{Drifts: drifts}, nil
}

// plan holds the in-memory result of running the build pipeline.
type plan struct {
	symbols []index.SymbolRecord
	digests map[string]memops.ProjectDigest
}

func buildPlan(paths store.MemproPaths, warnf func(format string, args ...any)) (plan, error) {
	spine, err := store.ReadSpine(paths.Spine)
	if err != nil {
		return plan{}, fmt.Errorf("read spine: %w", err)
	}
	threads, err := store.LoadAllThreadFrontmatter(paths, warnf)
	if err != nil {
		return plan{}, fmt.Errorf("load thread frontmatter: %w", err)
	}
	syms := index.BuildSymbols(spine, threads)
	digs, err := index.BuildDigests(spine, loadSpineProjectMetas(paths, spine, warnf), warnf)
	if err != nil {
		return plan{}, fmt.Errorf("build digests: %w", err)
	}
	return plan{symbols: syms, digests: digs}, nil
}

// loadSpineProjectMetas reads the meta of each project spine references.
// A meta that is missing is left out for BuildDigests to report; one that
// cannot be read or parsed is warned about and left out, so a damaged
// meta.json never fails the rebuild.
func loadSpineProjectMetas(paths store.MemproPaths, spine []memops.SpineRecord, warnf func(format string, args ...any)) []memops.ProjectMeta {
	var ids []string
	seen := make(map[string]bool)
	for _, r := range spine {
		if !seen[r.Project] {
			seen[r.Project] = true
			ids = append(ids, r.Project)
		}
	}
	sort.Strings(ids)
	metas := make([]memops.ProjectMeta, 0, len(ids))
	for _, id := range ids {
		meta, err := store.LoadProjectMeta(paths, id)
		if errors.Is(err, memops.ErrProjectNotFound) {
			continue
		}
		if err != nil {
			warnf("index: %v", err)
			continue
		}
		metas = append(metas, meta)
	}
	return metas
}

// ReadSymbols reads a symbols.jsonl file. A missing file is treated as an
// empty index.
func ReadSymbols(path string) ([]index.SymbolRecord, error) {
	records, err := store.ReadJSONL[index.SymbolRecord](path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return records, err
}

// writeSymbols writes a symbols.jsonl file, sorted by symbol.
func writeSymbols(path string, records []index.SymbolRecord) error {
	return store.WriteJSONL(path, records, func(r index.SymbolRecord) string { return r.Symbol })
}

// WriteDigest writes a single digest atomically to
// <projectsDir>/<projectID>/digest.json. The project directory is
// created if missing.
func WriteDigest(projectsDir, projectID string, digest memops.ProjectDigest) error {
	dir := filepath.Join(projectsDir, projectID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("write digest %s: mkdir: %w", projectID, err)
	}
	path := filepath.Join(dir, store.ProjectDigestFileName)
	encoded, err := encodeDigestJSON(digest)
	if err != nil {
		return fmt.Errorf("write digest %s: encode: %w", projectID, err)
	}
	if err := store.WriteFileAtomic(path, encoded); err != nil {
		return fmt.Errorf("write digest %s: %w", projectID, err)
	}
	return nil
}

// encodeDigestJSON returns the canonical on-disk byte form of a digest.
// Pretty-printed (2-space indent) for line-grain git diffs; trailing
// newline is appended by json.Encoder. The same byte stream is used by
// both write and check paths, so byte-for-byte comparison in `check` is
// faithful to whatever WriteDigest emits.
func encodeDigestJSON(d memops.ProjectDigest) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeSymbolsJSONL returns the canonical on-disk byte form of a
// symbols.jsonl file: records sorted by symbol, one JSON object per
// line, trailing newline. Mirrors store.WriteJSONL's encoding so
// `check` can compare without disk round-trips. Duplicate-symbol
// detection happens here too — BuildSymbols guarantees uniqueness, but
// being explicit keeps the layer contracted.
func encodeSymbolsJSONL(records []index.SymbolRecord) ([]byte, error) {
	sorted := make([]index.SymbolRecord, len(records))
	copy(sorted, records)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Symbol < sorted[j].Symbol })

	seen := make(map[string]struct{}, len(sorted))
	for _, r := range sorted {
		if _, dup := seen[r.Symbol]; dup {
			return nil, fmt.Errorf("duplicate symbol %q", r.Symbol)
		}
		seen[r.Symbol] = struct{}{}
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, r := range sorted {
		if err := enc.Encode(r); err != nil {
			return nil, fmt.Errorf("encode symbol %q: %w", r.Symbol, err)
		}
	}
	return buf.Bytes(), nil
}

func loggers(opts Options) (logf, warnf func(format string, args ...any)) {
	logf = func(string, ...any) {}
	if !opts.Quiet && opts.Logger != nil {
		logf = opts.Logger
	}
	warnf = opts.Warner
	if warnf == nil {
		warnf = logf
	}
	if opts.Quiet {
		warnf = func(string, ...any) {}
	}
	return
}
