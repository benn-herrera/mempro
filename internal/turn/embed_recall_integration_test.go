// Live integration test for embedding recall through the Recaller. It
// ALWAYS COMPILES (no build tag) and gates EXECUTION at runtime: without
// the live opt-in (testsupport.LiveTestsEnv) it skips, so bare `just test`
// compiles and skips it, hitting no endpoint. Run it via
// `just integration-test`, which sets the opt-in and the live endpoint's
// settings. Under the opt-in an unreachable/misconfigured
// endpoint is a FAILURE, not a skip.
//
// It exercises the real HTTPEmbedder end to end — measure.Service.Prepare
// builds the index over seeded threads, then Recall cosine-matches —
// confirming the runtime path works against an actual embedding model, not
// the mock.

package turn

import (
	"context"
	"testing"

	"mempro/internal/model"
	"mempro/internal/prompt"
	"mempro/internal/recall/measure"
	"mempro/internal/testsupport"
)

// instructedQueryEmbedder embeds queries as the memory service does, behind
// prompt.EmbeddingQuery's prefix for the model, and documents bare.
type instructedQueryEmbedder struct {
	model.Embedder
	modelRef string
}

func (e instructedQueryEmbedder) EmbedQuery(ctx context.Context, texts []string) ([][]float64, error) {
	input := make([]string, len(texts))
	for i, t := range texts {
		input[i] = prompt.EmbeddingQuery(e.modelRef, t)
	}
	return e.Embed(ctx, input)
}

// TestEmbeddingRecall_Live builds the Recaller's embedding index over
// two disjoint-topic threads with the real embedder, then checks that
// a knot-theory query recalls the knot thread as the top candidate.
func TestEmbeddingRecall_Live(t *testing.T) {
	testsupport.RequireLive(t)
	url, key, embeddingModel := testsupport.LiveURL(t), testsupport.LiveAPIKey(t), testsupport.LiveEmbeddingModel(t)

	// Fail fast if the configured embedding model is not actually served —
	// a stale model ref otherwise surfaces as an opaque mid-run error.
	client := model.NewHTTPClient(url, key)
	testsupport.RequireModelPresent(t, func(ctx context.Context) ([]string, error) {
		infos, err := client.ListModels(ctx)
		if err != nil {
			return nil, err
		}
		ids := make([]string, len(infos))
		for i, m := range infos {
			ids[i] = m.ID
		}
		return ids, nil
	}, embeddingModel)

	home, meta := newTestHome(t)
	seedThreadWithBody(t, home, meta.ID, "thr_1",
		"The trefoil knot is the simplest nontrivial knot in knot theory. "+
			"It has three crossings and a crossing number of three; it is chiral.")
	seedThreadWithBody(t, home, meta.ID, "thr_2",
		"Neutrino oscillation is the quantum phenomenon in which a neutrino "+
			"changes lepton flavor as it propagates, implying nonzero neutrino mass.")

	embedder := instructedQueryEmbedder{model.NewHTTPEmbedder(url, key, embeddingModel, 0), embeddingModel}
	svc := measure.NewService(home.ops, embedder, embeddingModel, 0)
	err := svc.Prepare(context.Background())
	testsupport.FailOnErr(t, "embedding recall prepare", err)

	results, err := svc.Recall(context.Background(), measure.Request{
		QueryText: "tell me about knots and their crossing number",
	})
	testsupport.FailOnErr(t, "embedding recall", err)
	t.Logf("recall results: %+v", results)
	if len(results) == 0 {
		t.Fatal("no recall results — knot query matched nothing")
	}
	if results[0].ThreadID != "thr_1" || results[0].Embedding == nil {
		t.Errorf("knot query: top result %s (embedding=%v), want thr_1 with an embedding hit",
			results[0].ThreadID, results[0].Embedding)
	}
}
