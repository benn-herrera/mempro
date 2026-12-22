# B5 The memory service answers only its plugin

- **Fixes:** PR-01.
- **Agent:** `devpro:go-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `internal/memservice/calls.go`, `service.go` (`New`, `sourceDelta`), `service_test.go`;
  `cmd/serve.go`; SPEC `8.2.3-environment-variables.md`; ARCHITECTURE
  `recurring-patterns/automatic-vs-model-controlled.md`.
- **Work.** Every call refuses a request whose `Host` is not the address the service listens on, or
  whose `Content-Type` is not `application/json`, before reading its body. `sourceDelta` reads a
  file only where its resolved path, symlinks followed, lies inside the session directory; any other
  path gives `tool.result` carrying the text. SPEC §8.2.3: the memory service answers only its
  plugin. ARCHITECTURE: the service reads a workspace file only where a tool result inside the
  session directory names it.
- **Facts.**
  - `sed -n 62,77p internal/memservice/calls.go` → `callEndpoint` decodes the body with no header
    check. `git grep -n 'net.Listen' -- cmd` → `cmd/serve.go:51`, TCP.
  - The plugin already sends both: `opencode-plugin/index.ts:164-166` (`content-type:
    application/json`), `:483` (the URL's host from `MEMPRO_SERVICE_ADDR`).
  - `git grep -n -e 'memservice.New(' -e 'svc := New(' -- '*.go'` → `cmd/serve.go:55`,
    `internal/memservice/service_test.go:94`.
  - `httptest.NewRequest` sets `Host: example.com`; the harness's `serve`
    (`service_test.go:110-117`) builds every test request through it.
- **Test entry.**
  - New `TestCallRefusesForeignRequest` (table): shows SPEC §8.2.3's new line. Tier: unit, the
    handler being an interface. Oracle: SPEC — a `connect` and a `prompt` with a foreign `Host`, or
    with `text/plain` and the right `Host`, are refused and leave no turn and no connected load;
    the right pair is answered. Setup: the existing harness. Fails on a check on `Origin` only, a
    `Content-Type` check alone, or a check on `connect` only.
  - New `TestFileDeltaOutsideSessionDirIsToolResult`: shows the ARCHITECTURE line. Unit, beside
    `TestFileDeltaCarriesDiskBytes`, sharing its setup. Oracle: the file's bytes are absent from the
    stored delta for an absolute path outside, a `../` path, and a symlink inside the directory to a
    file outside. Fails on a raw-string prefix check or one that skips relative paths.
  - Changes: the harness's `serve` sets the service address as `Host` and `application/json`.
- **Check:** `just test-run ./internal/memservice 'TestCallRefusesForeignRequest|TestFileDeltaOutsideSessionDirIsToolResult'`
  fails before the change completes (a foreign request is answered; the outside bytes are stored).
- **Done-line:** `just test` and `just docs-check-links` pass.

