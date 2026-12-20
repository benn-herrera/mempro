package measure

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"mempro/internal/memops/backend"
	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
)

// queryRecorder embeds through the mock and records each query text.
type queryRecorder struct {
	model.MockEmbedder
	queries []string
}

func (r *queryRecorder) EmbedQuery(ctx context.Context, texts []string) ([][]float64, error) {
	r.queries = append(r.queries, texts...)
	return r.Embed(ctx, texts)
}

// TestQueryEmbedKeepsNewestText fails when an over-cap query loses its
// newest text or is cut inside a rune.
func TestQueryEmbedKeepsNewestText(t *testing.T) {
	ops, _ := memopstest.Open(t, backend.Default)
	emb := &queryRecorder{MockEmbedder: *model.NewMockEmbedder()}
	svc := NewService(ops, emb)

	const newest = "the newest delta."
	query := strings.Repeat("é", maxQueryEmbedChars) + newest
	if utf8.RuneStart(query[len(query)-maxQueryEmbedChars]) {
		t.Fatal("the query's last maxQueryEmbedChars bytes start on a rune boundary; the test needs them to split one")
	}
	if svc.embedQuery(context.Background(), query) == nil {
		t.Fatal("embedQuery returned no vector")
	}

	if len(emb.queries) != 1 {
		t.Fatalf("embedder got %d queries; want 1", len(emb.queries))
	}
	got := emb.queries[0]
	if len(got) > maxQueryEmbedChars {
		t.Errorf("query sent is %d bytes; want at most %d", len(got), maxQueryEmbedChars)
	}
	if !utf8.ValidString(got) {
		t.Errorf("query sent is not valid UTF-8: starts %q", got[:4])
	}
	if !strings.HasSuffix(got, newest) || !strings.HasSuffix(query, got) {
		t.Errorf("query sent is not the text's end: ends %q", got[len(got)-len(newest):])
	}
}
