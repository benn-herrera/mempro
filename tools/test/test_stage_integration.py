"""Tests for the live-session stage scripts: stage-integration-test.sh's functions, run by
sourcing the script into bash, and the stage-tmux-up.sh and stage-tmux-down.sh scripts."""

import os
import shutil
import signal
import stat
import subprocess
import tempfile
import time
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
SCRIPT = SCRIPTS / "stage-integration-test.sh"
REPO = Path(__file__).resolve().parents[2]
SCRATCH = REPO / ".devpro-temp"
PROVIDER = "embedder"

COMMENTED = """{
  "provider": {
    "chat": {
      "options": { "apiKey": "fixture-not-a-key" }
    },
    /*
    "embedder": {
      "options": { "apiKey": "fixture-not-a-key" }
    }
    */
  }
}
"""

# COMMENTED with its `/*` and `*/` lines removed by hand.
UNCOMMENTED = """{
  "provider": {
    "chat": {
      "options": { "apiKey": "fixture-not-a-key" }
    },
    "embedder": {
      "options": { "apiKey": "fixture-not-a-key" }
    }
  }
}
"""

ABSENT = """{
  "provider": {
    "chat": {
      "options": { "apiKey": "fixture-not-a-key" }
    }
  }
}
"""


class ScratchTest(unittest.TestCase):
    def setUp(self) -> None:
        SCRATCH.mkdir(exist_ok=True)
        self.tmp = tempfile.TemporaryDirectory(dir=SCRATCH)

    def tearDown(self) -> None:
        self.tmp.cleanup()


