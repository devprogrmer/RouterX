"""Read-only synthetic evidence for explicitly named review heads. Never acceptance."""
import os
import re
import subprocess
import time
from urllib.parse import urlencode

import game_qualification as game
from qualification import JOBS, REPO, STEPS, page, require, validate_jobs

BRANCHES = ("review/u02-windows-frame", "review/u03-regional-frame")
QUICK = {
    "desktop-quick": {"browser": ("quick-ui-chromium",)},
    "android-ui": {"compose": (), "player": ()},
}
CHECKS = {
    **STEPS,
    "frame": STEPS["migration (35)"],
    "browser": ("Run all browser scenarios without installing a Windows service",
                "Frame forms with real platform HTTPS and disposable PostgreSQL"),
    "player": ("Exercise native Android HTTPS against the Go player API",),
    "compose": ("Compile presentation and run Android unit tests",),
}


def candidate(env, checkout):
    branch = env["GITHUB_REF"].removeprefix("refs/heads/")
    sha = env["GITHUB_SHA"]
    require(env["GITHUB_REPOSITORY"] == REPO and env["GITHUB_EVENT_NAME"] == "workflow_dispatch"
            and env["RUNNER_ENVIRONMENT"] == "github-hosted"
            and env["GITHUB_REF"] == "refs/heads/" + branch and branch in BRANCHES
            and re.fullmatch("[0-9a-f]{40}", sha) and checkout == sha, "invalid review candidate")
    require(env["INCLUDE_CLIENTS"] in ("true", "false"), "missing scope")
    return branch, sha


def current(branch, sha):
    ref = game.ci.api("git/ref/heads/" + branch)
    require(ref["ref"] == "refs/heads/" + branch and ref["object"]["type"] == "commit"
            and ref["object"]["sha"] == sha, "review head moved")


def latest(name, branch, sha):
    query = urlencode(dict(branch=branch, head_sha=sha))
    allow_push = (name, branch) in (("android-ui", BRANCHES[1]), ("desktop-quick", BRANCHES[0]))
    if not allow_push:
        query += "&event=workflow_dispatch"
    rows = page(f"workflows/{name}.yml/runs?{query}&", "workflow_runs")
    if not rows:
        return None
    run = max(rows, key=lambda row: row["run_number"])
    require(run["head_sha"] == sha and run["head_branch"] == branch
            and run["repository"]["full_name"] == REPO and run["head_repository"]["full_name"] == REPO
            and (run["event"] == "workflow_dispatch" or (allow_push and run["event"] == "push"))
            and run["path"] == f".github/workflows/{name}.yml"
            and all(type(run[k]) is int and run[k] > 0 for k in ("id", "run_attempt")),
            "unexpected review producer: " + name)
    return run


def bind(entry, run):
    require(run and (entry["run"], entry["attempt"]) == (run["id"], run["run_attempt"]),
            "review producer replaced or rerun")
    if run["status"] == "completed":
        require(run["conclusion"] == "success", f"unsuccessful review producer {run['path']} run {run['id']} attempt {run['run_attempt']}")
        return True
    return False


def evidence(name, sha, run):
    rid, attempt = run["id"], run["run_attempt"]
    jobs = page(f"runs/{rid}/attempts/{attempt}/jobs?", "jobs")
    assets = page(f"runs/{rid}/artifacts?", "artifacts")
    contract = QUICK[name] if name in QUICK else JOBS[name]
    if name == "android" and run["head_branch"] == BRANCHES[1]:
        contract = dict(contract, frame=("frame-android-review",))
    return validate_jobs(name, sha, run, jobs, assets, contract, CHECKS)


MOBILE = {
    "qualify (ipv4)": ("Direct IPv4 exchange confirmed during four authorized relay flows",
                       "Direct IPv4 exchange confirmed after game disconnect",
                       "D01 rejected signed wrong APK and UDP proof, accepted exact TCP assignment",
                       "D02 three signed UDP tuples, both families, 1150 bytes, concurrent TCP and excluded UID"),
    "qualify (ipv6)": ("40 echoes across migration for 2001:db8:90::2, 4 distinct stable mappings, fifth and excluded app denied",),
    "qualify (dual)": tuple(f"20 echoes across migration for 192.0.2.{i}, 2 distinct stable mappings, fifth and excluded app denied"
                             for i in (1, 2)),
    "frame": ("Local display import, linked art, restart, unlink and removal verified",),
}


def mobile(name, log):
    for marker in MOBILE[name]:
        require(marker in log, "missing Android evidence: " + name)
    return len(MOBILE[name])


def collect(report):
    branch, sha, runs = report["review_branch"], report["sha"], report["runs"]
    names = game.CORE
    if report["clients"]:
        names += ("desktop", "desktop-quick")
        if branch == BRANCHES[1]:
            names += ("android", "android-ui")
    started = time.monotonic()
    current(branch, sha)
    while True:
        elapsed = time.monotonic() - started
        require(elapsed < 36 * 60, "review producer deadline")
        for name in names:
            if name in runs and runs[name]["status"] == "success":
                continue
            run = latest(name, branch, sha)
            if not run:
                require(name not in runs and elapsed < 180, "missing manual suite " + name)
                continue
            entry = runs.setdefault(name, dict(run=run["id"], attempt=run["run_attempt"],
                                               source=run["event"], status="pending"))
            if not bind(entry, run):
                continue
            entry["jobs"] = evidence(name, sha, run)
            if name in game.CORE:
                key = "relay" if name == "benchmark" else "verify"
                parser = {"windows": game.windows, "transport": game.transport,
                          "benchmark": game.benchmark}[name]
                report[name] = parser(game.logs(entry["jobs"][key]["id"]))
            if name == "android":
                report["mobile_checks"] = {
                    lane: mobile(lane, game.logs(entry["jobs"][lane]["id"])) for lane in MOBILE}
            entry["status"] = "success"
        if all(runs.get(name, {}).get("status") == "success" for name in names):
            break
        time.sleep(45)
        current(branch, sha)
    for name in names:
        require(bind(runs[name], latest(name, branch, sha)), "review producer no longer complete")
    current(branch, sha)
    report["status"] = "passed"


if __name__ == "__main__":
    branch, sha = candidate(os.environ, subprocess.check_output(
        ["git", "rev-parse", "HEAD"], text=True).strip())
    data = dict(review_branch=branch, sha=sha, status="incomplete", acceptance=False,
                scope=game.SCOPE, runs={}, clients=os.environ["INCLUDE_CLIENTS"] == "true")
    try:
        collect(data)
    finally:
        game.save(data)
