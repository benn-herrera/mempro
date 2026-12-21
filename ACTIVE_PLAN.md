# Plan: CONVENTIONS states only the project's own rules, and the rules a machine can check are checked

Plan base: commit `a4aaea0`. Every line number below is at `a4aaea0`; where an earlier package of
this plan edits the same file, find the passage by its quoted text.

## Kickoff decisions

- **Lifetimes.** Every package is persistent: project documents, ROADMAP and test code.
  No package changes the memory service's behaviour, so the plan has no post-plan review and no
  burndown section, and the semver PATCH does not move
  ([Versioning and acceptance](PROJECT_DOCS/CONVENTIONS/repo-state/versioning-and-acceptance.md)).
- **Sim fidelity run.** P3 changes files under `internal/`, so the plan runs
  `just DURATION=1d sim-fidelity` once, in its last package (P6).
- **Language choices are ARCHITECTURE's.** Which language a component is written in is
  implementation structure, so P4 moves the three CONVENTIONS "Language constraints" leaves into
  one ARCHITECTURE leaf and removes the CONVENTIONS folder.
- **Landing.** P6 deletes `ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md` and removes the ROADMAP
  ticket "Review of CONVENTIONS": this plan accomplishes it.

## Every package

- **Verification.** Match verification to the edit: the default is reading the file. Run a test
  only where the edit's correctness is genuinely in doubt, and run the smallest test that could
  fail (`just test-run <pkg> <regexp>`). The done-line battery runs once, at the package's end.
  Known costs:
  - `just test` (the checkpoint gate): about 74 s, partly cached. Go packages run serially.
  - `just DURATION=1d sim-fidelity`: about 22 s.
  - `just docs-check-links`, `just roadmap-check` and a `just test-run` of one test: seconds each.
- Use the runner targets; never invoke the Go toolchain directly.
- No package edits `ACTIVE_PLAN.md` or `ACTIVE_PLAN_STATUS.md`.
- A package that writes text given below writes it exactly as given, apart from where a line
  wraps. A test that fails on behaviour its package does not say it changes is reported as a
  finding, never edited to pass.
- Shell utilities run through `command` (`command rm`, `command ls`, `command mkdir`). Scratch goes
  in `.devpro-temp/`. No git command that rewrites the working tree (`stash`, `checkout`, `clean`,
  working-tree `restore` or `reset`). Files are created or changed with the edit and write tools;
  `git mv` and `git rm` are allowed for moving and deleting a file.
- Never read `~/.api_keys/*`. Ignore `.opencode/`.
- **Commits.** A dispatched agent does not commit and does not edit the status table. Its report
  lists every path it changed, created, moved or removed, and the output of its done-line run and
  of each check below. After acceptance the session sets the row, stages the package's paths and
  the status document, and makes the package's one closing commit; with concurrent packages it
  commits only that package's paths (`git commit -- <paths>`). The commit has a body and ends with
  the attribution paragraph the development skill's *Commits and pull requests* gives.

## Sequence

Concurrency cap: 4.

1. P3 and P4 concurrently, at any point (their files are disjoint).
2. P6 after P3 and P4 have landed (P4 and P6 both edit `ROADMAP.md`).

## P3 A test enforces the clock rule; tests poll through `internal/clock`

