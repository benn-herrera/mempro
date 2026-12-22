"""Tests for embed_corpus.py: its query texts are the ones recall forms for the same model."""

import json
import unittest

from tools.test import embed_corpus

PROMPT_DIR = embed_corpus.REPO_ROOT / "internal" / "prompt"
INSTRUCTIONS = PROMPT_DIR / "embedding-query-instructions.json"
CASES = PROMPT_DIR / "testdata" / "embedding-query-cases.jsonl"
QUERY = "why does the relay drop the last chunk"


class QueryTextTest(unittest.TestCase):
    def test_shared_cases(self) -> None:
        entries = json.loads(INSTRUCTIONS.read_text(encoding="utf-8"))
        for line in CASES.read_text(encoding="utf-8").splitlines():
            case = json.loads(line)
            if case["match"] is None:
                want = QUERY
            else:
                (entry,) = (e for e in entries if case["match"] in e["match"])
                want = entry["prefix"] + QUERY
            with self.subTest(case=case["name"]):
                self.assertEqual(embed_corpus.query_text(case["model"], QUERY), want)


class SlugTest(unittest.TestCase):
    def test_accented_title_slugs_to_its_ascii_topic_name(self) -> None:
        self.assertEqual(embed_corpus.slug("Schrödinger equation"), "schrodinger-equation")


if __name__ == "__main__":
    unittest.main()
