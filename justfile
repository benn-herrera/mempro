# Show this recipe list — bare `just` runs it (the first recipe in the file).
info:
    @just --list --unsorted

# Alias for `build`, kept for anyone reaching for the conventional name.
all: build

BINDIR := "bin"

# GOPKGS is the set of Go package roots. All packages live under cmd/,
# internal/ and opencode-plugin/; test/ holds no Go code of its own, but the
# gitignored sim run directories under test/rundata/ hold Go files that make a
# bare `./...` fail. Scoping to the real roots covers 100% of the code and
# never descends into test/. Use GOPKGS, not ./..., in every vet/test/cover
# recipe.
GOPKGS := "./cmd/... ./internal/... ./opencode-plugin"

# GOSRCDIRS scopes directory WALKS to the Go source roots, mirroring the
# GOPKGS rationale: gofmt (and git's untracked-file scan) walk directory
# trees, so pointing either at test/ would descend into the sim run
# directories under test/rundata/, which hold Go files of their own. cmd/,
# internal/ and opencode-plugin/ hold 100% of the Go code; test/ holds none.
# Used by fmt/fmt-check and by test-changed's untracked-file scan. The pinned
# toolchain in go.mod keeps gofmt output identical across machines/agents.
GOSRCDIRS := "cmd internal opencode-plugin"

# GOTESTCOUNT is the test-cache control knob for the routine runs (`test`,
# `test-changed`). EMPTY by default — Go's test cache
# stays ON, the cheapest form of "test what changed": the cache key covers
# the package's source and transitive dependencies by content, and the
# files and directories a test reads or stats by stat info (mtime, size),
# plus the env vars it calls os.Getenv on. `just test-cache-why <pkg>`
# names the input behind a miss.
# Override for one call with `just GOTESTCOUNT=--count=1 test` (or the same
# spelling as an env var — this variable is a plain `:=` default, not
# env-sourced). The
# forced-clean path is `just test-nocache`, not a manual override; it is not
# applied to test-race/test-run/sim*/integration-test/recall-corpus-test/
# cover, which keep --count=1 hard-coded because a cached result from those
# would be a footgun (endpoint reachability, scheduling nondeterminism, -v
# output someone needs to actually see).
GOTESTCOUNT := ""

# GOTESTTIMEOUT is the per-package ceiling for every recipe that can reach
# the sim package — `test-run` and `test-changed`; `test` and
# `test-nocache` exclude it. internal/scenarios/sim measured 1508.8s on a
# quiet machine; 60m leaves headroom for a contended box without turning a genuine
# hang into a 30-minute-later discovery. test-race deliberately does not use
# this (see its own comment). Override with `just GOTESTTIMEOUT=30m test`.
GOTESTTIMEOUT := "60m"

RECALL_MADLIBS_DATA := "internal/scenarios/testdata/recall_madlibs"

# build is the compile EDIT GATE and ALWAYS recompiles (just recipes have no
# up-to-date/stale-file check the way a Make file-target would, so there is
# no stale-binary footgun to guard against here — that guard was needed in
# Make, not here, and is not a regression to replicate).
#
# It compiles in TWO steps and both are load-bearing. `go build {{GOPKGS}}`
# type-checks EVERY package; building only ./cmd walks the import graph from
# main, so a package nothing imports yet is never compiled and an edit gate
# run against it passes vacuously. Multi-package `go build` discards its objects — it is
# exactly a compile check. It runs first so the broadest check fails
# fastest; the linked binary follows, nearly free off the build cache.
#
# Compile bin/mempro — the cheapest edit-gate check.
build:
    @mkdir -p {{ BINDIR }}
    go build {{ GOPKGS }}
    go build -o {{ BINDIR }}/mempro ./cmd

# Canonically format every Go source root in place.
fmt:
    gofmt -w {{ GOSRCDIRS }}

# Wired into `test` so drift fails `test` and `test-changed`; runs in
# milliseconds, so it fronts the slow `go test` run (fail fast).
#
# Read-only gate: fails if any file isn't canonically formatted.
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    drift="$(gofmt -l {{ GOSRCDIRS }})"
    if [[ -n "${drift}" ]]; then
      echo "gofmt drift — these files are not canonically formatted:"
      echo "${drift}" | sed 's/^/  /'
      echo "run 'just fmt' to fix."
      exit 1
    fi

[doc("update devpro coding harness plugin")]
agents:
  @command -v devpro > /dev/null || { echo 'devpro not installed. run `brew install benn-herrera/tap/devpro`' >&2; exit 1; }
  devpro install .

# NOT the tool for adding one dependency (see add-dependency) — this is
# deliberate whole-graph churn.
#
# Upgrade every dependency to its latest version (go get -u ./...).
update-dependencies:
    go mod tidy
    go get -u ./...
    go mod tidy

# Pin ONE vetted module into go.mod/go.sum:
#   just add-dependency example.com/mod/v2@v2.1.2
# update-dependencies is the wrong tool here — its `go get -u ./...` upgrades
# the whole graph, unrelated churn on a commit whose subject is one import.
# The vetting checklist in the devpro:go-coder definition (release date, importers,
# deprecation status, transitive dep count, license; CONVENTIONS "Dependencies"
# says where the record goes) is a PRECONDITION of running this,
# not something it can check. Run it once the module's first import is in the
# tree: its `go mod tidy` drops a module nothing imports yet.
#
# Pin ONE vetted module into go.mod/go.sum.
add-dependency mod:
    @[[ -n "{{ mod }}" ]] || { echo "usage: just add-dependency <module>@<version>"; exit 1; }
    go get {{ mod }}
    go mod tidy

