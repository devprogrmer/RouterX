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
        for source, table, column, size in ((now, active, 1, 149), (later, future, 2, 17)):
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


    def test_integration_map_and_gates(self):
        from unittest.mock import patch
        report = Path("docs/engineering/POST_U07.md").read_text(encoding="utf-8")
        entries = [line.split(" | ") for line in report.splitlines() if line.startswith("| Y")]
        self.assertCountEqual([row[0][2:] for row in entries], scope.LINKS)
        rows, evidence = {}, {}
        for row in entries:
            key = row[0][2:]
            ref, owner, suites, _ = scope.ITEMS[key]
            self.assertEqual(row[1], ref)
            self.assertCountEqual(row[2].split(), [owner, *scope.LINK_PREDECESSORS.get(key, ())])
            self.assertEqual(row[3], suites)
            self.assertTrue(row[4].startswith("routerx-") and len(row[6]) > 25 and len(row[7]) > 60)
            rows[owner] = ("group", "criterion", "V")
            evidence[key] = dict.fromkeys(suites.split(","), "a")
        scope.transition(rows, evidence, {})
        for key, suites in evidence.items():
            owner = scope.ITEMS[key][1]
            with self.subTest(owner=owner), self.assertRaises(ValueError):
                scope.transition(rows | {owner: ("group", "criterion", "P")}, evidence, {})
            for suite in suites:
                remaining = {k: v for k, v in suites.items() if k != suite}
                with self.subTest(key=key, suite=suite), self.assertRaises(ValueError):
                    scope.transition(rows, evidence | {key: remaining}, {})
                if remaining:
                    with self.assertRaises(ValueError):
                        scope.transition(rows, evidence | {key: suites | {suite: "b"}}, {})
            for parent in scope.LINK_PREDECESSORS.get(key, ()):
                with self.subTest(key=key, parent=parent), self.assertRaises(ValueError):
                    scope.transition(rows, {k: v for k, v in evidence.items() if k != parent}, {})
        with patch.dict(scope.LINK_PREDECESSORS, Y04={"Y05"}), self.assertRaises(ValueError):
            scope.catalog()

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


    def test_first_release_mcp_contract(self):
        from unittest.mock import patch
        ids = {f"Q{i:02}" for i in range(1, 13)}
        self.assertEqual(set(scope.MCP_PREDECESSORS), ids)
        self.assertEqual(set().union(*scope.MCP_PREDECESSORS.values()), ids - {"Q12"})
        mapping = Path("tasks/acceptance-map.md").read_text(encoding="utf-8").split("## Later versions")[0]
        queue = Path("tasks/todo.md").read_text(encoding="utf-8").split("## Extensions ·")[0]
        rows, evidence = {}, {}
        for key in sorted(ids):
            ref, owner, suites, version = scope.ITEMS[key]
            self.assertEqual(version, "0.0.1")
            parents = " ".join([owner, *sorted(scope.MCP_PREDECESSORS[key])])
            self.assertIn(f"| {ref} | {key} · {parents} |", mapping)
            self.assertIn(f" · {suites} |", next(line for line in mapping.splitlines()
                                                if line.startswith(f"| {ref} |")))
            self.assertIn(f"Requires {parents}.", next(line for line in queue.splitlines()
                                                      if line[6:].startswith(f"{ref} · {key} ·")))
            rows[owner] = ("group", "criterion", "V")
            evidence[key] = dict.fromkeys(suites.split(","), "a")
        scope.transition(rows, evidence, {})
        for key in ids:
            ref, owner, suites, _ = scope.ITEMS[key]
            with self.subTest(key=key), self.assertRaises(ValueError):
                scope.transition(rows | {owner: ("group", "criterion", "P")}, evidence, {})
            with patch.dict(scope.ITEMS, {key: (ref, owner, suites, "0.1.0")}):
                with self.assertRaises(ValueError):
                    scope.catalog()
            for parent in scope.MCP_PREDECESSORS[key]:
                with self.assertRaises(ValueError):
                    scope.transition(rows, {k: v for k, v in evidence.items() if k != parent}, {})
            for suite in evidence[key]:
                with self.assertRaises(ValueError):
                    scope.transition(rows, evidence | {key: {s: "a" for s in evidence[key] if s != suite}}, {})
                with self.assertRaises(ValueError):
                    scope.transition(rows, evidence | {key: evidence[key] | {suite: "b"}}, {})
