"""Policy fixtures only. These tests cannot write or authorize acceptance."""
from copy import deepcopy
import json
from pathlib import Path
import unittest
from unittest.mock import Mock, patch

import acceptance_levels as levels
import work_register as work

SHA = "a" * 40
OTHER = "b" * 40


class FramePolicy(unittest.TestCase):
    def test_only_original_archived_clients_predate_comparisons(self):
        old = "69fe75e665ea8e19c7990ef617620c6bb8672a0b"
        for suite in ("desktop", "android"):
            contract = levels.JOBS[suite]
            current = levels.archived_contract(suite, SHA, contract)
            self.assertIn("frame-review", current)
            self.assertEqual(set(current), set(contract))
            original = levels.archived_contract(suite, old, contract)
            self.assertEqual(set(original), set(contract) - {"frame-review"})
            self.assertIn("frame-review", contract)

    def setUp(self):
        self.runs = {}
        for key, suites in levels.PATHS.items():
            for n, (suite, path) in enumerate(suites.items(), 1):
                levels.record(self.runs, key, "success", SHA, suite, str(n), path)
        self.rows = {k: ("group", "criterion", "V") for k in
                     ("U01", "U02", "U03", "G02", "G03", "B01", "B05", "W03", "W04", "W05",
                      "D01", "D02", "D03", "D04", "D05")}
        self.revisions = dict(U02=SHA, U03=SHA)
        self.approvals = dict.fromkeys(levels.SCOPES, SHA)
        self.status = {k: dict(engineering="Engineering Verified", tested_revision=SHA,
                               release="Blocked", candidate=None) for k in levels.PATHS}
        self.state = dict(client_acceptance=self.status, active_engineering=30)

    def test_exact_complete_engineering_is_still_blocked_for_release(self):
        with patch.object(levels, "producer") as producer:
            actual = levels.verify(self.rows, self.runs, {}, self.state, {("U02", "1")}, Mock())
        self.assertEqual(actual, self.status)
        producer.assert_any_call("transport", SHA, "1", True)
        self.assertEqual(producer.call_count, 11)
        for key in self.status:
            for field, value in (("release", "Release Qualified"), ("candidate", SHA),
                                 ("tested_revision", OTHER), ("engineering", "Partial")):
                forged = deepcopy(self.state)
                forged["client_acceptance"][key][field] = value
                with patch.object(levels, "producer"), self.assertRaises(ValueError):
                    levels.verify(self.rows, self.runs, {}, forged, set(), Mock())

    def test_all_suites_and_prerequisites_are_indispensable(self):
        for task, suites in levels.PATHS.items():
            for suite, path in suites.items():
                self.assertTrue(Path(path).is_file())
                missing = deepcopy(self.runs)
                del missing[task][suite]
                with self.subTest(task=task, suite=suite), self.assertRaises(ValueError):
                    levels.engineering(task, missing, self.rows.keys())
                with self.assertRaises(ValueError):
                    levels.record({}, task, "success", SHA, suite, "1", "README.md")
                with self.assertRaises(ValueError):
                    levels.record(self.runs, task, "success", SHA, suite, "8", path)
            for change in ((OTHER, "9"), (SHA, "1")):
                mixed = deepcopy(self.runs)
                mixed[task]["benchmark"] = change
                with self.assertRaises(ValueError):
                    levels.engineering(task, mixed, self.rows.keys())
            for key in ("U01", "B01", "B05", "U02" if task == "U03" else "W03"):
                with self.assertRaises(ValueError):
                    levels.engineering(task, self.runs, self.rows.keys() - {key})

    def test_failed_or_partial_attempt_invalidates_the_bundle(self):
        for task in levels.PATHS:
            for result in ("partial", "failure"):
                runs = deepcopy(self.runs)
                levels.record(runs, task, result, OTHER, "transport", "33", "test")
                with self.assertRaises(ValueError):
                    levels.engineering(task, runs, self.rows.keys())
                self.assertIsNone(levels.engineering(task, runs, self.rows.keys() - {task}))

    def test_partial_cannot_be_promoted_by_editing_state(self):
        state = json.loads((work.ROOT / "STATE.json").read_text(encoding="utf-8"))
        rows = {k: ("group", "criterion", "P") for k in levels.PATHS}
        for task in levels.PATHS:
            for field, value in (("engineering", "Engineering Verified"), ("release", "Release Qualified")):
                forged = deepcopy(state)
                forged["client_acceptance"][task][field] = value
                with self.assertRaisesRegex(ValueError, "disagrees"):
                    levels.verify(rows, {}, {}, forged, set(), Mock())

    def test_missing_frame_receipt_is_rejected_by_real_ledger_gate(self):
        from skill_receipt_gate import require_skill_receipts
        body = work.REGISTER.read_text(encoding="utf-8")
        for task, suite in (("U02", "desktop"), ("U03", "android-ui")):
            fake = (f"\n{task} | 2026-12-30 | success | {OTHER} | {suite} | 1 | "
                    f"{levels.PATHS[task][suite]} | Synthetic receipt rejection only.")
            with self.assertRaisesRegex(ValueError, f"{task}: missing"):
                require_skill_receipts(body + fake, "HEAD", work.git, work.REGISTER, work.LEDGER)

    def test_approval_or_signed_build_alone_cannot_qualify(self):
        for gate in self.approvals:
            missing = self.approvals.copy()
            del missing[gate]
            if gate == "E08":
                self.assertIsNone(levels.release(missing, self.revisions, 0, Mock()))
            else:
                with self.subTest(gate=gate), self.assertRaises(ValueError):
                    levels.release(missing, self.revisions, 0, Mock())
            with self.assertRaises(ValueError):
                levels.release(self.approvals | {gate: OTHER}, self.revisions, 0, Mock())
        for client in levels.PATHS:
            with self.assertRaises(ValueError):
                levels.release(self.approvals, self.revisions | {client: None}, 0, Mock())
        with self.assertRaises(ValueError):
            levels.release(self.approvals, self.revisions, 1, Mock())
        with self.assertRaisesRegex(ValueError, "stale"):
            levels.release(self.approvals, self.revisions, 0, Mock(side_effect=ValueError("stale")))

    def test_candidate_rechecks_current_workflows(self):
        current = Mock()
        with patch.object(levels.full_ci, "latest", return_value={"id": 123}) as latest, \
                patch.object(levels, "producer") as check:
            self.assertEqual(levels.release(self.approvals, self.revisions, 0, current), SHA)
            current.assert_called_once_with(SHA)
            for name in ("qualification", "inventory", "desktop", "desktop-quick", "windows",
                         "android", "android-ui", "ci-coverage", "transport", "benchmark"):
                check.assert_any_call(name, SHA, "123", live=True)
            latest.return_value = None
            with self.assertRaises(ValueError):
                levels.release(self.approvals, self.revisions, 0, current)

    def test_owner_identity_and_real_scope_for_every_external_gate(self):
        self.assertEqual(set(levels.SCOPES), {f"E0{i}" for i in range(1, 9)})
        for key, scope in levels.SCOPES.items():
            detail = scope + " " + "c"*64
            comment = dict(id=19, user=dict(login=work.REPO.split("/")[0], type="User"),
                           commit_id=SHA, body=f"RouterX {key} approved {SHA} {detail}",
                           created_at="t", updated_at="t")
            args = (key, SHA, "review-0000000000000013", detail)
            work.owner_review(*args, Mock(return_value=comment))
            for change in (dict(updated_at="u"), dict(user=dict(login="bot", type="Bot")),
                           dict(commit_id=OTHER), dict(body="Synthetic games passed")):
                with self.subTest(gate=key, change=change), self.assertRaises(ValueError):
                    work.owner_review(*args, Mock(return_value=comment | change))
            fake = "Emulator and synthetic test " + "c"*64
            with self.assertRaisesRegex(ValueError, "scope"):
                work.owner_review(*args[:3], fake, Mock(return_value=comment))

    def test_backend_jobs_must_have_executed_on_main(self):
        suite = "android-ui"
        run = dict(id=12, run_attempt=1, head_sha=SHA, head_branch="main", event="workflow_dispatch",
                   path=".github/workflows/android-ui.yml", repository=dict(full_name=work.REPO),
                   head_repository=dict(full_name=work.REPO), status="completed", conclusion="success")
        jobs = [dict(id=i, name=n, run_id=12, run_attempt=1, head_sha=SHA, labels=["ubuntu-24.04"],
                     runner_group_name="GitHub Actions", status="completed", conclusion="success",
                     steps=[dict(name=step, conclusion="success") for step in levels.CHECKS[n]])
                for i, n in enumerate(("compose", "player"), 1)]

        def verify(data, records):
            with patch.object(levels.full_ci, "latest", return_value=data), \
                    patch.object(levels, "page", return_value=records):
                levels.producer(suite, SHA, "12", True)
        verify(run, jobs)
        for changed in (dict(head_branch="review/frame-acceptance"), dict(head_sha=OTHER),
                        dict(id=99), dict(run_attempt=2), dict(event="pull_request"),
                        dict(conclusion="failure"), dict(repository=dict(full_name="fork"))):
            with self.assertRaises(ValueError):
                verify(run | changed, jobs)
        for changed in ([], jobs[:1], jobs + jobs[1:], [jobs[0], jobs[1] | dict(steps=[])],
                        [jobs[0], jobs[1] | dict(conclusion="skipped")]):
            with self.assertRaises(ValueError):
                verify(run, changed)

    def test_workflow_runs_both_gates_without_write_permissions(self):
        workflow = Path(".github/workflows/work-register.yml").read_text()
        for required in ("pull_request:", "branches: [main", "workflow_dispatch:", "test_acceptance_levels",
                         "test_skill_receipt_gate.py", "python3 tools/work_register.py"):
            self.assertIn(required, workflow)
        self.assertNotIn(": write", workflow)
        self.assertNotIn("continue-on-error", workflow)
