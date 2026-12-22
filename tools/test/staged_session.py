#!/usr/bin/env python3
"""Readers and waits for a live session run against a stage built by
`just stage-integration-test NAME` (`../mempro-test/NAME/`, given as `$MEMPRO_STAGE_ROOT/NAME`).

The stage's records, as read here:
  mempro-home/logs/*.log      mempro's log; the day files read in name order as one log
  mempro-home/working-set.json  `active_threads`, the active set, most recently engaged first
  `bin/mempro thread show ID`  a thread's registry record, run with the stage's HOME and MEMPRO_HOME
  capture/NNNN.request.json   the relay's record of each exchange (tools/test/capture_relay.py)
  user-home/.local/share/opencode/opencode*.db  opencode's database (read-only)
A composed request is one whose leading system messages hold the line in
internal/prompt/topic-tag-marker.txt.

The driver keeps a turn ledger, `ledger.jsonl`, one line per prompt sent:
  {"k": <index from 0>, "id": <prompt id>, "text": <prompt text or null>, "mark": <baselines>}
`ledger-add` writes a line, taking the baselines (`mark`) at that moment, so it runs just
before the prompt is sent. A turn's records are those between its mark and the next entry's.
`wait-turn` waits for the newest entry's turn to close and writes the active set at that
moment to `evidence/turn-<k>.close.json`. `query-embed-latency` writes its summary to
`evidence/query-embed-latency.json`, classing each embed by whether a chat exchange overlapped it; it
reads each capture's NNNN.response.meta.json `duration_ms` beside the request's `time`, and refuses
a stage with no chat exchange recorded a response or no `recall.query-embed` line.

Stdlib only; Python 3.12 floor.
"""

import argparse
import json
import os
import re
import sqlite3
import statistics
import subprocess
import sys
import time
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import datetime, timedelta
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
MEMPRO_BIN = REPO / "bin" / "mempro"
# `mempro thread show` exits 2 for an id no thread has, 1 for any other failure.
THREAD_NOT_FOUND_EXIT = 2
THREAD_SHOW_TIMEOUT_S = 60

RESPONSE_MARKER = "context.modified source=model.response"
TOPIC_TAG_MARKER = (REPO / "internal" / "prompt" / "topic-tag-marker.txt").read_text(encoding="utf-8").strip()
MATCH_FIRE_PATHS = {
    "spine.match-fire": "symbolic",
    "spine.embed-match-fire": "embed",
    "spine.intra-match-fire": "intra",
}
TURN_EVENT_PREFIXES = ("thread.", "recall.accept", "recall.query-embed") + tuple(MATCH_FIRE_PATHS)
# SPEC §5.1.2: the tag is searched for within the response's first 64 lines or 8 KiB.
TAG_SCAN_LINES = 64
TAG_SCAN_BYTES = 8192
POLL_S = 3


class StageError(Exception):
    """The stage or its ledger is missing something a reading needs."""


@dataclass(frozen=True)
class Stage:
    root: Path

    @property
    def project(self) -> Path:
        return self.root / "project"

    @property
    def retired(self) -> Path:
        return self.root / "retired"

    @property
    def capture(self) -> Path:
        return self.root / "capture"

    @property
    def mempro_home(self) -> Path:
        return self.root / "mempro-home"

    @property
    def working_set(self) -> Path:
        return self.mempro_home / "working-set.json"

    @property
    def user_home(self) -> Path:
        return self.root / "user-home"

    @property
    def ledger(self) -> Path:
        return self.root / "ledger.jsonl"

    @property
    def evidence(self) -> Path:
        return self.root / "evidence"

    def log_files(self) -> list[Path]:
        return sorted((self.mempro_home / "logs").glob("*.log"))

    def close_snapshot(self, k: int) -> Path:
        return self.evidence / f"turn-{k}.close.json"

    def db_path(self) -> Path | None:
        """opencode's database; its file name follows the build, so the newest match wins."""
        candidates = list((self.user_home / ".local/share/opencode").glob("opencode*.db"))
        return max(candidates, key=lambda p: p.stat().st_mtime) if candidates else None