# Pin ONE vetted tool as a go.mod `tool` directive, run with `go tool`:
#   just add-tool example.com/mod/cmd/tool@v1.2.3
# The same vetting precondition as add-dependency applies.
#
# Pin ONE vetted tool into go.mod/go.sum.
add-tool mod:
    @[[ -n "{{ mod }}" ]] || { echo "usage: just add-tool <package>@<version>"; exit 1; }
    go get -tool {{ mod }}
    go mod tidy

# Report unused code (staticcheck U1000) over GOPKGS.
deadcode:
    go tool staticcheck -checks U1000 {{ GOPKGS }}

# Prune and complete go.mod/go.sum to the current imports (go mod tidy).
tidy-dependencies:
    go mod tidy

# recall-madlibs regenerates the derived recall-fidelity query sets from the
# committed templates: hand-crafted C.2/C.3 templates -> queries.json
# (consumed by the default `just test`), and the Wikipedia-corpus templates
# -> corpus_queries.json (consumed only by the opt-in corpus tests). Both
# outputs are .gitignore'd; this is the only supported way to produce them.
# Python stdlib only — no venv, no deps.
#
# Regenerate derived recall-fidelity query fixtures from committed templates.
recall-madlibs:
    python3 tools/test/madlibs_generate.py
    python3 tools/test/madlibs_generate.py \
      --templates-dir {{ RECALL_MADLIBS_DATA }}/corpus_templates \
      --out {{ RECALL_MADLIBS_DATA }}/corpus_queries.json

# corpus_queries_m1..m4.json, each restricting columns to their first M
# cells (M=1 zero-drift canonical, M=4 full drift). .gitignore'd.
#
# Generate the synonym-depth-stratified query sets for the C.6 calibration sweep.
recall-corpus-sweep-data:
    #!/usr/bin/env bash
    set -euo pipefail
    for m in 1 2 3 4; do
      python3 tools/test/madlibs_generate.py \
        --templates-dir {{ RECALL_MADLIBS_DATA }}/corpus_templates \
        --synonym-depth "${m}" \
        --out {{ RECALL_MADLIBS_DATA }}/corpus_queries_m${m}.json
    done

# Writes the .gitignore'd embeddings.json the embedding-recall test
# consumes, via the `reaper` provider's /v1/embeddings endpoint.
#
# Embed the corpus texts and query strings. NETWORKED — needs `reaper` reachable.
recall-embed-data: recall-corpus-sweep-data
    python3 tools/test/embed_corpus.py

# The tests ALWAYS COMPILE (part of the normal `just test` compile);
# EXECUTION is opt-in via MEMPRO_CORPUS_TESTS (without it they skip, so
# they are not part of `just test`). Run -v to see the per-topic report and
# the synonym-depth x threshold calibration matrix.
#
# Wikipedia corpus recall-fidelity measurement + C.6 calibration sweep (opt-in).
recall-corpus-test: build recall-madlibs recall-corpus-sweep-data
    MEMPRO_CORPUS_TESTS=1 go test -run 'Corpus|Embed' ./internal/scenarios/... --count=1

# HEAVYWEIGHT, NETWORKED mining operation — NOT part of `just test` and not
# a pre-commit step. Fetches ~150 Wikipedia articles (minutes of wall-clock,
# polite rate limiting) and rewrites the committed corpus snapshot at
# internal/scenarios/testdata/corpus/corpus.json.
#
# Refresh/extend the recall-fidelity Wikipedia corpus; commit the result.
recall-corpus-fetch:
    python3 tools/test/wikipedia_corpus.py

# Runs the opt-in SLOW sim rungs gated by testsupport.RequireSlowSim
# (MEMPRO_SLOW_SIM_TESTS): the 14d arm of
# TestShadowLayerB_ReverseDivergence, plus the fixed-24h #98 embedding
# head-to-head machinery rungs. They ALWAYS COMPILE (`just test`'s go vet
# type-checks them) but their wall-clock would blow a per-package timeout
# budget, so EXECUTION is opted in here. -timeout 0 disables go test's
# default ceiling — a runaway here is the user's to Ctrl-C.
#
# Run the opt-in SLOW sim rungs (MEMPRO_SLOW_SIM_TESTS).
sim-shadow-slow-test: build recall-madlibs
    MEMPRO_SLOW_SIM_TESTS=1 go test ./internal/scenarios/sim/ \
      -run 'TestShadowLayerB_ReverseDivergence|TestSimEmbeddingHeadToHead_Machinery|TestSimNoEmbedder_HeadToHeadAbsent' \
      -count=1 -timeout 0 -v

# Shared body for `test` and `test-nocache` — ONE recipe, not a copy that
# can drift: count is the cache-control flag threaded through by each
# caller (empty = cached, --count=1 = forced clean).
_test-body count=GOTESTCOUNT: build fmt-check recall-madlibs
    go vet {{ GOPKGS }}
    go test $(go list {{ GOPKGS }} | grep -v -x 'mempro/internal/scenarios/sim') {{ count }} -timeout {{ GOTESTTIMEOUT }}

# fmt-check (drift fails) + go vet over {{GOPKGS}} + go test over every package
# in it except internal/scenarios/sim, whose runs are the sim* recipes.
# Go's test cache is ON by default (GOTESTCOUNT)
# — Go's test cache scopes the run, so unchanged packages return instantly.
# CHECKPOINT GATE: run once before a commit, not between edits.
#
# CHECKPOINT GATE: fmt-check + go vet + go test over every package but the sim (cached),
# then the plugin and Python suites.
test: _test-body plugin-test py-test

