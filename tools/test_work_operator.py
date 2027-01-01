"""Hosted checks for first-release panel planning."""
import re
import unittest
from pathlib import Path

import release_scope as scope


class OperatorPlanningTests(unittest.TestCase):
    def test_first_release_operator_matrix(self):
        plan = Path("tasks/operator-automation.md").read_text(encoding="utf-8")
        rows = re.findall(r"^\| (OP\d+) \| (J\d+) \| ([^|]+) \| [^|]+ \|$", plan, re.M)
        self.assertEqual([r[0] for r in rows], [f"OP{i:02}" for i in range(1, 13)])
        self.assertEqual({r[1] for r in rows}, {f"J{i}" for i in range(52, 60)})
        mapped = set(re.findall(r"\bJ\d+\b", " ".join(r[2] for r in rows)))
        for i in range(19, 36):
            self.assertIn(f"J{i}", mapped)
            self.assertEqual(scope.ITEMS[f"J{i}"][-1], "0.0.1")
        packages = Path("tasks/future-releases.md").read_text(encoding="utf-8")
        self.assertEqual(len(re.findall(r"^- \[[ xX]\] ", packages, re.M)), 36)
        self.assertEqual(re.findall(r"^## (\S+) · J", packages, re.M), ["0.0.1"] * 8)
