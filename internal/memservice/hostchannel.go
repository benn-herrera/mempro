package memservice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"mempro/internal/clock"
	"mempro/internal/memops"
	"mempro/internal/model"
	"mempro/internal/prompt"
)

const (
	// pollHold is the longest a long-poll is held before it is answered
	// empty for the plugin to renew.
	pollHold = 25 * time.Second
	// detachGrace is how long after its last long-poll was answered a
	// plugin still counts as attached: it renews at once.
	detachGrace = 5 * time.Second
	// queryTimeout stays well inside the plugin's 10-second per-RPC
	// timeout, since a query embedding runs inside a plugin call.
	queryTimeout    = 2 * time.Second
	documentTimeout = 120 * time.Second
)

// The plugin's embedding status, as its long-poll reports it.
const (
	embedReady        = "ready"
	embedNoRoute      = "no-route"
	embedUnknownModel = "unknown-model"
)

// reasonNoPlugin is the unavailable reason while no plugin is attached.
const reasonNoPlugin = "no-plugin"

// Embedding is the embedding model the service requests vectors from.
// A zero Model means none: recall runs symbolic-only.
type Embedding struct {
	Model        string // the host's model reference, passed to the plugin unchanged
	VectorLength int    // requested vector length; 0 means the model's own
}

// pollBody is what the plugin sends on each long-poll: its attachment
// (one per plugin setup) and its embedding status.
type pollBody struct {
	Instance string `json:"instance"`
	Embed    string `json:"embed"`
}

// hostRequest is one request the plugin runs through the host.
type hostRequest struct {
	ID    string       `json:"id"`
	Kind  string       `json:"kind"`
	Embed embedRequest `json:"embed"`
	reply chan hostResult
}

type embedRequest struct {
	Input   []string `json:"input"`
	Purpose string   `json:"purpose"`
}

// hostResult is the plugin's post of one request's outcome.
type hostResult struct {
	ID         string      `json:"id"`
	Instance   string      `json:"instance"`
	Embeddings [][]float64 `json:"embeddings"`
	Error      *hostError  `json:"error"`
}

type hostError struct {
	Kind    string `json:"kind"` // "unknown-model", "no-route" or "failed"
	Message string `json:"message"`
}

// hostChannel carries the service's host requests to the plugin, which
// takes them by long-poll and posts each result back, and tracks whether
// embedding is available through the attached plugin.
type hostChannel struct {
	ops       memops.MemoryOps
	embedding Embedding
	onAttach  func() // runs at each attach, off the lock
	requests  chan *hostRequest
	closed    chan struct{}
	closeOnce sync.Once

	mu        sync.Mutex
	nextID    int
	waiting   map[string]*hostRequest
	polls     int // long-polls held open now
	pollEnded clock.ProfilingTime
	gone      bool   // the last long-poll ended with the plugin disconnecting
	instance  string // the attachment; "" before the first long-poll
	status    string // its reported embedding status
	refused   bool   // a result of this attachment reported the model unknown
	reason    string // the unavailable reason last logged; "" while available
}

func newHostChannel(ops memops.MemoryOps, embedding Embedding, onAttach func()) *hostChannel {
	return &hostChannel{
		ops:       ops,
		embedding: embedding,
		onAttach:  onAttach,
		// Unbuffered: a request passes only to a long-poll held now, so
		// none waits in a queue past its caller's timeout.
		requests: make(chan *hostRequest),
		closed:   make(chan struct{}),
		waiting:  map[string]*hostRequest{},
		reason:   reasonNoPlugin,
	}
}

// close ends the held long-polls and fails every host request at once.
func (c *hostChannel) close() {
	c.closeOnce.Do(func() { close(c.closed) })
}

// detachedLocked reports whether no plugin is attached: none has polled,
// or none holds a poll and the last one ended with the plugin
// disconnecting or longer than detachGrace ago.
func (c *hostChannel) detachedLocked() bool {
	return c.instance == "" || (c.polls == 0 && (c.gone || clock.Since(c.pollEnded) > detachGrace))
}

