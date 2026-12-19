#!/usr/bin/env python3
"""Recording HTTP relay for model-in-the-loop test runs.

Point an OpenAI-compatible client's base URL at the relay; every request is
forwarded unchanged to the upstream and the traffic is written to the output
directory, so a test can read the exact request the model received.

Path mapping: the relay forwards the incoming path and query verbatim to the
upstream host, so the client's base URL carries the same path prefix as the
upstream URL. With `--upstream http://reaper.local:4000/v1`, point the client
at `http://127.0.0.1:PORT/v1`; relay `/v1/chat/completions` goes to
`http://reaper.local:4000/v1/chat/completions`.

Per exchange, numbered NNNN in arrival order:
  NNNN.request.json        seq, time, method, path, headers, body
  NNNN.response.txt        response body bytes as received (SSE text when streamed)
  NNNN.response.meta.json  status, headers, duration_ms
Authorization and any header whose name contains "key" or "token" are
forwarded but never written.

Stdlib only; Python 3.9 floor.
"""

import argparse
import http.client
import json
import logging
import signal
import sys
import threading
import time
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Dict, List, Tuple
from urllib.parse import urlsplit

log = logging.getLogger(__name__)

UPSTREAM_TIMEOUT_S = 600
READ_SIZE = 65536

# RFC 7230 section 6.1: per-connection headers, never forwarded by an intermediary.
HOP_BY_HOP = frozenset(
    {
        "connection",
        "keep-alive",
        "proxy-authenticate",
        "proxy-authorization",
        "te",
        "trailer",
        "transfer-encoding",
        "upgrade",
    }
)


def is_secret_header(name: str) -> bool:
    lowered = name.lower()
    return lowered == "authorization" or "key" in lowered or "token" in lowered


def redacted_headers(headers: List[Tuple[str, str]]) -> Dict[str, str]:
    return {name: value for name, value in headers if not is_secret_header(name)}


def recorded_body(body: bytes):
    """The body as parsed JSON when it is JSON, else as text."""
    text = body.decode("utf-8", errors="replace")
    try:
        return json.loads(text)
    except ValueError:
        return text


