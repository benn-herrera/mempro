package memservice

import (
	"context"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mempro/internal/model"
	"mempro/internal/opstate"
	"mempro/internal/prompt"
	"mempro/internal/testsupport"
)

// evictionTopic is one problem the scripted session works on: the user's
// prompt and the model's scripted reply, whose first line is its topic tag.
type evictionTopic struct {
	prompt, reply string
}

// evictionTopics are distinct problems, each opened with *new-topic* and
// sharing no anchors or vocabulary with another. The first is the thread
// recall must bring back once the others have pushed it out of the
// active set.
var evictionTopics = []evictionTopic{
	{
		prompt: "The billing ledger writer exhausts the pgbouncer connection pool under load: " +
			"LedgerWriter.flushBatch in services/billing/ledger_writer.go holds a connection across every batch retry.",
		reply: "*topic: " + prompt.NewTopicLiteral + " [pgbouncer, connection-pool, billing-ledger]*\n" +
			"LedgerWriter.flushBatch acquires a pooled connection before its retry loop and releases it only after " +
			"the last attempt, so a slow ledger insert pins one pgbouncer slot per retrying batch. " +
			"Release the connection between attempts and cap the retry backoff with a statement_timeout of 45 seconds.",
	},
	{
		prompt: "The dashboard sidebar collapses to zero width in Safari: web/dashboard/Sidebar.tsx uses " +
			"grid-template-columns with minmax(0, 1fr) and the nav labels overflow.",
		reply: "*topic: " + prompt.NewTopicLiteral + " [css-grid, sidebar, safari]*\n" +
			"Safari resolves minmax(0, 1fr) against the grid container's intrinsic size here; give the sidebar column " +
			"an explicit 240px track and let the content column take the remaining fraction.",
	},
	{
		prompt: "The nightly report CronJob in deploy/cron/nightly-report.yaml fires at the wrong hour after the " +
			"daylight saving change; the schedule is written in UTC.",
		reply: "*topic: " + prompt.NewTopicLiteral + " [cronjob, timezone, nightly-report]*\n" +
			"Set spec.timeZone to America/Chicago on the CronJob and express the schedule in local time, so the " +
			"controller applies the daylight saving shift itself.",
	},
	{
		prompt: "The polyphase resampler in dsp/resample/polyphase.c aliases above 18 kHz when converting " +
			"44.1 kHz audio to 48 kHz.",
		reply: "*topic: " + prompt.NewTopicLiteral + " [polyphase, resampler, aliasing]*\n" +
			"The prototype lowpass filter's cutoff sits at the input Nyquist; move it to 0.45 of the lower rate and " +
			"lengthen the Kaiser window to 64 taps per phase.",
	},
	{
		prompt: "The iOS app logs users out when two OAuth refresh requests race: ios/Auth/TokenStore.swift " +
			"stores the rotated refresh token after the second request already spent the old one.",
		reply: "*topic: " + prompt.NewTopicLiteral + " [oauth, refresh-token, keychain]*\n" +
			"Serialize refreshes behind a single in-flight task in TokenStore and write the rotated token to the " +
			"keychain before any waiting request retries.",
	},
}

// recallPrompt is answered by the first topic alone: its vocabulary, none
// of the others'.
const recallPrompt = "The pgbouncer connection pool is exhausted again by the billing ledger writer: " +
	"LedgerWriter.flushBatch in services/billing/ledger_writer.go still holds its connection across batch retries."

// evictedPhrase is from the first topic's reply only, so it reaches a
// composed working set only with that thread's own content.
const evictedPhrase = "statement_timeout of 45 seconds"

