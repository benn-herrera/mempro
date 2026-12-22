# README – mempro

> **Work in progress.** mempro runs under opencode as a demo, not a finished product: one session
> at a time, with the gaps listed under "What the demo does not do". Progress:
> [`ROADMAP.md`](ROADMAP.md).

mempro is a memory system for a coding agent, designed to run under unmodified
[opencode](https://opencode.ai) as a server plugin plus a Go memory service. It owns what enters
every model request, so the agent keeps one continuous career across sessions and projects.
What it is built from and what is new: [`THESIS.md`](THESIS.md); operating model:
[`SPEC.md`](SPEC.md) §1.

## Why

Standard rolling window context management with intermittent compaction can be charitably
described as peristalsis and accurately described as the output of that process.

An assistant without a past cannot be a partner. Memory must be continuous — and it must be owned
by something that does not forget.

Today's assistants live in sessions. Each conversation starts from zero, and long ones are compacted
until what mattered is gone. Whatever the model learned about the work, the person, or the last
project was never kept.

The aim is a durable assistant with one continuous career.

## Developer
Author identity proof (Keyoxide): <https://keyoxide.org/wkd/benn@bennherrera.dev>

## Requirements and Supported Platforms

- Go 1.27.3+ (`go.mod`) and [`just`](https://github.com/casey/just).
- macOS or Linux.
- opencode v2.6.6, the release the host side follows ([`ARCHITECTURE.md`](ARCHITECTURE.md)
  "Tense"). The service accepts any version: it logs the one the plugin reports
  (`session.plugin-connected host_version=...`) and does not compare it.
  That release runs the whole demo with symbolic-only recall. Embedding recall needs opencode's
  `experimental.generate.embed` plugin route, which no release offers yet (opencode issue #62794).
  It runs only on a local build of that release that adds the route (the maintainer's build: branch
  `embed-v2.6.6`, commit `32a35377da`).
- For embedding recall: an OpenAI-compatible embeddings endpoint, configured in opencode as a
  provider whose model has `type: "embedding"`.
- Development only: Python 3.12 or newer, standard library only. `just recall-madlibs` runs it,
  and most test and sim recipes depend on that recipe (`just py-test` refuses an older Python).
  Running mempro does not need Python.
- Development only, by recipe: `bun` for `just plugin-test` (so `just test`); `shellcheck` for
  `just lint-shell`. A live-session stage (`just stage-integration-test`, then `just stage-tmux-up`
  and the `session-*` recipes) runs on macOS only and needs, among others, `git`, `curl`, GNU
  `timeout`, `python3`, `tmux`, the embed-route opencode build at `OPENCODE_MEMPRO_BIN`, and
  reachable chat and embedding endpoints; staging or `stage-tmux-up` stops when one is missing. The
  full list: [`tools/test/recall-session.md`](tools/test/recall-session.md) "Prerequisites".

## Quick Start Guide

The demo runs mempro's memory service beside opencode: the plugin composes each opencode request
from memory, and the service writes the memory.

Steps 2 to 4 write the plugin into opencode's global configuration directory, `~/.config/mempro/`
and `~/.mempro/`. To keep the demo out of your own configuration, set the variables below in every
shell before running steps 2 to 4. Run step 1 (`just build`) before setting them: with `HOME` and
`XDG_CACHE_HOME` redirected, Go looks for its module and build caches under the contained `HOME`
(its defaults derive from `HOME`; the `justfile` does not override them), so the build starts from
a cold cache and downloads every module again, which fails offline.

### Containing the demo

`init`, `serve` and opencode read these variables. Set all of them and every write lands under
`$DEMO`, any directory you choose:

```sh
export DEMO=$PWD/demo
export HOME=$DEMO/userhome                          # mempro: ~/.config/mempro/*; opencode: ~/.claude, ~/.agents
export XDG_CONFIG_HOME=$HOME/.config                # opencode's global config root
export XDG_DATA_HOME=$HOME/.local/share
export XDG_STATE_HOME=$HOME/.local/state
export XDG_CACHE_HOME=$HOME/.cache
export OPENCODE_CONFIG_DIR=$HOME/.config/opencode   # where init installs the plugin
export MEMPRO_HOME=$DEMO/home                       # the memory store
export MEMPRO_SERVICE_ADDR=127.0.0.1:47820          # service and plugin must agree
```

The contained `HOME` hides your usual opencode providers and credentials: configure the providers
the demo needs again, as in step 3.

`mempro serve` reads `HOME` (for `config.toml`), `MEMPRO_HOME` and `MEMPRO_SERVICE_ADDR`.
`mempro init` reads `HOME`, `MEMPRO_HOME`, `OPENCODE_CONFIG_DIR` and `XDG_CONFIG_HOME`. The plugin
reads `MEMPRO_SERVICE_ADDR` from opencode's environment.

### Steps

1. Build:

   ```sh
   git clone <repo>
   cd mempro
   just build          # compiles every package and produces bin/mempro
   ```

2. Install the plugin:

   ```sh
   bin/mempro init
   ```

   This creates the memory store (`$MEMPRO_HOME`, default `~/.mempro/`) and installs the plugin as
   `plugins/mempro/index.ts` under opencode's global config directory (`$OPENCODE_CONFIG_DIR`,
   else `$XDG_CONFIG_HOME/opencode`, else `~/.config/opencode`). opencode loads it from there;
   `init` writes nothing into opencode's configuration, so opencode's own settings, compaction
   included, stay yours; compaction changes nothing a composed request carries
   ([`SPEC.md`](SPEC.md) §1.1). Re-running is safe. Run `init` before `serve`: `serve` opens the
   store `init` creates.

   opencode's background server outlives its TUI. After `init`, or after any provider-config
   change, run `opencode service stop` so the next opencode start reads the new settings. Other
   cases that call for it: [Troubleshooting](#troubleshooting).

   **Upgrading from an earlier install.** An earlier `init` wrote a `plugins` entry for
   `~/.config/mempro/opencode-plugin` and `compaction.auto: false` into opencode's global
   `opencode.json`. The current `init` leaves both in place. Remove the `plugins` entry and delete
   the `~/.config/mempro/opencode-plugin/` directory, then run `opencode service stop`. Left in
   place, the old entry shows in opencode as `1 plugin failed` (`/plugins` lists
   `x mempro failed, local`) while the new plugin still works. `compaction.auto: false` is your
   setting: nothing in mempro depends on it, so keep or remove it as you like.

3. Configure the chat model, and for embedding recall the embedding model. Put the provider in
   opencode's config (a project `opencode.json` works). A model on a local endpoint needs its
   `limit` and `capabilities` set here: opencode does not take a local endpoint's capabilities from
   its `/v1/models` listing, and otherwise caps the model at 200000 context, 32000 output and
   text-only input. mempro's token ceiling reads `limit.context`, so an unset limit budgets against
   the cap, not the model's window. List `"image"` in `capabilities.input` where the model takes
   images. A chat provider that serves long thinking turns also needs `"timeout": false` and
   `"chunkTimeout": 120000` under its `settings`:

   ```json
   {
     "providers": {
       "local": {
         "name": "local",
         "package": "@opencode/ai/providers/openai-compatible",
         "settings": {
           "baseURL": "http://<host>:<port>/v1",
           "apiKey": "<api-key>",
           "timeout": false,
           "chunkTimeout": 120000
         },
         "models": {
           "<chat-model>": {
             "limit": { "context": 262144, "output": 16384 },
             "capabilities": { "input": ["text", "image"] }
           }
         }
       }
     },
     "model": "local/<chat-model>"
   }
   ```

   The rest of this step is optional: it configures embedding recall, which runs only on the
   local build with the embed route (see Requirements). Skip it for symbolic-only recall. Name the
   embedding model in `~/.config/mempro/config.toml`:

   ```toml
   [embedding]
   model = "embed/<embedding-model>"   # "<opencode provider>/<model>"
   ```

   and give opencode that provider, with the model marked `type: "embedding"`, in its config:

   ```json
   {
     "providers": {
       "embed": {
         "name": "embed",
         "package": "@opencode/ai/providers/openai-compatible",
         "settings": { "baseURL": "http://<host>:<port>/v1", "apiKey": "<api-key>" },
         "models": {
           "<embedding-model>": {
             "type": "embedding",
             "package": "@opencode/ai/providers/openai-compatible/embeddings"
           }
         }
       }
     }
   }
   ```

   Without `[embedding]`, or when opencode does not serve the model as an embedding model, recall
   runs symbolic-only ([`SPEC.md`](SPEC.md) §8.2.2).

4. Start the memory service in its own terminal, **before** opencode:

   ```sh
   bin/mempro serve
   ```

   It listens on `127.0.0.1:47820` and runs in the foreground until Ctrl-C. Expect
   `mempro serve: listening on 127.0.0.1:47820`. `MEMPRO_SERVICE_ADDR` overrides the address; a
   non-loopback address is refused.

5. Open opencode in a project directory outside the mempro checkout: opencode also loads the
   plugins under the checkout's own `.opencode`. Use the released opencode for symbolic-only recall
   or the local build with the embed route for embedding recall. The plugin loads from opencode's
   global config directory.

   Before the first prompt, check that the plugin loaded and reached the service: the memory event
   log, `$MEMPRO_HOME/logs/YYYY-MM-DD.log`, holds a `session.plugin-connected` line. If it is
   absent, see [Troubleshooting](#troubleshooting).

### What to expect

- The memory event log gains one `context.modified source=user.prompt` line per prompt you send
  ([`SPEC.md`](SPEC.md) §2.8).
- Recall runs at every composition and promises nothing per prompt. When it brings a thread back,
  the log holds `recall.accept thr=<id> ...` on that turn. A run with no `recall.accept` line is
  not a setup fault; recall may simply not have found a match.
- Every eighth closed turn the plugin makes a checkpoint compaction in opencode, stored with the
  placeholder summary `mempro checkpoint compaction`. These are expected.
- To test memory, use a fresh, empty project directory outside the mempro checkout, and ask for
  what only earlier turns hold: an answer that is on disk proves nothing about memory.
- With embedding recall working, the log holds no `recall.embed-error` line, and opencode's log
  holds the plugin's `mempro: embedding` line with `status: "ready"` (`no-route` means the opencode
  build lacks the embed route; `unknown-model` means opencode does not list the model as an embedding
  model) and its `mempro: setup` line. opencode's log is in `$XDG_DATA_HOME/opencode/log/`, by
  default `~/.local/share/opencode/log/` (`opencode.log`); `opencode debug paths` prints the
  location.
- `bin/mempro thread show <thr_id>` prints a thread's registry record, and `bin/mempro store days`
  and `bin/mempro store dump` read the store's history ([Other Commands](#other-commands)).

### What the demo does not do

Each limit is tracked in [`ROADMAP.md`](ROADMAP.md).

- One session at a time, and no cross-session tools.
- No subagents.
- No thread closes, and no model-written summaries or judgments: text generation through the host
  is not built, so thread summaries are placeholders.
- opencode's `/goal` requests are not composed.
- Injections between turns are not carried.
- Embedding recall does not run on released opencode.
- A failed or aborted turn loses its prompt.
- A service restart loses the in-run history and the turn counter; only the working set reloads
  ([`ARCHITECTURE.md`](ARCHITECTURE.md) "Start order and resume").
- The topic tag shows in opencode's output.
- A dormant thread returning through recall has not been seen firing; the symbolic score is the
  suspected cause, and the one return seen came from the model recognizing a display line.
- Released opencode with symbolic-only recall is expected to run the demo; that run has not been
  observed.

## Troubleshooting

`opencode service stop` is the remedy for several symptoms below: opencode's background server
outlives its TUI and keeps what it read or was granted when it started. Run it after any
provider-config edit and after re-running `mempro init`.

| Symptom | Cause | Remedy |
|---|---|---|
| No `session.plugin-connected` line in `$MEMPRO_HOME/logs/` after opencode starts | A background server started before `init` or the config change is still running; or `serve` was not started first; or `MEMPRO_SERVICE_ADDR` differs between `serve` and opencode's environment | `opencode service stop`; start `bin/mempro serve`, then opencode, with the same `MEMPRO_SERVICE_ADDR` |
| `1 plugin failed` in opencode's footer | An earlier install's `plugins` entry is still in opencode's `opencode.json` | See "Upgrading from an earlier install" in Quick Start step 2 |
| A compaction at every step; opencode's database grows quickly | A large `compaction.buffer` (a run with 240000 on a 262144-token window did) makes opencode compact at every step. Each compaction carries the placeholder summary and changes nothing a composed request carries ([`SPEC.md`](SPEC.md) §1.1), so this is harmless to memory | Expected under a large buffer; to stop it, lower `compaction.buffer` toward its default. The database growth is tracked in [`ROADMAP.md`](ROADMAP.md) "opencode database cleanup" |
| macOS: a model endpoint on your local network is unreachable from opencode, though it works from your terminal | macOS Local Network permission belongs to the app the process was launched under; opencode's background server (and a long-running `opencode serve --service`) keeps the permissions it started with | Grant Local Network access to the terminal app, `opencode service stop`, start opencode again from that terminal |

## Other Commands

`bin/mempro` also carries the store-maintenance commands (`index`, `verify`, `archive`,
`version`); the full command surface: [`SPEC.md`](SPEC.md) §4.1.

`bin/mempro store days` lists the sealed days of permanent history, oldest first, one JSONL line
per day (index, UTC date, life events); a store with no sealed day prints nothing.
`bin/mempro store dump [--day YYYY-MM-DD]` prints the store's authoritative records, one JSONL line
per record naming its kind and key (the kinds: [`SPEC.md`](SPEC.md) §4.1); with `--day`, the records as they stood after that UTC day's
seal. A day that is not sealed exits 2. Both are reads, safe while `serve` runs.

`bin/mempro thread show <thr_id>` prints the thread's registry record as one JSONL line. For an
unknown id it exits 2 and names the id:

```console
$ bin/mempro thread show thr_nope; echo $?
[ERROR] no thread thr_nope
2
```

It only reads: it changes nothing and runs no startup recovery, so it is safe while `serve` runs.

## How an opencode Session Relates to Memory

An opencode session is a window into one continuous memory, not a container for it. The
cross-session tools are withheld from the model; the plugin's `mempro: setup` line in opencode's
log shows `withheldRemaining: "none"` once all of them are. Contract and open items:
[`SPEC.md`](SPEC.md) §1.1.

## Where Settings Live

| Where | Holds | Written by |
|---|---|---|
| `$MEMPRO_HOME` (default `~/.mempro/`) | the memory store; no settings file | `mempro init` creates it; the service writes it |
| `plugins/mempro/index.ts` under opencode's global config directory | the plugin | `mempro init` |
| `~/.config/mempro/config.toml` | mempro's own settings, such as `[embedding]` | you; `init` does not write it yet |
| opencode config (global or a project's `opencode.json`) | providers, models, `limit` and `capabilities` | you |

Contract: [`SPEC.md`](SPEC.md) §8.1, §8.2.2 and §2.1; [`ARCHITECTURE.md`](ARCHITECTURE.md) "One
inspection location". The current code does not match it yet; [`ROADMAP.md`](ROADMAP.md) tracks the gap.

## For Contributors

The demo path ends above. Build Targets and its subsections serve people changing mempro.

## Build Targets

```sh
just build                # compile every package, then bin/mempro (edit gate, step 1)
just test-run <pkg> [re]  # run only the touched test(s) (edit gate, step 2)
just test                 # checkpoint gate: fmt-check + go vet (all packages) + go test, cache-scoped; skips internal/scenarios/sim; then the plugin and Python suites
just test-changed         # diagnostic: only the packages the working tree could affect
just test-nocache         # `test` with the test cache defeated
just test-race            # diagnostic: -race over the packages with concurrent code
just plugin-test          # the plugin's bun tests over opencode-plugin/
just deadcode             # report unused code (staticcheck U1000)
just docs-check-links     # every relative link in PROJECT_DOCS/ and README.md resolves
just roadmap-check        # ROADMAP.md's ticket layout
just devpro-check-plan    # the active plan's status form
just devpro-check-design  # the active design's final form
just devpro-check-roadmap # ROADMAP.md's ticket layout, as the devpro board reads it
just fmt                  # gofmt -w over cmd/ and internal/
just fmt-check            # fail on gofmt drift
just cover                # coverage report across all packages
just bench <pkg> [bench_re]  # benchmarks of the named package, optionally filtered by regexp
just sim                  # acceptance simulation (see Sim Knobs)
just sim-fidelity         # mock sim compared against the committed baseline (see Gates)
just sim-baseline         # mock sim recorded as the committed baseline
just sim-completeness-rung  # live-embedder recall-completeness rung
just sim-tokenceiling-rung  # live-inference whole-request token-ceiling rung
just stage-integration-test NAME  # stage a contained opencode + mempro under ../mempro-test/NAME/ (see below)
just sim-shadow-slow-test # opt-in slow sim rungs
just integration-test     # live reaper endpoint tests (opt-in)
just recall-madlibs       # regenerate derived query fixtures from committed templates
just recall-corpus-sweep-data  # synonym-depth query sets for the calibration sweep
just recall-embed-data    # embed the corpus (networked; needs reaper)
just recall-corpus-test   # Wikipedia corpus recall-fidelity measurement (opt-in)
just recall-corpus-fetch  # refresh the committed Wikipedia corpus (networked, slow)
just add-dependency <mod>@<ver>  # pin one vetted module
just update-dependencies  # upgrade the whole module graph
just agents               # install the agent set
just clean                # remove bin/mempro
```

The table is not exhaustive: `just` alone lists every recipe with its description.

**Gates** ([`CONVENTIONS.md`](CONVENTIONS.md) "Two gates"):

- **Edit gate:** `just build` plus `just test-run <pkg> <regexp>` for the touched tests.
- **Checkpoint gate:** `just test`: every Go package except `internal/scenarios/sim`, scoped by Go's
  test cache; `go vet` still covers the sim package. It then runs the plugin and Python suites. The simulation runs through the `sim*`
  recipes or `just test-run ./internal/scenarios/sim`. A plan other than a probe plan that changes
  anything under `internal/` runs `just DURATION=1d sim-fidelity` once before its post-plan review
  ([`CONVENTIONS.md`](CONVENTIONS.md) "Sim harness gates").
- **Diagnostic:** `just test-changed` runs only the packages the working tree could affect;
  `just LIST=1 test-changed` prints the selection without running it.

`just stage-integration-test NAME` wipes and restages `../mempro-test/NAME/`, a directory beside the
repository that the recipe creates and git does not track (`MEMPRO_STAGE_ROOT` overrides the
location), for a live, tmux-driven opencode session; `just stage-tmux-down NAME` ends its tmux
server and every process its panes started. Its variables, key files and tmux socket:
[`tools/test/recall-session.md`](tools/test/recall-session.md).

### Sim Knobs

`just sim` runs `TestSim` in `internal/scenarios/sim/`. By default it is the mock, deterministic
acceptance simulation: scripted mock responses and symbolic-only recall (nil embedder).

```sh
just sim                                          # mock gate, default span (1w)
just DURATION=1d sim                              # named span
just DURATION=30d sim                             # bare-day form
just DURATION=168h sim                            # Go duration form
just LIVE_EMBEDDING=true sim                      # real embedder (reaper required)
just LIVE_INFERENCE=true DURATION=1d sim          # real inference, capped at 1 sim-day
just LIVE_EMBEDDING=true LIVE_INFERENCE=true DURATION=1d sim
just sim-completeness-rung                        # live embedder, several sim-days
just sim-tokenceiling-rung                        # live inference, 1 sim-day
```

| Knob | Values | Effect |
|---|---|---|
| `DURATION` | `1d`, `1w`, `<N>d`, Go duration (`168h`) | simulated span; default `1w` |
| `LIVE_EMBEDDING` | `true` / `false` (default `false`) | use the real embedder |
| `LIVE_INFERENCE` | `true` / `false` (default `false`) | use real inference; refused past 1 sim-day |
| `B1X4_COMPLETENESS_DURATION` | same forms as `DURATION`; default `4d` | span of `sim-completeness-rung` |

Knobs are `just` variables (`just DURATION=1d sim`; overrides go before the recipe name) or environment variables (`DURATION=1d just
sim`). Both live toggles use the endpoint the justfile's `LIVE_*` settings name (`MEMPRO_LIVE_URL`) and
need it reachable; a missing or unreachable endpoint is a hard failure, not a skip. The embedding
model is the justfile's `LIVE_EMBEDDING_MODEL` (override with `MEMPRO_LIVE_EMBEDDING_MODEL`); live
inference needs `MEMPRO_LIVE_CHAT_MODEL`, which has no default. On macOS, sim runs are wrapped in `caffeinate` and `taskpolicy` against
idle sleep and background-QoS demotion.

The mock runs (`just sim` and the other mock `sim*` recipes) run without the embedder, so
embedding recall and its completeness floor do not execute there ([`SPEC.md`](SPEC.md) §3.4). `sim-completeness-rung` covers
that case, and `sim-tokenceiling-rung` measures the whole-request token ceiling. `just test` runs
none of them.

### Live and slow test opt-ins

Slow and live tests always compile, so a refactor that breaks them fails `just test`. They gate
execution at runtime through environment variables; `//go:build` tags are not used, because tagged
tests drop out of the normal compile and rot silently.

| Opt-in | Set by | Effect |
|---|---|---|
| `MEMPRO_LIVE_TESTS=1` | `just integration-test` | live reaper endpoint tests; unreachable = failure |
| `MEMPRO_CORPUS_TESTS=1` | `just recall-corpus-test` | slow Wikipedia corpus measurement |
| `MEMPRO_SLOW_SIM_TESTS=1` | `just sim-shadow-slow-test` | slow sim rungs |
| `-sim.live-embedding` / `-sim.live-inference` | `just LIVE_*=true sim` | live sim elements |

## Module Map

See [`ARCHITECTURE.md`](ARCHITECTURE.md) "Module map".

## Storage Layout

The memory store is one SQLite database file, `mempro.db`, under `~/.mempro/`. Override the
directory with `$MEMPRO_HOME`, set for `init`, `serve` and the plugin's service alike so all use
one store; `--home` is a per-invocation testing override, not a setting to rely on.
The tree: [`ARCHITECTURE.md`](ARCHITECTURE.md) "Store directory layout"; outcomes: [`SPEC.md`](SPEC.md) §2.

## Crash Recovery

Contract: [`SPEC.md`](SPEC.md) §4.5.8, and §1.6 for turns opencode itself interrupted. Mechanism:
[`ARCHITECTURE.md`](ARCHITECTURE.md) "SQLite backend".

## Status

The plugin route runs as the demo described above; the work remaining on it is in
[`ROADMAP.md`](ROADMAP.md). The memory
runtime beneath it (storage, turn chain, recall, closing, archival, crash recovery) is exercised
in-process by the acceptance simulation ([`SPEC.md`](SPEC.md) §9.1). Open decisions are
listed in `ROADMAP.md` "Pending decisions"; known defects are `ROADMAP.md` items.

`mempro version` prints the version lines. What they are: [`SPEC.md`](SPEC.md) §9.1 "Version
lines" and [`CONVENTIONS.md`](CONVENTIONS.md) "Versioning and acceptance".

## Design Principles

[`ARCHITECTURE.md`](ARCHITECTURE.md) "Applying the thesis", "The model drafts, deterministic code
writes" and "Storage non-negotiables".

## Third Party Acknowledgments

| Package | Author / Org | License | Use |
|---|---|---|---|
| `github.com/BurntSushi/toml` | BurntSushi | MIT | reads `~/.config/mempro/config.toml` |
| `modernc.org/sqlite` | The Sqlite Authors (modernc.org) | BSD-3-Clause | the memory store's SQLite backend |
| `github.com/spf13/cobra` | Steve Francia | Apache 2.0 | the `mempro` subcommand tree |
| `honnef.co/go/tools` (staticcheck) | Dominik Honnef | MIT | development only: `just deadcode` |
| `effect` | Effectful Technologies | MIT | imported by the plugin; `just plugin-test` installs it for the plugin's tests |
