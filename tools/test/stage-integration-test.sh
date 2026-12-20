#!/usr/bin/env bash
# Stages a contained opencode + mempro environment under .devpro-temp/<name>/ for a
# model-in-the-loop session driven through tmux, then preflights it. Run it through
# `just stage-integration-test <name>`, which supplies the MEMPRO_LIVE_* settings and
# STORE_BACKEND, the staged store's backend (empty: the default).
#
# Contained: opencode's config, data (database, logs), state and cache, and the memory
# store, live under the stage. HOME is left alone so provider setups that read it keep
# working; the two consumers of HOME pointed under the stage are `mempro init`, run here,
# and `mempro serve`, through the mempro-serve function env.sh defines.
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
readonly REPO
readonly OPENCODE_MEMPRO_BIN="${OPENCODE_MEMPRO_BIN:-${REPO}/.devpro-temp/opencode-embed-work/dist/cli-darwin-arm64/bin/opencode}"
readonly MEMPRO_BIN="${REPO}/bin/mempro"
readonly USER_OPENCODE_CONFIG="${HOME}/.config/opencode"
# Off mempro's default port, so a user's own `mempro serve` keeps running beside the stage.
readonly STAGE_SERVICE_ADDR="127.0.0.1:47829"
# Ornith-1.5-122B's window by default; override for another chat model.
readonly CHAT_CONTEXT="${MEMPRO_LIVE_CHAT_CONTEXT:-262144}"
readonly CHAT_OUTPUT="${MEMPRO_LIVE_CHAT_OUTPUT:-16384}"
readonly OPENCODE_TIMEOUT=90
readonly CAPTURE_RELAY="${REPO}/tools/test/capture_relay.py"
readonly STAGE_RELAY_ADDR="127.0.0.1:${MEMPRO_CAPTURE_RELAY_PORT:-47830}"
readonly STORE_BACKEND="${STORE_BACKEND:-}"

function die() {
  printf 'stage-integration-test: %s\n' "$*" >&2
  exit 1
}

function note() {
  printf 'stage-integration-test: %s\n' "$*" >&2
}

# Names land in paths, JSON and TOML unescaped, so they are held to plain identifier characters.
function check_identifier() {
  local label="${1}" value="${2}"
  [[ "${value}" =~ ^[A-Za-z0-9_][A-Za-z0-9._:@-]*$ ]] || die "${label} '${value}' has characters outside [A-Za-z0-9._:@-]"
}

