"""Cross-check the offline Android directory against the tracked registry."""
import json
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class DirectoryTest(unittest.TestCase):
    def test_android_only(self):
        registry = json.loads((ROOT / "control/registry/directory.json").read_text(encoding="utf-8"))
        actual = json.loads((ROOT / "android/app/src/main/assets/android-games.json").read_text(encoding="utf-8"))
        expected = []
        for game in registry:
            if game["Android"]:
                self.assertRegex(game["Android"], r"^https://play\.google\.com/store/apps/details\?id=[A-Za-z0-9._]+$")
                expected.append(dict(pkg=game["Android"].split("=")[1],
                                     **{k: game[k] for k in ("Game", "Name", "Persian", "Alias", "Publisher")}))
        self.assertTrue(expected)
        self.assertEqual(len(expected), len({r["pkg"] for r in expected}))
        self.assertEqual(actual, expected)
