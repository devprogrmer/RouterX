"""Negative coverage for the acceptance ledger, using the immutable original scope."""
from pathlib import Path
import unittest
from unittest.mock import Mock, patch

import work_register as work


class RegisterTests(unittest.TestCase):
    def test_replay_includes_all_pr_commits_on_synchronize(self):
        workflow = Path(".github/workflows/work-register.yml").read_text(encoding="utf-8")
        prior = [line.strip() for line in workflow.splitlines() if line.strip().startswith("PRIOR:")]
        self.assertEqual(prior, ["PRIOR: ${{ github.event.pull_request.base.sha || "
                                 "(github.event.before != '" + "0" * 40 + "' && github.event.before) || '' }}"])

    @classmethod
    def setUpClass(cls):
        cls.original = work.git("show", f"{work.BASE}:{work.REGISTER}")
        cls.body = cls.original.replace("plus eight external", "plus 8 external") + "\n" + work.LEDGER + "\n"
        cls.attempt = f"A02 | 2026-12-17 | partial | {work.BASE} | checkpoint | 123 | tools/checkpoint.ps1 | Scoped evidence for file contention only."

    def validate(self, body, eng=91):
        return work.reconcile(self.original, body,
                              dict(engineering_remaining=eng, external_remaining=8),
                              [f"{eng} engineering tasks and 8 external gates"], Mock())

    @patch("work_register.api")
    def test_comparison_generation_requires_exact_native_jobs(self, api):
        sha = "0f32e831a1d9d2bc4adbb22b049b6c6f499f32f6"
        for suite, names in (("desktop", ["package", "installed-player", "frame-review"]),
                             ("android", list(work.android_jobs.JOBS))):
            def replay(records):
                api.side_effect = [
                    dict(head_sha=sha, head_branch="main", head_repository=dict(full_name=work.REPO),
                         event="push", path=f".github/workflows/{suite}.yml", conclusion="success", run_attempt=1),
                    dict(total_count=len(records), jobs=records)]
                work.hosted("456", sha, suite, "success")

            jobs = [dict(name=n, runner_group_name="GitHub Actions", conclusion="success",
                         labels=["windows-2025" if suite == "desktop" else "ubuntu-24.04"])
                    for n in names if n != "frame-review"]
            review = dict(name="frame-review", runner_group_name="GitHub Actions", conclusion="success",
                          labels=["ubuntu-24.04"], steps=[dict(name="Compare native captures to U06", conclusion="success")])
            replay(jobs + [review])
            for tail in ([], [review, review], [review | dict(steps=[])],
                         [review | dict(labels=["windows-2025"])], [review | dict(conclusion="skipped")],
                         [review | dict(steps=review["steps"] * 2)]):
                with self.subTest(suite=suite, tail=tail), self.assertRaises(ValueError):
                    replay(jobs + tail)
            with self.assertRaises(ValueError):
                replay(jobs[1:] + [review])

    def test_baseline(self):
        self.assertEqual(self.validate(self.body), (91, 8))

    def test_integrity(self):
        for old, new in [("A01", "A02"), ("A01", "A10"), ("Resolve plan drift", "Defer drift"),
                         ("| 4 | 0 | 0 | 4 |", "| 4 | 0 | 0 | 3 |"),
                         ("**99**", "**98**"), ("| E07 | E |", "| E07 | N |")]:
            with self.subTest(old=old), self.assertRaises(ValueError):
                self.validate(self.body.replace(old, new, 1))

    def test_partial_and_retry(self):
        self.validate(self.body + self.attempt.replace("partial", "failure") + "\n" + self.attempt)
        for attempt in [self.attempt.replace("partial", "success"),
                        self.attempt.replace("checkpoint |", "transport |"),
                        self.attempt.replace("tools/checkpoint.ps1", "not-a-test"),
                        self.attempt.replace("A02", "E01"),
                        self.attempt.replace(work.BASE, "abc")]:
            with self.subTest(attempt=attempt), self.assertRaises(ValueError):
                self.validate(self.body + attempt)

    def test_installed_catalog_evidence_is_supplemental(self):
        sample = ("G02 | 2026-12-20 | partial | 097768287544ecc88d6cf52c154e6725a1efdddc | desktop | "
                  "50636687847 | desktop/installed-controls.ps1 | Installed catalog replay check.")
        for outcome in ("partial", "failure"):
            self.validate(self.body + sample.replace("partial", outcome))
        for old, new in [("G02", "G01"), ("installed-controls", "qualify"), ("partial", "success")]:
            with self.subTest(new=new), self.assertRaisesRegex(ValueError, "unrelated suite desktop"):
                self.validate(self.body + sample.replace(old, new))

    def test_benchmark_scope(self):
        sample = self.attempt.replace("checkpoint |", "transport |")
        self.validate(self.body + sample.replace("A02", "A03"))
        with self.assertRaises(ValueError):
            self.validate(self.body + sample.replace("A02", "A01"))

    def test_close_and_reopen(self):
        closed = (self.body.replace("| A02 | P |", "| A02 | V |")
                  .replace("| 4 | 0 | 0 | 4 |", "| 3 | 0 | 0 | 3 |", 1)
                  .replace("**79**", "**78**").replace("**99**", "**98**")
                  .replace("requires 91", "requires 90").replace("those 91", "those 90"))
        success = self.attempt.replace("partial", "success")
        failure = self.attempt.replace("partial", "failure")
        self.assertEqual(self.validate(closed + success, 90), (90, 8))
        for invalid in [closed, closed + self.attempt, closed + success + "\n" + failure]:
            with self.assertRaises(ValueError):
                self.validate(invalid, 90)
        self.validate(self.body + success + "\n" + failure)

    @patch("work_register.api")
    def test_android_failed_prerequisite_cannot_supply_migration_evidence(self, api):
        def verify(outcome, *jobs):
            run = dict(head_sha=work.BASE, head_branch="main", head_repository=dict(full_name=work.REPO),
                       event="push", path=".github/workflows/android.yml", conclusion=outcome, run_attempt=1)
            api.side_effect = [run, dict(total_count=len(jobs), jobs=jobs)]
            work.hosted("123", work.BASE, "android", outcome)

        build = dict(name="mobile", labels=["ubuntu-24.04"], runner_group_name="GitHub Actions",
                     runner_id=12, steps=[{"name": "build"}], conclusion="failure")
        skipped = dict(name="migration", labels=["ubuntu-24.04"], runner_group_name=None, runner_id=None,
                       runner_group_id=None, runner_name=None, steps=[], status="completed", conclusion="skipped")
        verify("failure", build, skipped)
        for change in (dict(runner_id=1), dict(runner_name="assigned"), dict(steps=[{}]),
                       dict(labels=["self-hosted"]), dict(conclusion="success"), dict(status="queued")):
            with self.assertRaises(ValueError):
                verify("failure", build, skipped | change)
        for change in (dict(runner_group_name="private"), dict(steps=[]), dict(conclusion="success")):
            with self.assertRaises(ValueError):
                verify("failure", build | change, skipped)
        passed = build | dict(conclusion="success")
        matrix = [passed | dict(name=f"migration ({i})") for i in range(29, 36)]
        verify("success", passed, *matrix)
        builder = passed | dict(name="mobile-build")
        parallel = matrix + [passed | dict(name=n) for n in
                             ("qualify (ipv4)", "qualify (ipv6)", "qualify (dual)", "screens")]
        verify("success", builder, *parallel)
        frame = passed | dict(name="frame")
        with self.assertRaises(ValueError):
            verify("success", builder, *parallel, frame)
        with patch.object(work, "git", return_value="android/frame_captures.py"):
            verify("success", builder, *parallel, frame)
            with self.assertRaises(ValueError):
                verify("success", builder, *parallel)
        for invalid in ([], matrix, parallel[:-1], parallel[1:], parallel + parallel[-1:]):
            with self.assertRaises(ValueError):
                verify("success", builder, *invalid)
        for incomplete in ([skipped], matrix[:-1], matrix[:-1]+[matrix[0]],
                           matrix[:-1]+[matrix[-1] | dict(conclusion="skipped")]):
            with self.assertRaises(ValueError):
                verify("success", passed, *incomplete)

    @patch("work_register.api")
    def test_provenance(self, api):
        data = dict(head_sha=work.BASE, head_branch="main", head_repository=dict(full_name=work.REPO),
                    event="push", path=".github/workflows/checkpoint.yml", conclusion="success", run_attempt=1)
        job = dict(labels=["windows-2025"], runner_group_name="GitHub Actions", conclusion="success")
        jobs = dict(total_count=1, jobs=[job])
        api.side_effect = [data, jobs]
        work.hosted("123", work.BASE, "checkpoint", "success")
        for change in [dict(head_sha="bad"), dict(head_branch="topic"), dict(event="pull_request"),
                       dict(conclusion="failure"), dict(path="other"), dict(head_repository=dict(full_name="fork"))]:
            api.side_effect = [data | change]
            with self.assertRaises(ValueError):
                work.hosted("123", work.BASE, "checkpoint", "success")
        for change in [dict(labels=["self-hosted"]), dict(runner_group_name="private"), dict(conclusion="skipped")]:
            api.side_effect = [data, dict(total_count=1, jobs=[job | change])]
            with self.assertRaises(ValueError):
                work.hosted("123", work.BASE, "checkpoint", "success")
