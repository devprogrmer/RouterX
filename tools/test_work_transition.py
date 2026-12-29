"""P02 transition rehearsal. Synthetic reviews never touch the live register."""
import unittest
import json
from unittest.mock import Mock, patch

import release_scope as scope
import work_register as work

SHA = "a" * 40


class TransitionTests(unittest.TestCase):
    def test_candidate_round_trip(self):
        from skill_receipt_gate import require_skill_receipts
        base = "1e68748ba485d72fa6c0c68594f6dd310cac2186"
        original = work.git("show", f"{work.BASE}:{work.REGISTER}")
        old = work.git("show", f"{base}:{work.REGISTER}")
        state = json.loads(work.git("show", f"{base}:{work.ROOT}/STATE.json"))
        legacy, release = old.split(scope.TITLE)
        ledger = release.split(scope.MARKER)[1]
        for key in scope.MIXED:
            status = "E" if key.startswith("E") else "P"
            legacy = legacy.replace(f"| {key} | {status} |", f"| {key} | V |")
        legacy = (legacy.replace("M2 | 3 | 0 | 0 | 3 |", "M2 | 0 | 0 | 0 | 0 |")
                  .replace("0 | 0 | 8 | 8 |", "0 | 0 | 6 | 6 |")
                  .replace("**39** | **5** | **8** | **52**", "**36** | **5** | **6** | **47**")
                  .replace("requires 44 packages. Production requires those 44 plus 8",
                           "requires 41 packages. Production requires those 41 plus 6"))
        block, updates, summary = scope.render(work.criteria(legacy), {"J01", "J02", "J03", "J04"}, scope.MIXED)
        candidate = legacy + block + scope.MARKER + ledger
        for n in (1, 2):
            candidate += (f"\nE0{n} | 2026-12-25 | approved | {base} | owner | review-{n:016x} | "
                          "RELEASE_GATES.md | simulated private approval")
        for key in sorted(scope.NATIVE):
            for n, (suite, path) in enumerate((
                    ("driver", "windows/driver/maintenance/qualify.ps1" if key == "W06" else "windows/driver/build.ps1"),
                    ("windows", "windows/service/qualify.ps1"), ("desktop", "desktop/qualify.ps1"))):
                profile = "Native+Standard" if key == "W06" and suite == "desktop" else "Native"
                candidate += (f"\n{key} | 2026-12-25 | success | {base} | {suite} | {900+n} | "
                              f"{path} | {profile} synthetic qualification")
        def replay(body):
            return work.reconcile(original, body, state | updates, [summary], Mock())
        with patch.object(work, "owner_review"), patch.object(scope, "QUALIFIED", None):
            with self.assertRaisesRegex(ValueError, "qualification pending"):
                replay(candidate)
            with patch.object(scope, "QUALIFIED", ("123", base)), patch.object(work, "current_candidate"):
                self.assertEqual(replay(candidate), (136, 6))
                for bad in (candidate.rsplit("\n", 1)[0], candidate.replace("Native+Standard", "Standard"),
                            candidate.replace("desktop/qualify.ps1 | Native+Standard", "desktop/driver-free.ps1 | Native+Standard")):
                    with self.assertRaises(ValueError):
                        replay(bad)
                with self.assertRaisesRegex(ValueError, "missing .*W01"):
                    require_skill_receipts(candidate, base, work.git, work.REGISTER, scope.MARKER)
        # Replay historical rows and ledger with the current explanatory header.
        prior = old.split(scope.TITLE)[0] + scope.HEADER + "\n| J01 |" + release.split("\n| J01 |", 1)[1]
        with self.assertRaisesRegex(ValueError, "release rows or totals"):
            work.reconcile(original, prior, state, [], Mock())
        block, updates, summary = scope.render(work.criteria(old.split(scope.TITLE)[0]),
                                               {"J01", "J02", "J03", "J04"})
        expanded = old.split(scope.TITLE)[0] + block + scope.MARKER + ledger
        self.assertEqual(work.reconcile(original, expanded, state | updates, [summary], Mock()), (139, 8))

    def setUp(self):
        self.rows = {k: ("group", "criterion", "V") for k in
                     scope.MIXED | {"W03", "W04", "W05", "T04"}}
        self.suites = {k: {s: SHA for s in work.suites_for(k).split()}
                       for k in scope.NATIVE | {"T04", "J03"}}
        self.reviews = {"E01": SHA, "E02": SHA}

    def transition(self):
        return scope.transition(self.rows, self.suites, self.reviews)

    def test_complete_and_fail_closed(self):
        self.assertEqual(self.transition(), scope.MIXED)
        for key in scope.NATIVE | {"T04"}:
            for suite in list(self.suites[key]):
                with self.subTest(key=key, suite=suite):
                    saved = self.suites[key].pop(suite)
                    with self.assertRaises(ValueError):
                        self.transition()
                    self.suites[key][suite] = "b" * 40
                    with self.assertRaises(ValueError):
                        self.transition()
                    self.suites[key][suite] = saved
        for key in self.reviews.copy():
            self.reviews.pop(key)
            with self.assertRaises(ValueError):
                self.transition()
            self.reviews[key] = "b" * 40
            with self.assertRaises(ValueError):
                self.transition()
            self.reviews[key] = SHA
        self.assertEqual(self.transition(), scope.MIXED)

    def test_owner_identity_revision_and_scope(self):
        detail = "Native+Standard+Android signing " + "b" * 64
        comment = dict(id=19, user=dict(login=work.REPO.split("/")[0], type="User"),
                       commit_id=SHA, body=f"RouterX E01 approved {SHA} {detail}",
                       created_at="t", updated_at="t")
        lookup = Mock(return_value=comment)
        args = ("E01", SHA, "review-0000000000000013", detail, lookup)
        work.owner_review(*args)
        for change in (dict(id=20), dict(user=dict(login="other", type="User")),
                       dict(commit_id="b"*40), dict(updated_at="u"), dict(body="approved")):
            lookup.return_value = comment | change
            with self.assertRaises(ValueError):
                work.owner_review(*args)
        for invalid in ("Standard signing ", "Native signing ", "Native+Standard physical "):
            lookup.return_value = comment | dict(body=f"RouterX E01 approved {SHA} {invalid}" + "b"*64)
            with self.assertRaises(ValueError):
                work.owner_review("E01", SHA, args[2], invalid + "b"*64, lookup)

    def test_replay_profile_and_reset(self):
        evidence = {}
        for profile in ("Standard", "Native+Standard", "native"):
            with self.assertRaises(ValueError):
                scope.record(evidence, "W01", "success", "driver", SHA, profile + " evidence")
        scope.record(evidence, "W01", "success", "driver", SHA, "Native evidence")
        with self.assertRaises(ValueError):
            scope.record(evidence, "W01", "success", "driver", SHA, "Native evidence")
        scope.record(evidence, "W01", "partial", "windows", SHA, "")
        self.assertEqual(evidence, {})
        with self.assertRaises(ValueError):
            scope.record(evidence, "W06", "success", "desktop", SHA, "Native alone")

    def test_history_boundary_and_rollback(self):
        old = "row one\nrow two"
        for invalid in ("row one", old + " changed", "row one\nother"):
            with self.assertRaises(ValueError):
                work.appended(old, invalid)
        self.assertEqual(work.appended(old, old + "\nnew"), ["new"])
        self.assertEqual(work.appended(old, old), [])
        with self.assertRaises(ValueError):
            scope.render(self.rows, set())
        with self.assertRaises(ValueError):
            scope.rollback("legacy" + scope.TITLE + scope.MARKER + "\nE01 | approval", {})

    def test_stale_candidate_and_totals(self):
        with patch.object(work, "git", return_value="windows/service/src/main.rs"):
            with self.assertRaisesRegex(ValueError, "stale"):
                work.current_candidate(SHA)
        with patch.object(work, "git", return_value=""):
            work.current_candidate(SHA)
        body = work.REGISTER.read_text(encoding="utf-8").split(scope.TITLE)[0]
        total = next(line for line in body.splitlines() if line.startswith("| **Total**"))
        with self.assertRaisesRegex(ValueError, "total"):
            work.totals(body + total + "\n", work.criteria(body), {}, [])

    def test_fabric_chain_requires_every_mapped_dependency(self):
        rows = {k: ("group", "criterion", "V") for k in set.union(*scope.DEPENDS.values())}
        evidence = {k: {s: SHA for s in work.suites_for(k).split()}
                    for k in scope.DEPENDS.keys() | {"T04"}}
        rows.update(self.rows)
        evidence.update(self.suites)
        self.assertEqual(scope.transition(rows, evidence, self.reviews), scope.MIXED)
        for key in set.union(*scope.DEPENDS.values()):
            with self.subTest(key=key), self.assertRaises(ValueError):
                scope.transition(rows | {key: ("group", "criterion", "P")}, evidence, self.reviews)
        for key in scope.DEPENDS.keys() - {"J18", "J43"}:
            with self.subTest(key=key), self.assertRaises(ValueError):
                scope.transition(rows, {k: v for k, v in evidence.items() if k != key}, self.reviews)

    def test_dependencies_and_catalog(self):
        scope.catalog()
        with patch.object(scope, "SPEC", scope.SPEC + "\n" + scope.SPEC.splitlines()[0]):
            with self.assertRaises(ValueError):
                scope.catalog()
        with patch.dict(scope.DEPENDS, J05={"J06"}):
            with self.assertRaises(ValueError):
                scope.catalog()
        with self.assertRaises(ValueError):
            scope.transition(self.rows, self.suites | {"J05": {"transport": SHA}}, self.reviews)
        with self.assertRaises(ValueError):
            scope.transition(self.rows | {"F06": ("", "", "P")},
                             self.suites | {"J04": {}, "J05": {}}, self.reviews)