// TestRecallReturnsEvictedThread_Live drives a session through the
// plugin's calls, with scripted model replies and the live embedder
// answering the host's embedding requests, until thr_1 has left the
// active set; then a prompt only thr_1 answers must bring it back. It
// fails when recall does not match thr_1, when thr_1's content does not
// reach that turn's composed request, or when the turn that tags thr_1
// does not engage it back into the active set.
func TestRecallReturnsEvictedThread_Live(t *testing.T) {
	testsupport.RequireLive(t)
	url, key, embeddingModel := testsupport.LiveURL(t), testsupport.LiveAPIKey(t), testsupport.LiveEmbeddingModel(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	infos, err := model.NewHTTPClient(url, key).ListModels(ctx)
	testsupport.FailOnErr(t, "list models at "+url, err)
	ids := make([]string, len(infos))
	for i, m := range infos {
		ids[i] = m.ID
	}
	testsupport.RequireModelPresent(t, func(context.Context) ([]string, error) { return ids, nil }, embeddingModel)

	// The plugin runs each embedding request through the host; here the
	// host's embed is the live embedder.
	embedder := model.NewHTTPEmbedder(url, key, embeddingModel, 0)
	var thr1Embedded atomic.Bool
	h, srvURL := newChannelHarness(t, testsupport.LiveProvider(t)+"/"+embeddingModel)
	p := attachPlugin(t, srvURL, "inst-1", embedReady, func(r embedRequest) hostResult {
		vecs, err := embedder.Embed(context.Background(), r.Input)
		if err != nil {
			return hostResult{Error: &hostError{Kind: "failed", Message: err.Error()}}
		}
		if r.Purpose == "document" && strings.Contains(r.Input[0], evictedPhrase) {
			thr1Embedded.Store(true)
		}
		return hostResult{Embeddings: vecs}
	})
	defer func() { t.Logf("live embedding requests: %d", len(p.requests())) }()
	h.waitPrepared()

	var transcript []transcriptEntry
	turn := func(n int, text, reply string) composeAnswer {
		t.Helper()
		u, a := "u"+string(rune('0'+n)), "a"+string(rune('0'+n))
		h.prompt(u, text)
		transcript = append(transcript, user(u))
		ans := h.compose(transcript...)
		h.text(a, reply)
		h.ended("completed")
		transcript = append(transcript, assistant(a, reply))
		return ans
	}
	var last composeAnswer
	for i, tp := range evictionTopics {
		last = turn(i+1, tp.prompt, tp.reply)
	}

	// 1. thr_1 has left the active set: the saved working set no longer
	// lists it, and the last composed request carries none of its content.
	active, dormant, err := opstate.LoadWorkingSet(h.paths.WorkingSet)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(active, "thr_1") || len(active) == 0 {
		t.Fatalf("after %d distinct problems the active set is %v (dormant %v); want thr_1 out of a non-empty set",
			len(evictionTopics), active, dormant)
	}
	if strings.Contains(last.WorkingSet, evictedPhrase) {
		t.Fatalf("the composed request of turn %d still carries thr_1's content", len(evictionTopics))
	}

	// The dormancy flush indexes thr_1's body. The recall query below is
	// itself a host request the plugin takes only after posting that
	// embedding, so the index holds thr_1 by the time the query is scored.
	waitFor(t, "thr_1's embedding", thr1Embedded.Load)

	acceptsBefore := len(h.logLines("recall.accept thr=thr_1 "))
	matchesBefore := len(h.logLines("match-fire thr_1 "))
	queriesBefore := len(h.logLines("recall.query-embed"))
	engagedBefore := len(h.logLines("thread.engaged thr_1 "))
	n := len(evictionTopics) + 1
	recalled := turn(n, recallPrompt, "*topic: thr_1 [pgbouncer, connection-pool, billing-ledger]*\n"+
		"This is the ledger writer's pooled connection again; release it between retry attempts.")

	if q := h.logLines("recall.query-embed")[queriesBefore:]; !slices.ContainsFunc(q, func(l string) bool { return strings.Contains(l, "outcome=ok") }) {
		t.Errorf("the recall turn's query embedding did not succeed, so recall ran symbolic-only: %v", q)
	}

	// 2. The prompt produces a recall match on thr_1, fetched at the
	// request's composition.
	matches := h.logLines("match-fire thr_1 ")[matchesBefore:]
	accepts := h.logLines("recall.accept thr=thr_1 ")[acceptsBefore:]
	t.Logf("recall turn: matches on thr_1 %v; accepts %v", matches, accepts)
	if len(matches) == 0 {
		t.Errorf("no recall match on thr_1 for a prompt only it answers")
	}
	if !slices.ContainsFunc(accepts, func(l string) bool { return strings.Contains(l, "at=compose") }) {
		t.Errorf("thr_1 was not fetched at the request's composition; accepts %v", accepts)
	}

	// 3. That turn's composed request carries thr_1's content.
	if !strings.Contains(recalled.WorkingSet, evictedPhrase) {
		t.Errorf("the recall turn's composed request does not carry thr_1's content %q", evictedPhrase)
	}

	// 4. The reply tags thr_1; once the turn closes thr_1 is engaged and
	// back at the front of the active set.
	if len(h.logLines("thread.engaged thr_1 ")) == engagedBefore {
		t.Errorf("thr_1 was not engaged by the turn that tagged it")
	}
	active, _, err = opstate.LoadWorkingSet(h.paths.WorkingSet)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) == 0 || active[0] != "thr_1" {
		t.Errorf("after the turn that engaged thr_1 the active set is %v; want thr_1 first", active)
	}
}