# Run when a cached PASS is itself under suspicion, or after a toolchain/dependency change.
#
# `test` with the test cache DEFEATED — the same packages, forced clean.
test-nocache: (_test-body "--count=1")

# Seconds, not minutes. RUN defaults to running everything in PKG.
#   just test-run ./internal/scenarios TestDayOffThroughHarness
#   just test-run ./internal/recall/scoring TestScanChunks
#
# EDIT GATE — run only the touched test(s) instead of the checkpoint gate.
test-run pkg run='.': build recall-madlibs
    go test {{ pkg }} -run '{{ run }}' -count=1 -timeout {{ GOTESTTIMEOUT }}

[doc("DIAGNOSTIC (not a gate): run one package with the test cache ON; on a miss, print the test inputs (env vars, files stat'ed/opened) whose hash changed since this recipe's last run of the same pkg/run. Full debug log: bin/test-cache-why/<pkg-run>/debug.log")]
test-cache-why pkg run='.': build recall-madlibs
  #!/usr/bin/env bash
  set -uo pipefail
  out="{{ BINDIR }}/test-cache-why/$(tr -c 'A-Za-z0-9.\n' _ <<< '{{ pkg }}-{{ run }}')"
  mkdir -p "${out}"
  GODEBUG=gocachetest=1,gocachehash=1 go test {{ pkg }} -run '{{ run }}' -timeout {{ GOTESTTIMEOUT }} 2>"${out}/debug.log"
  status=$?
  grep '^testcache:' "${out}/debug.log"
  # One file per input-list hash: the checks (on a miss) come first, the save last.
  awk -v d="${out}" '/^HASH\[testInputs\]$/ { f = d "/inputs." ++n }
    f && /^HASH\[testInputs\]: "/ { print > f }
    /^HASH\[testInputs\]: [0-9a-f]+$/ { close(f); f = "" }' "${out}/debug.log"
  if grep -q 'test output not found' "${out}/debug.log" && [[ -f "${out}/saved" ]]; then
    echo "test-cache-why: inputs changed since the last saved run (< saved, > now):"
    diff "${out}/saved" "${out}/inputs.1" | grep '^[<>]' | sort | uniq -c
  fi
  last="$(command ls "${out}" | grep '^inputs\.' | sort -t. -k2 -n | tail -1)"
  if grep -q 'save test ID' "${out}/debug.log" && [[ -n "${last}" ]]; then
    command mv "${out}/${last}" "${out}/saved"
  fi
  command rm -f "${out}"/inputs.*
  exit "${status}"

# RACEPKGS: packages that earn a place under the race detector — one
# launches a goroutine in non-test code, or its own tests run >=2 goroutines
# against shared state. -race instruments every package linked into a test
# binary, so a single-goroutine package buys nothing.
#   internal/recall/measure  single indexer goroutine, atomic.Pointer
#                             snapshot swap, job channel
#   internal/model            SSE stream reader closeOnce/closeMu; mock mu
#   internal/eventlog         package-level writeMu serializing appends
#   internal/metrics          Run.mu behind the metric series
#   internal/log               global atomic.Pointer logger + sync.Once +
#                             emit mutex, written from every goroutine above
#   internal/scenarios        the memtel heap-watchdog goroutine — EXACT,
#                             not /..., see the sim exclusion below
#   internal/memservice       prepareRecall goroutine; per-request handlers
# EXCLUDED so nobody "fixes" this later by broadening it:
#   internal/scenarios/sim is ~1605s unraced; -race costs 2-10x, putting
#     this in the hours for concurrency already covered above through a
#     slower harness.
#   internal/memops/sqliteadapter has a mutex over its open transaction; it
#     IS instrumented, as a linked dependency of internal/memservice and
#     internal/scenarios under their concurrent tests.
#   internal/turn, internal/index,
#   internal/crashpoint:
#     checked and rejected — no non-test goroutine, no concurrent test.
RACEPKGS := "./internal/recall/measure/... ./internal/model/... \
             ./internal/eventlog/... ./internal/metrics/... ./internal/log/... \
             ./internal/scenarios ./internal/memservice"

# LIST is test-changed's print-only escape hatch (see its comment below).
LIST := env_var_or_default("LIST", "")

# DIAGNOSTIC, not a gate — run deliberately when you touch concurrent code
# (new goroutine, shared field, lock, channel, ticker). -count=1 defeats the
# test cache (a cached PASS proves nothing about a run that never
# happened). -timeout 30m is a LITERAL, not GOTESTTIMEOUT: RACEPKGS
# excludes the sim by construction, so the whole run is ~70s and 30m is
# already 25x that — inheriting the 60m sim-package raise would buy no
# margin this recipe lacks.
#
# DIAGNOSTIC (not a gate): -race over RACEPKGS, ~70s.
test-race: build recall-madlibs
    go test -race {{ RACEPKGS }} -count=1 -timeout 30m

