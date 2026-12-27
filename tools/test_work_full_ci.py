"""Policy fixtures for the hosted coordinator. No external API required."""
import unittest
from unittest.mock import patch
from pathlib import Path

import full_ci as ci


class Coordinator(unittest.TestCase):
    def setUp(self):
        self.sha = "a" * 40
        self.run = dict(id=19, head_sha=self.sha, head_branch="main", event="workflow_dispatch",
                        head_repository=dict(full_name=ci.REPO), path=".github/workflows/transport.yml",
                        status="completed", conclusion="success", run_attempt=1)

    def test_only_trusted_main_and_known_suites(self):
        ci.bind("transport", self.sha, self.run, 19)
        for change in (dict(id=20), dict(head_branch="dev"), dict(head_sha="b"*40),
                       dict(path=".github/workflows/desktop.yml"), dict(event="pull_request"),
                       dict(head_repository=dict(full_name="another/repo"))):
            with self.assertRaises(ValueError):
                ci.bind("transport", self.sha, self.run | change, 19)
        with self.assertRaises(ValueError):
            ci.dispatch("full-ci", self.sha)

    @patch("full_ci.api")
    def test_dispatch_returns_exact_run(self, api):
        api.side_effect = [dict(sha=self.sha), dict(workflow_run_id=73)]
        self.assertEqual(ci.dispatch("android", self.sha), 73)
        api.side_effect = [dict(sha="b"*40)]
        with self.assertRaises(ValueError):
            ci.dispatch("android", self.sha)

    @patch("full_ci.check")
    def test_reuse_only_complete_evidence(self, check):
        self.assertEqual(ci.reuse("transport", self.sha, self.run), 19)
        check.side_effect = ValueError("expired")
        self.assertIsNone(ci.reuse("transport", self.sha, self.run))
        self.assertIsNone(ci.reuse("transport", self.sha, self.run | dict(event="push")))
        self.assertIsNone(ci.reuse("transport", self.sha, self.run | dict(conclusion="failure")))
        self.assertEqual(ci.reuse("transport", self.sha, self.run | dict(status="queued")), 19)
        queued = self.run | dict(status="in_progress", event="push", conclusion=None)
        self.assertIsNone(ci.reuse("transport", self.sha, queued))
        queued["head_commit"] = {"message": "Test integrated packaging [linux-binaries]"}
        self.assertEqual(ci.reuse("transport", self.sha, queued), 19)

    def test_downstream_jobs_cannot_be_omitted(self):
        run = self.run | dict(path=".github/workflows/inventory.yml")
        jobs = [dict(name=n, status="completed", conclusion="success", run_id=19,
                     head_sha=self.sha, run_attempt=1, runner_group_name="GitHub Actions",
                     labels=["ubuntu-24.04"]) for n in ("inventory", "independent")]
        ci.final_jobs("inventory", run, jobs)
        for invalid in (jobs[:1], jobs * 2, [jobs[0], jobs[1] | dict(conclusion="skipped")],
                        [jobs[0], jobs[1] | dict(run_attempt=2)]):
            with self.assertRaises(ValueError):
                ci.final_jobs("inventory", run, invalid)

    def test_contract(self):
        self.assertEqual(set(ci.JOBS), set().union(*ci.GROUPS.values()))
        for name in (*ci.JOBS, *ci.FINAL):
            self.assertIn("workflow_dispatch:", Path(f".github/workflows/{name}.yml").read_text())
        import json
        state = json.loads(Path("docs/engineering/STATE.json").read_text(encoding="utf-8-sig"))
        self.assertEqual(len(ci.external()), state["external_remaining"])
        self.assertEqual(sum(map(len, ci.outstanding().values())), state["engineering_remaining"])

    @patch("full_ci.time.sleep")
    @patch("full_ci.latest")
    @patch("full_ci.api")
    def test_rejection_does_not_wait_for_another_producer(self, api, latest, sleep):
        queued = self.run | dict(status="in_progress", conclusion=None)
        android = queued | dict(id=20, path=".github/workflows/android.yml")
        latest.side_effect = [queued, android]
        api.side_effect = [android | dict(status="completed", conclusion="failure"), queued]
        report = {}
        with self.assertRaisesRegex(ValueError, "android"):
            ci.batch(("transport", "android"), self.sha, report, 65)
        sleep.assert_not_called()
        self.assertEqual(report["android"]["status"], "rejected")
        self.assertEqual(report["transport"]["status"], "pending")

    @patch("full_ci.latest")
    @patch("full_ci.api")
    def test_stalled_run_keeps_identity_and_deadline(self, api, latest):
        latest.return_value = api.return_value = self.run | dict(status="queued", conclusion=None)
        report = {}
        with self.assertRaisesRegex(ValueError, "transport"):
            ci.batch(("transport",), self.sha, report, 0)
        self.assertEqual(report["transport"]["run"], 19)
        self.assertEqual(report["transport"]["status"], "timeout")
        api.assert_not_called()

    @patch("full_ci.time.sleep")
    @patch("full_ci.subprocess.check_output")
    def test_transient_read_retry_never_replays_dispatch(self, call, sleep):
        error = ci.subprocess.TimeoutExpired("gh", 45)
        call.side_effect = [error, b'{"id":19}', error]
        self.assertEqual(ci.api("actions/runs/19")["id"], 19)
        with self.assertRaises(ci.subprocess.TimeoutExpired):
            ci.api("actions/workflows/desktop.yml/dispatches", post=True)
        self.assertEqual(call.call_count, 3)
