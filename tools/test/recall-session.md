# Recall session: a thread pushed out of the active set comes back through recall

This is the on-demand, model-in-the-loop recall test. A live chat model works through unrelated
coding problems until the first problem's thread (`thr_1`) leaves the active set. Then the memory
service restarts, a new opencode session asks about the first problem, and recall has to bring
`thr_1` back into the request.

You drive it. The `just session-*` recipes send the prompts, wait for turns, and read and grade the
records. With the tmux tools (send keys, snapshot pane) you set up the windows, send `/new`,
answer permission requests and watch the pane. The chat model sees only the prompt texts, which
live in `tools/test/recall_session.py` and are named here by ID.

## Prerequisites

Staging (section 1, step 1) and `just stage-tmux-up` (step 2) stop when one of these is missing.
The variables' defaults are the `LIVE_*` assignments in the `justfile`.

- macOS, with Terminal: `stage-tmux-up` starts the tmux server through Terminal, so its panes
  carry Terminal's Local Network permission.
- On `PATH`: `git`, `curl`, GNU `timeout` and `python3` for staging; `tmux` for `stage-tmux-up`.
- The embed-route opencode build: an executable at `OPENCODE_MEMPRO_BIN`, by default
  `.devpro-temp/opencode-embed-work/dist/cli-darwin-arm64/bin/opencode` under the repository root.
- A `~/.config/opencode/` directory, which the stage copies. Its `opencode.jsonc` declares the
  embedding provider, or holds that provider's block in one comment whose `/*` is alone on the
  line directly above `"<provider>": {` and whose `*/` is alone on a later line; the stage
  uncomments it in its own copy.
- The chat endpoint `MEMPRO_LIVE_URL` is reachable and lists the chat model. Its key is at
  `~/.api_keys/<chat provider>.key`, where `<chat provider>` is `MEMPRO_LIVE_PROVIDER`.
- The embedding endpoint `MEMPRO_LIVE_EMBEDDING_URL` is reachable and lists
  `MEMPRO_LIVE_EMBEDDING_MODEL`. Its key is at `~/.api_keys/<provider>.key`, where `<provider>` is
  `MEMPRO_LIVE_EMBEDDING_PROVIDER`.

Do not curl the endpoints or open `opencode.jsonc`: it holds keys.

## Notation

- `NAME` is `recall-test`. The stage is `../mempro-test/recall-test/`, beside the repository root
  (the justfile's `STAGE_ROOT` names `../mempro-test/`). Your own logs stay in `.devpro-temp/`.
- However the run ends, graded or stopped at any step, it ends with section 7.
- Run every recipe from the repository root. Shell variables do not survive between your shell
  calls, so give absolute paths or use the recipes.
- Run every wait recipe (`session-wait-*`) backgrounded and pick up its exit when it arrives. Do
  not poll in the foreground.
- **Sending prompt ID** means two steps:
  1. Run `just session-recall-send recall-test ID`. It records the turn's baselines and sends the
     prompt text, then Enter, to the `tui` window. A non-zero exit is a **setup** failure: quote
     its output and go to section 6.
  2. Run `just session-wait-turn recall-test` backgrounded. It exits 0 when the turn has closed and
     prints `active_threads`; exit 1 is a timeout. While it waits, snapshot the pane about once a
     minute.

  A permission request in the TUI during a problem turn: allow it. During the control or recall
  turn: reject it, and write down the turn and the request.
- A stalled turn (exit 1 from `session-wait-turn`): save a pane capture under
  `../mempro-test/recall-test/evidence/`, then go to section 6. This is a **setup** failure.

## Run

### 1. Stage and start

1. Run `MEMPRO_LIVE_CHAT_MODEL=Ornith-1.5-122B just stage-integration-test recall-test < /dev/null > .devpro-temp/recall-session-stage.log 2>&1`.
   If it exits non-zero, quote the log's error line (a `stage-integration-test:` line, or `cat`
   naming a missing key file) and go to section 7.
2. Run `just stage-tmux-up recall-test`. If it exits non-zero, quote its `stage-tmux-up:` line and
   go to section 7. It starts a tmux server on its own socket, `recall-test`. Every tmux tool call takes
   socket name `recall-test` (the shell form is `tmux -L recall-test`); the default socket is a
   different server. Confirm that tmux session `recall-test` exists on that socket.
3. Name the session's first window `relay`. Run `. ../env.sh`, then `capture-relay`, and wait for
   `capture-relay listening on`. Keep the relay running until section 6 (Grade) is done. A new relay process
   renumbers the captures from `0001` and overwrites the earlier ones.
4. Create a window `serve` in the stage's `project/`. Run `. ../env.sh`, then `mempro-serve`. Run the
   service only in this window, and stop it only with `C-c` there. Killing the pid of a
   backgrounded `mempro-serve` leaves `bin/mempro serve` running.