func (c *hostChannel) reasonLocked() string {
	switch {
	case c.detachedLocked():
		return reasonNoPlugin
	case c.status == embedNoRoute:
		return embedNoRoute
	case c.refused || c.status == embedUnknownModel:
		return embedUnknownModel
	}
	return ""
}

// observe returns the unavailable reason, "" while embedding is
// available, logging a change of it once.
func (c *hostChannel) observe(ctx context.Context) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setReasonLocked(ctx, c.reasonLocked())
	return c.reason
}

// setReasonLocked records the unavailable reason and logs a change of it.
// It logs under the lock so the lines keep the order of the states.
func (c *hostChannel) setReasonLocked(ctx context.Context, reason string) {
	if reason == c.reason {
		return
	}
	c.reason = reason
	ref := memops.SanitizeDetail(c.embedding.Model)
	if reason != "" {
		_ = c.ops.Log(ctx, memops.LogCategoryRecall, "embed-error", "reason="+reason+" model="+ref)
		return
	}
	_ = c.ops.Log(ctx, memops.LogCategoryRecall, "embed-ready", "model="+ref)
}

// poll holds the plugin's long-poll until a host request is ready for it
// (200 with the request) or pollHold passes or the channel closes (204).
// A poll from a new instance, or the first after a detach, is an attach:
// it logs the detach it ends where none was logged, and runs onAttach.
func (c *hostChannel) poll(w http.ResponseWriter, r *http.Request) {
	// Reading the body to its end lets the server notice the plugin
	// disconnecting while the poll is held.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var in pollBody
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil {
		http.Error(w, "poll body: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if in.Instance == "" || (in.Embed != embedReady && in.Embed != embedNoRoute && in.Embed != embedUnknownModel) {
		http.Error(w, "poll body: no instance or an unknown embed status", http.StatusUnprocessableEntity)
		return
	}
	ctx := r.Context()
	c.mu.Lock()
	attach := in.Instance != c.instance || c.detachedLocked()
	if attach {
		c.setReasonLocked(context.WithoutCancel(ctx), reasonNoPlugin)
	}
	if in.Instance != c.instance {
		c.instance, c.refused = in.Instance, false
	}
	c.status = in.Embed
	c.polls++
	c.gone = false
	c.mu.Unlock()
	c.observe(context.WithoutCancel(ctx))
	if attach {
		c.onAttach()
	}

	timer := time.NewTimer(pollHold)
	defer timer.Stop()
	var req *hostRequest
	gone := false
	select {
	case req = <-c.requests:
	case <-timer.C:
	case <-c.closed:
	case <-ctx.Done():
		gone = true
	}
	c.mu.Lock()
	c.polls--
	c.pollEnded = clock.Profiling()
	c.gone = gone
	c.mu.Unlock()
	if req == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(req); err != nil {
		_ = c.ops.Log(context.WithoutCancel(ctx), memops.LogCategorySession, "call-refused", "call=host/poll error="+memops.SanitizeDetail(err.Error()))
		c.mu.Lock()
		_, waiting := c.waiting[req.ID]
		delete(c.waiting, req.ID)
		c.mu.Unlock()
		if waiting {
			req.reply <- hostResult{ID: req.ID, Error: &hostError{Kind: "failed", Message: "poll response: " + err.Error()}}
		}
	}
}

// result takes the plugin's post of a request's outcome to its waiting
// caller; a caller that has given up is not waiting, and its result is
// dropped. An unknown model is recorded against the attachment.
func (c *hostChannel) result(w http.ResponseWriter, r *http.Request) {
	var res hostResult
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&res); err != nil || res.ID == "" {
		http.Error(w, "result body: no request id or malformed", http.StatusUnprocessableEntity)
		return
	}
	c.mu.Lock()
	req := c.waiting[res.ID]
	delete(c.waiting, res.ID)
	refused := res.Error != nil && res.Error.Kind == embedUnknownModel && res.Instance == c.instance
	if refused {
		c.refused = true
	}
	c.mu.Unlock()
	if refused {
		c.observe(context.WithoutCancel(r.Context()))
	}
	if req != nil {
		req.reply <- res
	}
	w.WriteHeader(http.StatusNoContent)
}