def stage_for(name: str) -> Stage:
    root = os.environ.get("MEMPRO_STAGE_ROOT")
    if not root:
        raise StageError("MEMPRO_STAGE_ROOT is unset or empty; run through the justfile's recipes, which set it")
    if not Path(root).is_absolute():
        raise StageError(
            f"MEMPRO_STAGE_ROOT '{root}' must be an absolute path; run through the justfile's recipes, which set it"
        )
    stage = Stage(Path(root) / name)
    if not stage.root.is_dir():
        raise StageError(f"no stage at {stage.root}; run `just stage-integration-test {name}`")
    return stage


# ---- mempro log ----


def read_log(stage: Stage) -> list[str]:
    lines: list[str] = []
    for path in stage.log_files():
        lines.extend(path.read_text(encoding="utf-8").splitlines())
    return lines


def line_event(line: str) -> str:
    parts = line.split(" ", 2)
    return parts[1] if len(parts) > 1 else ""


def response_count(lines: list[str]) -> int:
    return sum(RESPONSE_MARKER in line for line in lines)


def read_active_threads(stage: Stage) -> list[str] | None:
    if not stage.working_set.is_file():
        return None
    return json.loads(stage.working_set.read_text(encoding="utf-8")).get("active_threads") or []


def thread_show(stage: Stage, thread: str) -> tuple[str, dict] | None:
    """`mempro thread show THREAD` against the stage, as env.sh runs mempro: the verb's
    output line with its parsed record, or None when no thread has the id. Any other failure,
    including output that is not one JSON object, raises StageError."""
    env = dict(os.environ, HOME=str(stage.user_home), MEMPRO_HOME=str(stage.mempro_home))
    try:
        result = subprocess.run(
            [str(MEMPRO_BIN), "thread", "show", thread],
            env=env, stdin=subprocess.DEVNULL, capture_output=True, text=True, encoding="utf-8",
            timeout=THREAD_SHOW_TIMEOUT_S, check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        raise StageError(f"cannot run {MEMPRO_BIN} thread show {thread}: {error}") from error
    if result.returncode == THREAD_NOT_FOUND_EXIT:
        return None
    if result.returncode != 0:
        raise StageError(f"{MEMPRO_BIN} thread show {thread} exited {result.returncode}: {result.stderr.strip()}")
    line = result.stdout.strip()
    try:
        record = json.loads(line)
    except json.JSONDecodeError as error:
        raise StageError(f"{MEMPRO_BIN} thread show {thread} printed output that is not JSON: {line!r}") from error
    if not isinstance(record, dict):
        raise StageError(f"{MEMPRO_BIN} thread show {thread} printed output that is not a JSON object: {line!r}")
    return line, record


# ---- captures ----


@dataclass
class Capture:
    number: int
    path: str
    body: object

    @property
    def messages(self) -> list:
        return self.body.get("messages") or [] if isinstance(self.body, dict) else []

    @property
    def is_chat(self) -> bool:
        return self.path.split("?", 1)[0].endswith("/chat/completions") and isinstance(self.body, dict)

    @property
    def system_count(self) -> int:
        """The working set: the run of `system` messages at the head of the request."""
        count = 0
        for message in self.messages:
            if message.get("role") != "system":
                break
            count += 1
        return count

    @property
    def is_composed(self) -> bool:
        head = self.messages[: self.system_count]
        return self.is_chat and any(TOPIC_TAG_MARKER in message_text(m) for m in head)

    @property
    def tool_names(self) -> list[str]:
        tools = self.body.get("tools") or [] if isinstance(self.body, dict) else []
        return [t.get("function", {}).get("name", "") for t in tools]


def message_text(message: dict) -> str:
    content = message.get("content")
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "\n".join(part.get("text", "") for part in content if isinstance(part, dict))
    return ""


def capture_number(path: Path) -> int:
    return int(path.name.split(".", 1)[0])


def highest_capture(stage: Stage) -> int:
    return max((capture_number(p) for p in stage.capture.glob("*.request.json")), default=0)


def read_captures(stage: Stage, *, above: int, through: int | None) -> list[Capture]:
    captures = []
    for path in sorted(stage.capture.glob("*.request.json"), key=capture_number):
        number = capture_number(path)
        if number <= above or (through is not None and number > through):
            continue
        record = json.loads(path.read_text(encoding="utf-8"))
        captures.append(Capture(number, record.get("path", ""), record.get("body")))
    return captures


# ---- text matching, CARRIES and HISTORY ----

Matcher = Callable[[str], str | None]


def text_matcher(pattern: str, *, regex: bool) -> Matcher:
    """A matcher returns the first line of a text that holds the pattern, or None."""
    compiled = re.compile(pattern) if regex else None

    def match(text: str) -> str | None:
        for line in text.splitlines():
            if (compiled.search(line) if compiled else pattern in line):
                return line.strip()
        return None

    return match


def carries(composed: list[Capture], match: Matcher) -> dict:
    """CARRIES(turn, text) over a turn's composed requests, in capture order.

    yes: the working set of the first composed request holds the text; no: no message
    of any composed request holds it; undetermined otherwise, or with no composed request.
    """
    numbers = [c.number for c in composed]
    if not composed:
        return {"answer": "undetermined", "captures": numbers, "quote": None, "where": None}
    first = composed[0]
    for message in first.messages[: first.system_count]:
        quote = match(message_text(message))
        if quote is not None:
            return {"answer": "yes", "captures": numbers, "quote": quote, "where": f"{first.number} working set"}
    for capture in composed:
        for index, message in enumerate(capture.messages):
            quote = match(message_text(message))
            if quote is not None:
                where = f"{capture.number} message {index} ({message.get('role')})"
                return {"answer": "undetermined", "captures": numbers, "quote": quote, "where": where}
    return {"answer": "no", "captures": numbers, "quote": None, "where": None}


def history(composed: list[Capture]) -> dict:
    """HISTORY(turn): the messages between the working set and the turn's own prompt (the
    last message) of the turn's first composed request."""
    if not composed:
        return {"capture": None, "messages": None, "last_is_user": None}
    first = composed[0]
    messages = first.messages
    slot = messages[first.system_count : -1] if messages else []
    return {
        "capture": first.number,
        "messages": [{"role": m.get("role"), "text": message_text(m)} for m in slot],
        "last_is_user": bool(messages) and messages[-1].get("role") == "user",
    }


# ---- topic tag ----

# The memory service's patterns (internal/prompt/parser.go), applied line by line; Go's
# `\s` and `\d` are ASCII, hence re.ASCII. Anchors are reported as written: the service
# normalizes them, the grader does not.
_TAG = re.compile(r"^\s*\*topic:\s*([^\[]+?)\s*\[([^\]]*)\]\s*\*\s*$", re.ASCII)
_BARE_NEW_TOPIC = re.compile(r"^\s*\*new-topic\*\s*\[([^\]]*)\]\s*$", re.ASCII)
_THREAD_ENTRY = re.compile(r"thr_\d+|\*new-topic\*?", re.ASCII)


def _split_list(text: str) -> list[str]:
    return [entry.strip() for entry in text.split(",") if entry.strip()]


def _thread_list(text: str) -> list[str] | None:
    """A tag's thread list, or None when any entry is empty or not a thread."""
    threads = [entry.strip() for entry in text.split(",")]
    if not all(_THREAD_ENTRY.fullmatch(t) for t in threads):
        return None
    return ["*new-topic*" if t == "*new-topic" else t for t in threads]


def find_topic_tag(text: str) -> dict | None:
    """The first topic-tag line within the leading scan window (SPEC §5.1.2), as
    {"line", "threads", "anchors"}; `*new-topic` reads as `*new-topic*`."""
    window = text.encode("utf-8")[:TAG_SCAN_BYTES].decode("utf-8", errors="ignore")
    for raw in window.split("\n")[:TAG_SCAN_LINES]:
        bare = _BARE_NEW_TOPIC.match(raw)
        if bare:
            return {"line": raw.strip(), "threads": ["*new-topic*"], "anchors": _split_list(bare[1])}
        tag = _TAG.match(raw)
        threads = _thread_list(tag[1]) if tag else None
        if threads:
            return {"line": raw.strip(), "threads": threads, "anchors": _split_list(tag[2])}
    return None


# ---- opencode database ----


@dataclass
class TurnMessages:
    session_id: str
    text_parts: list[str] = field(default_factory=list)
    tool_calls: list[dict] = field(default_factory=list)

    @property
    def assistant_text(self) -> str:
        return "\n".join(self.text_parts)


def open_db(path: Path) -> sqlite3.Connection:
    return sqlite3.connect(f"{path.resolve().as_uri()}?mode=ro", uri=True)


def read_turn_messages(db: Path, *, since_ms: int, until_ms: int | None) -> TurnMessages | None:
    """The turn whose prompt is the first user message created after since_ms (and before
    until_ms): its assistant text parts and tool calls, up to the session's next user message."""
    with open_db(db) as conn:
        row = conn.execute(
            "select session_id, seq from session_message where type='user' and time_created>?"
            " and (? is null or time_created<?) order by time_created, seq limit 1",
            (since_ms, until_ms, until_ms),
        ).fetchone()
        if row is None:
            return None
        session_id, first_seq = row
        (end_seq,) = conn.execute(
            "select min(seq) from session_message where session_id=? and type='user' and seq>?",
            (session_id, first_seq),
        ).fetchone()
        parts = conn.execute(
            "select p.type, p.data from session_part p join session_message m on m.id=p.message_id"
            " where m.session_id=? and m.type='assistant' and m.seq>? and (? is null or m.seq<?)"
            " order by m.seq, p.ordinal",
            (session_id, first_seq, end_seq, end_seq),
        ).fetchall()
    turn = TurnMessages(session_id)
    for part_type, data in parts:
        part = json.loads(data)
        if part_type == "text":
            turn.text_parts.append(part.get("text", ""))
        elif part_type == "tool":
            turn.tool_calls.append({"name": part.get("name"), "input": part.get("state", {}).get("input")})
    return turn


# ---- ledger ----


def take_mark(stage: Stage) -> dict:
    lines = read_log(stage)
    return {
        "time": time.time(),
        "log_lines": len(lines),
        "responses": response_count(lines),
        "capture": highest_capture(stage),
    }


def read_ledger(stage: Stage) -> list[dict]:
    if not stage.ledger.is_file():
        return []
    return [json.loads(line) for line in stage.ledger.read_text(encoding="utf-8").splitlines() if line.strip()]


def ledger_add(stage: Stage, prompt_id: str, *, text: str | None = None) -> dict:
    entry = {"k": len(read_ledger(stage)), "id": prompt_id, "text": text, "mark": take_mark(stage)}
    with stage.ledger.open("a", encoding="utf-8") as ledger:
        ledger.write(json.dumps(entry, ensure_ascii=False) + "\n")
    return entry


def ledger_entry(ledger: list[dict], k: int | None) -> dict:
    if not ledger:
        raise StageError("the ledger is empty; `ledger-add` runs before each prompt is sent")
    if k is None:
        return ledger[-1]
    if not 0 <= k < len(ledger):
        raise StageError(f"no ledger entry {k}; entries are 0..{len(ledger) - 1}")
    return ledger[k]


# ---- one turn ----


@dataclass
class TurnReadout:
    k: int
    prompt_id: str
    span_start: int
    span: list[str]
    composed: list[Capture]
    other_chat: list[Capture]
    messages: TurnMessages | None
    active_threads: list[str] | None
    active_source: str

    @property
    def session_id(self) -> str | None:
        return self.messages.session_id if self.messages else None

    @property
    def tool_calls(self) -> list[dict]:
        return self.messages.tool_calls if self.messages else []

    @property
    def assistant_text(self) -> str:
        return self.messages.assistant_text if self.messages else ""

    @property
    def tag(self) -> dict | None:
        return find_topic_tag(self.assistant_text)

    def events(self, *prefixes: str) -> list[str]:
        return [line for line in self.span if line_event(line).startswith(prefixes or TURN_EVENT_PREFIXES)]

    def recall_accepts(self) -> list[dict]:
        accepts = []
        for line in self.events("recall.accept"):
            fields = dict(re.findall(r"(\w+)=(\S+)", line))
            accepts.append({"thread": fields.get("thr"), "layers": fields.get("layers"), "at": fields.get("at"), "line": line})
        return accepts

    def match_fires(self) -> list[dict]:
        fires = []
        for line in self.span:
            event = line_event(line)
            if event in MATCH_FIRE_PATHS:
                details = line.split(" ", 2)[2] if line.count(" ") >= 2 else ""
                score = re.search(r"score=(\S+)", details)
                fires.append({
                    "path": MATCH_FIRE_PATHS[event],
                    "thread": details.split(" ", 1)[0],
                    "score": score.group(1) if score else None,
                    "line": line,
                })
        return fires

    def last_response_index(self) -> int | None:
        """Index in the whole log of the turn's last model.response line."""
        hits = [i for i, line in enumerate(self.span) if RESPONSE_MARKER in line]
        return self.span_start + hits[-1] if hits else None

    def to_json(self) -> dict:
        return {
            "k": self.k,
            "id": self.prompt_id,
            "session_id": self.session_id,
            "tag": self.tag,
            "events": self.events(),
            "recall_accepts": self.recall_accepts(),
            "match_fires": self.match_fires(),
            "active_threads": self.active_threads,
            "active_source": self.active_source,
            "captures": {
                "composed": [c.number for c in self.composed],
                "first_composed": self.composed[0].number if self.composed else None,
                "other_chat": [{"capture": c.number, "first_user": first_user_text(c)[:80]} for c in self.other_chat],
            },
            "tool_calls": self.tool_calls,
            "assistant_text": self.assistant_text,
            "log_span": {"from_line": self.span_start + 1, "lines": len(self.span)},
        }


def first_user_text(capture: Capture) -> str:
    return next((message_text(m) for m in capture.messages if m.get("role") == "user"), "")


def read_turn(stage: Stage, ledger: list[dict], k: int, *, log: list[str] | None = None) -> TurnReadout:
    entry = ledger_entry(ledger, k)
    following = ledger[k + 1]["mark"] if k + 1 < len(ledger) else None
    mark = entry["mark"]
    lines = read_log(stage) if log is None else log
    span_end = following["log_lines"] if following else len(lines)
    chats = [c for c in read_captures(stage, above=mark["capture"], through=following["capture"] if following else None) if c.is_chat]
    db = stage.db_path()
    messages = None
    if db is not None:
        messages = read_turn_messages(
            db,
            since_ms=int(mark["time"] * 1000),
            until_ms=int(following["time"] * 1000) if following else None,
        )
    snapshot = stage.close_snapshot(k)
    if snapshot.is_file():
        active, source = json.loads(snapshot.read_text(encoding="utf-8"))["active_threads"], "at turn close"
    else:
        active, source = read_active_threads(stage), "working-set.json now (no close snapshot)"
    return TurnReadout(
        k=k,
        prompt_id=entry["id"],
        span_start=mark["log_lines"],
        span=lines[mark["log_lines"] : span_end],
        composed=[c for c in chats if c.is_composed],
        other_chat=[c for c in chats if not c.is_composed],
        messages=messages,
        active_threads=active,
        active_source=source,
    )


# ---- waits and their status functions ----


def ready_status(lines: list[str], run: int) -> list[str] | None:
    """Service run `run` (1-based, counted by system.bootstrap lines): its bootstrap,
    session.plugin-connected and then recall.embed-ready lines, or None while incomplete."""
    starts = [i for i, line in enumerate(lines) if line_event(line) == "system.bootstrap"]
    if len(starts) < run:
        return None
    begin = starts[run - 1]
    end = starts[run] if len(starts) > run else len(lines)
    found = [lines[begin]]
    for wanted in ("session.plugin-connected", "recall.embed-ready"):
        index = next((i for i in range(begin + 1, end) if line_event(lines[i]) == wanted), None)
        if index is None:
            return None
        found.append(lines[index])
        begin = index
    return found


def run_lines(lines: list[str], run: int) -> list[str]:
    starts = [i for i, line in enumerate(lines) if line_event(line) == "system.bootstrap"]
    if len(starts) < run:
        return []
    return lines[starts[run - 1] : starts[run] if len(starts) > run else len(lines)]


def embedded_status(lines: list[str], *, thread: str, after_index: int) -> dict:
    """Whether a flush of `thread`'s vectors completed (`recall.indexed thr=THREAD`) after the
    log line at after_index, with no index error for it since. A failure is final: no later
    flush clears the error line."""
    later = lines[after_index + 1 :]
    errors = [line for line in later if re.search(rf"recall\.index-error embed {re.escape(thread)}\b", line)]
    indexed = [line for line in later if line_event(line) == "recall.indexed" and f"thr={thread}" in line.split()]
    if errors:
        status = "fail"
    elif indexed:
        status = "pass"
    else:
        status = "pending"
    return {"status": status, "since_line": lines[after_index], "indexed": indexed, "index_errors": errors}


def wait_turn(stage: Stage, *, timeout_s: float, settle_s: float) -> dict:
    """Wait until the newest ledger entry's turn closes: the model.response count passes the
    entry's baseline, then (up to settle_s) a thread.created/engaged line follows it and
    working-set.json is rewritten. Records the active set in the entry's close snapshot."""
    entry = ledger_entry(read_ledger(stage), None)
    mark = entry["mark"]
    deadline = time.monotonic() + timeout_s
    while True:
        lines = read_log(stage)
        count = response_count(lines)
        if count > mark["responses"]:
            break
        if time.monotonic() >= deadline:
            return {"closed": False, "responses": count, "k": entry["k"]}
        time.sleep(POLL_S)
    settle = time.monotonic() + settle_s
    while True:
        last = max(i for i, line in enumerate(lines) if RESPONSE_MARKER in line)
        thread_line = any(line_event(line) in ("thread.created", "thread.engaged") for line in lines[last + 1 :])
        ws_fresh = stage.working_set.is_file() and stage.working_set.stat().st_mtime > mark["time"]
        if (thread_line and ws_fresh) or time.monotonic() >= settle:
            break
        time.sleep(1)
        lines = read_log(stage)
    active = read_active_threads(stage)
    stage.evidence.mkdir(exist_ok=True)
    snapshot = {"active_threads": active, "responses": response_count(lines), "time": time.time()}
    stage.close_snapshot(entry["k"]).write_text(json.dumps(snapshot) + "\n", encoding="utf-8")
    return {
        "closed": True,
        "k": entry["k"],
        "responses": snapshot["responses"],
        "thread_line_seen": thread_line,
        "working_set_rewritten": ws_fresh,
        "active_threads": active,
    }


# ---- query-embed latency ----


def chat_windows(stage: Stage) -> tuple[list[tuple[datetime, datetime]], int]:
    """Each chat exchange's span, its request `time` to that plus its response's `duration_ms`,
    and the count of chat exchanges skipped for having no recorded response."""
    windows = []
    skipped = 0
    for path in sorted(stage.capture.glob("*.request.json"), key=capture_number):
        record = json.loads(path.read_text(encoding="utf-8"))
        if not Capture(capture_number(path), record.get("path", ""), record.get("body")).is_chat:
            continue
        meta = path.with_name(path.name.removesuffix(".request.json") + ".response.meta.json")
        if not meta.is_file():
            skipped += 1
            continue
        start = datetime.fromisoformat(record["time"])
        duration_ms = json.loads(meta.read_text(encoding="utf-8"))["duration_ms"]
        windows.append((start, start + timedelta(milliseconds=duration_ms)))
    return windows, skipped


def chat_overlaps(embed_start: datetime, embed_end: datetime, windows: list[tuple[datetime, datetime]]) -> bool:
    return any(start <= embed_end and embed_start <= end for start, end in windows)


def latency_summary(samples: list[tuple[int, str]]) -> dict:
    times = [ms for ms, _ in samples]
    return {
        "count": len(samples),
        "median_ms": statistics.median(times) if times else None,
        "max_ms": max(times, default=None),
        "failed": sum(outcome == "failed" for _, outcome in samples),
    }


def query_embed_latency(lines: list[str], windows: list[tuple[datetime, datetime]]) -> dict:
    """The log's `recall.query-embed` lines, classed by whether a chat exchange overlapped the
    embed, as count, median and maximum `ms` and `outcome=failed` count per class. The line is
    stamped in whole seconds when the embed returns, so the embed spans `at - ms` to `at + 1 s`."""
    classes: dict[str, list[tuple[int, str]]] = {"during_chat": [], "outside_chat": []}
    for line in lines:
        if line_event(line) != "recall.query-embed":
            continue
        fields = dict(re.findall(r"(\w+)=(\S+)", line))
        at = datetime.fromisoformat(line.split(" ", 1)[0])
        ms = int(fields["ms"])
        overlapped = chat_overlaps(at - timedelta(milliseconds=ms), at + timedelta(seconds=1), windows)
        classes[("during_chat" if overlapped else "outside_chat")].append((ms, fields.get("outcome", "")))
    return {name: latency_summary(samples) for name, samples in classes.items()}


def poll(check: Callable[[], dict | None], timeout_s: float) -> dict | None:
    deadline = time.monotonic() + timeout_s
    while True:
        result = check()
        if result is not None or time.monotonic() >= deadline:
            return result
        time.sleep(POLL_S)


# ---- CLI ----


def emit(payload: object) -> None:
    json.dump(payload, sys.stdout, indent=2, ensure_ascii=False)
    sys.stdout.write("\n")


def cmd_mark(args: argparse.Namespace) -> int:
    emit(take_mark(stage_for(args.name)))
    return 0


def cmd_ledger_add(args: argparse.Namespace) -> int:
    emit(ledger_add(stage_for(args.name), args.id, text=args.text))
    return 0


def cmd_turn_count(args: argparse.Namespace) -> int:
    print(response_count(read_log(stage_for(args.name))))
    return 0


def cmd_wait_turn(args: argparse.Namespace) -> int:
    result = wait_turn(stage_for(args.name), timeout_s=args.timeout, settle_s=args.settle)
    emit(result)
    return 0 if result["closed"] else 1


def cmd_wait_ready(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)

    def check() -> dict | None:
        found = ready_status(read_log(stage), args.run)
        return {"ready": True, "run": args.run, "lines": found} if found else None

    result = poll(check, args.timeout)
    if result:
        emit(result)
        return 0
    emit({"ready": False, "run": args.run, "run_lines": run_lines(read_log(stage), args.run)})
    return 1


def cmd_wait_embedded(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)
    ledger = read_ledger(stage)
    k = ledger_entry(ledger, args.entry)["k"]
    after = read_turn(stage, ledger, k).last_response_index()
    if after is None:
        raise StageError(f"ledger entry {k}'s turn has no model.response line")

    def check() -> dict | None:
        status = embedded_status(read_log(stage), thread=args.thread, after_index=after)
        return None if status["status"] == "pending" else status

    result = poll(check, args.timeout) or embedded_status(read_log(stage), thread=args.thread, after_index=after)
    emit(result)
    return 0 if result["status"] == "pass" else 1


def cmd_turn(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)
    ledger = read_ledger(stage)
    emit(read_turn(stage, ledger, ledger_entry(ledger, args.entry)["k"]).to_json())
    return 0


def cmd_carries(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)
    ledger = read_ledger(stage)
    turn = read_turn(stage, ledger, ledger_entry(ledger, args.entry)["k"])
    emit(carries(turn.composed, text_matcher(args.text, regex=args.regex)))
    return 0


def cmd_history(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)
    ledger = read_ledger(stage)
    turn = read_turn(stage, ledger, ledger_entry(ledger, args.entry)["k"])
    result = history(turn.composed)
    prompts = {e["text"]: e["k"] for e in ledger if e.get("text")}
    for message in result["messages"] or []:
        if message["role"] == "user":
            message["ledger_entry"] = prompts.get(message["text"].strip())
    emit(result)
    return 0


def cmd_query_embed_latency(args: argparse.Namespace) -> int:
    stage = stage_for(args.name)
    lines = read_log(stage)
    windows, skipped = chat_windows(stage)
    if not windows:
        raise StageError(f"no chat exchange with a recorded response under {stage.capture}")
    if not any(line_event(line) == "recall.query-embed" for line in lines):
        raise StageError(f"no recall.query-embed line in {stage.mempro_home / 'logs'}")
    result = query_embed_latency(lines, windows) | {"chat_exchanges_without_response": skipped}
    stage.evidence.mkdir(exist_ok=True)
    (stage.evidence / "query-embed-latency.json").write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
    emit(result)
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = parser.add_subparsers(dest="command", required=True)

    def command(name: str, handler: Callable[[argparse.Namespace], int], help_text: str) -> argparse.ArgumentParser:
        p = sub.add_parser(name, help=help_text, description=help_text)
        p.add_argument("name", help="stage name: $MEMPRO_STAGE_ROOT/NAME/ (../mempro-test/NAME/)")
        p.set_defaults(handler=handler)
        return p

    def with_entry(p: argparse.ArgumentParser) -> None:
        p.add_argument("--entry", type=int, help="ledger entry k (default: the newest)")

    command("mark", cmd_mark, "Print the current baselines: log lines, model.response count, highest capture.")
    p = command("ledger-add", cmd_ledger_add, "Append a ledger entry for a prompt about to be sent, with baselines taken now.")
    p.add_argument("id", help="prompt id")
    p.add_argument("--text", help="the prompt text, for matching it in history slots")
    command("turn-count", cmd_turn_count, "Print the log's model.response count.")
    p = command("wait-turn", cmd_wait_turn, "Wait for the newest ledger entry's turn to close; record its active set.")
    p.add_argument("--timeout", type=float, default=600)
    p.add_argument("--settle", type=float, default=30, help="seconds to wait for the thread line after the close")
    p = command("wait-ready", cmd_wait_ready, "Wait for service run N's bootstrap, plugin-connected, then embed-ready.")
    p.add_argument("--run", type=int, default=1, help="service run, counted by system.bootstrap lines")
    p.add_argument("--timeout", type=float, default=120)
    p = command("wait-embedded", cmd_wait_embedded, "Wait for THREAD's recall.indexed line after a turn's close.")
    p.add_argument("thread")
    with_entry(p)
    p.add_argument("--timeout", type=float, default=600)
    with_entry(command("turn", cmd_turn, "Print one turn's readout as JSON."))
    p = command("carries", cmd_carries, "CARRIES(turn, text): yes, no or undetermined, with captures read.")
    p.add_argument("--text", required=True)
    p.add_argument("--regex", action="store_true", help="TEXT is a Python regular expression, matched per line")
    with_entry(p)
    with_entry(command("history", cmd_history, "HISTORY(turn): the history slot of the turn's first composed request."))
    command("query-embed-latency", cmd_query_embed_latency,
            "Write recall.query-embed latency, classed by whether a chat exchange overlapped the embed, "
            "to evidence/query-embed-latency.json; refuse a stage with no chat response or no embed line.")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        return args.handler(args)
    except StageError as error:
        print(f"staged_session: {error}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
