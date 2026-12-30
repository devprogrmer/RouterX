"""Cross-check the offline Android directory against the tracked registry."""
import json
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class DirectoryTest(unittest.TestCase):
    def test_dump_retries_without_reusing_a_stale_window(self):
        from hosted_adb import fresh_hierarchy
        from unittest.mock import patch
        paths = []

        def adb(*args):
            if args[1] == "uiautomator":
                paths.append(args[-1])
                return b"null root" if len(paths) == 1 else args[-1].encode()
            if args[1] == "cat":
                self.assertEqual(args[-1], paths[-1])
                return b"<broken" if len(paths) == 2 else b"<hierarchy><node/></hierarchy>"
            self.assertEqual(args, ("shell", "rm", "-f", paths[-1]))

        with patch("hosted_adb.time.sleep"):
            self.assertEqual(fresh_hierarchy(adb).tag, "hierarchy")
            self.assertEqual(len(set(paths)), 3)
            with self.assertRaises(RuntimeError):
                fresh_hierarchy(lambda *args: b"null root")

    def test_dump_retries_transient_adb_errors_without_reusing_output(self):
        from hosted_adb import fresh_hierarchy
        from unittest.mock import patch
        import subprocess
        paths, removed = [], []

        def adb(*args):
            if args[1] == "uiautomator":
                paths.append(args[-1])
                if len(paths) == 1:
                    raise subprocess.CalledProcessError(1, "dump")
                return args[-1].encode()
            if args[1] == "cat":
                if len(paths) == 2:
                    raise subprocess.CalledProcessError(1, "cat")
                return b"<hierarchy><node/></hierarchy>"
            self.assertEqual(args[1], "rm")
            removed.append(args[-1])

        with patch("hosted_adb.time.sleep"):
            self.assertEqual(fresh_hierarchy(adb).tag, "hierarchy")
        self.assertEqual(len(set(paths)), 3)
        self.assertEqual(removed, paths)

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