def write_json(path: Path, record: dict) -> None:
    path.write_text(json.dumps(record, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


class CaptureRelayServer(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, listen: Tuple[str, int], *, upstream: str, out_dir: Path) -> None:
        parts = urlsplit(upstream)
        if parts.scheme not in ("http", "https") or not parts.netloc:
            raise ValueError(f"upstream must be an http(s) URL, got {upstream!r}")
        self.upstream = upstream
        self.upstream_scheme = parts.scheme
        self.upstream_netloc = parts.netloc
        self.out_dir = out_dir
        self._seq = 0
        self._seq_lock = threading.Lock()
        super().__init__(listen, CaptureRelayHandler)

    def next_seq(self) -> int:
        with self._seq_lock:
            self._seq += 1
            return self._seq

    def upstream_connection(self) -> http.client.HTTPConnection:
        if self.upstream_scheme == "https":
            return http.client.HTTPSConnection(self.upstream_netloc, timeout=UPSTREAM_TIMEOUT_S)
        return http.client.HTTPConnection(self.upstream_netloc, timeout=UPSTREAM_TIMEOUT_S)


class CaptureRelayHandler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    server: CaptureRelayServer

    def do_GET(self) -> None:
        self.relay()

    do_POST = do_PUT = do_PATCH = do_DELETE = do_HEAD = do_OPTIONS = do_GET

    def relay(self) -> None:
        started = time.monotonic()
        seq = self.server.next_seq()
        stem = str(self.server.out_dir / f"{seq:04d}")
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        request_headers = list(self.headers.items())
        write_json(
            Path(f"{stem}.request.json"),
            {
                "seq": seq,
                "time": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%fZ"),
                "method": self.command,
                "path": self.path,
                "headers": redacted_headers(request_headers),
                "body": recorded_body(body),
            },
        )

        forward_headers = {
            name: value
            for name, value in request_headers
            if name.lower() not in HOP_BY_HOP and name.lower() != "host"
        }
        forward_headers["Host"] = self.server.upstream_netloc
        conn = self.server.upstream_connection()
        try:
            try:
                conn.request(self.command, self.path, body=body, headers=forward_headers)
                upstream = conn.getresponse()
            except OSError as exc:
                self.answer_unreachable(stem, started=started, error=exc)
                return
            self.relay_response(stem, upstream=upstream, started=started)
        finally:
            conn.close()

    def answer_unreachable(self, stem: str, *, started: float, error: OSError) -> None:
        log.error("upstream %s unreachable: %s", self.server.upstream, error)
        payload = f"capture-relay: upstream {self.server.upstream} unreachable: {error}\n".encode("utf-8")
        headers = [("Content-Type", "text/plain; charset=utf-8"), ("Content-Length", str(len(payload)))]
        Path(f"{stem}.response.txt").write_text(payload.decode("utf-8"), encoding="utf-8")
        self.send_response(502)
        for name, value in headers:
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(payload)
        self.write_meta(stem, status=502, headers=headers, started=started)

    def relay_response(self, stem: str, *, upstream: http.client.HTTPResponse, started: float) -> None:
        response_headers = upstream.getheaders()
        has_length = upstream.getheader("Content-Length") is not None
        chunked = not has_length and self.command != "HEAD" and upstream.status not in (204, 304)
        self.send_response(upstream.status, upstream.reason)
        for name, value in response_headers:
            if name.lower() not in HOP_BY_HOP:
                self.send_header(name, value)
        if chunked:
            self.send_header("Transfer-Encoding", "chunked")
        self.end_headers()

        # Body bytes are an opaque payload (possibly content-encoded); the
        # capture file holds them exactly as received.
        try:
            with open(f"{stem}.response.txt", "wb") as capture:
                while True:
                    data = upstream.read1(READ_SIZE)
                    if not data:
                        break
                    capture.write(data)
                    capture.flush()
                    if chunked:
                        self.wfile.write(b"%x\r\n%s\r\n" % (len(data), data))
                    else:
                        self.wfile.write(data)
                    self.wfile.flush()
            if chunked:
                self.wfile.write(b"0\r\n\r\n")
                self.wfile.flush()
        except OSError as exc:
            log.warning("exchange %s cut short: %s", stem, exc)
            self.close_connection = True
        finally:
            self.write_meta(stem, status=upstream.status, headers=response_headers, started=started)

    def write_meta(self, stem: str, *, status: int, headers: List[Tuple[str, str]], started: float) -> None:
        write_json(
            Path(f"{stem}.response.meta.json"),
            {
                "status": status,
                "headers": redacted_headers(headers),
                "duration_ms": round((time.monotonic() - started) * 1000),
            },
        )

    def log_message(self, format: str, *args) -> None:  # noqa: A002 - BaseHTTPRequestHandler's signature
        log.info("%s %s", self.address_string(), format % args)


def parse_listen(value: str) -> Tuple[str, int]:
    host, sep, port = value.rpartition(":")
    if not sep or not host or not port.isdigit():
        raise argparse.ArgumentTypeError(f"expected HOST:PORT, got {value!r}")
    return host, int(port)


def main() -> int:
    parser = argparse.ArgumentParser(
        description=__doc__.split("\n\n")[0],
        epilog=__doc__.split("\n\n", 1)[1],
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument("--listen", required=True, type=parse_listen, metavar="HOST:PORT")
    parser.add_argument("--upstream", required=True, metavar="URL", help="upstream base URL, e.g. http://reaper.local:4000/v1")
    parser.add_argument("--out", required=True, type=Path, metavar="DIR", help="capture directory (created if absent)")
    args = parser.parse_args()
    logging.basicConfig(level=logging.INFO, stream=sys.stderr, format="%(message)s")

    args.out.mkdir(parents=True, exist_ok=True)
    try:
        server = CaptureRelayServer(args.listen, upstream=args.upstream, out_dir=args.out)
    except ValueError as exc:
        parser.error(str(exc))
    except OSError as exc:
        log.error("capture-relay: cannot listen on %s:%d: %s", *args.listen, exc)
        return 1

    signal.signal(signal.SIGTERM, lambda signum, frame: sys.exit(0))
    host, port = server.server_address[:2]
    log.info("capture-relay listening on %s:%d -> %s", host, port, args.upstream)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
