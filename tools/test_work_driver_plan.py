"""Hosted planning checks only. No driver or hardware qualification."""
import re
import unittest
from pathlib import Path


class DriverPlanTests(unittest.TestCase):
    def test_driver_parents_and_dependency_order(self):
        plan = Path("tasks/driver-acceptance.md").read_text(encoding="utf-8")
        rows = [line.strip("|").split("|") for line in plan.splitlines()
                if line.startswith("| DR")]
        expected = {f"DR{i:02}": "W01" if i in (1, 2, 3, 11) else
                    "W06" if i in (13, 15) else "W02" for i in range(1, 16)}
        seen = set()
        for row in rows:
            key, parent, needs, scope, proof = map(str.strip, row)
            self.assertNotIn(key, seen)
            self.assertEqual(expected[key], parent)
            if key == "DR01":
                self.assertEqual(needs, "baseline")
            else:
                self.assertLessEqual(set(needs.split(", ")), seen, key)
            self.assertTrue(scope and proof, key)
            seen.add(key)
        self.assertEqual(seen, set(expected))

    def test_driver_plan_visible_from_release_and_queue(self):
        for path in ("tasks/windows-driver-001.md", "tasks/todo.md",
                     "ROADMAP.md", "RELEASE_GATES.md"):
            with self.subTest(path=path):
                text = Path(path).read_text(encoding="utf-8")
                link = re.search(r"\[DR01–DR15\]\(([^)]+)\)", text)
                self.assertIsNotNone(link)
                self.assertEqual(Path(path).parent / link[1],
                                 Path("tasks/driver-acceptance.md"))
