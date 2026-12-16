"""Hosted fixtures for the operations kit. No field samples are used."""
import json
import os
from pathlib import Path
import subprocess as sp
import sys
import unittest


def leg(rtt):
    return dict(rtt_us=[rtt]*120,wire_bytes=12000,disconnects=0,egress_changes=0)


def fixture():
    def pair(first):
        return dict(first=first,interval_ms=100,payload_bytes=64,direct=leg(20000),routed=leg(16000))
    return dict(version="routerx/paired/1",scope="game-round-trip",matched=True,consent=True,
                pairs=[pair("direct"),pair("routed")])


class Sessions(unittest.TestCase):
    def compare(self, document, valid=True):
        self.assertEqual(os.getenv("RUNNER_ENVIRONMENT"),"github-hosted")
        command = Path("evidence/operations/compare_sessions.py")
        data = document if type(document) is str else json.dumps(document)
        p = sp.run([sys.executable,"-I",command],input=data,text=True,capture_output=True,timeout=10)
        if valid:
            self.assertEqual(p.returncode,0,p.stderr)
            return json.loads(p.stdout)
        self.assertNotEqual(p.returncode,0)
        self.assertEqual(p.stdout,"")
        self.assertEqual(p.stderr.strip(),"Invalid paired game measurements")

    def test_tail_and_loss(self):
        doc=fixture()
        doc["pairs"][0]["routed"]["wire_bytes"]=15000
        other=doc["pairs"][1]["routed"]
        other["rtt_us"][3:7]=[None]*4
        other["rtt_us"][-2:]=[99000]*2
        report=self.compare(doc)
        self.assertFalse(report["release_qualified"])
        self.assertEqual(report["results"],dict(lower_routed_tail=1,reliability_regression=1))
        first,second=report["windows"]
        self.assertEqual(first["wire_change_percent"],25)
        self.assertEqual(first["routed_minus_direct"]["p95_us"],-4000)
        self.assertEqual(second["routed"]["p99_us"],99000)
        self.assertEqual(second["routed"]["longest_loss_run"],4)
        self.assertNotIn("rtt_us",str(report))

    def test_no_benefit_and_outage(self):
        doc=fixture()
        doc["pairs"][0]["routed"]=leg(20000)
        doc["pairs"][1]["direct"]=leg(None)
        report=self.compare(doc)
        self.assertEqual(report["results"],dict(no_latency_gain=1,insufficient_responses=1))
        self.assertIsNone(report["windows"][1]["routed_minus_direct"]["median_us"])
        doc["pairs"][0]["routed"]["egress_changes"]=1
        doc["pairs"][1]["routed"]["disconnects"]=1
        self.assertEqual(self.compare(doc)["results"],dict(reliability_regression=2))

    def test_reject_mismatch_and_unconsented_input(self):
        doc=fixture()
        for change in (dict(consent=False),dict(matched=False),dict(scope="relay"),dict(identifier="other"),
                       dict(pairs=doc["pairs"][:1]),dict(pairs=doc["pairs"][:1]*2)):
            self.compare(doc | change,False)
        self.compare(json.dumps(doc).replace('{"version"', '{"consent":false,"version"'),False)
        for values in ([1]*119,[True]*120,[0]*120,[-1]*120,[1.5]*120):
            doc["pairs"][0]["direct"]["rtt_us"]=values
            self.compare(doc,False)


if __name__=="__main__":
    unittest.main(verbosity=2)
