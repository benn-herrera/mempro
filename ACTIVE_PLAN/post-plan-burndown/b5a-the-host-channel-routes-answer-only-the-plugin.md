# B5a The host-channel routes answer only the plugin

- **Fixes:** PR-01, completing B5. B5 (`fb6a440`) put the `Host` and `Content-Type` refusals in
  `callEndpoint`, but `/host/poll` and `/host/result` are routed straight from `Handler()` and skip
  them. A page reached through DNS rebinding could then long-poll for embed requests, which carry
  memory text, or post forged results.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** mechanical.
- **Scope:** `internal/memservice/calls.go`, `internal/memservice/hostchannel_test.go`.
- **Work.**
  - Move `callEndpoint`'s two refusals into one wrapper: 403 for a `Host` that is not the service
    address, 415 for a body not declared `application/json`. Both run before the body is read.
  - `callEndpoint` and the two host-channel routes all go through that wrapper.
  - The wrapper logs each refusal it makes as `call-refused call=<route> error=<detail>`, through
    the `session` category the existing lines use. `<route>` is the route's path without its leading
    slash: `prompt`, `host/poll`, `host/result`. `seq` is omitted, because the body is unread.
  - `callEndpoint` keeps logging its own body refusals (422, 409) in their existing form,
    `call=<name> seq=<n> error=…`.
- **Facts.** These are at `fb6a440`, B5's landing, not at the section's `2a64e0c`.
  - `sed -n 54,58p internal/memservice/calls.go`: the poll and result routes are registered with
    no wrapper around either:
    - `mux.HandleFunc("POST /host/poll", s.host.poll)`
    - `mux.HandleFunc("POST /host/result", s.host.result)`
  - `grep -n 'r.Host != s.addr\|ParseMediaType' internal/memservice/calls.go`: both checks sit
    inside `callEndpoint`, at `:78` and `:84`. Its `refused` logs `call=%s seq=%d error=%s`
    (`:76`).
  - `grep -n 'call-refused' internal/memservice/hostchannel.go` returns `:227`. The poll route
    already logs one of its own refusals as `call=host/poll error=…`; the wrapper's form matches it.
  - `git grep -n 'call-refused call=' -- '*_test.go'` returns `service_test.go:618` and `:648`.
    Both assert body refusals (409, 422) with `seq=`, which the wrapper leaves unchanged.
  - The plugin sends JSON on both routes:
    - `opencode-plugin/index.ts:557` and `:615` post through `post`, which sets
      `content-type: application/json` (`:166`);
    - its `Host` is the address it dials, from `MEMPRO_SERVICE_ADDR` (`:483`).
  - The fake plugin does not send what the real plugin sends:
    - the service under test is built at `DefaultAddr` (`newEmbeddingHarness`,
      `service_test.go:90-97`);
    - the test server listens on a random port (`hostchannel_test.go:122`), so the fake plugin's
      requests carry that port's `Host`;
    - its poll (`:58`) sets no `Content-Type`; its result post (`:87`) uses `http.Post`.
  - `git grep -n -e 'newChannelHarness' -e 'fakePlugin{' -- '*.go'` returns:
    - `hostchannel_test.go:44, 119, 202, 223, 261, 289, 329, 358, 383`;
    - `recall_return_live_test.go:98`, which reaches `fakePlugin` only through those helpers, so
      the change below covers it.
- **Test entry.**
  - Changes `fakePlugin.run` (`hostchannel_test.go:58`, `:87`):
    - both requests set `req.Host = DefaultAddr`, as the real plugin sends the address it dials;
    - the poll also sets `Content-Type: application/json`;
    - the result post is built with `http.NewRequestWithContext`, as the poll already is.

    The harness and the service's address are unchanged.
  - New `TestHostChannelRefusesForeignRequest` (table). It shows SPEC §8.2.3's "the memory service
    answers only its plugin" for the host channel.
    - Tier: unit, against the handler.
    - Oracle: SPEC. Each of `/host/poll` and `/host/result` is refused when sent with either:
      - a foreign `Host`;
      - `text/plain` and `Host: DefaultAddr`.

      A refused poll receives no embed request; a refused result settles no pending request.
    - Setup: each case gets its own `newChannelHarness`, because an accepted poll attaches and
      replaces the channel's instance. Each request carries a client deadline of one second, so a
      poll held open fails the case at once instead of after `pollHold` (25 s).
    - Fails on a check applied to the protocol calls only, or to one of the two routes.
- **Check:** `just test-run ./internal/memservice TestHostChannelRefusesForeignRequest` fails before
  the wrapper lands. A foreign-`Host` poll is held open, so the case reports the client deadline
  exceeded where it wants 403.
- **Done-line:** `just test` passes.
- **Left alone:** `promptCall`/`loadState` (`service.go:445-447`) creates a project for any
  `directory`. Once the routes refuse foreign callers, only the plugin reaches that code. PR-01's
  settled direction names three fixes: the `Host` check, the content-type check, and bounding
  `sourceDelta`. Project creation is not among them.
