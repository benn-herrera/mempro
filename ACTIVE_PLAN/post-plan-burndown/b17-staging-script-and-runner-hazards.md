# B17 Staging script and runner hazards

- **Fixes:** PR-55, PR-20 (R12-W4), PR-56 (R5-08, the recipe).
- **Agent:** `devpro:shell-dsl-coder`. **Lifetime:** persistent. **Rating:** expert.
- **Scope:** `tools/test/stage-integration-test.sh`, `tools/test/test_stage_integration.py`,
  `justfile`.
- **Work.**
  - R12-W1: `stop_pid` keeps `kill`'s stderr, bounds the wait then `kill -KILL`, and after the
    preflight no process naming the stage survives.
  - R12-W2: `stage_tree` removes only an absent directory or one holding the script's own
    `env.sh`; otherwise it stops, naming the directory.
  - R12-W3: one key-file rule, `~/.api_keys/<provider>.key`, used by `LIVE_ENV` and the stage
    recipe; quoted; a missing file stops the recipe before its command runs.
  - R12-N2: `stage-tmux-up` stops off macOS, saying why; the launcher is bash.
  - R12-N3: the overlay's `compaction.buffer` states its intent in one comment line.
  - R12-N4: the preflight parses opencode's JSON with `python3`, keeping the key-bearing listing
    unprinted.
  - R12-W4: a `lint-shell` recipe runs `shellcheck` over `tools/test/*.sh`; the script passes it.
  - R5-08: a `session-recall-send NAME ID` recipe sends the prompt's exact text to the stage's
    `tui` window and records the ledger entry `session-recall-begin-turn` records.
- **Facts.** `sed -n 217,222p tools/test/stage-integration-test.sh` → `kill "${1}" 2> /dev/null ||
  true`. `sed -n 445,449p justfile` → `$(cat $HOME/.api_keys/reaper.key)`. `which shellcheck` →
  `/opt/homebrew/bin/shellcheck`. `git grep -n 'send-keys' -- justfile tools` → none sends text to a
  pane.
- **Test entry.** New in `test_stage_integration.py`, on its existing sourcing of the script: a stage
  directory without the script's `env.sh` is refused and left in place. Unit. Fails on an
  unguarded `rm -rf`.
- **Check:** `just py-test` fails on that test before the guard lands; `just lint-shell` reports
  before the script's fixes.
- **Done-line:** `just lint-shell`, `just py-test` and `just test` pass.

