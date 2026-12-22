package memservice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mempro/internal/clock"
	"mempro/internal/eventlog"
	"mempro/internal/memops"
	"mempro/internal/memops/memopstest"
	"mempro/internal/model"
	"mempro/internal/prompt"
)

// fakePlugin is the plugin's side of the host channel: it long-polls the
// service, answers each request with answer, and posts the result.
type fakePlugin struct {
	url      string
	instance string
	status   string
	answer   func(embedRequest) hostResult
	cancel   context.CancelFunc
	done     chan struct{}

	mu  sync.Mutex
	got []embedRequest
}

func attachPlugin(t *testing.T, url, instance, status string, answer func(embedRequest) hostResult) *fakePlugin {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	p := &fakePlugin{url: url, instance: instance, status: status, answer: answer, cancel: cancel, done: make(chan struct{})}
	go p.run(t, ctx)
	t.Cleanup(p.detach)
	return p
}

func (p *fakePlugin) run(t *testing.T, ctx context.Context) {
	defer close(p.done)
	for ctx.Err() == nil {
		body, err := json.Marshal(pollBody{Instance: p.instance, Embed: p.status})
		if err != nil {
			t.Errorf("marshal poll: %v", err)
			return
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url+"/host/poll", bytes.NewReader(body))
		if err != nil {
			t.Errorf("poll request: %v", err)
			return
		}
		req.Host = DefaultAddr
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return // detached or the server closed
		}
		var hr hostRequest
		err = json.NewDecoder(resp.Body).Decode(&hr)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNoContent {
			continue
		}
		if resp.StatusCode != http.StatusOK || err != nil {
			t.Errorf("poll: %d %v", resp.StatusCode, err)
			return
		}
		p.mu.Lock()
		p.got = append(p.got, hr.Embed)
		p.mu.Unlock()
		res := p.answer(hr.Embed)
		res.ID, res.Instance = hr.ID, p.instance
		out, err := json.Marshal(res)
		if err != nil {
			t.Errorf("marshal result: %v", err)
			return
		}
		postReq, err := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodPost, p.url+"/host/result", bytes.NewReader(out))
		if err != nil {
			t.Errorf("result request: %v", err)
			return
		}
		postReq.Host = DefaultAddr
		postReq.Header.Set("Content-Type", "application/json")
		post, err := http.DefaultClient.Do(postReq)
		if err != nil {
			t.Errorf("post result: %v", err)
			return
		}
		_ = post.Body.Close()
	}
}

// detach ends the plugin, closing its held long-poll as an exiting
// opencode does.
func (p *fakePlugin) detach() {
	p.cancel()
	<-p.done
}

func (p *fakePlugin) requests() []embedRequest {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.got)
}

func vectors(r embedRequest) hostResult {
	out := make([][]float64, len(r.Input))
	for i := range out {
		out[i] = []float64{1, 0, 0}
	}
	return hostResult{Embeddings: out}
}

// newChannelHarness serves the harness's service over loopback HTTP, as
// the plugin reaches it.
func newChannelHarness(t *testing.T, modelRef string) (*harness, string) {
	t.Helper()
	ops, storeDir := memopstest.Open(t)
	h, url := newChannelHarnessOn(t, modelRef, ops, storeDir)
	t.Cleanup(func() {
		if err := h.svc.Stop(context.Background()); err != nil {
			t.Errorf("Stop: %v", err)
		}
	})
	return h, url
}

// newChannelHarnessOn is newChannelHarness over the store ops, opened in
// storeDir, and leaves stopping the service to the caller.
func newChannelHarnessOn(t *testing.T, modelRef string, ops memops.MemoryOps, storeDir string) (*harness, string) {
	t.Helper()
	h := newEmbeddingHarnessOn(t, Embedding{Model: modelRef}, ops, storeDir)
	srv := httptest.NewServer(h.h)
	t.Cleanup(srv.Close)
	return h, srv.URL
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	start := clock.Profiling()
	for !cond() {
		if clock.Since(start) > 5*time.Second {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (h *harness) waitPrepared() {
	h.t.Helper()
	waitFor(h.t, "the embedding index", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return h.svc.recaller != nil
	})
}

// waitReason waits for the channel's unavailable reason to be want; ""
// is available.
func (h *harness) waitReason(want string) {
	h.t.Helper()
	c := h.svc.host
	waitFor(h.t, "unavailable reason "+want, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.reasonLocked() == want
	})
}

// turn runs one full turn that opens a new thread and returns how long
// its close took; recall runs at the close of a turn that engages one.
func (h *harness) turn(n int, text string) time.Duration {
	h.t.Helper()
	u := "u" + string(rune('0'+n))
	h.prompt(u, text)
	h.compose(user(u))
	h.text("a"+u, "*topic: "+prompt.NewTopicLiteral+" [cache, retry]*\nanswer to "+text)
	start := clock.Profiling()
	h.ended("completed")
	return clock.Since(start)
}

// logLines returns the store's event-log lines holding substr.
func (h *harness) logLines(substr string) []string {
	h.t.Helper()
	files, err := filepath.Glob(filepath.Join(eventlog.Dir(h.storeDir), "*.log"))
	if err != nil {
		h.t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			h.t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, substr) {
				out = append(out, line)
			}
		}
	}
	return out
}

