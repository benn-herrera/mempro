"""Tests for embed_corpus.py: its query texts are the ones recall forms for the same model."""

import json
import unittest

from tools.test import embed_corpus

INSTRUCTIONS = embed_corpus.REPO_ROOT / "internal" / "prompt" / "embedding-query-instructions.json"
QUERY = "why does the relay drop the last chunk"


class QueryTextTest(unittest.TestCase):
    def test_each_entry_prefixes_the_query(self) -> None:
        for entry in json.loads(INSTRUCTIONS.read_text(encoding="utf-8")):
            model = f"Lab/{entry['match'].upper()}-8B"
            with self.subTest(model=model):
                self.assertEqual(embed_corpus.query_text(model, QUERY), entry["prefix"] + QUERY)

    def test_unmatched_model_leaves_the_query_unchanged(self) -> None:
        self.assertEqual(embed_corpus.query_text("nomic-embed-text", QUERY), QUERY)


class SlugTest(unittest.TestCase):
    def test_accented_title_slugs_to_its_ascii_topic_name(self) -> None:
        self.assertEqual(embed_corpus.slug("Schrödinger equation"), "schrodinger-equation")


if __name__ == "__main__":
    unittest.main()