# DIAGNOSTIC (not a gate): the gate steps of `test` (build, fmt-check,
# recall-madlibs, go vet, go test) over only the packages the working tree
# could have affected, so a leaf-package change doesn't drag the 1625s sim
# package along. For fast iteration; a green test-changed does NOT satisfy
# the checkpoint gate (`test`).
#
# Selection: (1) changed paths = `git diff --name-only HEAD` (staged +
# unstaged + deletions) plus untracked files under GOSRCDIRS; (2) path ->
# owning package by walking up until a directory with *.go is found (so a
# testdata edit resolves to its package, matching how go's test cache
# hashes testdata); (3) reverse-dependency closure via `go list -test`
# (this is what catches a dependent reached only through _test.go imports);
# (4) `go vet` then `go test` over the selection, cached like `test`.
#
# Deliberate handling of the awkward inputs:
#   - clean tree -> selects nothing, says so, exits 0 after fmt-check (not an
#     error, not "run everything").
#   - go.mod/go.sum changed -> selects EVERY package (a dependency-version
#     change can reach anything).
#   - package directory whose changed files are all _test.go (added,
#     modified or deleted) -> selects only that package, no closure:
#     _test.go files compile into no other package. Any other changed
#     file there (non-test .go, testdata, embedded files) keeps the closure.
#   - changed path outside the GOSRCDIRS roots -> selects nothing, but is
#     LISTED (.md as ignored, anything else as not a selector: justfile,
#     tools/test/*, .gitignore). Untracked files outside
#     the GOSRCDIRS roots are not scanned.
# `just LIST=1 test-changed` prints the selected set without running it.
#
# DIAGNOSTIC (not a gate): gate steps over only the packages the working tree could affect.
test-changed: build fmt-check recall-madlibs
    #!/usr/bin/env bash
    set -uo pipefail
    changed="$( { git diff --name-only HEAD; \
                  git ls-files --others --exclude-standard -- {{ GOSRCDIRS }}; } \
                | sort -u )"
    forcefull=""; dirs=""; tdirs=""; outside=""
    for f in ${changed}; do
      case "${f}" in
        go.mod|go.sum) forcefull=1 ;;
        cmd/*|internal/*|opencode-plugin/*)
          d="${f}"
          while [[ -n "${d}" ]] && ! ls "${d}"/*.go >/dev/null 2>&1; do
            case "${d}" in */*) d="${d%/*}" ;; *) d="" ;; esac
          done
          [[ -n "${d}" ]] || continue
          # test-only only when the _test.go file sits directly in the package dir
          if [[ "${f}" == *_test.go && "${f%/*}" == "${d}" ]]; then
            tdirs="${tdirs} ./${d}"
          else
            dirs="${dirs} ./${d}"
          fi
          ;;
        *.md) outside="${outside}"$'\n'"  ${f} (ignored)" ;;
        *) outside="${outside}"$'\n'"  ${f} (not a selector)" ;;
      esac
    done
    # a directory with any non-test change keeps the closure
    tonly=""
    for t in ${tdirs}; do
      case " ${dirs} " in *" ${t} "*) ;; *) tonly="${tonly} ${t}" ;; esac
    done
    if [[ -n "${outside}" ]]; then
      echo "test-changed: changed paths outside {{ GOSRCDIRS }}:${outside}"
    fi
    if [[ -n "${forcefull}" ]]; then
      echo "test-changed: go.mod/go.sum changed — selecting every package."
      sel="$(go list {{ GOPKGS }} | sort -u)"
    else
      sel=""
      if [[ -n "${dirs}" ]]; then
        sel="$(go list -test -f '{{ "{{" }}.ImportPath{{ "}}" }}{{ "{{" }}range .Deps{{ "}}" }} {{ "{{" }}.{{ "}}" }}{{ "{{" }}end{{ "}}" }}' {{ GOPKGS }} \
               | awk -v ch="$(go list -e ${dirs} | sort -u | tr '\n' ' ')" \
                     -v all="$(go list {{ GOPKGS }} | tr '\n' ' ')" '
                   BEGIN { n=split(ch, A, " "); for (i=1;i<=n;i++) if (A[i]!="") CH[A[i]]=1;
                           m=split(all, B, " "); for (i=1;i<=m;i++) if (B[i]!="") ALL[B[i]]=1; }
                   { base=$1; sub(/\.test$/, "", base); sub(/_test$/, "", base);
                     hit=(base in CH);
                     for (i=2;i<=NF;i++) if ($i in CH) hit=1;
                     if (hit && (base in ALL)) SEL[base]=1; }
                   END { for (k in SEL) print k }')"
      fi
      if [[ -n "${tonly}" ]]; then
        sel="$( { printf '%s\n' "${sel}"; go list -e ${tonly}; } | sed '/^$/d' | sort -u)"
      fi
    fi
    if [[ -z "${sel}" ]]; then
      echo "test-changed: no changed Go packages — nothing to run."
      exit 0
    fi
    echo "test-changed: selected $(echo ${sel} | wc -w | tr -d ' ') package(s):"
    for p in ${sel}; do echo "  ${p}"; done
    if [[ -n "{{ LIST }}" ]]; then echo "test-changed: LIST=1 — not running."; exit 0; fi
    go vet ${sel} || exit 1
    go test ${sel} {{ GOTESTCOUNT }} -timeout {{ GOTESTTIMEOUT }}

# Run benchmarks only (no unit tests); pkg/bench_re select the target.
bench pkg bench_re='.': build
    go test {{ quote(pkg) }} -run '^$' -bench {{ quote(bench_re) }} -benchmem --count=1

# PROFILE_DIR receives every *-profile recipe's output. The test binary is
# written beside the profile (-o) so go test leaves no <pkg>.test in the
# repo root.
PROFILE_DIR := env_var_or_default("PROFILE_DIR", BINDIR + "/profiles")

# CPU-profile benchmarks into PROFILE_DIR/<name>.cpu.pprof.
bench-profile pkg bench_re name='bench' benchtime='1s': build
    @mkdir -p {{ PROFILE_DIR }}
    go test {{ quote(pkg) }} -run '^$' -bench {{ quote(bench_re) }} -benchmem --count=1 -benchtime {{ benchtime }} \
      -o {{ PROFILE_DIR }}/{{ name }}.test -cpuprofile {{ PROFILE_DIR }}/{{ name }}.cpu.pprof

# Arguments pass through to `go tool pprof` unchanged (quoting preserved).
#
# Report on a CPU profile.
[positional-arguments]
pprof +args:
    go tool pprof "$@"

