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

An assistant without a past cannot be a partner. Memory must be continuous — and it must be owned
by something that does not forget.

Today's assistants live in sessions. Each conversation starts from zero, and long ones are compacted
until what mattered is gone. Whatever the model learned about the work, the person, or the last
project was never kept.

The aim is a durable assistant with one continuous career.

## Developer
<https://keyoxide.org/wkd/benn@bennherrera.dev>

## Requirements and Supported Platforms

- Go 1.27.3+ (`go.mod`) and [`just`](https://github.com/casey/just).
- macOS or Linux.
- opencode **v2.6.3**, the supported release ([`ARCHITECTURE.md`](ARCHITECTURE.md) "Pinned
  release"). Released v2.6.3 runs the whole demo with symbolic-only recall. Embedding recall needs
  opencode's `experimental.generate.embed` plugin route, which no release offers yet (opencode
  issue #62794). It runs only on a local v2.6.3 build that adds the route (the maintainer's build:
  branch `embed-v2.6.3`, commit `54e16fedfa`). That build reports a version other than v2.6.3, so
  the service logs a version warning under it.
- For embedding recall: an OpenAI-compatible embeddings endpoint, configured in opencode as a
  provider whose model has `type: "embedding"`.
- Development only: Python 3, standard library only. `just recall-madlibs` runs it, and every
  test and sim recipe depends on that recipe. Running mempro does not need Python.

## Quick Start Guide

The demo runs mempro's memory service beside opencode: the plugin composes each opencode request
from memory, and the service writes the memory.

Steps 2 to 4 write opencode's global configuration, `~/.config/mempro/` and `~/.mempro/`. To keep
the demo out of your own configuration, set the variables in "Containing the demo" in every shell
before running them.

1. Build:

   ```sh
   git clone <repo>
   cd mempro
   just build          # compiles every package and produces bin/mempro
   ```

2. Install the plugin and write opencode's settings:

   ```sh
   bin/mempro init
   ```

   This creates the memory store (`$MEMPRO_HOME`, default `~/.mempro/`), installs the plugin as
   `~/.config/mempro/opencode-plugin/index.ts`, and sets `compaction.auto` to `false` and adds the
   plugin's directory to `plugins` in opencode's global `opencode.json`. Other keys are kept. A global
   config that holds comments is left as it is and `init` fails, naming the two settings to add by
   hand. Re-running is safe.

3. For embedding recall, name the embedding model in `~/.config/mempro/config.toml`:

   ```toml
   [embedding]
   model = "reaper/Qwen3-Embedding-8B"   # "<opencode provider>/<model>"
   ```

   and give opencode that provider, with the model marked `type: "embedding"`, in its config (a
   project `opencode.json` works):

   ```json
   {
     "providers": {
       "reaper": {
         "name": "reaper",
         "package": "@opencode/ai/providers/openai-compatible",
         "settings": { "baseURL": "http://reaper.local:4000/v1", "apiKey": "dummy" },
         "models": {
           "Qwen3-Embedding-8B": {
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

5. Open opencode in a project directory, with released v2.6.3 for symbolic-only recall or the local
   build with the embed route for embedding recall. The plugin loads from opencode's global config.

### What to expect

- The memory event log, `$MEMPRO_HOME/logs/YYYY-MM-DD.log`, gains one
  `context.modified source=user.prompt` line per prompt you send ([`SPEC.md`](SPEC.md) §2.8).
- Recall runs on every request. At most 3 threads are active at once, so a thread comes back through
  recall only after work on at least 3 other topics. To see it, give the first task a distinctive
  identifier, move through three or more other topics, then return to the identifier. The log then
  holds `recall.accept thr=<id> ...` on that turn.
- With embedding recall working, the log holds no `recall.embed-error` line, and opencode's log
  holds the plugin's `mempro: setup` and `mempro: embedding` lines.
- Each recorded turn is a commit in the day's turn repository:
  `git --git-dir="$MEMPRO_HOME/.git-daily" log --oneline`
  ([`ARCHITECTURE.md`](ARCHITECTURE.md) "Store directory layout").

### What the demo does not do

- One session at a time, and no cross-session tools (ROADMAP B5).
- No subagents (B6).
- No thread closes, and no model-written summaries or judgments: text generation through the host
  is not built (B16).
- opencode's `/goal` requests are not composed (B18).
- Injections between turns are not carried (A6).
- Embedding recall does not run on released opencode (A12a).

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
export OPENCODE_CONFIG_DIR=$HOME/.config/opencode   # where init writes opencode's settings
export MEMPRO_HOME=$DEMO/home                       # the memory store
export MEMPRO_SERVICE_ADDR=127.0.0.1:47820          # service and plugin must agree
```

`mempro serve` reads `HOME` (for `config.toml`), `MEMPRO_HOME` and `MEMPRO_SERVICE_ADDR`.
`mempro init` reads `HOME`, `MEMPRO_HOME`, `OPENCODE_CONFIG_DIR` and `XDG_CONFIG_HOME`. The plugin
reads `MEMPRO_SERVICE_ADDR` from opencode's environment.

## Other Commands

`bin/mempro` also carries the store-maintenance commands (`index`, `verify`, `archive`,
`version`); the full command surface: [`SPEC.md`](SPEC.md) §4.1.

## How an opencode Session Relates to Memory

An opencode session is a window into one continuous memory, not a container for it. Contract and
open items: [`SPEC.md`](SPEC.md) §1.1.

## Where Settings Live

opencode's configuration, mempro's own settings and the store directory: [`SPEC.md`](SPEC.md) §8.1,
§8.2.2 and §2.1; [`ARCHITECTURE.md`](ARCHITECTURE.md) "One inspection location". The current
code does not match them yet (ROADMAP A12, A12a).

## Build Targets

```sh
just build                # compile every package, then bin/mempro (edit gate, step 1)
just test-run <pkg> [re]  # run only the touched test(s) (edit gate, step 2)
just test                 # checkpoint gate: fmt-check + go vet (all packages) + go test, cache-scoped; skips internal/scenarios/sim
just test-changed         # diagnostic: only the packages the working tree could affect
just test-nocache         # `test` with the test cache defeated
just test-race            # diagnostic: -race over the packages with concurrent code
just fmt                  # gofmt -w over cmd/ and internal/
just fmt-check            # fail on gofmt drift
just cover                # coverage report across all packages
just bench                # recall hot-path benchmarks (pkg and bench_re arguments)
just sim                  # acceptance simulation (see Sim Knobs)
just sim-fidelity         # mock sim compared against the committed baseline (see Gates)
just sim-baseline         # mock sim recorded as the committed baseline
just sim-completeness-rung  # live-embedder recall-completeness rung
just sim-tokenceiling-rung  # live-inference whole-request token-ceiling rung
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

`just` alone lists every recipe with its description.

**Gates** ([`CONVENTIONS.md`](CONVENTIONS.md) "Two gates"):

- **Edit gate:** `just build` plus `just test-run <pkg> <regexp>` for the touched tests.
- **Checkpoint gate:** `just test`: every package except `internal/scenarios/sim`, scoped by Go's
  test cache; `go vet` still covers the sim package. The simulation runs through the `sim*`
  recipes or `just test-run ./internal/scenarios/sim`. A plan that changes anything under
  `internal/` runs `just DURATION=1d sim-fidelity` once before its post-plan review (CONVENTIONS
  "Sim harness gates").
- **Diagnostic:** `just test-changed` runs only the packages the working tree could affect;
  `just LIST=1 test-changed` prints the selection without running it.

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
sim`). Both live toggles use the `reaper` endpoint from `internal/testsupport` (override with
`MEMPRO_REAPER_URL`) and need a reachable `reaper.local` endpoint; a missing or unreachable endpoint is a
hard failure, not a skip. On macOS, sim runs are wrapped in `caffeinate` and `taskpolicy` against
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

