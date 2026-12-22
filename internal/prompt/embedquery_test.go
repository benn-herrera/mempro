package prompt

import (
	"strings"
	"testing"
)

func TestEmbeddingQuery(t *testing.T) {
	const query = "why does the reconcile skip archived threads"
	tests := []struct {
		name     string
		modelRef string
		prefixed bool
	}{
		{"qwen3 embedding, mixed case", "Lab/QWEN3-Embedding-8B", true},
		{"qwen3 vl embedding", "lab/Qwen3-VL-Embedding-8B", true},
		{"nomic", "nomic-embed-text", false},
		{"openai", "text-embedding-3-small", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EmbeddingQuery(tt.modelRef, query)
			if !tt.prefixed {
				if got != query {
					t.Errorf("EmbeddingQuery(%q) = %q, want the query unchanged", tt.modelRef, got)
				}
				return
			}
			if got == query || !strings.HasSuffix(got, query) {
				t.Errorf("EmbeddingQuery(%q) = %q, want a prefix before the query", tt.modelRef, got)
			}
		})
	}
}
