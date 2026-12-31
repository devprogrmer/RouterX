"""Offline fixtures for the hosted qualification policy."""
import unittest
from pathlib import Path

import qualification as q
from artifact_trace import current_asset, producer


class Candidate(unittest.TestCase):
    def setUp(self):
        self.origin = dict(id=11, run_attempt=2, head_sha="a"*40, head_branch="main",
                        event="push", path=".github/workflows/windows.yml",
                        head_repository={"full_name": q.REPO}, status="completed", conclusion="success")
        self.job = dict(id=21, name="verify", run_id=11, run_attempt=2, head_sha="a"*40,
                        labels=["windows-2025"], runner_group_name="GitHub Actions",
                        started_at="01", completed_at="03", status="completed", conclusion="success",
                        steps=[dict(name=n, conclusion="success") for n in q.REQUIRED["windows"]])
        self.asset = dict(id=31, name="windows-service-engineering", expired=False,
                          created_at="02", size_in_bytes=100, digest="sha256:"+"b"*64,
                          workflow_run=dict(id=11, head_sha="a"*40))

    def verify(self, jobs=None, assets=None):
        q.validate("windows", "a"*40, self.origin, [self.job] if jobs is None else jobs,
                   [self.asset] if assets is None else assets)

    def test_exact_attempt(self):
        self.verify()
        for change in (dict(head_sha="b"*40), dict(head_branch="dev"), dict(event="pull_request"),
                       dict(path="other"), dict(head_repository={"full_name":"fork"}),
                       dict(status="in_progress"), dict(conclusion="cancelled")):
            with self.subTest(change=change), self.assertRaises(ValueError):
                q.validate("windows", "a"*40, self.origin | change, [self.job], [self.asset])

    def test_jobs(self):
        for jobs in ([], [self.job]*2, *([self.job | change] for change in (
                dict(name="other"), dict(run_attempt=1), dict(labels=["self-hosted"]),
                dict(runner_group_name="other"), dict(steps=[]), dict(conclusion="failure"),
                dict(conclusion="skipped"), dict(steps=self.job["steps"]*2)))):
            with self.assertRaises(ValueError):
                self.verify(jobs=jobs)

    def test_artifacts(self):
        for assets in ([], [self.asset]*2, *([self.asset | change] for change in (
                dict(expired=True), dict(created_at="00"), dict(size_in_bytes=0),
                dict(digest="invalid"), dict(workflow_run=dict(id=12, head_sha="a"*40))))):
            with self.assertRaises(ValueError):
                self.verify(assets=assets)

    def test_native_webview_required_separately_from_timing(self):
        run = self.origin | dict(path=".github/workflows/desktop.yml")
        required = (*q.REQUIRED["desktop"], *q.STEPS["package"])
        steps = [dict(name=s, conclusion="success") for s in required]
        job = self.job | dict(name="package", steps=steps)
        assets = [self.asset | dict(name=a) for a in q.JOBS["desktop"]["package"]]
        steps.append(dict(name="Retain partial captures only for diagnosis", conclusion="skipped"))
        player = self.job | dict(id=22, name="installed-player", steps=[
            dict(name="Installed player via Windows TLS and loopback PostgreSQL", conclusion="success")])
        review = self.job | dict(id=23, name="frame-review", labels=["ubuntu-24.04"],
                                 steps=[dict(name="Compare native captures to U06", conclusion="success")])
        assets.append(self.asset | dict(id=32, name="desktop-frame-comparison"))
        for tail in ([], [review, review], [review | dict(labels=["windows-2025"])], [review | dict(steps=[])]):
            with self.assertRaises(ValueError):
                q.validate("desktop", "a"*40, run, [job, player] + tail, assets)
        with self.assertRaises(ValueError):
            q.validate("desktop", "a"*40, run, [job, player, review], assets[:-1])
        q.validate("desktop", "a"*40, run, [job, player, review], assets)
        player = player | dict(started_at="04", completed_at="06")
        page = dict(total_count=3, jobs=[player, job, review])
        package = producer("desktop", run, page)
        self.assertIs(package, job)
        installer = "desktop-engineering-nsis"
        self.assertEqual(current_asset(run, package, assets, installer)["id"], 31)
        with self.assertRaises(ValueError):
            current_asset(run, package, [self.asset | dict(name=installer, created_at="05")], installer)
        with self.assertRaises(ValueError):
            producer("desktop", run, page | dict(total_count=4))
        for change in (dict(run_attempt=1), dict(head_sha="b"*40), dict(run_id=12),
                       dict(runner_group_name="private"), dict(labels=["self-hosted"]),
                       dict(steps=player["steps"] * 2)):
            with self.subTest(change=change), self.assertRaises(ValueError):
                producer("desktop", run, page | dict(jobs=[job, player | change, review]))
        for invalid in ([job], [job, player, player], [job, player | dict(steps=[])],
                     [job, player | dict(conclusion="skipped")],
                     [job, player | dict(steps=[player["steps"][0] | dict(conclusion="failure")])],
                     [job | dict(steps=steps+[dict(name="unexpected", conclusion="skipped")]), player]):
            jobs = invalid + [review]
            with self.assertRaises(ValueError):
                q.validate("desktop", "a"*40, run, jobs, assets)
            with self.assertRaises(ValueError):
                producer("desktop", run, dict(total_count=len(jobs), jobs=jobs))
        for missing in ("desktop-installed-frame", "desktop-frame", "desktop-frame-fixtures"):
            self.assertIn(missing, q.JOBS["desktop"]["package"])
            with self.assertRaises(ValueError):
                q.validate("desktop", "a"*40, run, [job, player, review], [a for a in assets if a["name"] != missing])
        with self.assertRaises(ValueError):
            q.validate("desktop", "a"*40, run, [job, player, review],
                       [a for a in assets if a["name"] != "desktop-webview"])
        with self.assertRaises(ValueError):
            q.validate("desktop", "a"*40, run, [job, player, review],
                       [a for a in assets if a["name"] != "desktop-setup-window"])
        for missing in ("Check all native Frame views", "Retain the actual installer window", "Compare offline renderer readiness after uninstall",
                        "Build a separate unbundled capture with the measured frontend",
                        "Capture the offline Tauri WebView after timing"):
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                partial = job | dict(steps=[s for s in steps if s["name"] != missing])
                q.validate("desktop", "a"*40, run, [partial, player, review], assets)

    def test_android_parallel_provenance(self):
        from artifact_trace import producer
        run = self.origin | dict(path=".github/workflows/android.yml")
        jobs, assets = [], []
        for name, outputs in q.JOBS["android"].items():
            steps = q.REQUIRED["android"] if name == "mobile-build" else q.STEPS[name]
            jobs.append(self.job | dict(name=name, labels=["ubuntu-24.04"],
                                        steps=[dict(name=s, conclusion="success") for s in steps]))
            assets.extend(self.asset | dict(name=a) for a in outputs)
        def verify(records):
            return producer("android", run, dict(total_count=len(records), jobs=records))
        self.assertEqual(verify(jobs)["name"], "mobile-build")
        q.validate("android", "a"*40, run, jobs, assets)
        for invalid in (jobs[:-1], jobs + jobs[-1:], jobs[:-1]+[jobs[-1] | dict(run_attempt=1)],
                        jobs[:-1]+[jobs[-1] | dict(steps=[])]):
            with self.assertRaises(ValueError):
                verify(invalid)
            with self.assertRaises(ValueError):
                q.validate("android", "a"*40, run, invalid, assets)
        with self.assertRaises(ValueError):
            q.validate("android", "a"*40, run, jobs, assets[:-1])

    def test_monitoring_requires_both_observer_jobs(self):
        from artifact_trace import producer
        run = self.origin | dict(path=".github/workflows/monitoring.yml")
        verify, incidents = [
            self.job | dict(name=name, labels=["ubuntu-24.04"],
                            steps=[dict(name=s, conclusion="success") for s in q.REQUIRED[contract]])
            for name, contract in (("verify", "monitoring"), ("incidents", "monitoring-incidents"))]
        jobs = [incidents, verify]
        q.validate("monitoring", "a"*40, run, jobs, [])
        self.assertEqual(producer("monitoring", run, dict(total_count=2, jobs=jobs)), verify)
        for invalid in ([verify], [verify, verify], [verify, incidents | dict(steps=[])],
                        [verify, incidents | dict(run_attempt=1)]):
            with self.assertRaises(ValueError):
                q.validate("monitoring", "a"*40, run, invalid, [])
            with self.assertRaises(ValueError):
                producer("monitoring", run, dict(total_count=len(invalid), jobs=invalid))

    def test_platform_contract(self):
        self.assertEqual(set(q.JOBS), set().union(*q.GROUPS.values()))
        self.assertEqual(sum(map(len, q.GROUPS.values())), 12)
        for suite in q.JOBS:
            body = Path(f".github/workflows/{suite}.yml").read_text()
            self.assertIn("workflow_dispatch:", body)
            self.assertNotIn("continue-on-error: true", body)
            if "actions/cache@" in body:
                for key in [s for s in body.splitlines() if s.strip().startswith("key:")]:
                    for part in (suite, "runner.os", "runner.arch", "Cargo.lock", "rust-toolchain.toml"):
                        self.assertIn(part, key)
                self.assertNotIn("restore-keys:", body)
        workflow = Path(".github/workflows/qualification.yml").read_text()
        self.assertIn("needs: matrix", workflow)
        self.assertIn("needs: [matrix, pixels]", workflow)
        self.assertIn("if: always()", workflow)
        self.assertIn("platform: [linux, windows, android]", workflow)
