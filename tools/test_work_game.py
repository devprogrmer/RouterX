"""Counterexamples for synthetic gameplay evidence. Never contact live endpoints."""
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import game_qualification as game


def win_log():
    lines = [f"SCM WFP -> authenticated QUIC -> {proto} {host}:32124 verified and revoked"
             for proto in ("tcp", "udp") for host in ("127.0.0.1", "[::1]")]
    lines += [f"{state} game and excluded image retained direct UDP updates and 64 KiB TCP downloads on localhost"
              for state in ("active", "stopped")]
    lines += ["Unapproved image retained direct same-endpoint access on localhost",
              "Dual to single relay verified, 10/10 UDP echoes retained one origin mapping",
              "R02 signed region selected only slot 1, 10/10 UDP echoes, zero excluded primary dials",
              "Device revocation closed active worker and survived restart with valid grant"]
    return lines


def transport_log():
    lines = [f"V01 seed=22017 legs={leg} unique={n}/80 copies={copies} origin_duplicates={dup} "
             "recovery=4/4 completion_us_p50_p95_p99=5/10/15 mean_abs_delta_us=2 active_payload_kbps=3"
             for leg, n, copies, dup in [(0, 56, 60, 4), (1, 56, 60, 0), (2, 80, 140, 0)]]
    return "\n".join(lines + [
        "V01 local DNS SERVFAIL then game.test A restored",
        "V02 restored six agents, ten directed peer routes and three persistent clients, 32 consecutive replies each",
        "V02 crash_cleanup_ms=3", "V02 control_restore_ms=2",
        "V02 withdrawn=6 devices=0 tables=0 overlay_routes=0 shutdown_ms=4"])


class GameTests(unittest.TestCase):
    def test_require_every_windows_marker(self):
        lines = win_log()
        self.assertEqual(game.windows("\n".join(lines))["tcp6"], 1)
        for i in range(len(lines)):
            with self.subTest(i=i), self.assertRaises(ValueError):
                game.windows("\n".join(lines[:i] + lines[i+1:]))

    def test_impairment_and_cleanup(self):
        log = transport_log()
        self.assertEqual(game.transport(log)["paths"]["dual"]["delivered"], 80)
        for old, new in (("4/4", "3/4"), ("80/80", "79/80"), ("legs=1", "legs=2"),
                         ("devices=0", "devices=1"), ("5/10/15", "5/10/9"),
                         ("DNS SERVFAIL", "unknown"), ("restored six", "lost six")):
            with self.subTest(old=old), self.assertRaises(ValueError):
                game.transport(log.replace(old, new))
        with self.assertRaises(ValueError):
            game.transport(log + "\n" + log)

    def test_benchmark(self):
        row = dict(echo_count=120000, cpu_us=15, peak_kib=100, growth_kib=0, echo_p99_ns=1000)
        def log(x):
            return "V05 medians " + json.dumps(dict(candidate=x, unrelated="PRIVATE"))
        self.assertEqual(game.benchmark(log(row)), row)
        for bad in [dict(cpu_us=float("nan")), dict(echo_count=0), dict(peak_kib=True)]:
            with self.assertRaises(ValueError):
                game.benchmark(log(row | bad))

    def test_replaced_producer(self):
        sha = "a"*40
        entry = dict(run=7, attempt=1)
        run = dict(id=7, run_attempt=1, head_sha=sha, head_branch="main", event="push",
                   head_repository=dict(full_name=game.REPO), path=".github/workflows/windows.yml",
                   status="completed", conclusion="success")
        with patch.object(game.ci, "latest", return_value=run) as latest:
            self.assertEqual(game.checked_run("windows", sha, entry), run)
            for bad in (dict(id=9), dict(run_attempt=2), dict(head_sha="b"*40), dict(conclusion="failure")):
                latest.return_value = run | bad
                with self.assertRaises(ValueError):
                    game.checked_run("windows", sha, entry)

    def test_scope_and_failure(self):
        for clients in (True, False):
            with patch.object(game.ci, "current"), patch.object(game.ci, "batch", side_effect=ValueError) as batch:
                data = dict(sha="a"*40, runs={}, status="incomplete")
                with self.assertRaises(ValueError):
                    game.collect(data, clients)
                self.assertEqual(batch.call_args.args[0], game.CORE + (game.CLIENTS if clients else ()))
                self.assertEqual(data["status"], "incomplete")

    def test_report_contains_no_log_lines(self):
        data = dict(sha="a"*40, runs={}, status="incomplete",
                    transport=game.transport("PRIVATE\n"+transport_log()),
                    windows=game.windows("PRIVATE\n"+"\n".join(win_log())))
        with tempfile.TemporaryDirectory() as d, patch.dict(os.environ, GITHUB_STEP_SUMMARY="summary"):
            prev = Path.cwd()
            try:
                os.chdir(d)
                game.save(data)
                for f in ("game-report.html", "game-report.json", "summary"):
                    body = Path(f).read_text(encoding="utf-8")
                    self.assertNotIn("PRIVATE", body)
                    self.assertIn("incomplete", body)
            finally:
                os.chdir(prev)
