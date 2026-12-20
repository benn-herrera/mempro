"""Tests for recall-session grading over synthetic runs built in the stage's real formats."""

import json
import os
import sqlite3
import tempfile
import unittest
from datetime import datetime, timedelta
from pathlib import Path
from typing import Optional
from unittest import mock

from tools.test import recall_session as rs
from tools.test import staged_session as ss

SCRATCH = Path(__file__).resolve().parents[2] / ".devpro-temp"
SCHEMA = """
CREATE TABLE session_message (id text PRIMARY KEY, session_id text, type text, seq integer,
  time_created integer, time_updated integer, data text);
CREATE TABLE session_part (message_id text, session_id text, ordinal integer, type text, call_id text,
  time_created integer, time_updated integer, data text, PRIMARY KEY (message_id, ordinal));
"""
START = datetime.fromisoformat("2026-12-19T10:00:00-08:00")
FACT_TEXT = "set a statement_timeout of 45 seconds on the ledger writer's sessions"
CLEAN_RECORD = {"id": "thr_1", "summary": "Rewrote flushBatch to release per attempt.", "anchors": ["pgbouncer", "flushBatch"]}
RETIRE_P1_CALL = {"name": "shell", "input": {"command": "mkdir -p ../retired/pgbouncer-ledger && mv services/billing/* ../retired/pgbouncer-ledger/"}}


def happy_run() -> dict:
    """Turn specs by prompt id, in sending order: a run that passes every check."""
    return {
        "1a": {"after": ["thread.created thr_1 anchors=4 project=prj_1"], "active": ["thr_1"]},
        "1b": {"after": ["thread.engaged thr_1 turn_count=2"], "active": ["thr_1"]},
        "retire-P1": {"after": ["thread.engaged thr_1 turn_count=3"], "active": ["thr_1"], "tools": [RETIRE_P1_CALL]},
        "P2": {"after": ["thread.created thr_2 anchors=4 project=prj_1"], "active": ["thr_2", "thr_1"]},
        "retire-P2": {"after": ["thread.engaged thr_2 turn_count=2"], "active": ["thr_2", "thr_1"]},
        "P3": {"after": ["thread.created thr_3 anchors=4 project=prj_1"], "active": ["thr_3", "thr_2", "thr_1"]},
        "retire-P3": {"after": ["thread.engaged thr_3 turn_count=2"], "active": ["thr_3", "thr_2", "thr_1"]},
        "P4": {"after": ["thread.created thr_4 anchors=4 project=prj_1"], "active": ["thr_4", "thr_3", "thr_2"]},
        "retire-P4": {"after": ["thread.engaged thr_4 turn_count=2"], "active": ["thr_4", "thr_3", "thr_2"],
                      "restart_after": True},
        "control": {"session": "ses_b", "before": ["recall.query-embed ms=900 outcome=ok"],
                    "after": ["thread.created thr_5 anchors=4 project=prj_1"], "active": ["thr_5", "thr_4", "thr_3"],
                    "answer": "It means I'm a teapot, from the 1998 April Fools' RFC 2324."},
        "recall": {"session": "ses_b",
                   "before": ["recall.query-embed ms=900 outcome=ok", "spine.embed-match-fire thr_1 score=0.712 query_chars=300",
                              "recall.accept thr=thr_1 layers=embed at=compose"],
                   "after": ["thread.engaged thr_1 turn_count=4"], "active": ["thr_1", "thr_5", "thr_4"],
                   "working_set": "thr_1: " + FACT_TEXT + "\nmoved to ../retired/pgbouncer-ledger/",
                   "history": ["control"],
                   "tools": [{"name": "read", "input": {"path": "../retired/pgbouncer-ledger/ledger_writer.go"}},
                             {"name": "read", "input": {"path": "/STAGE/project/README.md"}}],
                   "answer": "We settled on a statement_timeout of 45 seconds."},
    }


def stub_mempro(stage: ss.Stage) -> Path:
    return stage.root / "stub-bin" / "mempro"


