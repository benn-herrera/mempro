# [Service protocol](../../PROJECT_DOCS/ARCHITECTURE/plugin-route/service-protocol.md)

**CODE:** New behavior, in `internal/memservice/calls.go` `sessionStatusCall`. Its answer gains
`turnMessageID`: the open turn's user message id where the service's open turn is this session's;
else the id of the session's registered prompt with the lowest registration order (the
`sess.prompts` entry with the smallest `order`); else the empty string. `turnsSinceMark` is
unchanged.

**TEST:**

- **New: `TestSessionStatusNamesUnclosedTurn`** in `internal/memservice/service_test.go`. It shows
  the Service protocol row "`turnMessageID`: the user message id of the session's earliest turn
  not yet closed, its open turn's where it has one, else its earliest registered prompt's that
  opened no turn, a refused one included; empty where it has neither". Tier: integration, through `Handler()` with a real
  service and the test harness's store, after an answered `connect`. Oracle: the message ids the
  test itself registers and the turn boundaries it drives. Steps and expectations: before any
  prompt, empty; prompt A registered, A; a `compose` whose transcript holds A opens A's turn, A;
  prompt B registered while A's turn is open, still A; an `ended` event with outcome `completed`
  closes A's turn, B; B's turn opened and closed with nothing registered after it, empty. Fails
  on: an answer naming the newest prompt in place of the earliest, naming a turn already closed, or
  empty while a registered prompt has opened no turn.
- `TestSessionStatusCountsSinceMark` stays as it is: it decodes only `turnsSinceMark`.
