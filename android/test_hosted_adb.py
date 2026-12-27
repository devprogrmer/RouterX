import subprocess
import unittest
from unittest.mock import patch

import hosted_adb as device


class HostedAdb(unittest.TestCase):
    @patch.dict(device.os.environ, {"RX_RUNNER": "github-hosted", "ANDROID_SERIAL": "emulator-5554"})
    @patch("hosted_adb.time.sleep")
    @patch("hosted_adb.probe")
    def test_offline_then_package_service_ready(self, probe, sleep):
        prefix = "List of devices attached\nemulator-5554\t"
        probe.side_effect = [prefix+"offline", "", prefix+"device", "1", "29", "1", "",
                             prefix+"device", "1", "29", "1", "package:/system/framework/framework-res.apk"]
        device.ready(29)
        self.assertEqual(sum(c.args == ("reconnect", "offline") for c in probe.call_args_list), 1)

    @patch.dict(device.os.environ, {"RX_RUNNER": "github-hosted", "ANDROID_SERIAL": "emulator-5554"})
    @patch("hosted_adb.probe")
    def test_wrong_device_or_api_fails_closed(self, probe):
        for rows in ("phone device", "emulator-5554 unauthorized", "emulator-5556 offline",
                     "emulator-5554 device\nemulator-5556 offline"):
            probe.return_value = "List of devices attached\n" + rows
            with self.assertRaises(RuntimeError):
                device.ready(29)
        probe.side_effect = ["List of devices attached\nemulator-5554 device", "1", "35"]
        with self.assertRaises(RuntimeError):
            device.ready(29)

    @patch.dict(device.os.environ, {"RX_RUNNER": "github-hosted"})
    @patch("hosted_adb.time.sleep")
    @patch("hosted_adb.probe", side_effect=subprocess.TimeoutExpired("adb", 3))
    def test_persistent_failure_is_bounded(self, probe, sleep):
        with self.assertRaisesRegex(RuntimeError, "not ready"):
            device.ready(35)
        self.assertEqual(probe.call_count, 8)