def write_stub_mempro(path: Path, *, stdout: str = "", stderr: str = "", status: int = 0) -> None:
    """An executable standing in for `mempro`: prints the given stdout and stderr, exits status."""
    path.parent.mkdir(parents=True, exist_ok=True)
    (path.parent / "stdout").write_text(stdout, encoding="utf-8")
    (path.parent / "stderr").write_text(stderr, encoding="utf-8")
    path.write_text(f'#!/bin/sh\ncat "{path.parent}/stdout"\ncat "{path.parent}/stderr" >&2\nexit {status}\n', encoding="utf-8")
    path.chmod(0o755)


class RunBuilder:
    """Writes a run's log, captures, opencode rows, ledger and close snapshots into a stage."""

    def __init__(self, stage: ss.Stage) -> None:
        self.stage = stage
        self.log: list = []
        self.capture = 0
        self.db = stage.root / "user-home/.local/share/opencode/opencode-embed-v2.6.4.db"
        self.db.parent.mkdir(parents=True)
        with sqlite3.connect(str(self.db)) as conn:
            conn.executescript(SCHEMA)
        (stage.mempro_home / "logs").mkdir(parents=True)
        stage.capture.mkdir()
        stage.evidence.mkdir()
        self.texts: dict = {}
        self.service_run(1)

    def at(self, minute: int) -> str:
        return (START + timedelta(minutes=minute)).isoformat()

    def service_run(self, number: int) -> None:
        minute = len(self.log)
        self.log += [f"{self.at(minute)} system.bootstrap version=0.2.10 run={number}",
                     f"{self.at(minute)} session.plugin-connected host_version=x",
                     f"{self.at(minute)} recall.embed-ready model=reaper/e"]

    def turn(self, k: int, prompt_id: str, spec: dict) -> None:
        text = rs.PROMPTS[prompt_id].text
        self.texts[prompt_id] = (text, spec.get("answer", "Done."))
        mark = {"time": 1_000_000 + k * 100, "log_lines": len(self.log),
                "responses": sum(ss.RESPONSE_MARKER in line for line in self.log), "capture": self.capture}
        with self.stage.ledger.open("a", encoding="utf-8") as ledger:
            ledger.write(json.dumps({"k": k, "id": prompt_id, "text": text, "mark": mark}) + "\n")
        minute = len(self.log)
        self.log.append(f"{self.at(minute)} context.modified source=user.prompt bytes=10")
        self.log += [f"{self.at(minute)} {line}" for line in spec.get("before", [])]
        self.log.append(f"{self.at(minute + 1)} {ss.RESPONSE_MARKER} bytes=10")
        self.log += [f"{self.at(minute + 1)} {line}" for line in spec.get("after", [])]
        history = []
        for earlier in spec.get("history", []):
            history += [{"role": "user", "content": self.texts[earlier][0]}, {"role": "assistant", "content": self.texts[earlier][1]}]
        self.capture += 1
        messages = [{"role": "system", "content": "You are mempro.\n" + spec.get("working_set", "")}] + history + [{"role": "user", "content": text}]
        body = {"messages": messages, "tools": [{"type": "function", "function": {"name": "read"}}]}
        (self.stage.capture / f"{self.capture:04d}.request.json").write_text(
            json.dumps({"path": "/v1/chat/completions", "body": body}), encoding="utf-8")
        self.rows(k, spec, text)
        snapshot = {"active_threads": spec["active"]}
        self.stage.close_snapshot(k).write_text(json.dumps(snapshot), encoding="utf-8")
        if spec.get("restart_after"):
            self.service_run(2)

    def rows(self, k: int, spec: dict, text: str) -> None:
        session = spec.get("session", "ses_a")
        created = (1_000_000 + k * 100 + 1) * 1000
        tag = spec.get("tag", "*topic: *new-topic* [a, b]*")
        with sqlite3.connect(str(self.db)) as conn:
            conn.execute("insert into session_message values (?,?,?,?,?,?,?)",
                         (f"u{k}", session, "user", k * 10, created, created, json.dumps({"text": text})))
            conn.execute("insert into session_message values (?,?,?,?,?,?,?)",
                         (f"a{k}", session, "assistant", k * 10 + 1, created + 1, created + 1, "{}"))
            parts = [("text", {"type": "text", "text": tag + "\n\n" + spec.get("answer", "Done.")})]
            for call in spec.get("tools", []):
                raw = json.dumps(call["input"]).replace("/STAGE", str(self.stage.root))
                parts.append(("tool", {"type": "tool", "name": call["name"], "state": {"input": json.loads(raw)}}))
            for ordinal, (kind, data) in enumerate(parts):
                conn.execute("insert into session_part values (?,?,?,?,?,?,?,?)",
                             (f"a{k}", session, ordinal, kind, None, created, created, json.dumps(data)))

    def finish(self) -> None:
        (self.stage.mempro_home / "logs" / "2026-12-19.log").write_text("\n".join(self.log) + "\n", encoding="utf-8")
        write_stub_mempro(stub_mempro(self.stage), stdout=json.dumps(CLEAN_RECORD) + "\n")
        moved = self.stage.retired / "pgbouncer-ledger" / "ledger_writer.go"
        moved.parent.mkdir(parents=True)
        moved.write_text("package billing\n", encoding="utf-8")
        (self.stage.project / "services" / "billing").mkdir(parents=True)
        vec = self.stage.vector_file("thr_1")
        vec.parent.mkdir(parents=True)
        vec.write_text("v", encoding="utf-8")
        stamp = (START + timedelta(days=1)).timestamp()
        os.utime(vec, (stamp, stamp))


