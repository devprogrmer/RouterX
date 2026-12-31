"""Hosted regression cases for the site, administration and security register."""
import json
import unittest
from pathlib import Path

import release_scope as scope
import skill_receipt_gate as gate


class TaskSkills(unittest.TestCase):
    def test_every_child_has_mapped_minimums(self):
        rules = json.loads(Path("tools/required_task_skills.json").read_text(encoding="utf-8"))
        guide = Path("tasks/site-admin-security.md").read_text(encoding="utf-8")
        self.assertEqual(set(rules), {f"J{i}" for i in range(44, 100)})
        for task, names in rules.items():
            with self.subTest(task=task):
                self.assertEqual(len(names), len(set(names)))
                self.assertIn(f"| {task} | {scope.ITEMS[task][0]} | {', '.join(names)} |", guide)
                applied = [dict(name=name, disposition="apply") for name in names]
                gate.check_task_skills(task, applied)
                for missing in names:
                    reduced = [x for x in applied if x["name"] != missing]
                    with self.assertRaisesRegex(ValueError, "missing required skills"):
                        gate.check_task_skills(task, reduced)
                    with self.assertRaisesRegex(ValueError, "missing required skills"):
                        gate.check_task_skills(task, reduced + [dict(name=missing, disposition="restricted")])

    def test_review_requires_parent_and_final_requires_complete_batch(self):
        verified = {owner for _, owner, _, _ in scope.ITEMS.values()}
        evidence = {key: {suite: "a" for suite in suites.split(",")}
                    for key, (_, _, suites, _) in scope.ITEMS.items() if int(key[1:]) >= 44}
        done = set(evidence)
        scope.validate_evidence(done, evidence)
        scope.validate_review_batch(done, verified)
        with self.assertRaisesRegex(ValueError, "missing owner"):
            scope.transition({}, {"J44": evidence["J44"]}, {})
        for missing in ("J44", "J52", "J60", "J98"):
            with self.assertRaisesRegex(ValueError, "incomplete security qualification"):
                scope.validate_review_batch(done - {missing}, verified)

    def test_planning_merge_preserves_separate_release_queues(self):
        deferred = {k for k, (_, _, _, version) in scope.ITEMS.items() if version != "0.0.1"}
        self.assertEqual(deferred, {f"J{i}" for i in range(19, 36)})
        self.assertEqual(set(scope.ITEMS), {f"J{i:02}" for i in range(1, 100)}
                         | {f"K{i:02}" for i in range(1, 5)}
                         | {f"Y{i:02}" for i in range(1, 33)} | {f"Q{i:02}" for i in range(1, 13)})
        # Neither a distribution nor an integration task can substitute for a security review.
        with self.assertRaisesRegex(ValueError, "incomplete security qualification"):
            scope.validate_review_batch({"J99", "K04", "Y32"}, {scope.ITEMS["J99"][1]})
