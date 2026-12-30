"""Hosted synthetic game checks. No external game, real accounts or kernel driver."""
import html
import json
import math
import os
from pathlib import Path
import re
import subprocess
import time

import full_ci as ci
from qualification import REPO, page, require, validate

CORE = ("windows", "transport", "benchmark")
CLIENTS = ("desktop", "android")
SCOPE = ("Disposable, configured endpoints only. No commercial game, transparent "
         "interception, anti-cheat, physical device, public ISP or release approval.")


def windows(log):
    # The fixture checks the origin's observed peer against the actual source
    # socket of the excluded process. Counting a successful reply is insufficient.
    checks = {}
    for family, address in (("4", "127.0.0.1"), ("6", "[::1]")):
        for proto in ("udp", "tcp"):
            pattern = (rf"SCM WFP -> authenticated QUIC -> {proto} "
                       + re.escape(address) + r":\d+ verified and revoked")
            checks[proto + family] = len(re.findall(pattern, log))
    for phase in ("active", "stopped"):
        checks[phase + "_direct"] = log.count(
            phase + " game and excluded image retained direct UDP updates and 64 KiB TCP downloads on ")
    checks["excluded_direct"] = log.count("Unapproved image retained direct same-endpoint access on ")
    checks["failover"] = log.count("Dual to single relay verified, 10/10 UDP echoes retained one origin mapping")
    checks["region"] = log.count("R02 signed region selected only slot 1, 10/10 UDP echoes, zero excluded primary dials")
    checks["revocation"] = log.count("Device revocation closed active worker and survived restart with valid grant")
    missing = [key for key, value in checks.items() if not value]
    require(not missing, "missing Windows evidence: " + ", ".join(missing))
    return checks


SAMPLE = re.compile(
    r"V01 seed=22017 legs=([012]) unique=(\d+)/80 copies=(\d+) origin_duplicates=(\d+) "
    r"recovery=4/4 completion_us_p50_p95_p99=(\d+)/(\d+)/(\d+) "
    r"mean_abs_delta_us=(\d+) active_payload_kbps=(\d+)\b")


def transport(log):
    paths = {}
    for row in SAMPLE.findall(log):
        n, delivered, copies, dup, p50, p95, p99, jitter, rate = map(int, row)
        name = ("direct", "single", "dual")[n]
        require(name not in paths and (delivered, copies, dup) ==
                ((56, 60, 4), (56, 60, 0), (80, 140, 0))[n], "invalid V01 schedule: " + name)
        require(0 <= p50 <= p95 <= p99 and rate > 0, "invalid V01 timing")
        paths[name] = dict(delivered=delivered, attempted=80, submitted=copies,
                           duplicates=dup, recovered=4, p50_us=p50, p95_us=p95,
                           p99_us=p99, mean_abs_delta_us=jitter, payload_kbps=rate)
    require(len(paths) == 3, "missing V01 path")
    require("V01 local DNS SERVFAIL then game.test A restored" in log, "missing DNS recovery")
    require("V02 restored six agents, ten directed peer routes and three persistent clients, "
            "32 consecutive replies each" in log, "missing fleet recovery")
    result = {"paths": paths}
    for key, pattern in (
            ("crash_cleanup_ms", r"V02 crash_cleanup_ms=(\d+)\b"),
            ("control_restore_ms", r"V02 control_restore_ms=(\d+)\b"),
            ("shutdown_ms", r"V02 withdrawn=6 devices=0 tables=0 overlay_routes=0 shutdown_ms=(\d+)\b")):
        values = re.findall(pattern, log)
        require(len(values) == 1, "missing or ambiguous " + key)
        result[key] = int(values[0])
    return result


def benchmark(log):
    rows = re.findall(r"V05 medians (\{[^\r\n]+\})", log)
    require(len(rows) == 1, "missing or ambiguous V05 medians")
    sample = json.loads(rows[0])["candidate"]
    result = {}
    for key in ("echo_count", "cpu_us", "peak_kib", "growth_kib", "echo_p99_ns"):
        v = sample[key]
        require(type(v) in (float, int) and math.isfinite(v) and v >= 0, "invalid metric " + key)
        result[key] = v
    require(result["echo_count"] == 120000 and result["cpu_us"] > 0
            and result["peak_kib"] > 0, "incomplete relay sample")
    return result


def logs(job_id):
    require(type(job_id) is int and job_id > 0, "invalid job ID")
    # Read completed job output only. Never print it, execute it, or put it in artifacts.
    for retry in range(3):
        try:
            return subprocess.check_output(
                ["gh", "run", "view", "--repo", REPO, "--job", str(job_id), "--log"],
                timeout=90, stderr=subprocess.DEVNULL).decode("utf-8", errors="replace")
        except (subprocess.CalledProcessError, subprocess.TimeoutExpired):
            if retry == 2:
                raise ValueError(f"unavailable job log {job_id}") from None
            time.sleep(5)


def checked_run(name, sha, entry):
    run = ci.latest(name, sha)
    require(run is not None, "missing producer " + name)
    ci.bind(name, sha, run, entry["run"])
    require(run["run_attempt"] == entry["attempt"] and run["status"] == "completed"
            and run["conclusion"] == "success", "producer changed: " + name)
    return run


