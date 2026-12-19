"""Tests for the recording relay: byte-faithful forwarding, secret redaction,
and incremental streaming."""

import http.client
import json
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from tools.test import capture_relay

SCRATCH = Path(__file__).resolve().parents[2] / ".devpro-temp"
TOKEN = "sk-relay-test-6f1c9a"
CHUNK_1 = b'data: {"delta": "first"}\n\n'
CHUNK_2 = b'data: {"delta": "second"}\n\ndata: [DONE]\n\n'


class FakeUpstream(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    received = []  # (path, headers, body) per request
    release_second_chunk = threading.Event()
    second_chunk_released = []

    def do_POST(self) -> None:
        body = self.rfile.read(int(self.headers["Content-Length"]))
        FakeUpstream.received.append((self.path, dict(self.headers.items()), body))
        if self.path.endswith("/stream"):
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Transfer-Encoding", "chunked")
            self.end_headers()
            self.write_chunk(CHUNK_1)
            FakeUpstream.second_chunk_released.append(FakeUpstream.release_second_chunk.wait(5))
            self.write_chunk(CHUNK_2)
            self.wfile.write(b"0\r\n\r\n")
            return
        payload = b'{"ok": true}'
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def write_chunk(self, data: bytes) -> None:
        self.wfile.write(b"%x\r\n%s\r\n" % (len(data), data))
        self.wfile.flush()

    def log_message(self, format: str, *args) -> None:  # noqa: A002 - BaseHTTPRequestHandler's signature
        pass


def serve_in_thread(server: ThreadingHTTPServer) -> threading.Thread:
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return thread


class CaptureRelayTest(unittest.TestCase):
    def setUp(self) -> None:
        FakeUpstream.received.clear()
        FakeUpstream.second_chunk_released.clear()
        FakeUpstream.release_second_chunk.clear()
        SCRATCH.mkdir(exist_ok=True)
        scratch = tempfile.TemporaryDirectory(dir=SCRATCH, prefix="capture-relay-test-")
        self.addCleanup(scratch.cleanup)
        self.out_dir = Path(scratch.name)

        upstream = ThreadingHTTPServer(("127.0.0.1", 0), FakeUpstream)
        upstream.daemon_threads = True
        relay = capture_relay.CaptureRelayServer(
            ("127.0.0.1", 0),
            upstream=f"http://127.0.0.1:{upstream.server_address[1]}/v1",
            out_dir=self.out_dir,
        )
        for server in (upstream, relay):
            thread = serve_in_thread(server)
            self.addCleanup(thread.join, 5)
            self.addCleanup(server.server_close)
            self.addCleanup(server.shutdown)
        self.relay_port = relay.server_address[1]

    def post(self, path: str, body: bytes) -> http.client.HTTPResponse:
        conn = http.client.HTTPConnection("127.0.0.1", self.relay_port, timeout=3)
        self.addCleanup(conn.close)
        conn.request(
            "POST",
            path,
            body=body,
            headers={"Content-Type": "application/json", "Authorization": f"Bearer {TOKEN}"},
        )
        return conn.getresponse()

    def test_json_body_forwarded_byte_identical_and_recorded_parsed(self) -> None:
        body = b'{"model": "m", "messages": [{"role": "user", "content": "caf\xc3\xa9"}],  "n": 1}'
        response = self.post("/v1/chat/completions", body)
        self.assertEqual(response.read(), b'{"ok": true}')

        path, _, received = FakeUpstream.received[0]
        self.assertEqual(path, "/v1/chat/completions")
        self.assertEqual(received, body)
        record = json.loads((self.out_dir / "0001.request.json").read_text(encoding="utf-8"))
        self.assertEqual(record["body"], json.loads(body))

    def test_authorization_forwarded_but_never_recorded(self) -> None:
        self.post("/v1/chat/completions", b"{}").read()

        _, headers, _ = FakeUpstream.received[0]
        self.assertEqual(headers["Authorization"], f"Bearer {TOKEN}")
        files = [path for path in self.out_dir.rglob("*") if path.is_file()]
        self.assertTrue(files)
        for path in files:
            self.assertNotIn(TOKEN, path.read_text(encoding="utf-8"), path.name)

    def test_stream_relayed_before_upstream_finishes(self) -> None:
        response = self.post("/v1/stream", b"{}")
        first = response.read1(len(CHUNK_1))
        FakeUpstream.release_second_chunk.set()
        rest = response.read()

        self.assertEqual(first, CHUNK_1)
        self.assertEqual(FakeUpstream.second_chunk_released, [True])
        self.assertEqual(first + rest, CHUNK_1 + CHUNK_2)


if __name__ == "__main__":
    unittest.main()