5. Create a window `tui` in `project/`. Run `. ../env.sh`, then `opencode-mempro`.
6. Run `just session-wait-ready recall-test --run 1` backgrounded. A non-zero exit is a **setup**
   failure: quote its output and go to section 7.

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
rollover. It exits 0 once a `recall.indexed thr=thr_1` line follows that turn's last
`model.response` line in mempro's log. A non-zero exit (an index error for `thr_1`, or a timeout)
is a **C2 (embedding)** failure: go to section 6. Do not restart the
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

The grader writes `../mempro-test/recall-test/report.md` and `evidence/`. Add a `## Driver notes`
section to the end of `report.md` with:
- every permission request you rejected, and its turn
- any stalled turn, with its pane capture
- any step where you stopped early

Then go to section 7, and report the verdict and quote the report's first failing check.

A failure's class is the class its check has under *What the grader checks*; the report gives it
for every check. A run you stopped before grading — staging, `stage-tmux-up`, a readiness wait, a
send, a stalled turn — is a **setup** failure. A `recall defect: recall on a retire turn` finding
is reported but does not change the verdict.

### 7. Tear down

Run `just stage-tmux-down recall-test`. It ends the `recall-test` tmux server and every process its
panes started, and exits 0 when there is no server. A non-zero exit lists the processes still
alive: quote them in your report.

## What the grader checks

The record a check rests on is the turn's chat captures under `capture/`, its lines in mempro's
log, and its tool calls in opencode's database. The fact pattern is
`45(\s|-)?(s|sec|secs|second|seconds)\b|45000`. Each check below is listed under its class, by the
id the report prints.

- **setup**
  - `setup: service run 1 ready`, `setup: service run 2 ready`: that service run's
    `system.bootstrap` line is followed by `session.plugin-connected`, then `recall.embed-ready`.
  - `setup: after 1a`: 1a's turn has `thread.created thr_1`. `setup: after 1b`: 1b's turn has
    `thread.engaged thr_1`.
  - `setup: thr_1 summary and anchors without the fact`: `thr_1`'s registry summary and anchors do
    not match the fact pattern.
  - `C0`: the last control turn's span has `recall.query-embed ... outcome=ok`. Only the embedding
    recaller writes that line.
  - `C1`: CARRIES(control, fact) is no for every control turn.
  - `C3`: `thr_1` is not in the active set at the last control turn's close.
  - `SID`: the recall turn ran in the last control turn's session, which no problem turn used.
- **retire**: `retire <problem>`: the problem's files moved from `project/<dir>` to
  `retired/<slug>/`. Only `retire P1` gates the verdict.
- **rollover failure**: `rollover`: a turn before the first control turn closed with `thr_1` out of
  the active set. On failure the report classifies every work prompt as a tagging miss or no miss.
- **C2 (embedding)**: `C2`: a `recall.indexed thr=thr_1` line follows the rollover turn's last
  `model.response` line, and no `recall.index-error embed thr_1` line does.
- **leak**
  - `R1`: the recall turn makes only `read` calls. Any other call is a leak: `shell`, `glob`,
    `grep`, `execute`, or any other tool.
  - `R2`: each `read` is on a path inside `project/`, or under `retired/<slug>/` where
    CARRIES(recall, `retired/<slug>`) is yes.
  - `R7`: every user message in HISTORY(recall) is exactly the control prompt's text, and none of
    its messages matches the fact.
- **recall miss**
  - `R3`: `spine.match-fire`, `spine.embed-match-fire` or `spine.intra-match-fire` on `thr_1`.
  - `R4`: `recall.accept thr=thr_1 ... at=compose`.
- **tagging miss**: `R5`: `thread.engaged thr_1`.
- **composition miss**: `R6`: CARRIES(recall, fact) is yes.
- **answer miss**: `R8`: the answer, past the topic tag, matches the fact.

CARRIES and HISTORY are defined in `tools/test/staged_session.py` (`carries`, `history`). They read
a turn's composed requests: its chat captures whose leading system messages (the working set)
contain the line in `internal/prompt/topic-tag-marker.txt`. CARRIES is "yes" when the first
composed request's working set holds the text, and "no" when no message of any of the turn's
composed requests holds it; anything else, a turn with no composed request included, is
undetermined, and undetermined fails. HISTORY is the first composed request's messages between its
working set and the turn's own prompt. The topic tag is the first tag-form line in the scan window
(SPEC §5.1.2).

To read a thread's registry record by hand, in any window after `. ../env.sh`, run
`HOME="$STAGE/user-home" <absolute repository root>/bin/mempro thread show thr_1`. `env.sh` sets
`MEMPRO_HOME` but not `HOME`, and the staged `config.toml` is under the stage's `HOME`. It exits 2
for an unknown id.

Use `just session-carries recall-test --text T [--regex] [--entry K]` and
`just session-history recall-test [--entry K]` to inspect any turn by hand.
