# B14 Plugin defects and their tests

- **Fixes:** PR-52 (R9-2, R10-F2 to F8), PR-44 (R9-5, the code comment).
- **Agent:** `devpro:typescript-coder`. **Lifetime:** shipped. **Rating:** expert.
- **Scope:** `opencode-plugin/index.ts`, `opencode-plugin/index.test.ts`; ARCHITECTURE
  `plugin-route/failure-handling.md` (R9-2).
- **Work.**
  - R9-2: read `../opencode` at v2.6.6 (CONVENTIONS "opencode clone: referent only") for what
    opencode does when the `session.compaction` hook fails for a foreground compaction. If the turn
    survives it, the hook fails whenever the stored messages cannot be read or the input's last id
    is not among them; if not, "Failure handling" states this branch as the accepted residual and
    its cost. The commit body cites the opencode file and line that decided it.
  - R10-F6: a failed `session.compact` logs "checkpoint compaction not enqueued" with its cause and
    is not counted as a fail-open.
  - R9-5: the comment at `index.ts:421-422` says a refusal is retried too.
  - R10-F5: `parseSessionStatus` is exported as `parseComposeAnswer` is.
- **Facts.** `sed -n 728,750p opencode-plugin/index.ts` → `stored messages unavailable`, continue
  with `[]`, `at === -1` skips the refusal. `sed -n 701,721p opencode-plugin/index.test.ts` → a real
  10 s wait. `git -C ../opencode describe --tags` → `v2.6.6`.
- **Test entry.**
  - New (R10-F2): `toolBody` on a failed `read` with a path gives `tool.result` and the error text;
    `edit` and `write` give `fs.write` with the path. Oracle: ARCHITECTURE "Event observation".
    Fails on dropping the `completed` condition.
  - New (R10-F3): four unanswered results give four calls, waits `[1000, 2000, 4000]`, then
    fail-open. Oracle: "Ordering and correlation". Fails on one retry or unbounded retries.
  - New (R10-F5): a `parseSessionStatus` table refusing a string or non-integer `turnsSinceMark`
    and a missing `turnMessageID`. Fails on `"8"` accepted.
  - New (R9-2), on the branch chosen: unreadable stored messages give the hook's failure, or the
    whole window. Fails on the other.
  - Changes (R10-F4): the no-answer case uses a stopped fake service's port (an immediate
    transport error); `until` takes a fake clock. The suite has no real wait.
  - Changes (R10-F7): the context-hook test keeps only its own claims; "request assembly"
    survives. Changes (R10-F8): the test is renamed to the claim it proves.
  - All unit, with the existing fake service; no new fixture.
- **Check:** where the chosen R9-2 branch changes the hook, `just plugin-test` fails on its test
  before that change. The R10-F2, F3 and F5 tests pin behavior the code already has and pass from
  the start.
- **Done-line:** `just plugin-test`, `just test` and `just docs-check-links` pass.