# -coverpkg instruments every package for every test binary, so the number
# reflects how much of the codebase the WHOLE suite exercises, not just each
# package's own tests. The final `total:` line is the headline; `go tool
# cover -html=cover.out` for a line-by-line view. cover.out is .gitignore'd.
# Env-gated tests (MEMPRO_LIVE_TESTS, MEMPRO_CORPUS_TESTS,
# MEMPRO_SLOW_SIM_TESTS) skip unless set in the caller's environment, and
# the sim runs at its default duration, so those paths are not counted.
#
# Aggregate test coverage report across all packages.
cover: build recall-madlibs
    go test -coverpkg={{ GOPKGS }} -coverprofile=cover.out {{ GOPKGS }} --count=1
    @go tool cover -func=cover.out | tail -1

SIM_WRAP := if os() == "macos" { "caffeinate -i taskpolicy -t 0 -l 0" } else { "" }

# The live endpoint's settings, each overridable from the environment. There
# is no default chat model: a live test that needs one fails naming
# MEMPRO_LIVE_CHAT_MODEL until it is set. LIVE_ENV is the environment
# prefix every live-test command line carries.
#
# A provider's API key is the file ~/.api_keys/<provider>.key, read when the
# command runs, so the echoed line shows the file, not the key. Each read is a
# standalone assignment, which takes cat's exit status: a missing file stops
# the line, cat naming the file, before its command runs. A key read goes
# first on a line: an assignment after LIVE_ENV's would leave those unexported.
LIVE_URL := env("MEMPRO_LIVE_URL", "http://reaper.local:4000/v1")
LIVE_PROVIDER := env("MEMPRO_LIVE_PROVIDER", "reaper")
LIVE_EMBEDDING_MODEL := env("MEMPRO_LIVE_EMBEDDING_MODEL", "Qwen3-VL-Embedding-8B")
LIVE_CHAT_MODEL := env("MEMPRO_LIVE_CHAT_MODEL", "")
# The staged session embeds on its own provider, so query embeds do not queue
# behind chat generation; only stage-integration-test passes these.
LIVE_EMBEDDING_PROVIDER := env("MEMPRO_LIVE_EMBEDDING_PROVIDER", "imp")
LIVE_EMBEDDING_URL := env("MEMPRO_LIVE_EMBEDDING_URL", "http://imp.local:4000/v1")
API_KEY_DIR := '"${HOME}/.api_keys/"'
LIVE_EMBEDDING_KEY_READ := 'MEMPRO_LIVE_EMBEDDING_API_KEY="$(cat ' + API_KEY_DIR + quote(LIVE_EMBEDDING_PROVIDER + ".key") + ')"' \
    + ' && export MEMPRO_LIVE_EMBEDDING_API_KEY &&'
LIVE_ENV := 'MEMPRO_LIVE_API_KEY="$(cat ' + API_KEY_DIR + quote(LIVE_PROVIDER + ".key") + ')"' \
    + ' && export MEMPRO_LIVE_API_KEY &&' \
    + ' MEMPRO_LIVE_URL=' + quote(LIVE_URL) \
    + ' MEMPRO_LIVE_PROVIDER=' + quote(LIVE_PROVIDER) \
    + ' MEMPRO_LIVE_EMBEDDING_MODEL=' + quote(LIVE_EMBEDDING_MODEL) \
    + ' MEMPRO_LIVE_CHAT_MODEL=' + quote(LIVE_CHAT_MODEL)
DURATION := env_var_or_default("DURATION", "1w")
LIVE_EMBEDDING := env_var_or_default("LIVE_EMBEDDING", "false")
LIVE_INFERENCE := env_var_or_default("LIVE_INFERENCE", "false")
SIM_BASELINE := justfile_directory() + "/internal/scenarios/testdata/baselines/sim-" + DURATION + ".json"

