"""Negative cases for review-only evidence. No network or privileged dispatch."""
from pathlib import Path
import unittest
from unittest.mock import patch

import game_review as r
import qualification as q


class Review(unittest.TestCase):
    def setUp(self):
        self.branch = r.BRANCHES[1]
        self.sha = "a"*40
        self.env = dict(GITHUB_REPOSITORY=q.REPO, GITHUB_REF="refs/heads/"+self.branch,
                        GITHUB_SHA=self.sha, INCLUDE_CLIENTS="true",
                        GITHUB_EVENT_NAME="workflow_dispatch", RUNNER_ENVIRONMENT="github-hosted")
        self.run = dict(id=19, run_number=2, run_attempt=1, head_branch=self.branch,
                        event="workflow_dispatch", head_sha=self.sha, status="completed",
                        conclusion="success", head_repository=dict(full_name=q.REPO),
                        repository=dict(full_name=q.REPO), path=".github/workflows/android.yml")

    def test_candidate(self):
        self.assertEqual(r.candidate(self.env, self.sha), (self.branch, self.sha))
        for change in (dict(GITHUB_REF="refs/heads/main"), dict(GITHUB_REF="refs/tags/"+self.branch),
                       dict(GITHUB_REF="refs/heads/"+self.branch+"-other"), dict(GITHUB_SHA="b"*40),
                       dict(GITHUB_EVENT_NAME="pull_request"), dict(GITHUB_REPOSITORY="fork"),
                       dict(RUNNER_ENVIRONMENT="self-hosted"), dict(INCLUDE_CLIENTS="yes")):
            with self.subTest(change=change), self.assertRaises(ValueError):
                r.candidate(self.env | change, self.sha)
        with patch.object(r.game.ci, "api", return_value=dict(ref="refs/heads/"+self.branch,
                          object=dict(type="commit", sha="b"*40))), self.assertRaises(ValueError):
            r.current(self.branch, self.sha)

    def test_origin_attempt_and_separation(self):
        with patch.object(r, "page") as page:
            page.return_value = [self.run]
            self.assertEqual(r.latest("android", self.branch, self.sha), self.run)
            for change in (dict(head_repository=dict(full_name="fork")), dict(head_branch="main"),
                           dict(head_sha="b"*40), dict(event="push"), dict(path="other")):
                page.return_value = [self.run | change]
                with self.assertRaises(ValueError):
                    r.latest("android", self.branch, self.sha)
        with self.assertRaisesRegex(ValueError, "wrong origin"):
            q.validate("android", self.sha, self.run, [], [])
        for change in (dict(id=20), dict(run_attempt=2), dict(conclusion="failure")):
            with self.assertRaises(ValueError):
                r.bind(dict(run=19, attempt=1), self.run | change)

    def test_frame_is_mandatory(self):
        jobs = [dict(name=name) for name in q.JOBS["android"] if name != "frame"]
        with patch.object(r, "page", side_effect=[jobs, []]), self.assertRaisesRegex(ValueError, "matrix"):
            r.evidence("android", self.sha, self.run)

    def test_integrated_review_can_reuse_only_the_exact_mobile_push(self):
        branch = "review/frame-acceptance"
        run = self.run | dict(event="push", head_branch=branch, path=".github/workflows/android-ui.yml")
        with patch.object(r, "page", return_value=[run]):
            self.assertEqual(r.latest("android-ui", branch, self.sha), run)
            with self.assertRaises(ValueError):
                r.latest("android-ui", branch, "b"*40)
            with self.assertRaises(ValueError):
                r.latest("android", branch, self.sha)

    def test_integrated_branch_cannot_finish_without_both_native_producers(self):
        report = dict(review_branch="review/frame-acceptance", sha=self.sha, runs={}, clients=True)
        with patch.object(r, "current"), patch.object(r, "latest", return_value=None) as latest, \
                patch.object(r.time, "sleep", side_effect=TimeoutError), self.assertRaises(TimeoutError):
            r.collect(report)
        self.assertEqual({call.args[0] for call in latest.call_args_list},
                         {"transport", "benchmark", "windows", "desktop", "desktop-quick",
                          "android", "android-ui"})

    def test_read_only(self):
        text = Path(".github/workflows/game-qualification.yml").read_text()
        review, main = text.split("\n  review:\n")[1].split("\n  qualify:\n")
        self.assertIn("actions: read", review)
        self.assertNotIn(": write", review)
        self.assertIn("ref: ${{ github.sha }}", review)
        self.assertIn("github.ref == 'refs/heads/main'", main)
        self.assertEqual(text.count("actions: write"), 1)

    def test_mobile_markers_cannot_be_omitted(self):
        for lane, markers in r.MOBILE.items():
            self.assertEqual(r.mobile(lane, "\n".join(markers)), len(markers))
            for i in range(len(markers)):
                with self.assertRaises(ValueError):
                    r.mobile(lane, "\n".join(markers[:i]+markers[i+1:]))