class StageTreeTest(ScratchTest):
    def test_directory_without_env_sh_is_refused_and_left_in_place(self) -> None:
        # Fails on an unguarded rm -rf.
        stage = Path(self.tmp.name) / "not-a-stage"
        stage.mkdir()
        kept = stage / "kept.txt"
        kept.write_text("kept\n", encoding="utf-8")
        # HOME under scratch: an unguarded stage_tree would copy HOME's opencode config.
        result = subprocess.run(
            ["bash", "-c", '. "$1"; stage_tree "$2"', "bash", str(SCRIPT), str(stage)],
            env={**os.environ, "HOME": self.tmp.name},
            stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(str(stage), result.stderr)
        self.assertEqual(kept.read_text(encoding="utf-8"), "kept\n")


class CheckInputsTest(ScratchTest):
    def test_relative_stage_root_is_refused_naming_it(self) -> None:
        # Fails on a check_inputs that accepts a relative root, which resolves inside the repository.
        result = subprocess.run(
            ["bash", "-c", '. "$1"; check_inputs recall-test', "bash", str(SCRIPT)],
            env={**os.environ, "MEMPRO_STAGE_ROOT": "mempro-test"},
            stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("MEMPRO_STAGE_ROOT", result.stderr)


    def test_stage_root_inside_the_repository_is_refused(self) -> None:
        # Fails on no check, and on a check refusing every root.
        env = {k: v for k, v in os.environ.items() if k != "MEMPRO_LIVE_URL"}
        for root, refused in ((Path(self.tmp.name) / "stages", True),
                              (REPO.parent / "mempro-test-check", False)):
            with self.subTest(root=str(root)):
                result = subprocess.run(
                    ["bash", "-c", '. "$1"; check_inputs recall-test', "bash", str(SCRIPT)],
                    env={**env, "MEMPRO_STAGE_ROOT": str(root)},
                    stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30)
                if refused:
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn("lies inside the repository", result.stderr)
                else:
                    self.assertNotIn("lies inside the repository", result.stderr)
                    self.assertIn("MEMPRO_LIVE_URL", result.stderr)


def pids_gone(pids: list[str]) -> bool:
    return all(subprocess.run(["ps", "-p", pid], stdin=subprocess.DEVNULL,
                              stdout=subprocess.DEVNULL).returncode != 0 for pid in pids)


@unittest.skipUnless(shutil.which("tmux"), "tmux not on PATH")
class StageTmuxDownTest(ScratchTest):
    def setUp(self) -> None:
        super().setUp()
        self.env = {k: v for k, v in os.environ.items() if k != "TMUX"}
        self.env.update(TMUX_TMPDIR=self.tmp.name, SHELL="/bin/sh")
        self.pids: list[str] = []

    def tearDown(self) -> None:
        # Before the temp dir goes: the server's socket lives in it.
        try:
            self.reap()
        finally:
            super().tearDown()

    def tmux(self, *args: str) -> subprocess.CompletedProcess:
        return subprocess.run(["tmux", "-f", "/dev/null", "-L", "t", *args], env=self.env,
                              stdin=subprocess.DEVNULL, capture_output=True, text=True,
                              timeout=30)

    def pane_tree(self) -> list[str]:
        queue = self.tmux("list-panes", "-a", "-F", "#{pane_pid}").stdout.split()
        tree = []
        while queue:
            pid = queue.pop(0)
            tree.append(pid)
            queue += subprocess.run(["pgrep", "-P", pid], stdin=subprocess.DEVNULL,
                                    capture_output=True, text=True).stdout.split()
        return tree

    def reap(self) -> None:
        for pid in self.pids:
            try:
                os.kill(int(pid), signal.SIGKILL)
            except ProcessLookupError:
                pass
        self.tmux("kill-server")
        deadline = time.monotonic() + 10
        while not pids_gone(self.pids) and time.monotonic() < deadline:
            time.sleep(0.1)
        self.assertTrue(pids_gone(self.pids), f"pane processes survive cleanup: {self.pids}")

    def test_pane_process_ignoring_hup_is_ended(self) -> None:
        # Fails on a SIGHUP-only teardown: the sleep ignores HUP and outlives the server.
        started = self.tmux("new-session", "-d", "-s", "t", "trap '' HUP; sleep 600")
        self.assertEqual(started.returncode, 0, started.stderr)
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            self.pids = self.pane_tree()
            comms = subprocess.run(["ps", "-o", "comm=", "-p", ",".join(self.pids)],
                                   stdin=subprocess.DEVNULL, capture_output=True,
                                   text=True).stdout.split()
            if any(Path(c).name == "sleep" for c in comms):
                break
            time.sleep(0.1)
        else:
            self.fail(f"pane never started sleep: {self.pids}")
        result = subprocess.run([str(SCRIPTS / "stage-tmux-down.sh"), "t"], env=self.env,
                                stdin=subprocess.DEVNULL, capture_output=True, text=True,
                                timeout=60)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue(pids_gone(self.pids), f"pane processes alive: {self.pids}")


class StageTmuxUpTest(ScratchTest):
    def test_missing_tmux_is_named(self) -> None:
        # Fails on no check: the script goes on to name the missing tmux-up.command.
        path = "/usr/bin:/bin"
        if shutil.which("tmux", path=path):
            self.skipTest(f"tmux found on {path}")
        result = subprocess.run(
            ["bash", str(SCRIPTS / "stage-tmux-up.sh"), str(Path(self.tmp.name) / "no-stage"), "t"],
            env={**os.environ, "PATH": path},
            stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30)
        self.assertEqual(result.returncode, 1)
        self.assertIn("stage-tmux-up: tmux not found on PATH", result.stderr)


class DeclareEmbeddingProviderTest(ScratchTest):
    def setUp(self) -> None:
        super().setUp()
        self.fixture = Path(self.tmp.name) / "opencode.jsonc"

    def declare(self, text: str) -> subprocess.CompletedProcess:
        self.fixture.write_text(text, encoding="utf-8")
        self.fixture.chmod(0o600)
        return subprocess.run(
            ["bash", "-c", '. "$1"; umask 022; declare_embedding_provider "$2"', "bash",
             str(SCRIPT), str(self.fixture)],
            env={**os.environ, "MEMPRO_LIVE_EMBEDDING_PROVIDER": PROVIDER},
            stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30)

    def test_commented_provider_is_uncommented_and_file_stays_private(self) -> None:
        # Fails on a rewrite that takes the umask's mode (0644), or drops other lines.
        result = self.declare(COMMENTED)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.fixture.read_text(encoding="utf-8"), UNCOMMENTED)
        self.assertEqual(stat.S_IMODE(self.fixture.stat().st_mode), 0o600)

    def test_declared_provider_is_left_as_is(self) -> None:
        # Fails on a transform that rewrites a provider declared outside a comment.
        result = self.declare(UNCOMMENTED)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.fixture.read_text(encoding="utf-8"), UNCOMMENTED)

    def test_absent_provider_fails_naming_it(self) -> None:
        # Fails on a transform that writes a file anyway.
        result = self.declare(ABSENT)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(PROVIDER, result.stderr)
        self.assertEqual(self.fixture.read_text(encoding="utf-8"), ABSENT)


if __name__ == "__main__":
    unittest.main()