# The simulation rung walk — TestSim at -sim.duration. By DEFAULT (both live
# toggles false) this is the MOCK, deterministic acceptance gate: symbolic-
# only recall + scripted mock responses, all hard gates active. `just sim`
# walks the rungs
# (1d|1w, <N>d like 30d, or a Go duration like 168h). -timeout 0 disables
# go test's 10-minute default for these long, deliberate, watched runs.
#
# LIVE_EMBEDDING / LIVE_INFERENCE (default false) opt the two live elements
# in independently — there is no separate sim-live recipe (#98):
#   just sim                                          # mock gate (default)
#   just LIVE_EMBEDDING=true sim                      # embedding-in-loop
#   just LIVE_INFERENCE=true DURATION=1d sim          # inference-in-loop
#   just LIVE_EMBEDDING=true LIVE_INFERENCE=true DURATION=1d sim
# (env-var form works too: `DURATION=1d just sim`.) A live run uses the
# endpoint LIVE_ENV names and FAILS (not skips) if it is unreachable. Embedding-in-loop keeps the
# recall oracle valid; inference-in-loop is a SHORT behavior-validation mode
# (oracle gates relaxed) REFUSED past a 1-sim-day cap — pass DURATION=1d
# alongside it. SIM_WRAP wraps Darwin runs with caffeinate + taskpolicy
# against idle-sleep/QoS demotion; empty on other platforms.
#
# Acceptance simulation rung walk (mock by default; see Sim Knobs above).
sim: build recall-madlibs
    {{ if LIVE_EMBEDDING == "true" { LIVE_ENV } else if LIVE_INFERENCE == "true" { LIVE_ENV } else { "" } }} {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run TestSim -count=1 -v -timeout 0 \
      -sim.duration={{ DURATION }} -sim.live-embedding={{ LIVE_EMBEDDING }} -sim.live-inference={{ LIVE_INFERENCE }}

# Shared body for sim-baseline and sim-fidelity: one test line, so the two cannot drift.
_sim-baseline-run mode: build recall-madlibs
    {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run '^TestSim$' -count=1 -v -timeout 0 \
      -sim.duration={{ DURATION }} -sim.live-embedding=false -sim.live-inference=false \
      -sim.baseline-{{ mode }}={{ quote(SIM_BASELINE) }}

# Runs TestSim alone, live toggles off, and writes its metrics blob to
# SIM_BASELINE (internal/scenarios/testdata/baselines/sim-<DURATION>.json).
# Overrides go before the recipe name:
#   just DURATION=1d sim-baseline
#
# Record the mock-sim metrics blob as the committed baseline for DURATION.
sim-baseline: (_sim-baseline-run "write")

# Fails on any metric that differs from the recorded baseline, compared as
# checkMetricsBaseline in internal/scenarios/sim/sim_test.go compares them.
# Overrides go before the recipe name:
#   just DURATION=1d sim-fidelity
#
# Re-run the mock sim and compare it against the committed baseline for DURATION.
sim-fidelity: (_sim-baseline-run "check")

# A CPU profile covers the whole run. To see one late span alone, profile
# two durations and diff them: the mock run is deterministic per seed, so
# the shorter run is a prefix of the longer one.
#   just DURATION=8d sim-profile && just DURATION=9d sim-profile
#   just pprof -top -diff_base=bin/profiles/sim-8d.cpu.pprof bin/profiles/sim-9d.cpu.pprof
#
# Runs TestSim alone (`sim`'s -run TestSim also matches the TestSim_* tests).
#
# CPU-profile the mock simulation (`sim` at DURATION, live toggles off).
sim-profile: build recall-madlibs
    @mkdir -p {{ PROFILE_DIR }}
    {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run '^TestSim$' -count=1 -v -timeout 0 \
      -sim.duration={{ DURATION }} -sim.live-embedding=false -sim.live-inference=false \
      -o {{ PROFILE_DIR }}/sim-{{ DURATION }}.test -cpuprofile {{ PROFILE_DIR }}/sim-{{ DURATION }}.cpu.pprof

B1X4_COMPLETENESS_DURATION := env_var_or_default("B1X4_COMPLETENESS_DURATION", "4d")

# B1 rung: the §3.4 completeness FLOOR. Live embedder + MOCK inference over
# several sim-days so the main thread scrolls a probe target into the
# flush-lag dead zone, where only the bounded lexical floor (#123) can hit.
# Asserts every dead-zone probe surfaced, plus non-vacuity (at least one
# observed). Not part of `just test`; reads the same live-endpoint config as
# `sim`. Override span with DURATION (e.g. DURATION=7d).
#
# B1: §3.4 recall-completeness floor rung (live embedder + mock inference).
sim-completeness-rung: build recall-madlibs
    {{ LIVE_ENV }} {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run TestSim -count=1 -v -timeout 0 \
      -sim.duration={{ B1X4_COMPLETENESS_DURATION }} -sim.live-embedding=true -sim.live-inference=false

# X4/X4-PROD rung: the whole-request token CEILING. Live inference at the
# 24h short cap, large-input workload injection ON. Asserts the fully
# assembled request's usage.prompt_tokens stays within the configured
# ceiling and reports max + P99. MEASURES the X4-PROD violation; the
# production bound is separate (#127) work. Not part of `just test`.
#
# X4/X4-PROD: whole-request token-ceiling rung (live inference, 1 sim-day cap).
sim-tokenceiling-rung: build recall-madlibs
    {{ LIVE_ENV }} {{ SIM_WRAP }} go test ./internal/scenarios/sim/ -run TestSim -count=1 -v -timeout 0 \
      -sim.duration=1d -sim.live-embedding=false -sim.live-inference=true

# Live-inference tests requiring the endpoint LIVE_ENV names reachable.
# ALWAYS COMPILE (part of the normal `just test` compile); EXECUTION opts in
# via MEMPRO_LIVE_TESTS — without it they skip, so bare `just test` compiles
# and hits no endpoint. Under the opt-in an unset setting or an
# unreachable/misconfigured endpoint is a FAILURE, not a skip.
#
# Live-endpoint tests (opt-in via MEMPRO_LIVE_TESTS).
integration-test: build recall-madlibs
    {{ LIVE_ENV }} MEMPRO_LIVE_TESTS=1 go test {{ GOPKGS }} --count=1 -timeout {{ GOTESTTIMEOUT }}

# Drives the memory service through the plugin's calls with scripted model
# replies until a thread leaves the active set, then shows a prompt only it
# answers recalls it into the composed request and engages it again. The
# live embedder at the endpoint LIVE_ENV names answers the host's embedding
# requests; the test fails, saying so, when it is unreachable.
#
# Live: a thread outside the active set is found again by recall.
recall-returns-evicted-thread: build
    {{ LIVE_ENV }} MEMPRO_LIVE_TESTS=1 go test ./internal/memservice -run '^TestRecallReturnsEvictedThread_Live$' -count=1 -v -timeout {{ GOTESTTIMEOUT }}

# Live-session stages sit beside the repository, never inside it, so no instruction or
# opencode configuration file of the repository's lies above a stage. Built from
# parent_directory, not "..": the preflight compares opencode's reported paths to it as text.
STAGE_ROOT := parent_directory(justfile_directory()) / "mempro-test"

# Wipes and restages STAGE_ROOT/NAME/; fails, not skips, when the chat endpoint LIVE_ENV
# names or the embedding endpoint LIVE_EMBEDDING_URL is unreachable, or the staged opencode
# loads config from outside the stage.
# Not part of `just test`.
[doc("Stage a contained opencode + mempro environment under ../mempro-test/NAME/ for a tmux-driven live session")]
stage-integration-test NAME: build
    {{ LIVE_EMBEDDING_KEY_READ }} {{ LIVE_ENV }} \
      MEMPRO_STAGE_ROOT={{ quote(STAGE_ROOT) }} \
      MEMPRO_LIVE_EMBEDDING_PROVIDER={{ quote(LIVE_EMBEDDING_PROVIDER) }} \
      MEMPRO_LIVE_EMBEDDING_URL={{ quote(LIVE_EMBEDDING_URL) }} \
      tools/test/stage-integration-test.sh {{ quote(NAME) }}

# Opened through Terminal so the tmux server carries Terminal's Local Network permission.
# Afterwards closes only the window tmux-up.command ran in, found by the tty it recorded,
# and quits Terminal only when this recipe launched it.
[doc("Start stage NAME's tmux server from Terminal and wait for its session; leaves no Terminal window behind")]
stage-tmux-up NAME:
    #!/usr/bin/env bash
    set -euo pipefail
    stage={{ quote(STAGE_ROOT / NAME) }}
    name={{ quote(NAME) }}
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

# Pane processes are tmux's children, not this recipe's, so they are collected by pid (each
# pane's process and its descendants) before the server goes, then checked for exit by pid.
[doc("End stage NAME's tmux server and every process its panes started; fail listing any still alive after 10s")]
stage-tmux-down NAME:
    #!/usr/bin/env bash
    set -euo pipefail
    name={{ quote(NAME) }}
    if ! panes="$(tmux -L "${name}" list-panes -a -F '#{pane_pid}' 2>&1 < /dev/null)"; then
      if [[ "${panes}" == *"no server running"* || "${panes}" == *"error connecting to"* ]]; then
        printf 'stage-tmux-down: no tmux server on socket %s\n' "${name}" >&2
        exit 0
      fi
      printf 'stage-tmux-down: %s\n' "${panes}" >&2
      exit 1
    fi
    pids=()
    # Unquoted on purpose: split the newline-separated pid list; pids are digits, so no globbing.
    queue=(${panes})
    while (( ${#queue[@]} > 0 )); do
      pid="${queue[0]}"
      queue=("${queue[@]:1}")
      pids+=("${pid}")
      if children="$(pgrep -P "${pid}")"; then
        queue+=(${children})
      else
        status=$?
        # pgrep exits 1 when nothing matches; anything above is its own failure.
        (( status == 1 )) || exit "${status}"
      fi
    done
    tmux -L "${name}" kill-server < /dev/null
    for _ in $(seq 20); do
      alive=()
      for pid in "${pids[@]}"; do
        if kill -0 "${pid}" 2>/dev/null; then alive+=("${pid}"); fi
      done
      if (( ${#alive[@]} == 0 )); then exit 0; fi
      sleep 0.5
    done
    printf 'stage-tmux-down: still alive 10s after killing tmux server %s: %s\n' "${name}" "${alive[*]}" >&2
    exit 1

# The session-* recipes read a stage while a live session runs against it; each takes the
# stage NAME and passes the rest through (`just session-turn NAME --help`). The ledger
# protocol and the files read are in the docstring of tools/test/staged_session.py.
STAGED_SESSION := "MEMPRO_STAGE_ROOT=" + quote(STAGE_ROOT) + " PYTHONPATH=. python3 tools/test/staged_session.py"
RECALL_SESSION := "MEMPRO_STAGE_ROOT=" + quote(STAGE_ROOT) + " PYTHONPATH=. python3 tools/test/recall_session.py"

# Print the current baselines: log lines, model.response count, highest capture.
[positional-arguments]
session-mark NAME:
    @{{ STAGED_SESSION }} mark "$@"

# Append a ledger entry for a prompt about to be sent: ID [--text TEXT].
[positional-arguments]
session-ledger-add NAME *ARGS:
    @{{ STAGED_SESSION }} ledger-add "$@"

# Print the log's model.response count.
[positional-arguments]
session-turn-count NAME:
    @{{ STAGED_SESSION }} turn-count "$@"

# Wait for the newest ledger entry's turn to close and record its active set; exit 1 on timeout.
[positional-arguments]
session-wait-turn NAME *ARGS:
    @{{ STAGED_SESSION }} wait-turn "$@"

# Wait for service run N's bootstrap, plugin-connected and embed-ready lines (--run N).
[positional-arguments]
session-wait-ready NAME *ARGS:
    @{{ STAGED_SESSION }} wait-ready "$@"

# Wait for a recall.indexed line for THREAD after the newest turn's close; exit 1 on an index error.
[positional-arguments]
session-wait-embedded NAME *ARGS:
    @{{ STAGED_SESSION }} wait-embedded "$@"

# Print one turn's readout as JSON (--entry K; default the newest).
[positional-arguments]
session-turn NAME *ARGS:
    @{{ STAGED_SESSION }} turn "$@"

# CARRIES(turn, text): --text TEXT [--regex] [--entry K].
[positional-arguments]
session-carries NAME *ARGS:
    @{{ STAGED_SESSION }} carries "$@"

# HISTORY(turn): the history slot of the turn's first composed request (--entry K).
[positional-arguments]
session-history NAME *ARGS:
    @{{ STAGED_SESSION }} history "$@"

# Write recall.query-embed latency, classed by whether a chat exchange was in flight, to evidence/.
[positional-arguments]
session-query-embed-latency NAME:
    @{{ STAGED_SESSION }} query-embed-latency "$@"

# Print a recall-session prompt's exact text (tools/test/recall-session.md).
[positional-arguments]
session-recall-prompt ID:
    @{{ RECALL_SESSION }} prompt "$@"

# Record the ledger entry for a recall-session prompt about to be sent; print the text to send.
[positional-arguments]
session-recall-begin-turn NAME ID:
    @{{ RECALL_SESSION }} begin-turn "$@"

# The tui window is checked before the ledger entry is recorded, so a missing window
# leaves no entry for a prompt never sent. The text goes literally; Enter is a separate key.
[doc("Record a recall-session prompt's ledger entry and send its exact text, then Enter, to stage NAME's tui window")]
session-recall-send NAME ID:
    #!/usr/bin/env bash
    set -euo pipefail
    name={{ quote(NAME) }}
    # Exact-match target: display-message would fall back to the current pane, list-panes fails.
    tui="=${name}:=tui"
    tmux -L "${name}" list-panes -t "${tui}" < /dev/null > /dev/null
    text="$({{ RECALL_SESSION }} begin-turn "${name}" {{ quote(ID) }})"
    tmux -L "${name}" send-keys -t "${tui}" -l -- "${text}"
    tmux -L "${name}" send-keys -t "${tui}" Enter

# Whether a problem's files moved from project/<dir> to retired/<slug>/; exit 1 if not.
[positional-arguments]
session-recall-retire-check NAME PROBLEM:
    @{{ RECALL_SESSION }} retire-check "$@"

# Grade a recall session: write NAME's report.md and evidence/; exit 0 on PASS, 1 on FAIL.
[positional-arguments]
session-grade-recall NAME:
    @{{ RECALL_SESSION }} grade "$@"

# The Python tests for the scripts under tools/test/ (stdlib unittest).
py-test python="python3":
    {{ python }} -c 'import sys; sys.exit(0 if sys.version_info >= (3, 12) else "py-test needs Python 3.12 or newer, found " + sys.version.split()[0])'
    PYTHONPATH=. {{ python }} -m unittest discover -s tools/test -p 'test_*.py'

# Lint the shell scripts under tools/test/ with shellcheck.
lint-shell:
    shellcheck tools/test/*.sh

# Remove the compiled binary.
clean:
    rm -f {{ BINDIR }}/mempro


# The roadmap's shape: every item is a ### ticket under a ## category, so the board and
# check-roadmap read one item where a human does. Override to check an older copy:
# just ROADMAP_FILE=.devpro-temp/roadmap-before.md roadmap-check
ROADMAP_FILE := "ROADMAP.md"

INSTALLED_DEVPRO_SH := ".claude/skills/devpro/tools/devpro.sh"

# Check ROADMAP.md's shape: no bold or bullet item outside a ticket, no checked-off item.
roadmap-check:
    {{ quote(justfile_directory() / INSTALLED_DEVPRO_SH) }} check-roadmap '{{ ROADMAP_FILE }}'
    awk '/^[[:space:]]*(```|~~~)/ { f = !f } \
         !f && /^##?[^#]/ { t = 0 } \
         !f && /^###[^#]/ { t = 1 } \
         /^[[:space:]]*- \[[xX]\]/ { printf "roadmap-check: %s:%d: finished item still present: %s\n", FILENAME, FNR, $0 ; bad = 1 ; next } \
         !f && (/^[[:space:]]*([-*+] |[0-9]+[.)] )/ || /^[[:space:]]*\*\*/) { \
           if (!t) { printf "roadmap-check: %s:%d: item outside a ticket: %s\n", FILENAME, FNR, $0 ; bad = 1 } \
           next } \
         END { exit bad }' '{{ ROADMAP_FILE }}'

# Check that every relative link in PROJECT_DOCS/ and README.md resolves.
docs-check-links:
    {{ quote(justfile_directory() / INSTALLED_DEVPRO_SH) }} check-links PROJECT_DOCS
    {{ quote(justfile_directory() / INSTALLED_DEVPRO_SH) }} check-links README.md

# PLUGIN_TOOLS holds the plugin tests' one package, effect, pinned to the
# version the opencode release the host side follows supplies: test tooling, not a plugin dependency. It lives under
# bin/ because opencode-plugin/ ships index.ts alone.
PLUGIN_TOOLS := justfile_directory() / BINDIR / "plugin-tools"

# Rewrites the manifest and tsconfig each run; bun install is a no-op in
# milliseconds once node_modules matches the manifest. index.ts sits under no
# node_modules, so the tsconfig's paths resolve its `effect` import; the
# target is a file because bun's paths resolver does not read a package
# directory's exports.
#
# Run the plugin's bun tests over opencode-plugin/.
plugin-test:
    #!/usr/bin/env bash
    set -euo pipefail
    command mkdir -p {{ quote(PLUGIN_TOOLS) }}
    cat > {{ quote(PLUGIN_TOOLS / "package.json") }} <<'EOF'
    { "private": true, "dependencies": { "effect": "4.1.0" } }
    EOF
    cat > {{ quote(PLUGIN_TOOLS / "tsconfig.json") }} <<'EOF'
    { "compilerOptions": { "paths": { "effect": ["{{ PLUGIN_TOOLS }}/node_modules/effect/dist/index"] } } }
    EOF
    bun install --cwd {{ quote(PLUGIN_TOOLS) }} --silent < /dev/null
    bun test --tsconfig-override={{ quote(PLUGIN_TOOLS / "tsconfig.json") }} {{ quote(justfile_directory() / "opencode-plugin") }}

import? '.claude/skills/devpro/tools/runner-snippets/devpro.just'