- **Lifetime:** persistent (test code, a CONVENTIONS leaf, and a doc comment in
  `internal/clock/clock.go`). **Rating:** expert (the source check's implementation). **Agent:** `devpro:go-coder`.
- **Facts:**
  - Direct clock reads outside `internal/clock`:
    `git grep -n -E 'time\.(Now|Since|Until)\(' -- '*.go' ':!internal/clock'` → 12 lines, all
    in tests: `internal/recall/measure/intra_recall_test.go:23`, `:24`;
    `internal/recall/measure/veccache_test.go:56`, `:57`, `:236`, `:237`;
    `internal/recall/measure/watermark_tie_internal_test.go:77`, `:79`;
    `internal/turn/embed_recall_test.go:116`, `:117`, `:172`, `:173`. Each is a real-time poll
    deadline (`deadline := time.Now().Add(…)`, then `time.Now().Before(deadline)` or
    `time.Now().After(deadline)`); `deadline` is used nowhere else in those files:
    `git grep -n -w deadline -- internal/recall/measure/intra_recall_test.go internal/recall/measure/veccache_test.go internal/recall/measure/watermark_tie_internal_test.go internal/turn/embed_recall_test.go`
    → 15 lines: the 12 above, plus the word in a comment and two `t.Fatalf` messages
    (`intra_recall_test.go:15`, `:38`, `veccache_test.go:63`).
  - A comment that names `time.Now` and is not a read:
    `internal/turn/turn_test.go:1123` "The eventlog uses its own clock (real time.Now at write)".
  - The clock API: `internal/clock/clock.go:75` `func Profiling() ProfilingTime`, `:82`
    `func Since(t ProfilingTime) time.Duration`. `internal/clock` holds only `clock.go`
    (`command ls internal/clock`); it imports only `time` (`:20`).
  - No aliased import of `time`: `git grep -n -E '^\s+[A-Za-z_.]+ "time"$' -- '*.go'` → no output.
  - Go code lives under `cmd/`, `internal/` and `opencode-plugin/` (`justfile:16` `GOPKGS`).
- **Scope:**
  - New `internal/clock/reads_test.go`, package `clock_test`: the test the entry below designs.
  - The 12 reads:
    - In `intra_recall_test.go`, `veccache_test.go` (`:56`, `:236`) and `embed_recall_test.go`
      (`:116`, `:172`), `deadline := time.Now().Add(5 * time.Second)` becomes
      `start := clock.Profiling()`, and the `for time.Now().Before(deadline)` line after it becomes
      `for clock.Since(start) < 5*time.Second`.
    - In `watermark_tie_internal_test.go`, `:77` `deadline := time.Now().Add(10 * time.Second)`
      becomes `start := clock.Profiling()`; the loop condition at `:78`
      (`for s.pendingFlushDepth("thr_1") != 0`) is unchanged; `:79` `time.Now().After(deadline)`
      becomes `clock.Since(start) > 10*time.Second`.
    - Add the `mempro/internal/clock` import to each of the four files that lacks it. Of the four,
      only `veccache_test.go` imports it:
      `command grep -l 'mempro/internal/clock' internal/recall/measure/intra_recall_test.go internal/recall/measure/veccache_test.go internal/recall/measure/watermark_tie_internal_test.go internal/turn/embed_recall_test.go`
      → `internal/recall/measure/veccache_test.go`.
  - `internal/clock/clock.go:15-17`, the package doc's invariant: "(time.Now, time.Since)" becomes
    "(time.Now, time.Since, time.Until)", and "are forbidden outside this package." becomes "are
    forbidden outside this package, tests included; reads_test.go enforces it."
  - `PROJECT_DOCS/CONVENTIONS/house-rules-for-agents/all-clock-reads-use-internal-clock.md`, whole
    text:

    ```
    ### All clock reads use `internal/clock`

    Direct reads of the `time` package clock (`time.Now`, `time.Since`, `time.Until`) are forbidden
    outside `internal/clock`, tests included; `just test` fails on one. Use `clock.Timeline()` for
    simulated-world timestamps and `clock.Profiling()` / `clock.Since()` for real-time and latency
    measurement.
    ```
- **Tests** (test entry):
  - New, `TestNoDirectClockReads` in `internal/clock/reads_test.go`. Behaviour: CONVENTIONS "All
    clock reads use `internal/clock`" — no Go file outside `internal/clock`, tests included, reads
    the `time` package clock directly. Tier: unit (a source check; the rule has no runtime
    surface). Oracle: the Go parser's syntax tree of each file (`go/parser`, `go/ast`): a read is a
    selector `<name>.Now`, `<name>.Since` or `<name>.Until`, called or taken as a value, where
    `<name>` is the file's local name for import path `"time"` (`time` unless the import renames
    it); a dot import of `"time"` is itself reported. Comments are not code and are never reported.
    Setup: real files, nothing faked. It walks `../../cmd`, `../../internal` and
    `../../opencode-plugin` (a test runs in its package directory), reads every `*.go` file, and
    skips `internal/clock` itself, every `testdata` directory and every directory whose name
    starts with `.` or `_`. It reports every read as `<path from the repository root>:<line>:
    <name>.<Func>` through `t.Errorf`, then fails. About 255 files, under a second.
  - It fails on: the 12 reads at `a4aaea0`; a check that scans only non-test files (all 12 are in
    `_test.go` files); a check that matches text instead of syntax, which fails on the
    `turn_test.go:1123` comment; a read through a renamed import (`t "time"`, then `t.Now()`); a
    method value (`now := time.Now`).
  - **Failure observed before the change completes:** with the test written and the 12 reads not
    yet changed, `just test-run ./internal/clock TestNoDirectClockReads` fails and names exactly
    the 12 reads the first fact lists. Report the output.
  - The four changed test files keep their behaviour; no existing test is expected to break, and
    the done-line run confirms it.
