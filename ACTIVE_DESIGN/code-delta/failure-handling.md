# [Failure handling](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/failure-handling.md)

Refactor. The service's boundary checks move to the new call bodies (see "Service protocol"): it
refuses, with HTTP 422 and a `session.call-refused` line, a body missing a field its call requires
(every field but those the protocol names optional), a `source`, event `kind` or `outcome` outside
the values the protocol names, or a file source with no `path`. It refuses with HTTP 409 a call
whose `load` has no answered `connect`. The plugin's answer checks move with it: a `compose`
answer fails the call open, and the hook input stays as opencode built it, where its `from` is not
an integer from 0 to the transcript's length, its `history` entries lack a string `role` and
`text`, its `bounded` values are not strings, or its `maxTokens` is not a positive integer. The media-handle checks go, since no
message crosses to the service. The leaf stays true.