# URLs land in JSON unescaped.
function check_url() {
  local label="${1}" value="${2}"
  [[ "${value}" =~ ^https?://[A-Za-z0-9._:/%-]+$ ]] || die "${label} '${value}' is not a plain http(s) URL"
}

function check_inputs() {
  (( $# == 1 )) || die "usage: stage-integration-test.sh NAME"
  [[ "${1}" =~ ^[A-Za-z0-9_][A-Za-z0-9._-]*$ ]] || die "NAME '${1}' must be one path component of [A-Za-z0-9._-] not starting with '.'"
  local var
  for var in MEMPRO_LIVE_URL MEMPRO_LIVE_API_KEY MEMPRO_LIVE_PROVIDER MEMPRO_LIVE_CHAT_MODEL MEMPRO_LIVE_EMBEDDING_MODEL \
    MEMPRO_LIVE_EMBEDDING_PROVIDER MEMPRO_LIVE_EMBEDDING_URL MEMPRO_LIVE_EMBEDDING_API_KEY; do
    [[ -n "${!var:-}" ]] || die "${var} is unset or empty"
  done
  check_identifier MEMPRO_LIVE_PROVIDER "${MEMPRO_LIVE_PROVIDER}"
  check_identifier MEMPRO_LIVE_CHAT_MODEL "${MEMPRO_LIVE_CHAT_MODEL}"
  check_identifier MEMPRO_LIVE_EMBEDDING_MODEL "${MEMPRO_LIVE_EMBEDDING_MODEL}"
  check_identifier MEMPRO_LIVE_EMBEDDING_PROVIDER "${MEMPRO_LIVE_EMBEDDING_PROVIDER}"
  [[ -z "${STORE_BACKEND}" ]] || check_identifier STORE_BACKEND "${STORE_BACKEND}"
  [[ "${CHAT_CONTEXT}" =~ ^[0-9]+$ && "${CHAT_OUTPUT}" =~ ^[0-9]+$ ]] || die "MEMPRO_LIVE_CHAT_CONTEXT and MEMPRO_LIVE_CHAT_OUTPUT must be integers"
  [[ "${STAGE_RELAY_ADDR}" =~ ^127\.0\.0\.1:[0-9]+$ ]] || die "MEMPRO_CAPTURE_RELAY_PORT must be a port number"
  check_url MEMPRO_LIVE_URL "${MEMPRO_LIVE_URL}"
  check_url MEMPRO_LIVE_EMBEDDING_URL "${MEMPRO_LIVE_EMBEDDING_URL}"
  [[ -f "${CAPTURE_RELAY}" ]] || die "capture relay missing: ${CAPTURE_RELAY}"
  [[ -x "${OPENCODE_MEMPRO_BIN}" ]] || die "opencode fork binary not executable: ${OPENCODE_MEMPRO_BIN} (set OPENCODE_MEMPRO_BIN)"
  [[ -x "${MEMPRO_BIN}" ]] || die "${MEMPRO_BIN} missing; run \`just build\`"
  [[ -d "${USER_OPENCODE_CONFIG}" ]] || die "no opencode config to copy at ${USER_OPENCODE_CONFIG}"
  local tool
  for tool in git curl timeout python3; do
    command -v "${tool}" > /dev/null || die "${tool} not on PATH"
  done
}

# Checks the endpoint at <base URL> lists <model>. The key goes to curl on stdin, never on
# its command line.
function preflight_endpoint() {
  local url="${1%/}/models" key="${2}" model="${3}" listing
  listing="$(printf 'Authorization: Bearer %s\n' "${key}" \
    | curl -sS -f --max-time 15 -H @- "${url}")" || die "endpoint ${url} unreachable or refused the key"
  grep -qF "\"${model}\"" <<< "${listing}" || die "endpoint ${url} does not list model ${model}"
  note "endpoint ${url} reachable; lists ${model}"
}

function stage_tree() {
  local stage="${1}"
  command rm -rf "${stage}"
  command mkdir -p "${stage}/project" "${stage}/retired" "${stage}/mempro-home" "${stage}/capture" \
    "${stage}/user-home/.config/mempro" "${stage}/user-home/.local/share" \
    "${stage}/user-home/.local/state" "${stage}/user-home/.cache"
  git -C "${stage}/project" init -q
  # service*.json are the user's own service settings, password included; the stage writes its own.
  command mkdir -p "${stage}/user-home/.config/opencode"
  find "${USER_OPENCODE_CONFIG}" -mindepth 1 -maxdepth 1 ! -name 'service*.json' \
    -exec cp -Rp {} "${stage}/user-home/.config/opencode/" \;
}

# The user's config may carry the embedding provider's block commented out: a line that is
# `/*` alone, directly followed by `"<provider>": {`, through the first `*/` alone after it.
# The copy drops those two delimiter lines. A provider already declared outside a comment
# is left as it is.
function declare_embedding_provider() {
  local file="${1}" provider="${MEMPRO_LIVE_EMBEDDING_PROVIDER}" scan count opener closer declared
  [[ -f "${file}" ]] || die "no ${file} to declare provider ${provider} in"
  scan="$(awk -v want="\"${provider}\": {" '
    { line = $0; gsub(/^[[:space:]]+|[[:space:]]+$/, "", line) }
    !comment && line == want { declared = 1 }
    prev == "/*" && line == want { count++; opener = NR - 1 }
    opener && !closer && NR > opener + 1 && line == "*/" { closer = NR }
    line ~ /^\/\*/ { comment = 1 }
    comment && line ~ /\*\/$/ { comment = 0 }
    { prev = line }
    END { print count + 0, opener + 0, closer + 0, declared + 0 }
  ' "${file}")" || die "could not scan ${file} for provider ${provider}"
  read -r count opener closer declared <<< "${scan}"
  if ((declared)); then
    note "${file} already declares provider ${provider}"
    return
  fi
  ((count == 1 && closer > 0)) \
    || die "${file} neither declares provider ${provider} nor holds it in one /* */ block opening on the line above \"${provider}\": {"
  # The file holds API keys: its replacement is created private, whatever the caller's umask.
  (umask 077 && awk -v opener="${opener}" -v closer="${closer}" 'NR != opener && NR != closer' "${file}" > "${file}.tmp") \
    || die "could not rewrite ${file}"
  command mv "${file}.tmp" "${file}"
  note "uncommented provider ${provider} in ${file}"
}

# The relay's origin with the endpoint's path: opencode's requests reach the relay at the
# paths they would have used upstream.
function capture_relay_url() {
  local rest="${MEMPRO_LIVE_URL#*://}" path=""
  if [[ "${rest}" == */* ]]; then
    path="/${rest#*/}"
  fi
  printf 'http://%s%s\n' "${STAGE_RELAY_ADDR}" "${path%/}"
}

# Layered over the copied global config through OPENCODE_CONFIG, which opencode ranks above it;
# provider settings merge per key, so each copied apiKey stays. The chat provider's baseURL
# points at the relay; the embedding provider's at its own endpoint, with no relay, since the
# session's grading reads only chat-completion captures.
function write_opencode_overlay() {
  local file="${1}" provider="${MEMPRO_LIVE_PROVIDER}"
  cat > "${file}" <<EOF
{
  "providers": {
    "${provider}": {
      "settings": { "baseURL": "$(capture_relay_url)" },
      "models": {
        "${MEMPRO_LIVE_CHAT_MODEL}": {
          "capabilities": { "input": ["text", "image"] },
          "limit": { "context": ${CHAT_CONTEXT}, "output": ${CHAT_OUTPUT} }
        }
      }
    },
    "${MEMPRO_LIVE_EMBEDDING_PROVIDER}": {
      "settings": { "baseURL": "${MEMPRO_LIVE_EMBEDDING_URL}" },
      "models": {
        "${MEMPRO_LIVE_EMBEDDING_MODEL}": {
          "type": "embedding",
          "package": "@opencode/ai/providers/openai-compatible/embeddings"
        }
      }
    }
  },
  "model": "${provider}/${MEMPRO_LIVE_CHAT_MODEL}",
  "compaction": { "buffer": 240000 }
}
EOF
}

function write_env_sh() {
  local stage="${1}" file="${2}" uh="${1}/user-home"
  {
    printf '# Source in each pane of the %s session: . %q\n' "$(basename "${stage}")" "${file}"
    printf '# Generated by tools/test/stage-integration-test.sh; restaging rewrites it.\n'
    printf 'export STAGE=%q\n' "${stage}"
    printf 'export XDG_CONFIG_HOME=%q\n' "${uh}/.config"
    printf 'export XDG_DATA_HOME=%q\n' "${uh}/.local/share"
    printf 'export XDG_STATE_HOME=%q\n' "${uh}/.local/state"
    printf 'export XDG_CACHE_HOME=%q\n' "${uh}/.cache"
    printf 'export OPENCODE_CONFIG_DIR=%q\n' "${uh}/.config/opencode"
    printf 'export OPENCODE_CONFIG=%q\n' "${uh}/opencode-overlay.json"
    printf '# No walk up from project/ into the enclosing repo, and no .claude / CLAUDE.md pickup.\n'
    printf 'export OPENCODE_DISABLE_PROJECT_CONFIG=1\n'
    printf 'export OPENCODE_DISABLE_CLAUDE_CODE=1\n'
    printf 'export MEMPRO_HOME=%q\n' "${stage}/mempro-home"
    printf 'export MEMPRO_SERVICE_ADDR=%q\n' "${STAGE_SERVICE_ADDR}"
    printf 'function opencode-mempro() {\n  %q "$@"\n}\n' "${OPENCODE_MEMPRO_BIN}"
    printf '# mempro serve reads its settings from ~/.config/mempro/config.toml, so HOME points into the stage.\n'
    printf 'function mempro-serve() {\n  HOME=%q %q serve "$@"\n}\n' "${uh}" "${MEMPRO_BIN}"
    printf '# opencode reaches the chat endpoint %s only through this relay, which records every exchange under capture/.\n' "${MEMPRO_LIVE_URL}"
    printf 'export CAPTURE_RELAY_ADDR=%q\n' "${STAGE_RELAY_ADDR}"
    printf 'export CAPTURE_RELAY_URL=%q\n' "$(capture_relay_url)"
    printf 'function capture-relay() {\n  command python3 %q --listen %q --upstream %q --out %q "$@"\n}\n' \
      "${CAPTURE_RELAY}" "${STAGE_RELAY_ADDR}" "${MEMPRO_LIVE_URL}" "${stage}/capture"
  } > "${file}"
}

function write_tmux_up() {
  local stage="${1}" file="${2}" name
  name="$(basename "${stage}")"
  {
    printf '#!/bin/zsh\n'
    printf "# Starts the %s tmux server from Terminal, so its panes carry Terminal's Local Network permission.\n" "${name}"
    printf '# Its own socket: a server already running on the default one, started outside Terminal, lacks that permission.\n'
    printf 'tmux -L %q has-session -t %q 2>/dev/null || tmux -L %q new-session -d -s %q -x 180 -y 50 -c %q\n' \
      "${name}" "${name}" "${name}" "${name}" "${stage}/project"
  } > "${file}"
  chmod 0755 "${file}"
}

PREFLIGHT_SERVER_PID=""
PREFLIGHT_RELAY_PID=""

function stop_pid() {
  [[ -n "${1}" ]] || return 0
  kill "${1}" 2> /dev/null || true
  # The exit status is the signal's; only the process's absence matters here.
  wait "${1}" 2> /dev/null || true
}

function stop_preflight_server() {
  stop_pid "${PREFLIGHT_SERVER_PID}"
  PREFLIGHT_SERVER_PID=""
}

function stop_preflight_relay() {
  stop_pid "${PREFLIGHT_RELAY_PID}"
  PREFLIGHT_RELAY_PID=""
}

function stop_preflight_processes() {
  stop_preflight_server
  stop_preflight_relay
}

# Waits until a background process writes a line containing <ready> to <log>; fails if it exits first.
function await_ready() {
  local pid="${1}" log="${2}" ready="${3}" what="${4}" deadline=$((SECONDS + OPENCODE_TIMEOUT))
  until grep -qF "${ready}" "${log}" 2> /dev/null; do
    kill -0 "${pid}" 2> /dev/null || die "${what} exited; see ${log}"
    ((SECONDS < deadline)) || die "${what} did not report ready; see ${log}"
    sleep 1
  done
}

function start_preflight_relay() {
  local stage="${1}" log="${1}/preflight-capture-relay.log"
  trap stop_preflight_processes EXIT
  command python3 "${CAPTURE_RELAY}" --listen "${STAGE_RELAY_ADDR}" --upstream "${MEMPRO_LIVE_URL}" \
    --out "${stage}/capture" < /dev/null > "${log}" 2>&1 &
  PREFLIGHT_RELAY_PID=$!
  await_ready "${PREFLIGHT_RELAY_PID}" "${log}" "capture-relay listening on ${STAGE_RELAY_ADDR}" "capture relay"
  note "capture relay listening on ${STAGE_RELAY_ADDR} -> ${MEMPRO_LIVE_URL}"
}

# The preflight's traffic must have gone through the relay, and the recording must not hold
# the key. capture/ is then emptied, so the session's capture starts clean.
function check_preflight_capture() {
  local stage="${1}" exchanges
  stop_preflight_relay
  exchanges="$(find "${stage}/capture" -name '*.request.json' | wc -l | tr -d ' ')"
  ((exchanges > 0)) || die "no exchange recorded under ${stage}/capture during preflight; opencode did not go through the relay"
  # The key reaches grep as a pattern file, never on its command line.
  if grep -rqF -f <(printf '%s\n' "${MEMPRO_LIVE_API_KEY}") "${stage}/capture"; then
    die "the API key appears in the preflight capture under ${stage}/capture"
  fi
  command rm -rf "${stage}/capture"
  command mkdir "${stage}/capture"
  note "capture relay recorded ${exchanges} preflight exchange(s), none holding the key; capture/ emptied"
}

# `opencode models` lists chat models only, and every one-shot command reads its private
# server's catalog before plugins and providers settle. So one staged server is started,
# and its model list polled until the chat and embedding models appear, each under its own
# provider. The listing carries provider settings, keys included: it is matched, never printed.
function preflight_opencode_models() {
  local stage="${1}" log="${1}/preflight-opencode-serve.log" password url deadline
  local p="${MEMPRO_LIVE_PROVIDER}" chat="${MEMPRO_LIVE_CHAT_MODEL}"
  local e="${MEMPRO_LIVE_EMBEDDING_PROVIDER}" embed="${MEMPRO_LIVE_EMBEDDING_MODEL}"
  local chats="" embeds=""
  password="$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')"
  trap stop_preflight_processes EXIT
  (cd "${stage}/project" && OPENCODE_PASSWORD="${password}" exec "${OPENCODE_MEMPRO_BIN}" serve \
    --hostname 127.0.0.1 --port 0 < /dev/null > "${log}" 2>&1) &
  PREFLIGHT_SERVER_PID=$!
  await_ready "${PREFLIGHT_SERVER_PID}" "${log}" "server listening on " "staged opencode server"
  url="$(sed -n 's/^server listening on //p' "${log}")"
  deadline=$((SECONDS + OPENCODE_TIMEOUT))
  until grep -qF "\"id\":\"${chat}\",\"modelID\":\"${chat}\",\"providerID\":\"${p}\"" <<< "${chats}" \
    && grep -qF "\"id\":\"${embed}\",\"modelID\":\"${embed}\",\"providerID\":\"${e}\"" <<< "${embeds}"; do
    ((SECONDS < deadline)) || die "staged opencode does not list ${p}/${chat} as chat and ${e}/${embed} as embedding"
    sleep 1
    chats="$(OPENCODE_PASSWORD="${password}" timeout 30 "${OPENCODE_MEMPRO_BIN}" api --server "${url}" \
      GET '/api/model?types=chat' < /dev/null)" || die "chat model list request to the staged opencode server failed"
    embeds="$(OPENCODE_PASSWORD="${password}" timeout 30 "${OPENCODE_MEMPRO_BIN}" api --server "${url}" \
      GET '/api/model?types=embedding' < /dev/null)" || die "embedding model list request to the staged opencode server failed"
  done
  stop_preflight_server
  note "staged opencode lists ${p}/${chat} (chat) and ${e}/${embed} (embedding)"
}

# Every config source opencode reports must sit under user-home/; anything else (the
# enclosing repo's .opencode/, a system or MDM directory) fails the stage. The staged
# opencode.jsonc must be among them: opencode drops a file it cannot parse from its
# sources without failing.
function preflight_opencode_config() {
  local stage="${1}" jsonc="${1}/user-home/.config/opencode/opencode.jsonc" config paths outside
  config="$(cd "${stage}/project" && timeout "${OPENCODE_TIMEOUT}" "${OPENCODE_MEMPRO_BIN}" debug config < /dev/null)" \
    || die "opencode debug config failed under the staged env"
  paths="$(grep -oE '"(path|directory)": *"/[^"]*"' <<< "${config}" | sed -E 's/^[^:]*: *"(.*)"$/\1/' | sort -u)"
  [[ -n "${paths}" ]] || die "opencode debug config reported no config source paths; cannot check containment"
  # grep -v exits 1 when every path is contained: that is the passing case.
  outside="$(grep -vF "${stage}/user-home/" <<< "${paths}" || true)"
  [[ -z "${outside}" ]] || die "opencode loads config from outside ${stage}/user-home/:"$'\n'"${outside}"
  grep -qxF "${jsonc}" <<< "${paths}" || die "opencode did not load ${jsonc} (it may not parse)"
  note "opencode config sources, all under user-home/:"
  printf '%s\n' "${paths}" >&2
}

# opencode reads $HOME/.agents (skills) whenever global config is on; with HOME kept, that is the user's own.
function report_agents() {
  local agents="${HOME}/.agents"
  if [[ -d "${agents}" ]]; then
    note "opencode still reads ${agents} (not contained); it holds:"
    find "${agents}" -mindepth 1 -maxdepth 2 -print | sort >&2
  else
    note "${agents} absent; nothing read from it"
  fi
}

function main() {
  check_inputs "$@"
  local stage="${REPO}/.devpro-temp/${1}"
  preflight_endpoint "${MEMPRO_LIVE_URL}" "${MEMPRO_LIVE_API_KEY}" "${MEMPRO_LIVE_CHAT_MODEL}"
  preflight_endpoint "${MEMPRO_LIVE_EMBEDDING_URL}" "${MEMPRO_LIVE_EMBEDDING_API_KEY}" "${MEMPRO_LIVE_EMBEDDING_MODEL}"
  stage_tree "${stage}"
  declare_embedding_provider "${stage}/user-home/.config/opencode/opencode.jsonc"
  write_opencode_overlay "${stage}/user-home/opencode-overlay.json"
  {
    printf '[embedding]\nmodel = "%s/%s"\n' "${MEMPRO_LIVE_EMBEDDING_PROVIDER}" "${MEMPRO_LIVE_EMBEDDING_MODEL}"
    if [[ -n "${STORE_BACKEND}" ]]; then
      printf '\n[store]\nbackend = "%s"\n' "${STORE_BACKEND}"
    fi
  } > "${stage}/user-home/.config/mempro/config.toml"
  write_env_sh "${stage}" "${stage}/env.sh"
  write_tmux_up "${stage}" "${stage}/tmux-up.command"

  # env.sh is generated just above, so shellcheck has no file to follow.
  # shellcheck source=/dev/null
  . "${stage}/env.sh"
  # A disabled background service makes every opencode command run a private server that
  # exits with it, so nothing staged attaches to, or leaves behind, a background service.
  timeout "${OPENCODE_TIMEOUT}" "${OPENCODE_MEMPRO_BIN}" service set disabled true < /dev/null
  HOME="${stage}/user-home" "${MEMPRO_BIN}" init --quiet < /dev/null
  preflight_opencode_config "${stage}"
  start_preflight_relay "${stage}"
  preflight_opencode_models "${stage}"
  check_preflight_capture "${stage}"
  report_agents
  note "staged ${stage}; open ${stage}/tmux-up.command from Terminal (tmux socket $(basename "${stage}"): tmux -L $(basename "${stage}") attach), source ${stage}/env.sh in each pane, and run capture-relay before opencode-mempro"
}

# Not `[[ … ]] && main`: sourced, that returns 1, and the set -e above ends the sourcing shell.
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  main "$@"
fi