// available returns an error wrapping model.ErrEmbedderUnavailable while
// embedding through the plugin is unavailable, nil while it is.
func (c *hostChannel) available(ctx context.Context) error {
	if reason := c.observe(ctx); reason != "" {
		return fmt.Errorf("embedding through the host (%s): %w", reason, model.ErrEmbedderUnavailable)
	}
	return nil
}

// embed runs one embedding request through the plugin and waits at most
// timeout for its vectors. The caller has checked available.
func (c *hostChannel) embed(ctx context.Context, input []string, purpose string, timeout time.Duration) ([][]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req := &hostRequest{Kind: "embed", Embed: embedRequest{Input: input, Purpose: purpose}, reply: make(chan hostResult, 1)}
	c.mu.Lock()
	c.nextID++
	req.ID = "h" + strconv.Itoa(c.nextID)
	c.waiting[req.ID] = req
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.waiting, req.ID)
		c.mu.Unlock()
	}()

	select {
	case c.requests <- req:
	case <-ctx.Done():
		return nil, fmt.Errorf("embed request %s: no plugin took it: %w", req.ID, ctx.Err())
	case <-c.closed:
		return nil, fmt.Errorf("embed request %s: %w", req.ID, model.ErrEmbedderUnavailable)
	}
	var res hostResult
	select {
	case res = <-req.reply:
	case <-ctx.Done():
		return nil, fmt.Errorf("embed request %s: %w", req.ID, ctx.Err())
	case <-c.closed:
		return nil, fmt.Errorf("embed request %s: %w", req.ID, model.ErrEmbedderUnavailable)
	}
	switch {
	case res.Error != nil && res.Error.Kind == embedUnknownModel:
		return nil, fmt.Errorf("embed request %s: the host serves no embedding model %s: %w", req.ID, c.embedding.Model, model.ErrEmbedderUnavailable)
	case res.Error != nil && res.Error.Kind == embedNoRoute:
		return nil, fmt.Errorf("embed request %s: the host has no embed route: %w", req.ID, model.ErrEmbedderUnavailable)
	case res.Error != nil:
		return nil, fmt.Errorf("embed request %s: %s", req.ID, memops.SanitizeDetail(res.Error.Message))
	case len(res.Embeddings) != len(input):
		return nil, fmt.Errorf("embed request %s: %d vectors for %d texts", req.ID, len(res.Embeddings), len(input))
	}
	return res.Embeddings, nil
}

// hostEmbedder is the model.Embedder over the host channel: documents
// and queries embed with their own purpose and timeout.
type hostEmbedder struct{ c *hostChannel }

func (e hostEmbedder) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	if err := e.c.available(ctx); err != nil {
		return nil, err
	}
	return e.c.embed(ctx, texts, "document", documentTimeout)
}

// EmbedQuery logs each query it sends with its duration and outcome.
func (e hostEmbedder) EmbedQuery(ctx context.Context, texts []string) ([][]float64, error) {
	if err := e.c.available(ctx); err != nil {
		return nil, err
	}
	input := make([]string, len(texts))
	for i, t := range texts {
		input[i] = prompt.EmbeddingQuery(e.c.embedding.Model, t)
	}
	start := clock.Profiling()
	vecs, err := e.c.embed(ctx, input, "query", queryTimeout)
	outcome := "ok"
	if err != nil {
		outcome = "failed"
	}
	ms := strconv.FormatInt(clock.Since(start).Milliseconds(), 10)
	_ = e.c.ops.Log(context.WithoutCancel(ctx), memops.LogCategoryRecall, "query-embed", "ms="+ms+" outcome="+outcome)
	return vecs, err
}