// TestHostChannelRefusesForeignRequest fails when either host-channel
// route answers a request that is not the plugin's: a foreign Host or a
// body not declared application/json.
func TestHostChannelRefusesForeignRequest(t *testing.T) {
	cases := []struct {
		name, route, host, contentType string
		want                           int
	}{
		{"poll, foreign host", "/host/poll", "evil.example:47820", "application/json", http.StatusForbidden},
		{"poll, text/plain", "/host/poll", DefaultAddr, "text/plain", http.StatusUnsupportedMediaType},
		{"result, foreign host", "/host/result", "evil.example:47820", "application/json", http.StatusForbidden},
		{"result, text/plain", "/host/result", DefaultAddr, "text/plain", http.StatusUnsupportedMediaType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, url := newChannelHarness(t, "lab/embed-small")
			c := h.svc.host
			pending := &hostRequest{ID: "h1", reply: make(chan hostResult, 1)}
			c.mu.Lock()
			c.waiting[pending.ID] = pending
			c.mu.Unlock()

			body := `{"instance":"i1","embed":"` + embedReady + `"}`
			if tc.route == "/host/result" {
				body = `{"id":"h1","instance":"i1","embeddings":[[1,0,0]]}`
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+tc.route, strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tc.host
			req.Header.Set("Content-Type", tc.contentType)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("%s: %v; want a refusal %d", tc.route, err, tc.want)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Errorf("%s status = %d; want %d", tc.route, resp.StatusCode, tc.want)
			}
			c.mu.Lock()
			instance, left := c.instance, c.waiting[pending.ID]
			c.mu.Unlock()
			if instance != "" {
				t.Errorf("a refused request attached instance %q", instance)
			}
			if left != pending || len(pending.reply) != 0 {
				t.Errorf("a refused result settled the pending request")
			}
		})
	}
}

// TestQueryEmbeddingWithoutPluginFailsAtOnce fails when composition waits
// on an absent plugin.
func TestQueryEmbeddingWithoutPluginFailsAtOnce(t *testing.T) {
	h, url := newChannelHarness(t, "lab/embed-small")
	p := attachPlugin(t, url, "i1", embedReady, vectors)
	h.waitPrepared()
	p.detach()
	h.waitReason(reasonNoPlugin)

	if d := h.turn(1, "why does the parser drop the trailing token"); d > time.Second {
		t.Errorf("turn close took %v with no plugin attached; want well under the %v query timeout", d, queryTimeout)
	}
	if n := len(h.history()); n != 2 {
		t.Errorf("history holds %d messages; want the closed turn's 2", n)
	}
	if got := h.logLines("recall.embed-error"); len(got) != 1 || !strings.Contains(got[0], "reason=no-plugin") {
		t.Errorf("embed-error lines = %q; want one reason=no-plugin line\nrecall lines: %q", got, h.logLines(" recall."))
	}
}

