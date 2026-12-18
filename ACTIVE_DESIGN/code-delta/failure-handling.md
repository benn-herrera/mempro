# [Failure handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/failure-handling.md)

**CODE:** Refactor. The service's boundary checks move to the new call bodies (see "Service protocol"): it
refuses, with HTTP 422 and a `session.call-refused` line, a body missing a field its call requires
(every field but those the protocol names optional), a `source`, event `kind` or `outcome` outside
the values the protocol names, or a file source with no `path`. It refuses with HTTP 409 a call
whose `load` has no answered `connect`. The plugin's answer checks move with it: a `compose`
answer fails the call open, and the hook input stays as opencode built it, where its `from` is not
an integer from 0 to the transcript's length, its `history` entries lack a string `role` and
`text`, its `bounded` values are not strings, or its `maxTokens` is not a positive integer. The media-handle checks go, since no
message crosses to the service. The leaf stays true.

**TEST:** New integration tests in `internal/memservice/service_test.go`, real service, recorded
log: a call from a `load` with no answered `connect` gets 409 and a `call-refused` line (fails on a
service that applies a call from a plugin load that never reconnected); a body missing a required
field, an unknown `source`, a file source with no `path`, an unknown event `kind` or `outcome` each
get 422 and a `call-refused` line (fails on a malformed call applied silently). New plugin tests in
`opencode-plugin/index.test.ts`: each malformed `compose` answer field fails the call open, leaving
the input as opencode built it (fails on a malformed answer replacing the request). The tests
pinning the media-handle checks are deleted with them.