- **Done-line:** `just test` passes, and the first fact's search prints nothing.

## P4 CONVENTIONS keeps only the project's own rules; language choices move to ARCHITECTURE

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** `devpro:prompt-engineer`.
- **Facts:**
  - The passages this package removes or replaces:
    `git grep -n -F -e 'reference search:' -e 'edit gate:' -e 'Permanently out' -e 'rigin: commit' -e '_venv' -e 'dispatchability review' -e "plan's closing package" -e 'Tests land with the feature' -e 'Bake metrics' -e 'derived files' -e 'JSONL schemas' -e 'Unused SPEC section numbers' -e 'Do not report the departure' -e 'An acceptance claim states' -e 'stating the fact and where' -e 'Stdlib-first' -e 'It takes no package dependency' -e 'The cache keys what tests' -e 'ROADMAP.md is updated when' -e 'active plan:' -e 'Does it have a measurement story' -e 'Fail safe, not fail hot' -e 'no `match`' -e 'Application code talks to' -e 'Read THESIS and' -- PROJECT_DOCS/CONVENTIONS`
    → 26 lines at `a4aaea0`, across `before-a-change.md`, `build-test/docs-stay-current.md`,
    `build-test/two-gates-do-not-conflate-them.md`, `document-conventions.md`,
    `house-rules-for-agents/dependencies.md`, `house-rules-for-agents/opencode-clone-referent-only.md`,
    the three `language-constraints/` leaves, `plan-execute-process/index.md`,
    `probe-work.md`, `sim-harness-gates.md`, and the two `repo-state/` leaves.
  - Every link to the `language-constraints/` folder:
    `git grep -n 'language-constraints' -- PROJECT_DOCS` → 4 lines: `CONVENTIONS/entry-point.md:17`,
    `:18`, `:19`, `:20` (its Contents entries). `language-constraints/index.md` links the three
    leaves by filename (`:5-7`) and goes with the folder. Outside `PROJECT_DOCS`, only
    `ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md` (`:143`, `:318`, `:326`) names it; P6 deletes
    that file. No document cites the leaves by title:
    `git grep -n -i -e 'Auxiliary scripts' -e 'Memory service: Go' -e 'TypeScript usage' -e 'Language constraints' -- ':!ACTIVE_PLAN.md' ':!PROJECT_DOCS/CONVENTIONS'`
    → `ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md:316` only, in the file P6 deletes.
  - Where the languages are stated in ARCHITECTURE today, in passing only:
    `plugin-route/tense.md:16` "TypeScript, loaded by opencode in its own Bun process", `:19`
    "imports only what the host supplies, so all memory logic is in Go", `:22` "**Memory service**
    (Go)"; `module-map.md:27` "The plugin (TypeScript, `index.ts`)". No ARCHITECTURE leaf names
    Python. The Python scripts are all under `tools/test/` (`git ls-files '*.py'` → 10 files, all
    there), run by recipes (`justfile:143` "# Python stdlib only — no venv, no deps.").
  - The coder definitions carry the vetting record and the data-format order:
    `.claude/skills/devpro/agents/go-coder.md:113` "**Vet adoption and maintenance from the
    registry, not the README.**", `:109` "**Data formats**: … prefer TOML; YAML when the shape is
    genuinely a tree … JSON last. Cases that override that order: JSONL for flat records".
    (`.claude/` is gitignored, `.gitignore:22`: read it with `command grep`, not `git grep`.)
  - Run memory stores under `test/rundata/` are still emptied, never replaced, with the SQLite
    store: `internal/scenarios/harness_setup.go:37` takes the store directory from `runDataHome`,
    which calls `emptyRunHome` (`internal/scenarios/harness_paths.go:46-50`); `emptyRunHome`
    removes the entries inside the run home, the `mempro.db` file among them, and never the home
    itself (`:57-76`).
  - `check-roadmap` reports a list item outside a ticket only where it opens at the line's start
    with a bold lead (`.claude/skills/devpro/tools/devpro/doccheck/planform.py:58`
    `_OLD_FORM_ITEM = re.compile(r"(?:[-*+]|[0-9]+[.)]) \*\*")`, applied at `:651`), and has no
    `[x]` rule. The awk in `roadmap-check` (`justfile:715-724`) also reports a plain or indented
    list item, or a bold line, outside a ticket, and a checked-off `[x]` item; it stays.
  - The deletion trigger for the spawned-process leaf, false today:
    `command grep -l -F 'Nothing you start outlives' .claude/skills/devpro/agents/*.md | command xargs command grep -L -F 'jobs -p' | command wc -l`
    → `17`.
