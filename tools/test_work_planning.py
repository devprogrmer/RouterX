"""Hosted P02 checks. Planning references cannot confer acceptance."""
import re
import unittest
from pathlib import Path

import work_register as work
import release_scope as scope


class PlanningTests(unittest.TestCase):
    def test_queue_maps_once_within_release(self):
        queue = Path("tasks/todo.md").read_text(encoding="utf-8")
        mapping = Path("tasks/acceptance-map.md").read_text(encoding="utf-8")
        now, later = queue.split("## Extensions ·")
        active, future = mapping.split("## Later versions")
        # Only the reference columns confer coverage. Mentions in prose don't count.
        for source, table, column, size in ((now, active, 1, 101), (later, future, 2, 17)):
            expected = re.findall(r"^- \[[ xX]\] (\w+) ·", source, re.M)
            self.assertEqual(len(expected), size)
            self.assertEqual(len(set(expected)), size)
            cells = [row.split("|")[column] for row in table.splitlines()
                     if row.startswith("| ")]
            actual = re.findall(r"\b[A-Z]+\d+\b", " ".join(cells))
            self.assertCountEqual([key for key in actual if not key.startswith(("PAIR", "AUTO"))],
                                  expected)

    def test_pair_and_auto_are_ordered_and_separate(self):
        mapping = Path("tasks/acceptance-map.md").read_text(encoding="utf-8")
        preflight = Path("tasks/tunnel-preflight.md").read_text(encoding="utf-8")
        children = re.findall(r"^\| (?:FAB\d )?((?:PAIR|AUTO)\d+) \|", mapping, re.M)
        self.assertEqual(children, [f"PAIR{i}" for i in range(1, 9)] +
                         [f"AUTO{i}" for i in range(1, 8)])
        self.assertEqual(children, re.findall(r"^\d+\. \*\*((?:PAIR|AUTO)\d+) ·", preflight, re.M))

    def test_planning_cannot_replace_historical_criteria(self):
        original = work.git("show", f"{work.BASE}:{work.REGISTER}")
        current = work.REGISTER.read_text(encoding="utf-8").split(scope.TITLE)[0]
        before = work.criteria(original)
        rows = work.criteria(current)
        for key in ("W01", "W02", "W06", "E01", "E02", "Z01", "Z02", "Z03", "T04", "W03"):
            with self.subTest(key=key):
                self.assertEqual(rows[key][:2], before[key][:2])
                changed = current.replace(f"| {key} | {rows[key][-1]} |", f"| {key} | deferred |")
                self.assertNotEqual(changed, current)
                with self.assertRaisesRegex(ValueError, key):
                    work.criteria(changed)


    def test_multi_requires_child_proofs_and_matching_revisions(self):
        evidence = {k: {s: "a" for s in work.suites_for(k).split()}
                    for k in scope.MULTI_PREDECESSORS}
        scope.validate_evidence(set(evidence), evidence)
        for missing in ("J36", "J37", "J38", "J39", "J40", "J41", "J42"):
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                scope.validate_evidence(set(evidence) - {missing}, evidence)
        evidence["J43"]["android"] = "b"
        with self.assertRaises(ValueError):
            scope.validate_evidence(set(evidence), evidence)

