#!/usr/bin/env bash
# Usage: stage-tmux-down.sh NAME — run through `just stage-tmux-down NAME`.
# Pane processes are tmux's children, not this script's, so they are collected by pid (each
# pane's process and its descendants) before the server goes, then sent TERM and checked for
# exit by pid: the server's SIGHUP does not end a process that ignores it.
set -euo pipefail
name="${1}"

if ! err="$(tmux -L "${name}" has-session 2>&1 < /dev/null)"; then
  if [[ "${err}" == *"no server running"* || "${err}" == *"error connecting to"* ]]; then
    printf 'stage-tmux-down: no tmux server on socket %s\n' "${name}" >&2
    exit 0
  fi
  printf 'stage-tmux-down: %s\n' "${err}" >&2
  exit 1
fi

queue=()
function enqueue() {
  local line
  while read -r line; do queue+=("${line}"); done <<< "${1}"
}

panes="$(tmux -L "${name}" list-panes -a -F '#{pane_pid}' < /dev/null)"
enqueue "${panes}"
pids=()
while (( ${#queue[@]} > 0 )); do
  pid="${queue[0]}"
  queue=("${queue[@]:1}")
  if [[ ! "${pid}" =~ ^[0-9]+$ ]]; then
    printf 'stage-tmux-down: not a pid: %s\n' "${pid}" >&2
    exit 1
  fi
  pids+=("${pid}")
  if children="$(pgrep -P "${pid}")"; then
    enqueue "${children}"
  else
    status=$?
    # pgrep exits 1 when nothing matches; anything above is its own failure.
    (( status == 1 )) || exit "${status}"
  fi
done

tmux -L "${name}" kill-server < /dev/null
for pid in "${pids[@]}"; do
  # A pid already gone is the expected case; any other failure is shown, and the wait names it.
  if ! err="$(kill -TERM "${pid}" 2>&1)" && ps -p "${pid}" > /dev/null; then
    printf 'stage-tmux-down: %s\n' "${err}" >&2
  fi
done

for _ in $(seq 20); do
  alive=()
  for pid in "${pids[@]}"; do
    if ps -p "${pid}" > /dev/null; then alive+=("${pid}"); fi
  done
  if (( ${#alive[@]} == 0 )); then exit 0; fi
  sleep 0.5
done
printf 'stage-tmux-down: still alive 10s after killing tmux server %s: %s\n' "${name}" "${alive[*]}" >&2
exit 1
