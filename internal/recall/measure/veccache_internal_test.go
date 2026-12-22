package measure

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"mempro/internal/recall/scoring"
)

// TestVecCache_RefusesAnotherModelsManifest: Write and Sweep refuse a manifest
// recording another embedding key, or none while holding entries, and leave
// the cache directory as they found it.
func TestVecCache_RefusesAnotherModelsManifest(t *testing.T) {
	entries := map[string]manifestEntry{"thr_old": {Watermark: 1, BodyHash: "h", ChunkCount: 0}}
	tests := []struct {
		name string
		seed func(t *testing.T, dir string)
	}{
		{"another key", func(t *testing.T, dir string) {
			old := newVecCache(nil, nil, embeddingKey{Model: "a/one", VectorLength: 2}, dir)
			if err := old.saveManifest(manifest{Threads: entries}); err != nil {
				t.Fatalf("seed manifest: %v", err)
			}
		}},
		{"no key with entries", func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, vecCacheManifestName), []byte(`{"threads":{"thr_old":{"dispatch_watermark":1,"body_hash":"h","chunk_count":0}}}`), 0o644); err != nil {
				t.Fatalf("seed manifest: %v", err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.seed(t, dir)
			before, err := os.ReadFile(filepath.Join(dir, vecCacheManifestName))
			if err != nil {
				t.Fatalf("read seeded manifest: %v", err)
			}

			c := newVecCache(nil, nil, embeddingKey{Model: "a/two", VectorLength: 2}, dir)
			ctx := context.Background()
			err = c.Write(ctx, cacheEntry{
				threadID: "thr_new",
				coarse:   scoring.ThreadVector{ThreadID: "thr_new", Vector: []float64{1, 0}},
				bodyHash: "h2",
			})
			if err == nil {
				t.Error("Write on another model's manifest returned nil")
			}
			if err := c.Sweep(ctx, nil); err == nil {
				t.Error("Sweep on another model's manifest returned nil")
			}

			after, err := os.ReadFile(filepath.Join(dir, vecCacheManifestName))
			if err != nil {
				t.Fatalf("read manifest after: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Errorf("manifest changed:\nbefore %s\nafter  %s", before, after)
			}
			if _, err := os.Stat(c.vecPath("thr_new")); !os.IsNotExist(err) {
				t.Errorf("Write left a .vec: stat err = %v", err)
			}
		})
	}
}
