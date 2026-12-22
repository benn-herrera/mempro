#!/usr/bin/env bash
# Usage: stage-tmux-up.sh STAGE NAME — run through `just stage-tmux-up NAME`.
# Opened through Terminal so the tmux server carries Terminal's Local Network permission.
# Afterwards closes only the window tmux-up.command ran in, found by the tty it recorded,
# and quits Terminal only when this script launched it.
set -euo pipefail
stage="${1}"
name="${2}"
if ! command -v tmux > /dev/null; then
  printf 'stage-tmux-up: tmux not found on PATH\n' >&2
  exit 1
fi
if [[ "$(uname -s)" != Darwin ]]; then
  printf 'stage-tmux-up: macOS only: it launches tmux through Terminal (open, osascript) for its Local Network permission\n' >&2
  exit 1
fi
if [[ ! -x "${stage}/tmux-up.command" ]]; then
  printf 'stage-tmux-up: %s/tmux-up.command missing; run just stage-integration-test %s\n' "${stage}" "${name}" >&2
  exit 1
fi
terminal_was_running=0
if pgrep -xq Terminal; then terminal_was_running=1; fi
command rm -f "${stage}/tmux-up.tty"
open "${stage}/tmux-up.command"
function tmux_up_done() {
  [[ -s "${stage}/tmux-up.tty" ]] && tmux -L "${name}" has-session -t "${name}" 2>/dev/null
}
for _ in $(seq 60); do
  if tmux_up_done; then break; fi
  sleep 0.5
done
if ! tmux_up_done; then
  printf 'stage-tmux-up: tmux-up.command did not finish with session %s on socket %s within 30s; its Terminal window is left open\n' "${name}" "${name}" >&2
  exit 1
fi
osascript - "$(< "${stage}/tmux-up.tty")" <<'EOF'
on run argv
  tell application "Terminal"
    repeat with w in windows
      repeat with t in tabs of w
        if tty of t is item 1 of argv then
          repeat 50 times
            if not busy of t then exit repeat
            delay 0.1
          end repeat
          close w
          return
        end if
      end repeat
    end repeat
  end tell
end run
EOF
if (( terminal_was_running == 0 )); then
  osascript -e 'quit app "Terminal"'
fi
