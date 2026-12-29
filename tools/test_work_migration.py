"""Hosted rehearsal against the actual pre-migration snapshot."""
import json
import unittest
from unittest.mock import Mock

import work_register as work
import release_scope as scope


class MigrationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        base = "8875a05bd15401a673706fd5fafa2118c9a693f2"
        cls.old = work.git("show", f"{base}:{work.REGISTER}") + "\n"
        cls.state = json.loads(work.git("show", f"{base}:{work.ROOT}/STATE.json"))
        cls.body, cls.new = scope.migrate(cls.old, cls.state)

    def test_round_trip_preserves_ledger_and_replays(self):
        old, state = scope.rollback(self.body, self.new)
        self.assertEqual((old, state), (self.old, self.state))
        self.assertEqual(scope.migrate(old, state), (self.body, self.new))
        self.assertEqual(self.body.split(work.LEDGER)[1], self.old.split(work.LEDGER)[1])
        self.assertEqual(self.new["engineering_remaining"], 156)
        self.assertEqual(self.new["active_engineering"], 139)
        self.assertEqual(self.new["future_engineering"], 17)
        self.assertEqual(self.new["external_remaining"], 8)
        with self.assertRaises(ValueError):
            scope.migrate(self.body, self.new)

    def test_reject_loss_reassignment_false_completion_and_bad_counts(self):
        for old, new in [("J01", "J02"), ("PAIR1 |", "PAIR2 |"), ("J01 | N", "J01 | V"),
                         ("J19 | D", "J19 | V"), ("0.0.2 | FIX1", "0.0.1 | FIX1"),
                         ("139 active", "74 active")]:
            with self.subTest(old=old):
                changed = self.body.replace(old, new, 1)
                self.assertNotEqual(changed, self.body)
                with self.assertRaises(ValueError):
                    scope.rollback(changed, self.new)
        for key in ("active_engineering", "future_engineering", "engineering_remaining",
                    "external_remaining"):
            with self.subTest(key=key), self.assertRaises(ValueError):
                scope.rollback(self.body, self.new | {key: 1})

    def test_rollback_cannot_drop_evidence(self):
        with self.assertRaises(ValueError):
            scope.rollback(self.body + "J01 | evidence\n", self.new)

    def test_live_reader_and_restored_reader(self):
        baseline = work.git("show", f"{work.BASE}:{work.REGISTER}")
        old, state = scope.rollback(self.body, self.new)
        summary = "156 engineering tasks and 8 external gates. 139 active, 17 future."
        self.assertEqual(work.reconcile(baseline, self.body, self.new, [summary], Mock()), (156, 8))
        self.assertEqual(work.reconcile(baseline, old, state,
                                       ["57 engineering tasks and 8 external gates"], Mock()), (57, 8))
        for revised in (self.body.replace("J01 | N", "J01 | V"),
                        self.body.replace("J19 | D", "J19 | V"),
                        self.body.replace("139 active", "76 active")):
            with self.assertRaises(ValueError):
                work.reconcile(baseline, revised, self.new, [summary], Mock())

    def test_active_completion_needs_all_suites_and_prerequisites(self):
        evidence = {"J06": {"transport": "a"}}
        with self.assertRaises(ValueError):
            scope.validate_evidence({"J06"}, evidence)
        evidence["J06"]["wireguard"] = "a"
        with self.assertRaises(ValueError):
            scope.validate_evidence({"J06"}, evidence)
        for key in ("J04", "J05"):
            evidence[key] = {"transport": "a"}
        scope.validate_evidence(set(evidence), evidence)
        evidence["J06"]["wireguard"] = "b"
        with self.assertRaises(ValueError):
            scope.validate_evidence(set(evidence), evidence)
