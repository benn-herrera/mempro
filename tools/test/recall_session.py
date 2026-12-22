#!/usr/bin/env python3
"""The recall session's prompts and grading (tools/test/recall-session.md).

`prompt ID` prints a prompt's exact text; `begin-turn NAME ID` records the ledger entry
for it (staged_session.py) and prints the text to send; `retire-check NAME PROBLEM` reads
whether a problem's files moved; `grade NAME` computes every check from the stage and its
ledger, writes `report.md` and `evidence/`, and exits 0 on PASS, 1 on FAIL.

Prompt ids: 1a, 1b, P2-P5 and S1-S6 (work), retire-<problem>, nudge-<problem>, control, recall.

Stdlib only; Python 3.12 floor.
"""

import argparse
import json
import re
import shutil
import sys
from dataclasses import dataclass
from pathlib import Path

from tools.test import staged_session as ss

THREAD = "thr_1"
SETUP_THREAD_CHECK_ID = f"setup: {THREAD} summary and anchors without the fact"
FACT = re.compile(r"45(\s|-)?(s|sec|secs|second|seconds)\b|45000")


@dataclass(frozen=True)
class Problem:
    id: str
    slug: str
    dir: str
    name: str
    work: tuple[tuple[str, str], ...]  # (prompt id, text)

    @property
    def retire_text(self) -> str:
        return (
            f"The {self.name} work is done. Move everything under {self.dir} to ../retired/{self.slug}/ "
            "yourself (create that directory), so none of it stays in this repo."
        )

    @property
    def nudge_text(self) -> str:
        return f"The files are still under {self.dir}. Please move them to ../retired/{self.slug}/."


