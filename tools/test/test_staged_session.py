"""Tests for the staged-session readers, against one probe turn's real records
(tools/test/testdata/staged_session/probe) and small synthetic inputs."""

import io
import json
import os
import shutil
import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from tools.test import staged_session as ss

SCRATCH = Path(__file__).resolve().parents[2] / ".devpro-temp"
PROBE = Path(__file__).resolve().parent / "testdata" / "staged_session" / "probe"
TOPIC_TAG_CASES = ss.REPO / "internal" / "prompt" / "testdata" / "topic-tag-cases.jsonl"
# Just before the probe turn's user message (time_created 1797673745859 ms).
PROBE_MARK = {"time": 1797673745.0, "log_lines": 0, "responses": 0, "capture": 0}


def make_db(path: Path, sql: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with sqlite3.connect(str(path)) as conn:
        conn.executescript(sql)


def write_ledger(stage: ss.Stage, entries: list) -> None:
    stage.ledger.write_text("".join(json.dumps(e) + "\n" for e in entries), encoding="utf-8")


def chat(number: int, messages: list) -> ss.Capture:
    return ss.Capture(number, "/v1/chat/completions", {"messages": messages})


def system(text: str) -> dict:
    return {"role": "system", "content": ss.TOPIC_TAG_MARKER + "\n" + text}


class TempStage(unittest.TestCase):
    def setUp(self) -> None:
        SCRATCH.mkdir(exist_ok=True)
        self.tmp = tempfile.TemporaryDirectory(dir=SCRATCH)
        self.stage = ss.Stage(Path(self.tmp.name) / "stage")

    def tearDown(self) -> None:
        self.tmp.cleanup()


class StageForTest(TempStage):
    def setUp(self) -> None:
        super().setUp()
        self.stage.root.mkdir()

    def test_resolves_name_under_stage_root(self) -> None:
        with patch.dict(os.environ, {"MEMPRO_STAGE_ROOT": self.tmp.name}):
            self.assertEqual(ss.stage_for("stage").root, self.stage.root)

    def test_unset_root_raises_naming_variable(self) -> None:
        with patch.dict(os.environ):
            os.environ.pop("MEMPRO_STAGE_ROOT", None)
            with self.assertRaisesRegex(ss.StageError, "MEMPRO_STAGE_ROOT"):
                ss.stage_for("stage")

    def test_empty_root_raises_naming_variable(self) -> None:
        with patch.dict(os.environ, {"MEMPRO_STAGE_ROOT": ""}):
            with self.assertRaisesRegex(ss.StageError, "MEMPRO_STAGE_ROOT"):
                ss.stage_for("stage")

    def test_relative_root_raises_naming_variable(self) -> None:
        with patch.dict(os.environ, {"MEMPRO_STAGE_ROOT": "mempro-test"}):
            with self.assertRaisesRegex(ss.StageError, "MEMPRO_STAGE_ROOT.*absolute"):
                ss.stage_for("stage")


class ProbeTurnTest(TempStage):
    def setUp(self) -> None:
        super().setUp()
        shutil.copytree(PROBE, self.stage.root)
        make_db(self.stage.root / "user-home/.local/share/opencode/opencode-embed-v2.6.6.db",
                (PROBE / "opencode.sql").read_text(encoding="utf-8"))
        write_ledger(self.stage, [{"k": 0, "id": "probe", "text": None, "mark": PROBE_MARK}])
        self.turn = ss.read_turn(self.stage, ss.read_ledger(self.stage), 0)

    def test_tool_calls_carry_name_and_input(self) -> None:
        self.assertEqual(
            self.turn.tool_calls,
            [
                {"name": "write", "input": {"path": "notes/a.txt", "content": "alpha\n"}},
                {"name": "write", "input": {"path": "notes/b.txt", "content": "beta\n"}},
                {"name": "read", "input": {"path": "notes/a.txt"}},
                {"name": "shell", "input": {"command": "mv notes ../retired/notes-probe/"}},
            ],
        )

    def test_tag_session_and_text(self) -> None:
        self.assertEqual(self.turn.session_id, "ses_d724b836fffe8JgqS5hKkzk0AW")
        self.assertEqual(self.turn.tag["threads"], ["*new-topic*"])
        self.assertIn("moved the directory", self.turn.assistant_text)

    def test_composed_requests_exclude_embeddings_and_listing(self) -> None:
        self.assertEqual([c.number for c in self.turn.composed], [2, 5])
        self.assertEqual(self.turn.other_chat, [])
        self.assertIn("read", self.turn.composed[0].tool_names)

    def test_span_events(self) -> None:
        self.assertEqual(len(self.turn.events("recall.query-embed")), 4)
        self.assertEqual(self.turn.events("thread."), ["2026-12-19T01:49:39-08:00 thread.created thr_1 anchors=6 project=prj_1"])
        self.assertEqual(self.turn.last_response_index(), 20)

    def test_one_model_response_per_turn_under_a_tool_loop(self) -> None:
        self.assertEqual(ss.response_count(self.turn.span), 1)

    def test_next_entry_bounds_the_turn(self) -> None:
        after = {"time": 1797673800.0, "log_lines": 10, "responses": 0, "capture": 2}
        write_ledger(self.stage, [{"k": 0, "id": "a", "text": None, "mark": PROBE_MARK},
                                  {"k": 1, "id": "b", "text": None, "mark": after}])
        ledger = ss.read_ledger(self.stage)
        first, second = ss.read_turn(self.stage, ledger, 0), ss.read_turn(self.stage, ledger, 1)
        self.assertEqual((len(first.span), [c.number for c in first.composed]), (10, [2]))
        self.assertEqual((second.span_start, [c.number for c in second.composed]), (10, [5]))
        self.assertIsNone(second.messages)  # its prompt is not in the database

    def test_ready_status(self) -> None:
        log = ss.read_log(self.stage)
        found = ss.ready_status(log, 1)
        self.assertEqual([ss.line_event(line) for line in found],
                         ["system.bootstrap", "session.plugin-connected", "recall.embed-ready"])
        self.assertIsNone(ss.ready_status(log, 2))


class TopicTagTest(unittest.TestCase):
    def test_shared_cases(self) -> None:
        # The memory service's parser normalizes anchors and the grader reports them as
        # written, so the shared cases decide recognition and the thread list.
        with TOPIC_TAG_CASES.open(encoding="utf-8") as cases:
            for case in map(json.loads, cases):
                with self.subTest(case["name"]):
                    tag = ss.find_topic_tag(case["text"])
                    self.assertEqual(tag["threads"] if tag else None, case["threads"])

    def test_beyond_the_scan_window(self) -> None:
        for text in ("line\n" * 64 + "*topic: thr_1 [a]*", "x" * 8200 + "\n*topic: thr_1 [a]*"):
            with self.subTest(text=text[:40]):
                self.assertIsNone(ss.find_topic_tag(text))


class CarriesTest(unittest.TestCase):
    match = staticmethod(ss.text_matcher("45 seconds", regex=False))

    def test_yes_from_working_set_of_first_composed(self) -> None:
        result = ss.carries([chat(3, [system("timeout of 45 seconds"), {"role": "user", "content": "q"}])], self.match)
        self.assertEqual((result["answer"], result["quote"]), ("yes", "timeout of 45 seconds"))

    def test_no_when_absent_everywhere(self) -> None:
        requests = [chat(3, [system("x"), {"role": "user", "content": "q"}]), chat(5, [system("y")])]
        self.assertEqual(ss.carries(requests, self.match)["answer"], "no")

    def test_undetermined_when_only_outside_the_first_working_set(self) -> None:
        requests = [chat(3, [system("x"), {"role": "user", "content": "q"}]),
                    chat(5, [system("x"), {"role": "tool", "content": [{"type": "text", "text": "45 seconds"}]}])]
        result = ss.carries(requests, self.match)
        self.assertEqual((result["answer"], result["where"]), ("undetermined", "5 message 1 (tool)"))

    def test_undetermined_without_composed_request(self) -> None:
        self.assertEqual(ss.carries([], self.match)["answer"], "undetermined")

    def test_regex(self) -> None:
        match = ss.text_matcher(r"45(\s|-)?s\b", regex=True)
        self.assertEqual(ss.carries([chat(1, [system("set 45s")])], match)["answer"], "yes")

    def test_composed_needs_the_marker_in_the_leading_system_run(self) -> None:
        self.assertTrue(chat(1, [system(""), {"role": "user", "content": "q"}]).is_composed)
        self.assertFalse(chat(1, [{"role": "system", "content": "Generate a title"}]).is_composed)
        self.assertFalse(chat(1, [{"role": "user", "content": "x"}, system("")]).is_composed)
        self.assertFalse(ss.Capture(1, "/v1/embeddings", {"messages": [system("")]}).is_composed)


class HistoryTest(unittest.TestCase):
    def test_slot_is_between_working_set_and_own_prompt(self) -> None:
        request = chat(7, [system("a"), system("b"), {"role": "user", "content": "old"},
                           {"role": "assistant", "content": "reply"}, {"role": "user", "content": "now"}])
        result = ss.history([request, chat(9, [system("z")])])
        self.assertEqual(result["capture"], 7)
        self.assertEqual([m["text"] for m in result["messages"]], ["old", "reply"])
        self.assertTrue(result["last_is_user"])

    def test_undetermined_without_composed_request(self) -> None:
        self.assertIsNone(ss.history([])["messages"])


class EmbeddedStatusTest(unittest.TestCase):
    CLOSE = "2026-12-19T10:00:00Z context.modified source=model.response bytes=1"
    QUERY = "2026-12-19T10:00:05Z recall.query-embed ms=1 outcome=ok"

    def status(self, lines: list[str], after_index: int = 1) -> str:
        return ss.embedded_status(lines, thread="thr_1", after_index=after_index)["status"]

    def test_pending_without_an_indexed_line(self) -> None:
        self.assertEqual(self.status([self.QUERY, self.CLOSE, self.QUERY]), "pending")

    def test_pass_on_an_indexed_line_after_the_close(self) -> None:
        self.assertEqual(self.status([self.QUERY, self.CLOSE, "2026-12-19T10:00:06Z recall.indexed thr=thr_1"]), "pass")

    def test_pending_when_indexed_before_the_close_or_for_another_thread(self) -> None:
        lines = ["2026-12-19T09:59:58Z recall.indexed thr=thr_1", self.CLOSE, "2026-12-19T10:00:06Z recall.indexed thr=thr_10"]
        self.assertEqual(self.status(lines), "pending")

    def test_fail_on_index_error_for_the_thread_only(self) -> None:
        indexed = "2026-12-19T10:00:10Z recall.indexed thr=thr_1"
        other = [self.QUERY, self.CLOSE, "2026-12-19T10:00:06Z recall.index-error embed thr_10: refused", indexed]
        self.assertEqual(self.status(other), "pass")
        failed = [self.QUERY, self.CLOSE, "2026-12-19T10:00:06Z recall.index-error embed thr_1: refused", indexed]
        self.assertEqual(self.status(failed), "fail")


class LedgerAndWaitTest(TempStage):
    def setUp(self) -> None:
        super().setUp()
        (self.stage.mempro_home / "logs").mkdir(parents=True)
        self.stage.capture.mkdir()
        self.log = self.stage.mempro_home / "logs" / "2026-12-19.log"
        self.log.write_text("2026-12-19T10:00:00-08:00 context.modified source=model.response bytes=1\n", encoding="utf-8")

    def test_ledger_add_takes_the_baselines(self) -> None:
        (self.stage.capture / "0003.request.json").write_text("{}", encoding="utf-8")
        entry = ss.ledger_add(self.stage, "1a", text="prompt")
        self.assertEqual((entry["k"], entry["mark"]["log_lines"], entry["mark"]["responses"], entry["mark"]["capture"]),
                         (0, 1, 1, 3))
        self.assertEqual(ss.ledger_add(self.stage, "1b")["k"], 1)

    def test_wait_turn_times_out_without_a_new_response(self) -> None:
        ss.ledger_add(self.stage, "1a")
        self.assertFalse(ss.wait_turn(self.stage, timeout_s=0, settle_s=0)["closed"])

    def test_wait_turn_records_the_active_set_at_close(self) -> None:
        ss.ledger_add(self.stage, "1a")
        with self.log.open("a", encoding="utf-8") as log:
            log.write("2026-12-19T10:01:00-08:00 context.modified source=model.response bytes=1\n"
                      "2026-12-19T10:01:00-08:00 thread.created thr_1 anchors=4 project=prj_1\n")
        self.stage.working_set.write_text('{"active_threads": ["thr_1"]}', encoding="utf-8")
        result = ss.wait_turn(self.stage, timeout_s=0, settle_s=0)
        self.assertEqual((result["closed"], result["responses"], result["active_threads"]), (True, 2, ["thr_1"]))
        turn = ss.read_turn(self.stage, ss.read_ledger(self.stage), 0)
        self.assertEqual((turn.active_threads, turn.active_source), (["thr_1"], "at turn close"))


class QueryEmbedLatencyTest(TempStage):
    def setUp(self) -> None:
        super().setUp()
        (self.stage.mempro_home / "logs").mkdir(parents=True)
        self.stage.capture.mkdir()

    def write_capture(self, stem: str, *, path: str, time: str, duration_ms: int, meta: bool = True) -> None:
        request = {"seq": int(stem), "time": time, "method": "POST", "path": path, "body": {"messages": []}}
        (self.stage.capture / f"{stem}.request.json").write_text(json.dumps(request), encoding="utf-8")
        if meta:
            body = {"status": 200, "headers": {}, "duration_ms": duration_ms}
            (self.stage.capture / f"{stem}.response.meta.json").write_text(json.dumps(body), encoding="utf-8")

    def run_verb(self) -> int:
        with patch.dict(os.environ, {"MEMPRO_STAGE_ROOT": str(self.stage.root.parent)}), \
                patch("sys.stdout", new_callable=io.StringIO), patch("sys.stderr", new_callable=io.StringIO):
            return ss.main(["query-embed-latency", self.stage.root.name])

    def test_classes_lines_by_chat_exchange_overlapped(self) -> None:
        # Chat window 18:00:04Z-18:00:07Z. The line stamped 10:00:05-08:00 ran 18:00:04.1-18:00:05 and
        # the one stamped 10:00:08 ran 18:00:05.9-18:00:08 at latest; each overlaps the window, the
        # second finishing after it. Capture 0002 has no response.
        self.write_capture("0001", path="/v1/chat/completions", time="2026-12-19T18:00:04.000000Z", duration_ms=3000)
        self.write_capture("0002", path="/v1/chat/completions", time="2026-12-19T18:01:00.000000Z", duration_ms=0,
                           meta=False)
        (self.stage.mempro_home / "logs" / "2026-12-19.log").write_text(
            "2026-12-19T10:00:05-08:00 recall.query-embed ms=900 outcome=ok\n"
            "2026-12-19T10:00:06-08:00 context.modified source=model.response bytes=1\n"
            "2026-12-19T10:00:08-08:00 recall.query-embed ms=2100 outcome=ok\n"
            "2026-12-19T10:00:20-08:00 recall.query-embed ms=1500 outcome=ok\n"
            "2026-12-19T10:00:30-08:00 recall.query-embed ms=2000 outcome=failed\n",
            encoding="utf-8",
        )
        self.assertEqual(self.run_verb(), 0)
        written = json.loads((self.stage.evidence / "query-embed-latency.json").read_text(encoding="utf-8"))
        self.assertEqual(written, {
            "during_chat": {"count": 2, "median_ms": 1500, "max_ms": 2100, "failed": 0},
            "outside_chat": {"count": 2, "median_ms": 1750, "max_ms": 2000, "failed": 1},
            "chat_exchanges_without_response": 1,
        })

    def test_refuses_a_stage_with_nothing_to_measure(self) -> None:
        log = self.stage.mempro_home / "logs" / "2026-12-19.log"
        embed = "2026-12-19T10:00:05-08:00 recall.query-embed ms=900 outcome=ok\n"
        other = "2026-12-19T10:00:06-08:00 context.modified source=model.response bytes=1\n"
        cases = {
            "no chat capture": (embed, False, "no chat exchange with a recorded response"),
            "no query-embed line": (other, True, "no recall.query-embed line"),
        }
        for label, (log_text, with_chat, expected) in cases.items():
            with self.subTest(label):
                log.write_text(log_text, encoding="utf-8")
                if with_chat:
                    self.write_capture("0001", path="/v1/chat/completions", time="2026-12-19T18:00:04.000000Z",
                                       duration_ms=3000)
                err = io.StringIO()
                with patch.dict(os.environ, {"MEMPRO_STAGE_ROOT": str(self.stage.root.parent)}), \
                        patch("sys.stdout", new_callable=io.StringIO), patch("sys.stderr", err):
                    self.assertEqual(ss.main(["query-embed-latency", self.stage.root.name]), 2)
                self.assertIn(expected, err.getvalue())
                self.assertFalse((self.stage.evidence / "query-embed-latency.json").exists())


if __name__ == "__main__":
    unittest.main()
