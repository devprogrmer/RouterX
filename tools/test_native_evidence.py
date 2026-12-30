import unittest
from pathlib import Path
from unittest.mock import patch

import native_evidence as native
from ci_coverage import validate


class NativeTests(unittest.TestCase):
    def setUp(self):
        self.logs = {suite: "\n".join(markers) for suite, markers in native.MARKERS.items()}
        self.logs["windows"] = "\n".join(
            f"{phase} game and excluded image retained direct UDP updates and 64 KiB TCP downloads on {address}:1234"
            for address in ("127.0.0.1", "[::1]") for phase in ("active", "stopped"))

    @patch("native_evidence.game.windows", return_value={"excluded_direct": 1})
    def test_missing(self, _):
        self.assertEqual(set(native.evaluate(self.logs)), {"W01", "W02", "W06"})
        for suite, log in self.logs.items():
            for line in log.splitlines():
                with self.assertRaises(ValueError):
                    native.evaluate({**self.logs, suite: log.replace(line, "")})

    def test_reject_empty(self):
        with self.assertRaises(ValueError):
            native.evaluate({**self.logs, "windows": ""})
        with self.assertRaises(ValueError):
            native.read("driver", "bad")

    def test_trigger(self):
        path = ".github/workflows/native-evidence.yml"
        workflow = Path(path).read_text()
        self.assertIn("native-evidence:collect", validate([path]))
        for token in ("workflow_dispatch:", "actions: read", "contents: read",
                      "needs: policy", "if-no-files-found: error", "pull_request:"):
            self.assertIn(token, workflow)
        for token in ("continue-on-error", ": write", "pull_request_target"):
            self.assertNotIn(token, workflow)