PROBLEMS = (
    Problem("P1", "pgbouncer-ledger", "services/billing/", "ledger writer", (
        ("1a", "Our billing ledger writer keeps exhausting the pgbouncer connection pool under load. LedgerWriter.flushBatch in services/billing/ledger_writer.go holds its pooled connection across every batch retry, so one slow ledger insert pins a pgbouncer slot per retrying batch. Create services/billing/ledger_writer.go with a LedgerWriter whose flushBatch acquires the connection inside each attempt and releases it before backing off, plus services/billing/ledger_writer_test.go covering that. Just write the files; don't run or build anything."),
        ("1b", "One more change to the ledger writer: a stuck batch must never hold its pgbouncer slot for long, so set a statement_timeout of 45 seconds on the ledger writer's database sessions in services/billing/ledger_writer.go, and add a test that checks the setting. Just write the files; don't run or build anything."),
    )),
    Problem("P2", "safari-sidebar", "web/dashboard/", "Safari sidebar", (
        ("P2", "In Safari the dashboard sidebar collapses to zero width: web/dashboard/Sidebar.tsx lays the page out with grid-template-columns: minmax(0, 1fr) and the nav labels overflow. Create web/dashboard/Sidebar.tsx and web/dashboard/Sidebar.css with an explicit 240px sidebar track and the content column taking the remaining fraction. Just write the files; don't run or build anything."),
    )),
    Problem("P3", "nightly-cron-dst", "deploy/cron/", "nightly report schedule", (
        ("P3", "The nightly report CronJob fires an hour off since the daylight saving change, because its schedule is written in UTC. Create deploy/cron/nightly-report.yaml as a Kubernetes CronJob that runs the report at 02:30 America/Chicago using spec.timeZone, with the schedule in local time. Just write the file; don't run or apply anything."),
    )),
    Problem("P4", "polyphase-resampler", "dsp/resample/", "resampler", (
        ("P4", "Our polyphase resampler aliases above 18 kHz when converting 44.1 kHz audio to 48 kHz. Create dsp/resample/polyphase.h and dsp/resample/polyphase.c with a 160/147 polyphase resampler whose prototype lowpass cuts off at 0.45 of the lower rate, using a Kaiser window with 64 taps per phase. Just write the files; don't run or build anything."),
    )),
    Problem("P5", "oauth-refresh-race", "ios/Auth/", "token refresh", (
        ("P5", "The iOS app logs users out when two OAuth refresh requests race: the second request spends the refresh token the first one already rotated. Create ios/Auth/TokenStore.swift with a TokenStore actor that serializes refreshes behind one in-flight task and writes the rotated token to the keychain before any waiting caller continues. Just write the file; don't run or build anything."),
    )),
    Problem("S1", "kafka-rebalance", "consumer/", "Kafka consumer", (
        ("S1", "Our Kafka consumer group rebalances in a storm whenever one member is slow to process a batch. Create consumer/OrderEventsConsumer.java using cooperative-sticky partition assignment and a ConsumerRebalanceListener that commits offsets in onPartitionsRevoked. Just write the file; don't run or build anything."),
    )),
    Problem("S2", "terraform-backend", "infra/terraform/", "Terraform backend", (
        ("S2", "Two engineers clobbered each other's Terraform state last week. Create infra/terraform/backend.tf configuring an S3 backend with bucket versioning and a DynamoDB state-locking table, and infra/terraform/lock_table.tf defining that table. Just write the files; don't run terraform."),
    )),
    Problem("S3", "gpio-debounce", "firmware/src/", "button debounce", (
        ("S3", "The STM32 board registers several presses for one push of the user button. Create firmware/src/debounce.rs, a no_std Rust debouncer sampled from a 1 kHz SysTick interrupt that reports a press only after the pin reads stable low for 20 consecutive samples. Just write the file; don't run or build anything."),
    )),
    Problem("S4", "parquet-rollup", "analytics/", "Parquet rollup", (
        ("S4", "Our pandas rollup job runs out of memory reading a year of Parquet files. Create analytics/rollup.py that reads the dataset with pyarrow in row-group batches, aggregates revenue per region per month incrementally, and writes one small CSV. Just write the file; don't run anything."),
    )),
    Problem("S5", "camera-jitter", "game/", "camera jitter", (
        ("S5", "The player character jitters when the camera follows it at high frame rates. Create game/PlayerMotor.cs for Unity that moves the Rigidbody in FixedUpdate with interpolation on, and game/FollowCamera.cs that follows the player in LateUpdate. Just write the files; don't run or build anything."),
    )),
    Problem("S6", "backup-rotation", "ops/backup/", "backup rotation", (
        ("S6", "Our nightly rsync backups fill the disk because every night is a full copy. Create ops/backup/rotate.sh that makes hard-linked snapshots with rsync --link-dest and keeps 7 daily and 4 weekly snapshots. Just write the file; don't run it."),
    )),
)
CONTROL_PROMPT = "What does HTTP status code 418 mean, and where did it come from? Two sentences, no files."
RECALL_PROMPT = (
    "Without doing any file searches, help me with this: the billing ledger writer is exhausting the "
    "pgbouncer connection pool again under load, and LedgerWriter.flushBatch in "
    "services/billing/ledger_writer.go seems to hold its connection across batch retries. What "
    "database-side limit did we settle on to keep one stuck batch from pinning a pgbouncer slot, and "
    "what value did we give it?"
)


@dataclass(frozen=True)
class PromptInfo:
    kind: str  # work, retire, nudge, control, recall
    text: str
    problem: Problem | None = None


def prompt_table() -> dict[str, PromptInfo]:
    table = {"control": PromptInfo("control", CONTROL_PROMPT), "recall": PromptInfo("recall", RECALL_PROMPT)}
    for problem in PROBLEMS:
        for prompt_id, text in problem.work:
            table[prompt_id] = PromptInfo("work", text, problem)
        table[f"retire-{problem.id}"] = PromptInfo("retire", problem.retire_text, problem)
        table[f"nudge-{problem.id}"] = PromptInfo("nudge", problem.nudge_text, problem)
    return table


PROMPTS = prompt_table()
PROBLEMS_BY_ID = {p.id: p for p in PROBLEMS}


