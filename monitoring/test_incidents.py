"""State transitions with an injected clock. Network scenarios run separately."""
import json
from pathlib import Path
import tempfile
import unittest

from incidents import advance, inspect_source, load, MAX_ATTEMPTS


class IncidentTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.file = Path(directory.name) / "current.json"
        self.calls = []
        self.refused = set()

    def tick(self, now, causes=(), stamp=None):
        def send(channel, payload):
            self.calls.append((channel, payload.copy()))
            return channel not in self.refused

        advance(self.file, now, set(causes), now if stamp is None else stamp, send)
        return load(self.file)

    def test_correlation_restart_escalation_and_restoration(self):
        fault = ["RouterXLinkReportsMissing", "RouterXTopologyExpiring"]
        first = self.tick(100, fault)
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.calls[0][1]["causes"], sorted(fault))
        self.tick(115, reversed(fault))
        self.assertEqual(len(self.calls), 1)
        self.tick(160, fault)
        self.assertEqual([x[0] for x in self.calls], [0, 1])
        self.assertEqual(self.calls[-1][1]["phase"], "escalated")
        self.tick(175)
        self.tick(190, stamp=175)
        self.assertEqual(len(self.calls), 2)
        self.tick(205, fault)
        self.tick(220)
        final = self.tick(235)
        self.assertEqual([c for c, event in self.calls if event["phase"] == "resolved"], [0, 1])
        self.assertEqual({event["incident"] for _, event in self.calls}, {first["id"]})
        self.assertEqual(final, {})
        self.assertNotEqual(self.tick(250, fault)["id"], first["id"])

    def test_bounded_outage_and_failed_resolution(self):
        self.refused = {0, 1}
        for now in range(100, 1100, 15):
            state = self.tick(now, ["missing"])
        self.assertEqual(len(self.calls), 2 * MAX_ATTEMPTS)
        self.assertTrue(state["exhausted"])
        self.assertEqual(len({x["key"] for _, x in self.calls}), 2)
        self.tick(1200)
        self.assertTrue(self.tick(1215)["closing"])
        self.refused.clear()
        self.assertEqual(self.tick(1300), {})

    def test_replay_after_lost_ack_and_failed_failback(self):
        fault = ["degraded"]
        self.refused = {0}
        self.tick(100, fault)
        self.tick(101, fault)
        self.assertEqual(len(self.calls), 2)
        self.tick(115, fault)
        self.assertEqual(self.calls[0][1], self.calls[-1][1])
        self.refused.clear()
        self.tick(145, fault)
        self.assertEqual(self.calls[-1][0], 0)
        self.tick(160)
        self.refused = {0}
        self.assertTrue(self.tick(175)["closing"])
        resumed = self.tick(190, fault)
        self.assertFalse(resumed["closing"])
        self.assertEqual(self.calls[-1][1]["phase"], "reopened")

    def test_corrupt_retry_never_reaches_receiver(self):
        self.refused = {0, 1}
        state = self.tick(100, ["missing"])
        state["outbox"]["0"]["body"]["node"] = "private"
        self.file.write_text(json.dumps(state))
        with self.assertRaises(ValueError):
            self.tick(115, ["missing"])
        self.assertEqual(len(self.calls), 2)

    def test_interrupted_ack_replays_identical_body(self):
        def interrupt(channel, payload):
            self.calls.append((channel, payload))
            raise InterruptedError

        with self.assertRaises(InterruptedError):
            advance(self.file, 100, {"missing"}, 0, interrupt)
        self.tick(115, ["missing"])
        self.assertEqual(self.calls[0], self.calls[1])
        self.assertEqual(self.calls[2][0], 1)

    def test_missing_stale_degraded_and_private_labels(self):
        def read(query):
            if query.startswith("ALERTS"):
                return [{"metric":{"alertname":"RouterXWireLinkDrift","node":"private"}, "value":[100,"1"]}]
            return [{"metric":{}, "value":[100,values[query]]}]

        values = {"timestamp(up{job=\"routerx-platform\"})":"99",
                  "timestamp(routerx_desired_nodes{job=\"routerx-platform\"})":"98",
                  "up{job=\"routerx-platform\"}":"1",
                  "routerx:scrape_duration_seconds:p95_5m":"2.2",
                  "routerx:scrape_success:ratio5m":"0.94"}
        for objective in ("routerx:scrape_duration_seconds:p95_5m", "routerx:scrape_success:ratio5m"):
            values[f"timestamp({objective})"] = "99"
        causes, _ = inspect_source(100, read)
        self.assertEqual(causes, {"degraded", "RouterXWireLinkDrift"})
        values[f"timestamp({objective})"] = "54"
        self.assertIn("missing", inspect_source(100, read)[0])
        self.assertIn("missing", inspect_source(160, read)[0])
        self.assertIn("missing", inspect_source(100, lambda _: [])[0])
        self.assertIn("missing", inspect_source(100, lambda _: [None])[0])
        self.assertNotIn("private", json.dumps(sorted(causes)))
        values['up{job="routerx-platform"}'] = "0"
        self.assertIn("unavailable", inspect_source(100, read)[0])


if __name__ == "__main__":
    unittest.main()