Memory is plain text in git under `~/.mempro/` (override with `$MEMPRO_HOME` or `--home`).
The tree: [`ARCHITECTURE.md`](ARCHITECTURE.md) "Store directory layout"; outcomes: [`SPEC.md`](SPEC.md) §2.

## Crash Recovery

Contract: [`SPEC.md`](SPEC.md) §4.5.8, and §1.6 for turns opencode itself interrupted. Mechanism:
[`ARCHITECTURE.md`](ARCHITECTURE.md) "Crash recovery and the turn and history repositories".

## Status

The plugin route is not built; sequencing is in [`ROADMAP.md`](ROADMAP.md) Part A. The memory
runtime beneath it (storage, turn chain, recall, closing, archival, crash recovery) exists and is
exercised in-process by the acceptance simulation ([`SPEC.md`](SPEC.md) §9.1). Open decisions are
listed in `ROADMAP.md` "Pending decisions"; known defects are `ROADMAP.md` items.

`mempro version` prints the version lines. What they are: [`SPEC.md`](SPEC.md) §9.1 "Version
lines" and [`CONVENTIONS.md`](CONVENTIONS.md) "Versioning and acceptance".

## Design Principles

[`ARCHITECTURE.md`](ARCHITECTURE.md) "Applying the thesis", "The model drafts, deterministic code
writes" and "Storage non-negotiables".

## Third Party Acknowledgements

| Package | Author / Org | License | Use |
|---|---|---|---|
| `github.com/BurntSushi/toml` | BurntSushi | MIT | `version.toml` parsing |
| `github.com/go-git/go-git/v5` | go-git contributors | Apache 2.0 | `internal/autogit` — automatic git operations on `~/.mempro/` |
| `github.com/go-git/go-billy/v5` | go-git contributors | Apache 2.0 | `internal/autogit`, `internal/store` — filesystem layer under go-git |
| `github.com/spf13/cobra` | Steve Francia | Apache 2.0 | CLI subcommand dispatch (`cmd/`) |
| `gopkg.in/yaml.v3` | Canonical Ltd. | MIT / Apache 2.0 | Thread frontmatter read/write |