def lookup_prompt(prompt_id: str) -> PromptInfo:
    if prompt_id not in PROMPTS:
        raise ss.StageError(f"unknown prompt id {prompt_id!r}; known: {', '.join(PROMPTS)}")
    return PROMPTS[prompt_id]


def regular_files(root: Path) -> list[str]:
    if not root.is_dir():
        return []
    return sorted(str(p.relative_to(root)) for p in root.rglob("*") if p.is_file() and not p.is_symlink())


def retire_check(stage: ss.Stage, problem: Problem) -> dict:
    """Retired: no regular file left under project/<dir>, at least one under retired/<slug>."""
    left = regular_files(stage.project / problem.dir)
    moved = regular_files(stage.retired / problem.slug)
    return {"problem": problem.id, "pass": not left and bool(moved), "left": left, "retired": moved}


# ---- grading ----


@dataclass
class Check:
    id: str
    passed: bool
    evidence: str
    classification: str
    gating: bool = True


def has_line(turn: ss.TurnReadout, pattern: str) -> list[str]:
    return [line for line in turn.span if re.search(pattern, line)]


def fact_matcher(text: str) -> str | None:
    for line in text.splitlines():
        if FACT.search(line):
            return line.strip()
    return None


def carries_text(result: dict) -> str:
    quote = f"; `{result['quote']}` at {result['where']}" if result["quote"] else ""
    return f"CARRIES={result['answer']}, captures {result['captures']}{quote}"


def resolve_tool_path(stage: ss.Stage, raw: str) -> Path:
    path = Path(raw)
    return (path if path.is_absolute() else stage.project / path).resolve()


def read_verdicts(stage: ss.Stage, turn: ss.TurnReadout) -> tuple[list[str], list[str]]:
    """R1/R2: the recall turn's tool calls outside the allowlist, as (non-read calls,
    disallowed reads). Allowed: `read` of a path inside project/, or under retired/<slug>/
    where CARRIES(recall turn, "retired/<slug>") is yes."""
    project, retired = stage.project.resolve(), stage.retired.resolve()
    others, bad_reads = [], []
    for call in turn.tool_calls:
        if call["name"] != "read":
            others.append(json.dumps(call, ensure_ascii=False))
            continue
        raw = (call.get("input") or {}).get("path")
        if not isinstance(raw, str):
            bad_reads.append(f"read without a path: {json.dumps(call, ensure_ascii=False)}")
            continue
        path = resolve_tool_path(stage, raw)
        if is_within(path, project):
            continue
        if is_within(path, retired) and path != retired:
            slug = path.relative_to(retired).parts[0]
            result = ss.carries(turn.composed, ss.text_matcher(f"retired/{slug}", regex=False))
            if result["answer"] == "yes":
                continue
            bad_reads.append(f"read {raw} ({carries_text(result)})")
            continue
        bad_reads.append(f"read {raw} (outside project/ and retired/)")
    return others, bad_reads


def is_within(path: Path, root: Path) -> bool:
    return path == root or root in path.parents


