"""Synthetic review signals. No branch setting or remote fixture is needed."""
import unittest
from unittest.mock import Mock

import review_status as review


class ReviewTests(unittest.TestCase):
    def setUp(self):
        self.sha = "a" * 40
        self.check = dict(name="trace", workflowName="Acceptance register",
                          status="COMPLETED", conclusion="SUCCESS")
        self.pr = dict(baseRefName="main", headRefOid=self.sha, reviewDecision="APPROVED",
                       isDraft=False, statusCheckRollup=[self.check])

    def test_exact_context_and_current_review(self):
        self.assertEqual(review.flags(self.sha, self.pr), [])
        for field, value in (("reviewDecision", "CHANGES_REQUESTED"), ("isDraft", True),
                             ("reviewDecision", None), ("baseRefName", "other"),
                             ("headRefOid", "b" * 40)):
            with self.subTest(field=field, value=value):
                self.assertIn("review unconfirmed", review.flags(self.sha, self.pr | {field: value}))

    def test_missing_failed_pending_ambiguous_or_wrong_workflow(self):
        for checks in ([], [self.check | dict(conclusion="FAILURE")],
                       [self.check | dict(conclusion="SKIPPED")],
                       [self.check | dict(status="IN_PROGRESS")],
                       [self.check, self.check], [self.check | dict(workflowName="other")],
                       [self.check, self.check | dict(name="audit", conclusion="FAILURE")]):
            with self.subTest(checks=checks):
                self.assertIn("check evidence incomplete",
                              review.flags(self.sha, self.pr | dict(statusCheckRollup=checks)))

    def test_no_pull_request_or_unavailable_metadata(self):
        for event in ({}, {"pull_request": {"number": 0}}):
            query = Mock()
            self.assertIn("review unconfirmed", review.report(event, query))
            query.assert_not_called()
        query = Mock(side_effect=OSError("private diagnostic"))
        event = {"pull_request": {"number": 7, "head": {"sha": self.sha}}}
        message = review.report(event, query)
        self.assertIn("review unconfirmed", message)
        self.assertNotIn("private", message)
        self.assertIn("snapshot only", review.report(event, Mock(return_value=self.pr)))
