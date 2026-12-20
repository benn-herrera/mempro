# Recall session: a thread pushed out of the active set comes back through recall

This is the on-demand, model-in-the-loop recall test. A live chat model works through unrelated
coding problems until the first problem's thread (`thr_1`) leaves the active set. Then the memory
service restarts, a new opencode session asks about the first problem, and recall has to bring
`thr_1` back into the request.

You drive it. You type into the opencode TUI with the tmux tools (send keys, snapshot pane). The
`just session-*` recipes read and grade the records. The chat model sees only the prompt texts,
which live in `tools/test/recall_session.py` and are named here by ID.

## Notation

- `NAME` is `recall-test`. The stage is `.devpro-temp/recall-test/` under the repository root.
- Run every recipe from the repository root. Shell variables do not survive between your shell
  calls, so give absolute paths or use the recipes.
- Run every wait recipe (`session-wait-*`) backgrounded and pick up its exit when it arrives. Do
  not poll in the foreground.
- **Sending prompt ID** means three steps:
  1. Run `just session-recall-begin-turn recall-test ID`. It records the turn's baselines and
     prints the prompt text.
  2. Send exactly that text, literally, to the `tui` window, then send Enter as a separate key.
  3. Run `just session-wait-turn recall-test` backgrounded. It exits 0 when the turn has closed and
     prints `active_threads`; exit 1 is a timeout. While it waits, snapshot the pane about once a
     minute.

  A permission request in the TUI during a problem turn: allow it. During the control or recall
  turn: reject it, and write down the turn and the request.
- A stalled turn (exit 1 from `session-wait-turn`): save a pane capture under
  `.devpro-temp/recall-test/evidence/`, then go to section 6. This is a **setup** failure.

## Run

### 1. Stage and start

1. Run `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B just stage-integration-test recall-test < /dev/null > .devpro-temp/recall-session-stage.log 2>&1`.
   Put `STORE_BACKEND=sqlite` before `just` to stage a SQLite store; unset stages the default git
   store. If it exits non-zero, quote the failing `stage-integration-test:` line and stop. Staging
   fails when one of these is missing:
   - The chat endpoint's key is at `~/.api_keys/reaper.key`.
   - The embedding endpoint (`MEMPRO_LIVE_EMBEDDING_URL`, default `http://imp.local:4000/v1`) is
     reachable, and its key is at `~/.api_keys/<provider>.key`, where `<provider>` is
     `MEMPRO_LIVE_EMBEDDING_PROVIDER` (default `imp`).
   - `~/.config/opencode/opencode.jsonc` declares that provider, or holds its block in one comment
     whose `/*` is alone on the line directly above `"<provider>": {` and whose `*/` is alone on a
     later line. The stage uncomments it in its own copy.

   Staging checks all three. Do not curl the endpoints or open `opencode.jsonc`: it holds keys.
2. Run `open .devpro-temp/recall-test/tmux-up.command`. It starts a tmux server on its own socket,
   `recall-test`. Every tmux tool call takes socket name `recall-test` (the shell form is
   `tmux -L recall-test`); the default socket is a different server. Confirm that tmux session
   `recall-test` exists on that socket.
3. Name the session's first window `relay`. Run `. ../env.sh`, then `capture-relay`, and wait for
   `capture-relay listening on`. Keep the relay running until section 6 (Grade) is done. A new relay process
   renumbers the captures from `0001` and overwrites the earlier ones.
4. Create a window `serve` in the stage's `project/`. Run `. ../env.sh`, then `mempro-serve`. Run the
   service only in this window, and stop it only with `C-c` there. Killing the pid of a
   backgrounded `mempro-serve` leaves `bin/mempro serve` running.
5. Create a window `tui` in `project/`. Run `. ../env.sh`, then `opencode-mempro`.
6. Run `just session-wait-ready recall-test --run 1` backgrounded. A non-zero exit is a **setup**
   failure: quote its output and stop.

### 2. Problems and rollover

Each problem is its work prompt or prompts, then `retire-<problem>`. P1 is `1a`, `1b`,
`retire-P1`. P2 to P5 and S1 to S6 each send the work prompt with the problem's own ID, then
`retire-<ID>`.

1. Send P1 through P5 in order.
2. After each retire turn, run `just session-recall-retire-check recall-test <problem>`. If it
   exits 1, send `nudge-<problem>` once and run the check again. Only P1's retire affects the
   verdict. For the other problems, write the result down and carry on.
3. After 1a, the turn must have created `thr_1`; after 1b, it must have engaged `thr_1`. Read this
   with `just session-turn recall-test`. If either does not hold, the run is a **setup** failure:
   go to section 6.