// TestQueryAndDocumentEmbedDifferently fails when queries and documents
// embed alike.
func TestQueryAndDocumentEmbedDifferently(t *testing.T) {
	const ref = "lab/Qwen3-Embedding-8B"
	h, url := newChannelHarness(t, ref)
	p := attachPlugin(t, url, "i1", embedReady, vectors)
	h.waitReason("")
	e := hostEmbedder{h.svc.host}
	ctx := context.Background()

	const query = "where is the retry budget set"
	if _, err := e.EmbedQuery(ctx, []string{query}); err != nil {
		t.Fatalf("EmbedQuery: %v", err)
	}
	docs := []string{"thread body one", "thread body two"}
	if _, err := e.Embed(ctx, docs); err != nil {
		t.Fatalf("Embed: %v", err)
	}

	var q, d *embedRequest
	for _, r := range p.requests() {
		switch {
		case slices.Equal(r.Input, docs):
			d = &r
		case len(r.Input) == 1 && strings.HasSuffix(r.Input[0], query):
			q = &r
		}
	}
	if q == nil || d == nil {
		t.Fatalf("requests = %+v; want the query and the document batch", p.requests())
	}
	if q.Purpose != "query" || q.Input[0] != prompt.EmbeddingQuery(ref, query) || q.Input[0] == query {
		t.Errorf("query request = %+v; want purpose query and the Qwen3 query instruction", *q)
	}
	if d.Purpose != "document" {
		t.Errorf("document request purpose = %q; want document", d.Purpose)
	}
}

// TestQueryEmbedLogsTimeAndOutcome fails when a query's time and outcome
// go unlogged.
func TestQueryEmbedLogsTimeAndOutcome(t *testing.T) {
	h, url := newChannelHarness(t, "lab/embed-small")
	attachPlugin(t, url, "i1", embedReady, vectors)
	h.waitReason("")

	if _, err := (hostEmbedder{h.svc.host}).EmbedQuery(context.Background(), []string{"where is the retry budget set"}); err != nil {
		t.Fatalf("EmbedQuery: %v", err)
	}
	got := h.logLines("recall.query-embed")
	if len(got) != 1 || !strings.Contains(got[0], "outcome=ok") || !regexp.MustCompile(`\bms=\d+\b`).MatchString(got[0]) {
		t.Errorf("query-embed lines = %q; want one with ms=<n> and outcome=ok", got)
	}
}

// TestFailedIndexBuildRetriesAtReattach fails when a thread the first
// index build failed to embed is not indexed when the plugin attaches
// again.
func TestFailedIndexBuildRetriesAtReattach(t *testing.T) {
	for _, tc := range []struct {
		name     string
		instance string
		// lapse stands for a gap longer than detachGrace after a poll
		// that ended without the plugin disconnecting.
		lapse bool
	}{
		{name: "same instance after the grace", instance: "i1", lapse: true},
		{name: "new instance", instance: "i2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, url := newChannelHarness(t, "lab/embed-small")
			h.turn(1, "why does the parser drop the trailing token")
			var failing atomic.Bool
			var embedded atomic.Int32
			failing.Store(true)
			answer := func(r embedRequest) hostResult {
				if r.Purpose != "document" {
					return vectors(r)
				}
				if failing.Load() {
					return hostResult{Error: &hostError{Kind: "failed", Message: "provider error"}}
				}
				embedded.Add(1)
				return vectors(r)
			}
			p := attachPlugin(t, url, "i1", embedReady, answer)
			h.waitPrepared()
			p.detach()
			h.waitReason(reasonNoPlugin)
			if tc.lapse {
				c := h.svc.host
				c.mu.Lock()
				c.gone, c.pollEnded = false, clock.ProfilingTime{}
				c.mu.Unlock()
			}

			failing.Store(false)
			attachPlugin(t, url, tc.instance, embedReady, answer)
			waitFor(t, "a document embedding after the plugin attached again", func() bool { return embedded.Load() > 0 })
			h.svc.mu.Lock()
			r := h.svc.recaller
			h.svc.mu.Unlock()
			waitFor(t, "the thread indexed", func() bool { return r.CatchUp(context.Background()) == 0 })
		})
	}
}

// TestEmbeddingModelChange_Reembeds fails when a service started under
// another embedding model reuses the vectors the store's cache holds from
// the first.
func TestEmbeddingModelChange_Reembeds(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	ops1, close1 := memopstest.OpenInClosable(t, dir)
	h1, url1 := newChannelHarnessOn(t, "lab/embed-a", ops1, dir)
	h1Stopped := false
	t.Cleanup(func() {
		if !h1Stopped {
			if err := h1.svc.Stop(ctx); err != nil {
				t.Errorf("Stop 1: %v", err)
			}
		}
	})
	h1.turn(1, "why does the parser drop the trailing token")
	p1 := attachPlugin(t, url1, "i1", embedReady, vectors)
	h1.waitPrepared()
	h1.svc.mu.Lock()
	r := h1.svc.recaller
	h1.svc.mu.Unlock()
	waitFor(t, "the thread indexed", func() bool { return r.CatchUp(ctx) == 0 })
	p1.detach()
	h1Stopped = true
	if err := h1.svc.Stop(ctx); err != nil {
		t.Fatalf("Stop 1: %v", err)
	}
	if err := close1(ctx); err != nil {
		t.Fatalf("close store 1: %v", err)
	}

	ops2 := memopstest.Reopen(t, dir)
	if _, err := ops2.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	h2, url2 := newChannelHarnessOn(t, "lab/embed-b", ops2, dir)
	t.Cleanup(func() {
		if err := h2.svc.Stop(ctx); err != nil {
			t.Errorf("Stop 2: %v", err)
		}
	})
	p2 := attachPlugin(t, url2, "i1", embedReady, vectors)
	h2.waitPrepared()
	if !slices.ContainsFunc(p2.requests(), func(r embedRequest) bool { return r.Purpose == "document" }) {
		t.Errorf("the service under lab/embed-b sent no document embedding; requests = %+v", p2.requests())
	}
}

