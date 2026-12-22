"""Tests for stage-integration-test.sh's declare_embedding_provider, the rewrite of the
user's key-bearing opencode.jsonc, run by sourcing the script into bash."""

import os
import stat
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "stage-integration-test.sh"
SCRATCH = Path(__file__).resolve().parents[2] / ".devpro-temp"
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