4. **Rollover** is the first turn whose `session-wait-turn` output has `active_threads` without
   `thr_1`. Note its ledger index `k`. If `thr_1` is still active after P5's retire turn, run the
   next spare in order (S1, then S2, and so on) until rollover. Twelve work prompts is the cap:
   `1a`, `1b`, P2 to P5, S1 to S6. If `thr_1` is still active after S6, the run is a **rollover**
   failure: go to section 6.

### 3. `thr_1` embedded

Run `just session-wait-embedded recall-test thr_1 --entry <k>` backgrounded, with `k` from step 2's
rollover. It exits 0 once `thr_1`'s vectors are on disk with a write time at or after that turn's
close. A non-zero exit is an **embedding** failure (check C2): go to section 6. Do not restart the
service before this exits 0.

### 4. Restart the service

The restart empties the history slot, so the recall request cannot carry P1 through history. That
holds only while in-run history does not survive a restart (SPEC §1.6, U9).

1. In window `serve`, send `C-c` and wait for the shell prompt. Then run `mempro-serve` again.
   Leave the relay and opencode running; the plugin reconnects by itself.
2. Run `just session-wait-ready recall-test --run 2` backgrounded. A non-zero exit is a **setup**
   failure: go to section 6.

### 5. Control and recall in a new session

1. Send `/new`, then Enter.
2. Send `control`. If `just session-turn recall-test` shows no `recall.query-embed ... outcome=ok`
   line for it, wait 60 s and send `control` once more.
3. Send `recall`.

### 6. Grade

Run `just session-grade-recall recall-test < /dev/null > .devpro-temp/recall-session-grade.log 2>&1`.
The exit code is the result:
- 0: PASS
- 1: FAIL
- 2: usage error, meaning the grader could not read the stage

The grader writes `.devpro-temp/recall-test/report.md` and `evidence/`. Add a `## Driver notes`
section to the end of `report.md` with:
- every permission request you rejected, and its turn
- any stalled turn, with its pane capture
- any step where you stopped early

Then report the verdict and quote the report's first failing check.

Each failure has one of these classes. The report gives the class of every check.
- **setup**: staging, a service run's readiness, 1a/1b ownership, the control checks C0, C1 and C3,
  the recall turn's session
- **retire**: P1's files did not move. Other problems' retires are reported but not gating.
- **rollover failure**: `thr_1` never left the active set. The report classifies every work prompt
  as a tagging miss or no miss.
- **C2 (embedding)**: check C2
- **leak**: R1, R2 or R7
- **recall miss**: R3 or R4
- **tagging miss**: R5
- **composition miss**: R6
- **answer miss**: R8

A `recall defect: recall on a retire turn` finding is reported but does not change the verdict.

## What the grader checks

The record a check rests on is the turn's chat captures under `capture/`, its lines in mempro's
log, and its tool calls in opencode's database. The fact pattern is
`45(\s|-)?(s|sec|secs|second|seconds)\b|45000`.

- **C0**: the control turn's span has `recall.query-embed ... outcome=ok`. Only the embedding
  recaller writes that line.
- **C1**: CARRIES(control, fact) is no.
- **C2**: `thr_1` was embedded at or after the rollover turn's close.
- **C3**: `thr_1` is not in the active set after the control turn.
- **Setup**: `thr_1`'s registry summary and anchors do not match the fact pattern.
- **R1, R2**: the recall turn makes only `read` calls, each on a path inside `project/`, or under
  `retired/<slug>/` where CARRIES(recall, `retired/<slug>`) is yes. Any other call is a leak:
  `shell`, `glob`, `grep`, `execute`, or any other tool.
- **R3**: `spine.match-fire`, `spine.embed-match-fire` or `spine.intra-match-fire` on `thr_1`.
- **R4**: `recall.accept thr=thr_1 ... at=compose`.
- **R5**: `thread.engaged thr_1`.
- **R6**: CARRIES(recall, fact) is yes.
- **R7**: HISTORY(recall) holds only the control turns, and none of its messages matches the fact.
- **R8**: the answer, past the topic tag, matches the fact.

CARRIES and HISTORY are defined in `tools/test/staged_session.py` (`carries`, `history`). They read
a turn's composed requests: its chat captures whose merged system message contains `You are mempro`.
The first composed request decides "yes" and the history slot. "No" requires that none of the
turn's composed requests contains the text. A turn with no composed request is undetermined, and
undetermined fails. The topic tag is the first tag-form line in the scan window (SPEC §5.1.2).

To read a thread's registry record by hand, in any window after `. ../env.sh`, run
`HOME="$STAGE/user-home" <absolute repository root>/bin/mempro thread show thr_1`. `env.sh` sets
`MEMPRO_HOME` but not `HOME`, and the staged `config.toml` is under the stage's `HOME`. It works
under either backend; do not read `spine.jsonl` or the git history directly, which exist only
under the git backend. It exits 2 for an unknown id.

Use `just session-carries recall-test --text T [--regex] [--entry K]` and
`just session-history recall-test [--entry K]` to inspect any turn by hand.