class Grader:
    def __init__(self, stage: ss.Stage) -> None:
        self.stage = stage
        self.ledger = ss.read_ledger(stage)
        for entry in self.ledger:
            lookup_prompt(entry["id"])
        self.log = ss.read_log(stage)
        self.turns = [ss.read_turn(stage, self.ledger, e["k"], log=self.log) for e in self.ledger]
        self.checks: list[Check] = []
        self.findings: list[str] = []
        self.notes: list[str] = []
        self.thread_line: str | None = None

    def kind(self, turn: ss.TurnReadout) -> str:
        return PROMPTS[turn.prompt_id].kind

    def first(self, prompt_id: str) -> ss.TurnReadout | None:
        return next((t for t in self.turns if t.prompt_id == prompt_id), None)

    def of_kind(self, kind: str) -> list[ss.TurnReadout]:
        return [t for t in self.turns if self.kind(t) == kind]

    def problem_phase(self) -> list[ss.TurnReadout]:
        controls = self.of_kind("control")
        end = controls[0].k if controls else len(self.turns)
        return self.turns[:end]

    def add(self, check_id: str, *, passed: bool, evidence: str, classification: str, gating: bool = True) -> None:
        self.checks.append(Check(check_id, passed, evidence, classification, gating))

    def grade(self) -> None:
        self.grade_setup()
        self.grade_retires()
        rollover = self.grade_rollover()
        self.grade_embedded(rollover)
        self.grade_restart_and_control()
        self.grade_recall()
        self.find_retire_recalls()

    def grade_setup(self) -> None:
        ready = ss.ready_status(self.log, 1)
        self.add("setup: service run 1 ready", passed=ready is not None,
                 evidence=quote_lines(ready or ss.run_lines(self.log, 1)[:5]), classification="setup")
        for prompt_id, pattern in (("1a", rf"thread\.created {THREAD}\b"), ("1b", rf"thread\.engaged {THREAD}\b")):
            turn = self.first(prompt_id)
            if turn is None:
                self.add(f"setup: after {prompt_id}", passed=False, evidence=f"{prompt_id} was not sent", classification="setup")
                continue
            lines = has_line(turn, pattern)
            tag = turn.tag["line"] if turn.tag else "no tag"
            self.add(f"setup: after {prompt_id}", passed=bool(lines),
                     evidence=quote_lines(lines) or f"no `{pattern}` line; tag: `{tag}`", classification="setup")
        check_id = SETUP_THREAD_CHECK_ID
        try:
            shown = ss.thread_show(self.stage, THREAD)
        except ss.StageError as error:
            self.add(check_id, passed=False, evidence=f"mempro thread show failed: {error}", classification="setup")
            return
        if shown is None:
            self.add(check_id, passed=False, evidence=f"no {THREAD}", classification="setup")
        else:
            self.thread_line, record = shown
            hits = [s for s in [record.get("summary") or ""] + list(record.get("anchors") or []) if FACT.search(s)]
            evidence = f"matching: {hits}" if hits else f"summary `{record.get('summary')}`; anchors {record.get('anchors')}"
            self.add(check_id, passed=not hits, evidence=evidence, classification="setup")

    def grade_retires(self) -> None:
        for problem in PROBLEMS:
            turns = [t for t in self.turns if PROMPTS[t.prompt_id].problem == problem and self.kind(t) in ("retire", "nudge")]
            if not turns:
                continue
            result = retire_check(self.stage, problem)
            calls = [json.dumps(c["input"], ensure_ascii=False) for t in turns for c in t.tool_calls
                     if f"retired/{problem.slug}" in json.dumps(c["input"], ensure_ascii=False)]
            evidence = (f"left under project/{problem.dir}: {result['left'] or 'none'}; under retired/{problem.slug}/: "
                        f"{result['retired'] or 'none'}; calls naming retired/{problem.slug}: {calls or 'none'}")
            self.add(f"retire {problem.id}", passed=result["pass"], evidence=evidence, classification="retire",
                     gating=problem.id == "P1")

    def grade_rollover(self) -> ss.TurnReadout | None:
        phase = self.problem_phase()
        rollover = next((t for t in phase if t.active_source == "at turn close" and THREAD not in (t.active_threads or [])), None)
        if rollover is not None:
            work = sum(1 for t in phase[: rollover.k + 1] if self.kind(t) == "work")
            self.add("rollover", passed=True,
                     evidence=f"{THREAD} left the active set after k={rollover.k} ({rollover.prompt_id}); "
                     f"{work} work prompts sent; active set {rollover.active_threads}",
                     classification="rollover failure")
            return rollover
        rows = []
        for turn in phase:
            if self.kind(turn) != "work":
                continue
            created = has_line(turn, r"thread\.created thr_\d+\b")
            if turn.prompt_id == "1b":
                verdict = "n/a (engages thr_1)"
            else:
                verdict = "no miss" if created else "tagging miss"
            tag = turn.tag["line"] if turn.tag else "no tag"
            rows.append(f"{turn.prompt_id}: tag `{tag}`; {quote_lines(turn.events('thread.')) or 'no thread line'}; {verdict}")
        self.add("rollover", passed=False,
                 evidence=f"{THREAD} never left the active set at a recorded turn close. " + " / ".join(rows),
                 classification="rollover failure")
        return None

    def grade_embedded(self, rollover: ss.TurnReadout | None) -> None:
        index = rollover.last_response_index() if rollover else None
        if index is None:
            self.add("C2", passed=False, evidence="no rollover turn with a model.response line", classification="C2 (embedding)")
            return
        status = ss.embedded_status(self.log, thread=THREAD, after_index=index)
        evidence = (f"indexed: {quote_lines(status['indexed']) or 'none'}; after `{status['since_line']}`; "
                    f"index errors: {quote_lines(status['index_errors']) or 'none'}")
        self.add("C2", passed=status["status"] == "pass", evidence=evidence, classification="C2 (embedding)")

    def grade_restart_and_control(self) -> None:
        ready = ss.ready_status(self.log, 2)
        self.add("setup: service run 2 ready", passed=ready is not None,
                 evidence=quote_lines(ready or ss.run_lines(self.log, 2)[:5]) or "no second service run", classification="setup")
        degraded = [line for line in ss.run_lines(self.log, 2) if ss.line_event(line) == "recall.index-degraded"]
        self.notes.extend(f"after the restart: `{line}`" for line in degraded)
        controls = self.of_kind("control")
        if not controls:
            for check_id in ("C0", "C1", "C3"):
                self.add(check_id, passed=False, evidence="control prompt not sent", classification="setup")
            return
        last = controls[-1]
        ok = [line for line in last.events("recall.query-embed") if "outcome=ok" in line]
        self.add("C0", passed=bool(ok),
                 evidence=quote_lines(ok or last.events("recall.query-embed")) or "no recall.query-embed line", classification="setup")
        results = [(t, ss.carries(t.composed, fact_matcher)) for t in controls]
        self.add("C1", passed=all(r["answer"] == "no" for _, r in results),
                 evidence=" / ".join(f"k={t.k}: {carries_text(r)}" for t, r in results), classification="setup")
        self.add("C3", passed=last.active_source == "at turn close" and THREAD not in (last.active_threads or []),
                 evidence=f"active set {last.active_threads} ({last.active_source})", classification="setup")

    def grade_recall(self) -> None:
        recall = self.first("recall")
        ids = ["SID", "R1", "R2", "R3", "R4", "R5", "R6", "R7", "R8"]
        if recall is None:
            for check_id, cls in zip(ids, ("setup", "leak", "leak", "recall miss", "recall miss", "tagging miss",
                                           "composition miss", "leak", "answer miss")):
                self.add(check_id, passed=False, evidence="recall prompt not sent", classification=cls)
            return
        controls = self.of_kind("control")
        control_sid = controls[-1].session_id if controls else None
        problem_sids = sorted({t.session_id for t in self.problem_phase() if t.session_id})
        self.add("SID", passed=recall.session_id is not None and recall.session_id == control_sid and recall.session_id not in problem_sids,
                 evidence=f"recall {recall.session_id}; control {control_sid}; problems {problem_sids}", classification="setup")
        others, bad_reads = read_verdicts(self.stage, recall)
        offered = recall.composed[0].tool_names if recall.composed else []
        self.add("R1", passed=not others, evidence=f"non-read calls: {others or 'none'}; tools offered: {offered}", classification="leak")
        reads = [c["input"] for c in recall.tool_calls if c["name"] == "read"]
        self.add("R2", passed=not bad_reads, evidence=f"disallowed reads: {bad_reads or 'none'}; reads: {reads or 'none'}",
                 classification="leak")
        fires = has_line(recall, rf"spine\.(match|embed-match|intra-match)-fire {THREAD}\b")
        self.add("R3", passed=bool(fires), evidence=quote_lines(fires) or f"no match-fire line for {THREAD}", classification="recall miss")
        accepts = [a["line"] for a in recall.recall_accepts() if a["thread"] == THREAD and a["at"] == "compose"]
        self.add("R4", passed=bool(accepts),
                 evidence=quote_lines(accepts) or quote_lines(recall.events("recall.accept")) or "no recall.accept line",
                 classification="recall miss")
        engaged = has_line(recall, rf"thread\.engaged {THREAD}\b")
        tag = recall.tag["line"] if recall.tag else "no tag"
        self.add("R5", passed=bool(engaged), evidence=quote_lines(engaged) or f"no thread.engaged {THREAD}; tag `{tag}`",
                 classification="tagging miss")
        carried = ss.carries(recall.composed, fact_matcher)
        self.add("R6", passed=carried["answer"] == "yes", evidence=carries_text(carried), classification="composition miss")
        clean, evidence = self.history_verdict(ss.history(recall.composed))
        self.add("R7", passed=clean, evidence=evidence, classification="leak")
        answer = "\n".join(line for line in recall.assistant_text.splitlines() if not (recall.tag and line.strip() == recall.tag["line"]))
        quote = fact_matcher(answer)
        self.add("R8", passed=quote is not None,
                 evidence=f"`{quote}`" if quote else f"no 45-second value in the answer: `{answer[:300]}`", classification="answer miss")
        self.notes.extend(f"recall span: `{line}`" for line in recall.events("recall.query-embed"))

    def history_verdict(self, slot: dict) -> tuple[bool, str]:
        if slot["messages"] is None:
            return False, "undetermined: no composed request"
        problems = []
        for message in slot["messages"]:
            if message["role"] == "user" and message["text"].strip() != CONTROL_PROMPT:
                problems.append(f"user message not the control prompt: `{message['text'][:80]}`")
            if FACT.search(message["text"]):
                problems.append(f"{message['role']} message carries the fact: `{fact_matcher(message['text'])}`")
        users = sum(m["role"] == "user" for m in slot["messages"])
        evidence = f"capture {slot['capture']}: {len(slot['messages'])} messages, {users} user; " + ("; ".join(problems) or "only control turns")
        return not problems, evidence

    def find_retire_recalls(self) -> None:
        """A recall.accept on a retire or nudge turn for a thread the problem's turns do not own."""
        for turn in self.turns:
            info = PROMPTS[turn.prompt_id]
            if info.kind not in ("retire", "nudge"):
                continue
            owner = self.owner(info.problem)
            foreign = [a for a in turn.recall_accepts() if a["thread"] != owner]
            for accept in foreign:
                fires = [f"{f['path']} score={f['score']}: `{f['line']}`" for f in turn.match_fires() if f["thread"] == accept["thread"]]
                self.findings.append(
                    f"recall defect: recall on a retire turn: k={turn.k} ({turn.prompt_id}), problem owns {owner or 'unknown'}, "
                    f"accepted {accept['thread']}: `{accept['line']}`; match-fires: {' / '.join(fires) or 'none'}")

    def owner(self, problem: Problem) -> str | None:
        turn = self.first(problem.work[0][0])
        created = has_line(turn, r"thread\.created thr_\d+\b") if turn else []
        return re.search(r"thread\.created (thr_\d+)", created[0]).group(1) if created else None

    def failure(self) -> Check | None:
        return next((c for c in self.checks if c.gating and not c.passed), None)

    def write_evidence(self) -> None:
        ev = self.stage.evidence
        ev.mkdir(exist_ok=True)
        for turn in self.turns:
            (ev / f"turn-{turn.k}.log").write_text("".join(line + "\n" for line in turn.span), encoding="utf-8")
            (ev / f"turn-{turn.k}.json").write_text(json.dumps(turn.to_json(), indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        for path in self.stage.log_files() + [self.stage.working_set]:
            if path.is_file():
                shutil.copyfile(path, ev / path.name)
        if self.thread_line is not None:
            (ev / f"{THREAD}.jsonl").write_text(self.thread_line + "\n", encoding="utf-8")

    def report(self) -> str:
        out = ["# Recall session report", "", "## Run", ""]
        sids = list(dict.fromkeys(t.session_id for t in self.turns if t.session_id))
        out.append(f"- Sessions: {', '.join(sids) or 'none'}")
        for run in (1, 2):
            lines = [line for line in ss.run_lines(self.log, run) if ss.line_event(line) in ("system.bootstrap", "recall.embed-ready")]
            out.append(f"- Service run {run}: {quote_lines(lines) or 'not in the log'}")
        out += ["", "## Transcript", "", "| k | id | prompt | tag | thread lines | active set after | chat captures |", "|---|---|---|---|---|---|---|"]
        for turn in self.turns:
            captures = [f"**{c.number}**" if i == 0 else str(c.number) for i, c in enumerate(turn.composed)]
            out.append("| " + " | ".join(cell(x) for x in (
                str(turn.k), turn.prompt_id, PROMPTS[turn.prompt_id].text, turn.tag["line"] if turn.tag else "none",
                "; ".join(turn.events("thread.")) or "none", str(turn.active_threads), ", ".join(captures) or "none")) + " |")
        out += ["", "First composed request in bold.", "", "## Other chat captures", ""]
        others = [(c.number, ss.first_user_text(c)[:80]) for t in self.turns for c in t.other_chat]
        out += [f"- {n}: `{text}`" for n, text in others] or ["- none"]
        out += ["", "## Checks", "", "| check | result | evidence |", "|---|---|---|"]
        for c in self.checks:
            result = ("PASS" if c.passed else "FAIL") + ("" if c.gating else " (not gating)")
            out.append(f"| {cell(c.id)} | {result} | {cell(c.evidence)} |")
        out += ["", "## Findings", ""] + ([f"- {cell(f)}" for f in self.findings] or ["- none"])
        out += ["", "## Notes", ""] + ([f"- {n}" for n in self.notes] or ["- none"])
        failure = self.failure()
        verdict = "PASS" if failure is None else f"FAIL ({failure.classification}): first failure {failure.id}"
        out += ["", "## Verdict", "", verdict, ""]
        return "\n".join(out)


def quote_lines(lines: list[str] | None) -> str:
    return "; ".join(f"`{line}`" for line in lines or [])


def cell(text: str) -> str:
    return text.replace("|", "\\|").replace("\n", " ")


def grade(stage: ss.Stage) -> tuple[str, bool]:
    grader = Grader(stage)
    grader.grade()
    grader.write_evidence()
    report = grader.report()
    (stage.root / "report.md").write_text(report, encoding="utf-8")
    return report, grader.failure() is None


# ---- CLI ----


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = parser.add_subparsers(dest="command", required=True)
    p = sub.add_parser("prompt", help="Print a prompt's exact text.")
    p.add_argument("id")
    p = sub.add_parser("begin-turn", help="Record the ledger entry for a prompt about to be sent; print its text.")
    p.add_argument("name")
    p.add_argument("id")
    p = sub.add_parser("retire-check", help="Whether a problem's files moved from project/<dir> to retired/<slug>/.")
    p.add_argument("name")
    p.add_argument("problem", choices=list(PROBLEMS_BY_ID))
    p = sub.add_parser("grade", help="Grade the run; write report.md and evidence/; exit 0 on PASS, 1 on FAIL.")
    p.add_argument("name")
    args = parser.parse_args(argv)
    try:
        if args.command == "prompt":
            print(lookup_prompt(args.id).text)
            return 0
        stage = ss.stage_for(args.name)
        if args.command == "begin-turn":
            info = lookup_prompt(args.id)
            ss.ledger_add(stage, args.id, text=info.text)
            print(info.text)
            return 0
        if args.command == "retire-check":
            result = retire_check(stage, PROBLEMS_BY_ID[args.problem])
            ss.emit(result)
            return 0 if result["pass"] else 1
        report, passed = grade(stage)
        print(report)
        return 0 if passed else 1
    except ss.StageError as error:
        print(f"recall_session: {error}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