def collect(report, clients):
    sha, runs = report["sha"], report["runs"]
    names = CORE + (CLIENTS if clients else ())
    ci.current(sha)
    ci.batch(names, sha, runs, 36)
    for name in names:
        entry = runs[name]
        run = checked_run(name, sha, entry)
        rid = run["id"]
        jobs = page(f"runs/{rid}/attempts/{run['run_attempt']}/jobs?", "jobs")
        assets = page(f"runs/{rid}/artifacts?", "artifacts")
        evidence = validate(name, sha, run, jobs, assets)
        entry["jobs"] = evidence
        if name in CORE:
            job = evidence["relay" if name == "benchmark" else "verify"]["id"]
            parser = {"windows": windows, "transport": transport, "benchmark": benchmark}[name]
            report[name] = parser(logs(job))
    for name in names:
        checked_run(name, sha, runs[name])
    ci.current(sha)
    report["status"] = "passed"


def save(report):
    status = report["status"]
    title = "RouterX · Synthetic game qualification · " + status
    if report.get("review_branch"):
        title += " · REVIEW ONLY · " + report["review_branch"]
    lines = [f"# {title}", "", SCOPE, "", "Revision " + report["sha"], ""]
    for name, run in report["runs"].items():
        rid = run.get("run")
        link = f"https://github.com/{REPO}/actions/runs/{rid}"
        lines.append(f"- [{name}]({link}) · {run['source']} · {run['status']}")
    if "mobile_checks" in report:
        lines += ["", "Android · direct excluded UID, signed assignment, dual destinations, IPv6 migration and local artwork lifecycle verified."]
    if "windows" in report:
        lines += ["", "Windows · authenticated TCP/UDP IPv4 + IPv6, direct excluded process, "
                  "direct updates and bulk transfers, failover, signed region and revocation verified."]
    if "transport" in report:
        lines += ["", "Seed 22017 · controlled losses, 80 attempts per path. Times are completion measurements.",
                  "", "|Path|Unique|Sent|Origin duplicates|p50 µs|p95 µs|p99 µs|Mean absolute delta µs|",
                  "|---|---:|---:|---:|---:|---:|---:|---:|"]
        for name, row in report["transport"]["paths"].items():
            lines.append(f"|{name}|{row['delivered']}|{row['submitted']}|{row['duplicates']}|"
                         f"{row['p50_us']}|{row['p95_us']}|{row['p99_us']}|{row['mean_abs_delta_us']}|")
        t = report["transport"]
        lines += ["", f"DNS and six agents recovered. Controller {t['control_restore_ms']} ms, "
                  f"crash cleanup {t['crash_cleanup_ms']} ms, withdrawal {t['shutdown_ms']} ms."]
    if "benchmark" in report:
        b = report["benchmark"]
        lines += ["", f"Relay medians · {b['cpu_us']:.3f} µs CPU/exchange, peak RSS {b['peak_kib']} KiB, "
                  f"growth {b['growth_kib']} KiB, echo p99 {b['echo_p99_ns']/1000:.2f} µs."]
    summary = "\n".join(lines)
    Path("game-report.json").write_text(json.dumps(report, indent=2, allow_nan=False), encoding="utf-8")
    page_html = ('<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width">'
                 '<title>RouterX · Game lab</title><style>body{background:#12191f;color:#eef6fa;'
                 'max-width:980px;margin:4vw auto;padding:16px;font:16px/1.6 system-ui}'
                 'a,h1{color:#82e4c4}pre{white-space:pre-wrap;overflow-wrap:anywhere}'
                 'meter{width:55%;margin:0 12px}label{display:block}</style>'
                 f'<h1>{html.escape(title)}</h1><p>{SCOPE}</p>')
    for name, row in report.get("transport", {}).get("paths", {}).items():
        v = row["delivered"]
        page_html += f'<label>{name}<meter max="80" value="{v}"></meter>{v}/80 unique replies</label>'
    for name, run in report["runs"].items():
        page_html += f'<p><a href="https://github.com/{REPO}/actions/runs/{run.get("run")}">{name}</a> · {html.escape(run["status"])}</p>'
    Path("game-report.html").write_text(page_html + "<pre>" + html.escape(summary) + "</pre>", encoding="utf-8")
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(summary, file=out)


if __name__ == "__main__":
    env = os.environ
    require(env["GITHUB_REPOSITORY"] == REPO and env["GITHUB_REF"] == "refs/heads/main"
            and env["GITHUB_EVENT_NAME"] == "workflow_dispatch"
            and env["RUNNER_ENVIRONMENT"] == "github-hosted", "manual trusted run required")
    require(env["INCLUDE_CLIENTS"] in ("true", "false"), "missing scope")
    data = dict(sha=env["GITHUB_SHA"], status="incomplete", scope=SCOPE, runs={},
                clients=env["INCLUDE_CLIENTS"] == "true")
    try:
        collect(data, data["clients"])
    finally:
        save(data)
