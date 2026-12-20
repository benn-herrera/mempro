# P40 The staging script keeps keys private, fails early and has its own tmux server

- **Lifetime:** persistent. **Rating:** expert. **Agent:** `devpro:shell-dsl-coder`.
- **Review:** R12, R13 and R15; the review note "awk exit masked"; and the process observation
  that `tmux-up.command` reused an existing tmux server.
- **Facts** (`tools/test/stage-integration-test.sh`):
  - `stage_tree` copies the user's opencode config with `cp -Rp`, keeping its `0600` mode.
    `declare_embedding_provider` (`:103-125`) rewrites the key-bearing `opencode.jsonc` with
    `awk … > "${file}.tmp"` and `command mv` (`:122-123`). The new file takes the umask's mode
    (`0644` under umask `022`).
  - The same function runs its first `awk` inside `read … < <(awk …)` (`:106`). The awk's exit
    status is lost.
  - `main` (`:328-358`) runs `start_preflight_relay` (`:352`), then `preflight_opencode_models`
    (`:353`), which waits up to `OPENCODE_TIMEOUT` for the model lists, then
    `preflight_opencode_config` (`:354`). `preflight_opencode_config` (`:304`) runs
    `opencode debug config` alone and needs neither the relay nor a server. It collects the
    reported `"path"`/`"directory"` values and checks that each lies under `user-home/`.
  - `opencode debug config` does not fail on an unparseable `opencode.jsonc`. It leaves the file
    out of its source list. This was established at P29, using `$OPENCODE_MEMPRO_BIN` (`:15`) on a
    scratch stage per case:
    - with `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`,
      `OPENCODE_CONFIG_DIR`, `OPENCODE_CONFIG` (an overlay holding `{}`),
      `OPENCODE_DISABLE_PROJECT_CONFIG=1` and `OPENCODE_DISABLE_CLAUDE_CODE=1` set as
      `write_env_sh` (`:171`) sets them;
    - running `opencode service set disabled true` as `main` does;
    - then running `opencode debug config < /dev/null` from the stage's `project/`.

    The fixtures hold no keys.
    - Case `valid`, an empty `provider` block: exit 0, with three sources (the `opencode.jsonc`
      document, the config directory, the overlay document).
    - Case `bad`, the same file with an unclosed `/*`: exit 0, stderr empty, and two sources. The
      `opencode.jsonc` document is missing.
  - The header (`:8-10`) says "the one consumer of HOME pointed under the stage is `mempro serve`".
    `:351` runs `mempro init` under the stage's HOME too.
  - `write_tmux_up` (`:199-209`) writes `tmux has-session -t <name> … || tmux new-session -d -s <name> …`
    on the default socket. An existing server on that socket, started outside Terminal, is reused
    and lacks Terminal's Local Network permission. The P27 run worked around it with `tmux -L recall`.
  - The script ends with `main "$@"` (`:360`), so a test cannot source it.
  - `just py-test` runs `python3 -m unittest discover -s tools/test -p 'test_*.py'` (`justfile`,
    recipe `py-test`). No test covers this script, and no shell test runner exists. CONVENTIONS
    "Auxiliary scripts: Python, stdlib only" governs `tools/test` tests.
- **Scope** (`tools/test/stage-integration-test.sh`):
  - The `opencode.jsonc` rewrite writes its temp file under `umask 077`, in a subshell.
  - The first awk's output is captured with `$(…) || die …`, then read with `read … <<<`.
  - `preflight_opencode_config` also requires the staged
    `user-home/.config/opencode/opencode.jsonc` among the reported source paths. When it is
    missing, the function dies, naming the file and saying opencode did not load it (it may not
    parse). `main` runs `preflight_opencode_config` before `start_preflight_relay`, so a broken
    rewrite fails before the 90 s model-list wait.
  - The header names both consumers of the stage's HOME, `mempro init` and `mempro serve`.
  - `tmux-up.command` uses a socket named for the stage (`tmux -L <name>`) for both commands. The
    final `note` names the socket.
  - The last line becomes `[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"`, so `main` runs only
    when the script is executed, not when it is sourced.
- **TEST:**
  - New `tools/test/test_stage_integration.py` (stdlib `unittest`). Each case runs
    `bash -c '. "$1"; umask 022; declare_embedding_provider "$2"' bash <script> <fixture>`, with
    `MEMPRO_LIVE_EMBEDDING_PROVIDER` set. `<script>` is resolved from the test file's `__file__`,
    and `<fixture>` is a file under a temporary directory.
    - The provider is held in one `/* */` block, and the fixture's mode is `0600`. Expected: exit
      0; the file equals the fixture minus exactly the two delimiter lines; the mode is still
      `0600`. Fails on: today's rewrite (mode `0644`), and on any transform that drops other lines.
    - The provider is declared outside a comment. Expected: exit 0; the file is byte-identical.
      Fails on: a transform that rewrites a declared provider.
    - The provider is absent. Expected: non-zero exit, and stderr names the provider. Fails on: a
      transform that writes a file anyway.
    - Behavior: the function's own contract, in its comment (`:99-102`).
    - Tier: unit (a deterministic text transform).
    - Oracle: the fixture text, with the two delimiter lines removed by hand.
  - Nothing tests the tmux socket, the source-list check, the preflight order or the header. The
    first three need a live opencode or tmux server; the header is a comment.
- **Done-line:** `just py-test` passes.
- **Close:** one commit.
