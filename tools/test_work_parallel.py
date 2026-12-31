"""The register must reject failures from any concurrent evidence worker."""
import unittest
from unittest.mock import Mock, call

from work_register import verify_runs


class HostedEvidenceTests(unittest.TestCase):
    def test_only_identical_contracts_share_validation(self):
        verify = Mock()
        base = ("1", "a", "windows", "success")
        different = [("1", "b", "windows", "success"), ("1", "a", "desktop", "success"),
                     ("1", "a", "windows", "failure"), ("2", "a", "windows", "success")]
        verify_runs([base, *different, base], verify)
        self.assertCountEqual(verify.call_args_list, [call(*args) for args in [base, *different]])
        verify_runs([base], verify)
        self.assertEqual(verify.call_count, 6)

    def test_failure_propagates(self):
        def check(run, *rest):
            if run == "3":
                raise ValueError("missing hosted evidence")
        with self.assertRaisesRegex(ValueError, "missing hosted evidence"):
            verify_runs([(str(i), "a", "desktop", "success") for i in range(9)], check)