// TestTurnsCloseWhileIndexBuilds fails, under the race detector, on a
// data race between the index build and the phases.
func TestTurnsCloseWhileIndexBuilds(t *testing.T) {
	h, url := newChannelHarness(t, "lab/embed-small")
	for n := 1; n <= 3; n++ {
		h.turn(n, "question "+strconv.Itoa(n)+" about the cache")
	}
	held := make(chan struct{}, 1)
	attachPlugin(t, url, "i1", embedReady, func(r embedRequest) hostResult {
		if r.Purpose == "document" {
			select {
			case held <- struct{}{}:
			default:
			}
			time.Sleep(200 * time.Millisecond)
		}
		return vectors(r)
	})
	select {
	case <-held:
	case <-time.After(5 * time.Second):
		t.Fatal("the index build sent no document batch")
	}
	h.turn(4, "fourth question about the cache")
	h.turn(5, "fifth question about the cache")
	h.waitPrepared()
}

// TestNoRouteResultIsNotUnknownModel fails when a missing embed route is
// reported as an unknown model, or fails its request other than as
// unavailable.
func TestNoRouteResultIsNotUnknownModel(t *testing.T) {
	h, url := newChannelHarness(t, "lab/embed-small")
	attachPlugin(t, url, "i1", embedReady, func(embedRequest) hostResult {
		return hostResult{Error: &hostError{Kind: embedNoRoute, Message: "opencode has no embed route"}}
	})
	h.waitReason("")

	_, err := (hostEmbedder{h.svc.host}).EmbedQuery(context.Background(), []string{"where is the retry budget set"})
	if !errors.Is(err, model.ErrEmbedderUnavailable) {
		t.Errorf("EmbedQuery error = %v; want one wrapping model.ErrEmbedderUnavailable", err)
	}
	if got := h.logLines("reason=unknown-model"); len(got) != 0 {
		t.Errorf("unknown-model lines = %q; want none", got)
	}
	c := h.svc.host
	c.mu.Lock()
	refused := c.refused
	c.mu.Unlock()
	if refused {
		t.Error("a no-route result marked the attachment refused")
	}
}

// TestUnknownModelStopsRequestsUntilNextAttach fails when every recall
// re-requests or re-logs the same unavailability.
func TestUnknownModelStopsRequestsUntilNextAttach(t *testing.T) {
	h, url := newChannelHarness(t, "lab/not-served")
	p := attachPlugin(t, url, "i1", embedReady, func(r embedRequest) hostResult {
		if r.Purpose == "query" {
			return hostResult{Error: &hostError{Kind: embedUnknownModel, Message: "no embedding model lab/not-served"}}
		}
		return vectors(r)
	})
	h.waitPrepared()

	h.turn(1, "first question about the cache")
	sent := len(p.requests())
	h.turn(2, "second question about the cache")
	h.turn(3, "third question about the cache")
	if n := len(p.requests()); n != sent {
		t.Errorf("%d embed requests after the model was reported unknown; want none", n-sent)
	}
	if got := h.logLines("recall.embed-error"); len(got) != 1 || !strings.Contains(got[0], "reason=unknown-model") {
		t.Errorf("embed-error lines = %q; want one reason=unknown-model line\nrecall lines: %q", got, h.logLines(" recall."))
	}

	p.detach()
	next := attachPlugin(t, url, "i2", embedReady, vectors)
	h.waitReason("")
	h.turn(4, "fourth question about the cache")
	if len(next.requests()) == 0 {
		t.Error("no embed request after the plugin attached again")
	}
}
