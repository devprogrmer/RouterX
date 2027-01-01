"""Hosted checks for the RouterX planning counter."""
import unittest

from propose_version import propose


class VersionPlanTests(unittest.TestCase):
    def test_first_hundred_targets(self):
        current = "0.0.1"
        for i in range(2, 102):
            current = propose(current)
            self.assertEqual(current, f"{i // 100}.{i // 10 % 10}.{i % 10}")
        self.assertEqual(propose("1.9.9"), "2.0.0")
        self.assertEqual(propose("9.9.9"), "10.0.0")

    def test_candidates_keep_target_until_final(self):
        self.assertEqual(propose("0.0.9", "alpha"), "0.1.0-alpha.1")
        self.assertEqual(propose("0.1.0-alpha.9", "alpha"), "0.1.0-alpha.10")
        self.assertEqual(propose("0.1.0-alpha.10", "beta"), "0.1.0-beta.1")
        self.assertEqual(propose("0.1.0-beta.2", "rc"), "0.1.0-rc.1")
        self.assertEqual(propose("0.0.1-rc.1", "final"), "0.0.1")

    def test_ambiguous_or_invalid_proposals(self):
        for value, stage in [("0.0.1-rc.1", None), ("0.0.1-rc.1", "beta"),
                             ("0.0.1", "other"), ("0.0.10", None), ("0.10.0", None),
                             ("00.1.1", None), ("0.1.1-rc.0", "rc"), ("v0.0.1", None)]:
            with self.subTest(value=value, stage=stage), self.assertRaises(ValueError):
                propose(value, stage)
