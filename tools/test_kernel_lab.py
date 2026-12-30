"""Hosted lab must never turn a Linux probe into Windows driver acceptance."""
from pathlib import Path
import unittest

from kernel_lab import report
from ci_coverage import validate


class LabTests(unittest.TestCase):
    def setUp(self):
        self.sha = "1" * 40
        self.jobs = dict.fromkeys(("policy", "guest", "driver", "service"), "success")
        self.boot = f"ROUTERX_KVM_BOOT:{self.sha}:x86_64:UEFI:TPM2"

    def test_evidence(self):
        result = report(self.sha, self.jobs, self.boot, 12000)
        self.assertFalse(result["acceptance"])
        self.assertFalse(result["windows_kernel_loaded"])
        self.assertFalse(result["live_isolation_verified"])
        self.assertEqual(result["free_mib"], 12000)

    def test_fail_closed(self):
        for key in self.jobs:
            for state in ("cancelled", "failure", "skipped", ""):
                with self.assertRaises(ValueError):
                    report(self.sha, {**self.jobs, key: state}, self.boot, 100)
            with self.assertRaises(ValueError):
                report(self.sha, {k: v for k, v in self.jobs.items() if k != key}, self.boot, 100)
        for marker in ("", "UEFI", self.boot.replace("1", "2"), self.boot + " EXTRA"):
            with self.assertRaises(ValueError):
                report(self.sha, self.jobs, marker, 100)
        with self.assertRaises(ValueError):
            report(self.sha, self.jobs, self.boot, 0)

    def test_dispatch(self):
        path = ".github/workflows/kernel-lab.yml"
        data = Path(path).read_text()
        for token in ("workflow_dispatch:", "pull_request:", "ci/kernel-virtual-lab",
                      "needs: [policy, guest, driver, service]", "if: always()",
                      "contents: read", "if-no-files-found: error"):
            self.assertIn(token, data)
        for token in ("pull_request_target", "continue-on-error", "secrets:", ": write"):
            self.assertNotIn(token, data)
        for suite in ("driver", "windows"):
            child = f".github/workflows/{suite}.yml"
            self.assertIn(f"uses: ./{child}", data)
            self.assertIn("  workflow_call:", Path(child).read_text())
        self.assertIn("kernel-lab:summary", validate([path]))
        self.assertIn("kernel-lab:guest", validate(["tools/kernel_lab.sh"]))
