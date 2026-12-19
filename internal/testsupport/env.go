// Package testsupport holds the environment-driven gates and settings shared
// by opt-in tests in more than one package; a *_test.go helper cannot cross a
// package boundary.
//
// The tests always compile and are gated at run time: without its opt-in a
// test skips, so `just test` compiles it and touches no endpoint. Once a live
// test has opted in, a missing setting or an unreachable endpoint fails it.
//
// This package imports only stdlib: internal/model's tests import it, so an
// import of internal/model here would be a cycle.
package testsupport

import (
	"context"
	"os"
	"testing"
)

// LiveTestsEnv opts in to the live-endpoint tests when set to any non-empty value.
const LiveTestsEnv = "MEMPRO_LIVE_TESTS"

// CorpusTestsEnv opts in to the slow recall-corpus measurement tests, which
// depend on generated artifacts rather than a live endpoint.
const CorpusTestsEnv = "MEMPRO_CORPUS_TESTS"

// SlowSimTestsEnv opts in to the sim mock rungs too slow for `just test`'s
// per-package timeout.
const SlowSimTestsEnv = "MEMPRO_SLOW_SIM_TESTS"

// RequireLive skips the calling test unless the live opt-in is set.
func RequireLive(t *testing.T) {
	t.Helper()
	if os.Getenv(LiveTestsEnv) == "" {
		t.Skipf("live test skipped — set %s=1 (or run `just integration-test`) to exercise the live endpoint", LiveTestsEnv)
	}
}

// RequireCorpus skips the calling test unless the corpus opt-in is set.
// Opted in with a generated artifact absent, the artifact loaders still skip
// with a regeneration hint: the artifacts are gitignored.
func RequireCorpus(t *testing.T) {
	t.Helper()
	if os.Getenv(CorpusTestsEnv) == "" {
		t.Skipf("corpus measurement skipped — run `just recall-corpus-test` (sets %s) to exercise it", CorpusTestsEnv)
	}
}

// RequireSlowSim skips the calling test unless the slow-sim opt-in is set.
func RequireSlowSim(t *testing.T) {
	t.Helper()
	if os.Getenv(SlowSimTestsEnv) == "" {
		t.Skipf("slow sim rung skipped — run `just sim-shadow-slow-test` (sets %s) to exercise it", SlowSimTestsEnv)
	}
}

// LiveURL is the live endpoint's base URL, from MEMPRO_LIVE_URL.
func LiveURL(t *testing.T) string {
	t.Helper()
	return requireEnv(t, "MEMPRO_LIVE_URL")
}

// LiveAPIKey is the live endpoint's API key, from MEMPRO_LIVE_API_KEY.
func LiveAPIKey(t *testing.T) string {
	t.Helper()
	return requireEnv(t, "MEMPRO_LIVE_API_KEY")
}

// LiveProvider is the provider id the host names the live endpoint by in a
// "provider/model" reference, from MEMPRO_LIVE_PROVIDER.
func LiveProvider(t *testing.T) string {
	t.Helper()
	return requireEnv(t, "MEMPRO_LIVE_PROVIDER")
}

// LiveEmbeddingModel is the embedding model id the live endpoint serves, from
// MEMPRO_LIVE_EMBEDDING_MODEL.
func LiveEmbeddingModel(t *testing.T) string {
	t.Helper()
	return requireEnv(t, "MEMPRO_LIVE_EMBEDDING_MODEL")
}

// LiveChatModel is the chat model id the live endpoint serves, from
// MEMPRO_LIVE_CHAT_MODEL.
func LiveChatModel(t *testing.T) string {
	t.Helper()
	return requireEnv(t, "MEMPRO_LIVE_CHAT_MODEL")
}

// requireEnv returns the named variable, failing the test when it is unset or
// empty. The value never appears in the message: it may be a secret.
func requireEnv(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		t.Fatalf("live test setting %s is unset; set it in the environment (the justfile's live recipes do)", name)
	}
	return v
}

// FailOnErr fails the test if err is non-nil. Once a live test has opted in,
// any endpoint error, an unreachable endpoint included, is a failure, never a skip.
func FailOnErr(t *testing.T, context string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v (live opt-in %s is set, so an unreachable or "+
			"misconfigured endpoint is a failure, not a skip)", context, err, LiveTestsEnv)
	}
}

// ModelLister returns the model ids a provider serves; callers adapt their
// model client to it.
type ModelLister func(ctx context.Context) (ids []string, err error)

// RequireModelPresent fails the test unless the endpoint serves model, so a
// stale model id fails up front with a clear message instead of mid-run.
func RequireModelPresent(t *testing.T, lister ModelLister, model string) {
	t.Helper()
	ids, err := lister(context.Background())
	FailOnErr(t, "list models", err)
	for _, id := range ids {
		if id == model {
			return
		}
	}
	t.Fatalf("configured model %q is not served by the endpoint (available: %v)", model, ids)
}