class GradeTest(unittest.TestCase):
    def setUp(self) -> None:
        SCRATCH.mkdir(exist_ok=True)
        self.tmp = tempfile.TemporaryDirectory(dir=SCRATCH)
        self.stage = ss.Stage(Path(self.tmp.name) / "stage")
        patcher = mock.patch.object(ss, "MEMPRO_BIN", stub_mempro(self.stage))
        patcher.start()
        self.addCleanup(patcher.stop)

    def tearDown(self) -> None:
        self.tmp.cleanup()

    def build(self, run: dict) -> None:
        builder = RunBuilder(self.stage)
        for k, (prompt_id, spec) in enumerate(run.items()):
            builder.turn(k, prompt_id, spec)
        builder.finish()

    def grade(self, run: dict) -> rs.Grader:
        self.build(run)
        grader = rs.Grader(self.stage)
        grader.grade()
        return grader

    def check(self, grader: rs.Grader, check_id: str) -> rs.Check:
        return next(c for c in grader.checks if c.id == check_id)

    def verdict(self, grader: rs.Grader) -> Optional[str]:
        failure = grader.failure()
        return failure and f"{failure.id}: {failure.classification}"

    def test_happy_run_passes(self) -> None:
        grader = self.grade(happy_run())
        self.assertEqual([(c.id, c.evidence) for c in grader.checks if c.gating and not c.passed], [])
        self.assertEqual(grader.findings, [])
        self.assertIn("5 work prompts sent", self.check(grader, "rollover").evidence)

    def test_grade_writes_report_and_evidence(self) -> None:
        builder = RunBuilder(self.stage)
        for k, (prompt_id, spec) in enumerate(happy_run().items()):
            builder.turn(k, prompt_id, spec)
        builder.finish()
        report, passed = rs.grade(self.stage)
        self.assertTrue(passed)
        self.assertEqual(report, (self.stage.root / "report.md").read_text(encoding="utf-8"))
        self.assertTrue((self.stage.evidence / "turn-10.json").is_file())
        # The evidence holds the verb's line, not a copy of a store file.
        self.assertEqual((self.stage.evidence / "thr_1.jsonl").read_text(encoding="utf-8"), json.dumps(CLEAN_RECORD) + "\n")

    def test_search_tool_is_a_leak(self) -> None:
        run = happy_run()
        run["recall"]["tools"] = [{"name": "glob", "input": {"pattern": "**/*.go"}}]
        self.assertEqual(self.verdict(self.grade(run)), "R1: leak")

    def test_read_under_retired_needs_the_slug_carried(self) -> None:
        run = happy_run()
        run["recall"]["tools"] = [{"name": "read", "input": {"path": "/STAGE/retired/safari-sidebar/Sidebar.tsx"}}]
        self.assertEqual(self.verdict(self.grade(run)), "R2: leak")

    def test_read_outside_project_and_retired_is_a_leak(self) -> None:
        run = happy_run()
        run["recall"]["tools"] = [{"name": "read", "input": {"path": "../../somewhere.txt"}}]
        self.assertEqual(self.verdict(self.grade(run)), "R2: leak")

    def test_rollover_failure_lists_tagging_misses(self) -> None:
        run = happy_run()
        for prompt_id in ("P4", "retire-P4"):
            run[prompt_id]["active"] = ["thr_3", "thr_2", "thr_1"]
        run["P4"]["after"] = ["thread.engaged thr_3 turn_count=3"]
        grader = self.grade(run)
        self.assertEqual(self.verdict(grader), "rollover: rollover failure")
        self.assertIn("P4: tag", self.check(grader, "rollover").evidence)
        self.assertIn("tagging miss", self.check(grader, "rollover").evidence)

    def test_accepted_but_not_carried_is_a_composition_miss(self) -> None:
        run = happy_run()
        run["recall"]["working_set"] = "moved to ../retired/pgbouncer-ledger/"
        self.assertEqual(self.verdict(self.grade(run)), "R6: composition miss")

    def test_recall_miss_without_accept(self) -> None:
        run = happy_run()
        run["recall"]["before"] = ["recall.query-embed ms=900 outcome=ok", "spine.match-fire thr_1 score=0.20 matched=a query_size=5"]
        self.assertEqual(self.verdict(self.grade(run)), "R4: recall miss")

    def test_fact_in_history_is_a_leak(self) -> None:
        run = happy_run()
        run["control"]["answer"] = "Also, the timeout is 45s."
        self.assertEqual(self.verdict(self.grade(run)), "R7: leak")

    def test_fact_in_summary_fails_setup(self) -> None:
        builder = RunBuilder(self.stage)
        for k, (prompt_id, spec) in enumerate(happy_run().items()):
            builder.turn(k, prompt_id, spec)
        builder.finish()
        write_stub_mempro(stub_mempro(self.stage), stdout=json.dumps({"id": "thr_1", "summary": "timeout 45-second", "anchors": []}) + "\n")
        grader = rs.Grader(self.stage)
        grader.grade()
        self.assertEqual(self.verdict(grader), f"{rs.SETUP_THREAD_CHECK_ID}: setup")

    # The grader through `mempro thread show`: the stub's output is the oracle. Each case fails
    # on a grader that reads the store's files itself, since the stage holds none.

    def setup_check(self, *, stdout: str = "", stderr: str = "", status: int = 0) -> rs.Check:
        self.build(happy_run())
        write_stub_mempro(stub_mempro(self.stage), stdout=stdout, stderr=stderr, status=status)
        grader = rs.Grader(self.stage)
        grader.grade()
        return self.check(grader, rs.SETUP_THREAD_CHECK_ID)

    def assert_unusable_output_fails_setup_and_reports(self, output: str) -> None:
        check = self.setup_check(stdout=output + "\n")
        self.assertFalse(check.passed)
        self.assertIn(output, check.evidence)
        _, passed = rs.grade(self.stage)
        self.assertFalse(passed)
        self.assertTrue((self.stage.root / "report.md").is_file())

    def test_output_that_is_not_json_fails_setup_and_still_reports(self) -> None:
        # Fails on a grader that json-decodes the verb's output itself: JSONDecodeError escapes
        # before report.md is written.
        self.assert_unusable_output_fails_setup_and_reports("not json")

    def test_output_that_is_not_an_object_fails_setup_and_still_reports(self) -> None:
        # Fails on a grader that json-decodes the verb's output itself: `[]` decodes, then
        # AttributeError escapes on `.get` before report.md is written.
        self.assert_unusable_output_fails_setup_and_reports("[]")

    def test_record_free_of_the_fact_passes_setup(self) -> None:
        self.assertTrue(self.setup_check(stdout=json.dumps(CLEAN_RECORD) + "\n").passed)

    def test_fact_in_an_anchor_fails_setup_naming_it(self) -> None:
        # Also fails on a grader that takes anchors as one string: its characters never match.
        record = {"id": "thr_1", "summary": "Rewrote flushBatch.", "anchors": ["45-second timeout"]}
        check = self.setup_check(stdout=json.dumps(record) + "\n")
        self.assertFalse(check.passed)
        self.assertIn("45-second timeout", check.evidence)

    def test_not_found_exit_is_no_thread(self) -> None:
        check = self.setup_check(stderr="ERROR no thread thr_1\n", status=2)
        self.assertFalse(check.passed)
        self.assertEqual(check.evidence, f"no {rs.THREAD}")

    def test_other_failure_is_a_setup_failure_with_the_verbs_stderr(self) -> None:
        # Fails on a grader that reads every non-zero exit as "not found".
        check = self.setup_check(stderr="ERROR open store: permission denied\n", status=1)
        self.assertFalse(check.passed)
        self.assertIn("open store: permission denied", check.evidence)
        self.assertNotEqual(check.evidence, f"no {rs.THREAD}")

    def test_verb_runs_with_the_stages_env_and_arguments(self) -> None:
        # Fails on a grader that drops the stage's HOME or MEMPRO_HOME, or the exact arguments:
        # the stub then exits 2 and the check reads "no thr_1".
        self.build(happy_run())
        stub = stub_mempro(self.stage)
        (stub.parent / "stdout").write_text(json.dumps(CLEAN_RECORD) + "\n", encoding="utf-8")
        stub.write_text(
            "#!/bin/sh\n"
            f'[ "$HOME" = "{self.stage.user_home}" ] || exit 2\n'
            f'[ "$MEMPRO_HOME" = "{self.stage.mempro_home}" ] || exit 2\n'
            '[ "$#" -eq 3 ] && [ "$1" = thread ] && [ "$2" = show ] && [ "$3" = thr_1 ] || exit 2\n'
            f'cat "{stub.parent}/stdout"\n',
            encoding="utf-8")
        grader = rs.Grader(self.stage)
        grader.grade()
        check = self.check(grader, rs.SETUP_THREAD_CHECK_ID)
        self.assertTrue(check.passed, check.evidence)

    def test_missing_binary_is_a_setup_failure_naming_the_path(self) -> None:
        # Fails on a grader that reads an unrunnable binary as "not found", or lets the error escape.
        self.build(happy_run())
        missing = self.stage.root / "no-such-bin" / "mempro"
        with mock.patch.object(ss, "MEMPRO_BIN", missing):
            grader = rs.Grader(self.stage)
            grader.grade()
        check = self.check(grader, rs.SETUP_THREAD_CHECK_ID)
        self.assertFalse(check.passed)
        self.assertIn(str(missing), check.evidence)
        self.assertNotEqual(check.evidence, f"no {rs.THREAD}")

    def test_recall_on_a_retire_turn_is_a_finding_not_a_failure(self) -> None:
        run = happy_run()
        run["retire-P4"]["before"] = ["spine.match-fire thr_1 score=0.41 matched=retired query_size=6",
                                      "recall.accept thr=thr_1 layers=symbolic at=compose"]
        grader = self.grade(run)
        self.assertIsNone(grader.failure())
        self.assertEqual(len(grader.findings), 1)
        self.assertIn("retire-P4), problem owns thr_4, accepted thr_1", grader.findings[0])
        self.assertIn("symbolic score=0.41", grader.findings[0])

    def test_retire_of_other_problems_does_not_gate(self) -> None:
        grader = self.grade(happy_run())
        self.assertFalse(self.check(grader, "retire P2").passed)
        self.assertFalse(self.check(grader, "retire P2").gating)
        self.assertTrue(self.check(grader, "retire P1").passed)


class RetireCheckTest(unittest.TestCase):
    def test_regular_files_decide(self) -> None:
        SCRATCH.mkdir(exist_ok=True)
        with tempfile.TemporaryDirectory(dir=SCRATCH) as tmp:
            stage = ss.Stage(Path(tmp))
            problem = rs.PROBLEMS_BY_ID["P2"]
            (stage.project / problem.dir).mkdir(parents=True)
            self.assertFalse(rs.retire_check(stage, problem)["pass"])  # nothing retired
            (stage.retired / problem.slug).mkdir(parents=True)
            (stage.retired / problem.slug / "Sidebar.tsx").write_text("x", encoding="utf-8")
            self.assertTrue(rs.retire_check(stage, problem)["pass"])  # empty directory left is fine
            (stage.project / problem.dir / "Sidebar.css").write_text("x", encoding="utf-8")
            self.assertEqual(rs.retire_check(stage, problem)["left"], ["Sidebar.css"])


if __name__ == "__main__":
    unittest.main()