- **Scope.** Paths are under `PROJECT_DOCS/CONVENTIONS/` unless they start with `PROJECT_DOCS/` or
  are `ROADMAP.md`. "Whole text" means the file becomes exactly the fenced block.
  - `before-a-change.md`, whole text:

    ```
    ## Before a change

    Read ARCHITECTURE "Applying the thesis" before a non-trivial change to this repository, and
    ARCHITECTURE "Storage non-negotiables" before touching storage, persistence or derived records.
    Do not write the following changes; report them to whoever assigned the work, with the row or
    clause they match, and continue only on that person's direction:

    - a change that matches a row of ARCHITECTURE "Anti-patterns to push back on";
    - a change that writes behavior or process memory other than through SPEC §1.8's single write
      path, or that hard-codes a routing SPEC §1.8 leaves to the user's policy (SPEC §1.8 "Feedback
      directive tuning");
    - a backend concept added at the `memops` port without the user's approval;
    - a change that inverts a recurring pattern (ARCHITECTURE "Recurring patterns").

    New code emits its metrics through `internal/metrics` in the change that adds it.
    ```
  - `plan-execute-process/index.md`, whole text:

    ```
    ## Plan & Execute Process

    Contents:

    - [Sim harness gates](sim-harness-gates.md)
    - [Probe work](probe-work.md)
    - [ROADMAP](roadmap.md)
    ```
  - `plan-execute-process/sim-harness-gates.md`, whole text:

    ```
    ### Sim harness gates

    A plan gives lifetime shipped to every package that changes a file under `internal/scenarios/`
    (`internal/scenarios/sim/` included), except in a probe plan ("Probe work").

    A plan other than a probe plan whose work changes any file under `internal/` runs
    `just DURATION=1d sim-fidelity` once: in its post-plan review package before the reviewers are
    dispatched, where a failure is a finding of that review, or, in a plan with no post-plan review,
    in its last package, where a failure blocks that package. The sim package's other tests run
    through `just test-run ./internal/scenarios/sim` or the `sim*` recipes; no gate requires them.
    ```
  - `plan-execute-process/probe-work.md:7-8`: "- A system defect found during probe work is
    recorded as a ROADMAP item stating the fact and where it lives, and is not fixed on the probe
    branch." becomes "- A system defect found during probe work is not fixed on the probe branch."
  - `git mv PROJECT_DOCS/CONVENTIONS/build-test/docs-stay-current.md PROJECT_DOCS/CONVENTIONS/plan-execute-process/roadmap.md`;
    its whole text:

    ```
    ### ROADMAP

    A known defect is a ROADMAP ticket. No list item or bold line stands outside a ticket, and no
    item is checked off with `[x]`; `just roadmap-check` runs `check-roadmap` and checks both.
    ```
  - `build-test/index.md:9`, the line `- [Docs stay current](docs-stay-current.md)`, is deleted.
  - `build-test/two-gates-do-not-conflate-them.md`, whole text (the `checkpoint gate:` line is the
    project's binding; its target stays `just test`):

    ```
    ### Two gates — do not conflate them

    - The edit gate, where an edit needs a test (the development skill's verification discipline),
      is `just build` plus `just test-run <pkg> <regexp>` for the touched tests only.
    - checkpoint gate: `just test` (the sim package excepted: "Sim harness gates")

    Probe plans gate as "Probe work" states.
    ```
  - New `house-rules-for-agents/test-cache-hygiene.md`:

    ```
    ### Test-cache hygiene

    Go's test cache scopes `just test`; these rules keep it from rerunning packages whose inputs did
    not change.

    - A generator that rewrites a file tests read leaves identical content untouched.
    - A test never creates or removes entries in a directory another package's tests read: run
      memory stores under `test/rundata/` are emptied, never replaced.
    - A cache miss is diagnosed with `just test-cache-why <pkg>`, which names the changed input.
    ```
  - `house-rules-for-agents/dependencies.md`, whole text:

    ```
    ### Dependencies

    - **A dependency lands with its first consumer, never before**; no hand-built complex substitute
      for one that would just work. `go.mod` is the catalog.
    - **The vetting record** the coder definitions require goes in the message of the commit that
      pins the module with `just add-dependency` (a tool: `just add-tool`), and is written before
      that recipe runs.
    ```
  - `house-rules-for-agents/serialized-data-is-debuggable.md`, whole text:

    ```
    ### Serialized data is debuggable

    The coder definitions' "Data formats" order governs command output too. Machine-emitted YAML
    decodes into typed structs and quotes string values on emit. A format outside that order states
    its reason in the change that introduces it.
    ```
  - `house-rules-for-agents/opencode-clone-referent-only.md:6-21`, the bullet
    "- **Spawned processes: self-limiting, or verified dead** …" through "… carry rules 1–4.", is
    deleted; lines 1-5 stay.
  - New `house-rules-for-agents/spawned-processes.md`:

    ```
    ### Spawned processes: verified dead

    Binding on any background process an agent starts — load generators, watchers, servers, opencode
    servers, children of stress harnesses:

    1. **Kill by collected PIDs, never `$(jobs -p)`.** Record `$!` at spawn and kill that list. In
       zsh, `$(jobs -p)` expands in a subshell whose job table is empty, so `kill $(jobs -p)` is a
       silent no-op.
    2. **Verify the kill.** A post-cleanup count probe (`ps ... | wc -l`) returning 0 is part of the
       task's definition of done. Nonzero is a failed gate, not a warning.
    3. **Never silence cleanup stderr.** A cleanup command's stderr is the only witness when it
       breaks; `kill ... 2>/dev/null` hides the error that exposes a no-op.
    4. **Prefer in-process contention.** `go test -cpu 8,8,...` and `-count` create scheduler
       pressure inside the test process and leak nothing; external burners are a last resort, carry
       the rules above, and bound their own lifetime with a `timeout N` wrapper or an iteration cap.
    ```
  - `house-rules-for-agents/index.md`: after the line
    `- [opencode clone: referent only](opencode-clone-referent-only.md)` add
    `- [Spawned processes: verified dead](spawned-processes.md)` and
    `- [Test-cache hygiene](test-cache-hygiene.md)`.
  - **Language choices move to ARCHITECTURE.**
    - New `PROJECT_DOCS/ARCHITECTURE/languages.md`, whole text:

      ```
      ## Languages

      - **Go:** the memory service and the CLI (`cmd/`, `internal/`), and the package in
        `opencode-plugin/` that installs the plugin.
      - **TypeScript:** the plugin, in `opencode-plugin/` and nowhere else.
      - **Python, standard library only:** the auxiliary scripts under `tools/`, run through runner
        targets. No `pip`, no virtualenvs, no lockfiles, and no exception for one small dependency.
        Python 3.9 is the floor (macOS command-line tools). The shipped Go binary never depends on
        Python; Python may generate committed or derived fixtures.
      ```
    - `PROJECT_DOCS/ARCHITECTURE/entry-point.md`, Contents: after the line
      `- [Module map](module-map.md)` add `- [Languages](languages.md)`.
    - `git rm -r PROJECT_DOCS/CONVENTIONS/language-constraints` (its `index.md` and three leaves).
    - `entry-point.md`, Contents: delete the four lines
      `- [Language constraints](language-constraints/index.md)` through
      `  - [Auxiliary scripts: Python, stdlib only](language-constraints/auxiliary-scripts-python-stdlib-only.md)`.
  - `repo-state/pre-production-no-transition-scaffolding.md:7`: "Do not report the departure."
    becomes "Such a departure is recorded by a "Not built" marker ("Document conventions") on the
    ARCHITECTURE statement of the shipping behavior; a departure so marked is not reported."
  - `repo-state/versioning-and-acceptance.md`:
    - `:7` "once per plan, in the plan's closing package, when the change lands through a plan"
      becomes "once per plan, in the commit that lands the plan, when the change lands through a
      plan".
    - `:11-12` "An acceptance claim states its coverage (simulated, modeled, parked) as SPEC §9.1's
      honesty clause requires." becomes "A claim that the SPEC §9.1 acceptance criterion is met
      states its coverage as §9.1's honesty clause requires."
  - `document-conventions.md`:
    - `:5` "- **JSONL schemas** use TypeScript-style `interface` notation; it is descriptive only."
      becomes "- **Record schemas** use TypeScript-style `interface` notation; it is descriptive
      only."
    - The bullet opening "- **Not built**" (`:17-21` at `a4aaea0`) becomes:

      ```
      - **Not built** marks an ARCHITECTURE statement the code does not yet meet, in one of two
        forms: a sentence opening "Not built:", or "(not built)" inside a sentence. Where a ROADMAP
        ticket holds the work, the marker may name it — "Not built (ROADMAP X):", or "(not built,
        ROADMAP X)" — where X is the ticket's id (A8, B17), or its heading in quotes where it has
        none. SPEC states the required outcome and may be ahead of the code; it needs no such
        marker.
      ```
    - The bullet opening "- **Unused SPEC section numbers**" (`:22-24` at `a4aaea0`) becomes:

      ```
      - **Retired SPEC section numbers** are never reassigned; code cites sections by number. A
        retired section keeps its heading, opening "Unused", and says what replaced it, or, with no
        heading of its own, is named unused in its parent section's text. §0 and §7 are unused and
        have no heading.
      ```

      The SPEC leaves already meet this:
      `git grep -n -E '^Unused|likewise\)|are unused|is unused' -- PROJECT_DOCS/SPEC` → 4.2, 4.3
      (`:3` and `:6-7`, which names §4.3.1, §4.3.2 and §4.3.4), 4.4 ("§4.4.1–§4.4.4 likewise"),
      4.5.4, 4.5.5, 4.5.6, 4.6 and 6 ("§6.1–§6.5 likewise").
  - `entry-point.md`, Contents, besides the language lines above:
    - after `  - [Probe work](plan-execute-process/probe-work.md)` add
      `  - [ROADMAP](plan-execute-process/roadmap.md)`;
    - delete `  - [Docs stay current](build-test/docs-stay-current.md)`;
    - after `  - [opencode clone: referent only](house-rules-for-agents/opencode-clone-referent-only.md)`
      add `  - [Spawned processes: verified dead](house-rules-for-agents/spawned-processes.md)` and
      `  - [Test-cache hygiene](house-rules-for-agents/test-cache-hygiene.md)`.
  - `ROADMAP.md`, category "## Maintenance": after the ticket "### Review of CONVENTIONS" and its
    text, add:

    ```
    ### Spawned-process rules leave CONVENTIONS once the coder definitions carry them.
    CONVENTIONS "Spawned processes: verified dead" holds rules that name nothing of mempro's; devpro
    has change request `CR_CODER_AGENT_PROCESS_SPAWN_RULE.md` to carry them in its coder agent
    definitions. Delete the leaf and its contents lines once every installed coder definition that
    carries "Nothing you start outlives your work" also carries the PID-kill, kill-verification and cleanup-stderr rules, and go-coder
    the in-process-contention rule. First check, which prints `0` once they do:
    `command grep -l -F 'Nothing you start outlives' .claude/skills/devpro/agents/*.md | command xargs command grep -L -F 'jobs -p' | command wc -l`.
    ```
- **Tests:** none; documents only.
- **Done-line:** `just docs-check-links` and `just roadmap-check` pass; the first fact's search
  prints nothing; `git grep -n 'language-constraints' -- PROJECT_DOCS` prints nothing.

## P6 Landing: the review's burndown and its ticket leave; the simulation fidelity run

- **Lifetime:** persistent. **Rating:** mechanical. **Agent:** the session (no dispatch).
- **Precondition:** P3 and P4 landed.
- **Scope:**
  - `git rm ROADMAP_DESIGNS/CONVENTIONS_REVIEW_BURNDOWN.md`.
  - `ROADMAP.md`: delete the ticket `### Review of CONVENTIONS` (`:12` at `a4aaea0`) and its text,
    through the line before the next `###` heading. Its one citation of the burndown is in that
    text: `git grep -n -F 'CONVENTIONS_REVIEW_BURNDOWN' -- ':!ACTIVE_PLAN.md'` → `ROADMAP.md:16`
    only.
  - Run `just DURATION=1d sim-fidelity` once (CONVENTIONS "Sim harness gates": P3 changed files
    under `internal/`). A failure blocks this package; report it.
- **Tests:** none.
- **Done-line:** `just DURATION=1d sim-fidelity`, `just roadmap-check` and `just docs-check-links`
  pass; `git grep -n -F 'CONVENTIONS_REVIEW_BURNDOWN' -- ':!ACTIVE_PLAN.md'` and
  `git grep -n 'language-constraints' -- ':!ACTIVE_PLAN.md'` print nothing.
