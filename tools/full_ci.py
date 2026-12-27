"""Coordinate trusted main workflows. Never fetch producer binaries or run release operations."""
import json
import os
from pathlib import Path
import re
import subprocess
import time

from qualification import GROUPS, JOBS, REPO, check_attempt, page, require, validate

FINAL = {
    "qualification": ("matrix (linux)", "matrix (windows)", "matrix (android)", "pixels / compare", "required"),
    "inventory": ("inventory", "independent"),
}
BASE = f"repos/{REPO}"


def api(route, post=False):
    args = ["gh", "api", "-H", "X-GitHub-Api-Version: 2026-03-10", BASE + "/" + route]
    if post:
        args += ["-X", "POST", "-f", "ref=main"]
    try:
        return json.loads(subprocess.check_output(args, timeout=45))
    except (subprocess.TimeoutExpired, subprocess.CalledProcessError):
        if post:
            raise  # A lost response does not imply the dispatch failed.
        print("Actions read failed, retrying once", flush=True)
        time.sleep(2)
        return json.loads(subprocess.check_output(args, timeout=45))


def current(sha):
    require(api("commits/main")["sha"] == sha, "main changed; start a fresh run on main")


def dispatch(name, sha):
    require(name in JOBS or name in FINAL, "unknown suite")
    current(sha)
    rid = api(f"actions/workflows/{name}.yml/dispatches", post=True)["workflow_run_id"]
    require(type(rid) is int and rid > 0, "missing dispatch ID")
    return rid


def bind(name, sha, run, rid):
    require(run["id"] == rid and run["head_sha"] == sha and run["head_branch"] == "main"
            and run["event"] in ("push", "workflow_dispatch")
            and run["path"] == f".github/workflows/{name}.yml"
            and run["head_repository"]["full_name"] == REPO, "unexpected run identity")


def final_jobs(name, run, jobs):
    require(sorted(j["name"] for j in jobs) == sorted(FINAL[name]), "incomplete final jobs")
    for job in jobs:
        check_attempt(run, job)
        require(job["status"] == "completed" and job["conclusion"] == "success"
                and job["runner_group_name"] == "GitHub Actions"
                and job["labels"] == ["ubuntu-24.04"], "unqualified final job")


def check(name, sha, run):
    rid, attempt = run["id"], run["run_attempt"]
    jobs = page(f"runs/{rid}/attempts/{attempt}/jobs?", "jobs")
    if name in FINAL:
        final_jobs(name, run, jobs)
        return
    assets = page(f"runs/{rid}/artifacts?", "artifacts") if any(JOBS[name].values()) else []
    validate(name, sha, run, jobs, assets)


def reuse(name, sha, run):
    if not run:
        return None
    bind(name, sha, run, run["id"])
    if run["status"] != "completed":
        # A normal Transport push skips packaging. Dispatch the full suite separately.
        if name == "transport" and run["event"] == "push":
            message = (run.get("head_commit") or {}).get("message", "")
            if "[linux-binaries]" not in message.lower():
                return None
        return run["id"]
    if run["conclusion"] != "success":
        return None
    try:
        check(name, sha, run)
    except ValueError:
        return None
    return run["id"]


def latest(name, sha):
    runs = page(f"workflows/{name}.yml/runs?branch=main&head_sha={sha}&", "workflow_runs")
    return max(runs, key=lambda r: r["run_number"], default=None)


def batch(names, sha, report, minutes):
    start = time.monotonic()
    deadline = start + 60 * minutes
    pending = set()
    for name in names:
        rid = None if name in FINAL else reuse(name, sha, latest(name, sha))
        record = report[name] = dict(source="existing" if rid else "dispatch", status="pending")
        record["run"] = rid or dispatch(name, sha)
        print(name, record, flush=True)
        pending.add(name)
    heartbeat = start
    while pending:
        now = time.monotonic()
        if now >= heartbeat:
            print("Waiting", int(now - start), "seconds",
                  {n: report[n]["run"] for n in sorted(pending)}, flush=True)
            heartbeat = now + 120
        for name in sorted(pending):
            entry = report[name]
            if time.monotonic() >= deadline:
                for remaining in pending:
                    report[remaining].update(status="timeout", reason="batch deadline")
                raise ValueError("timed out waiting for " + ", ".join(sorted(pending)))
            run = api(f"actions/runs/{entry['run']}")
            bind(name, sha, run, entry["run"])
            entry["observed"] = run["status"]
            if run["status"] != "completed":
                continue
            pending.remove(name)
            entry.update(attempt=run["run_attempt"], status=run["conclusion"])
            try:
                require(run["conclusion"] == "success", f"workflow result: {run['conclusion']}")
                check(name, sha, run)
            except ValueError as exc:
                entry.update(status="rejected", reason=str(exc))
            print(name, entry, flush=True)
        # Do not cancel sibling producers. A subsequent coordinator can
        # reuse them after validating the exact run, attempt and artifacts.
        rejected = [n for n in names if report[n]["status"] == "rejected"]
        require(not rejected, "required evidence failed: " + ", ".join(rejected))
        if pending:
            time.sleep(min(40, max(0, deadline - time.monotonic())))
    require(all(report[n]["status"] == "success" for n in names), "required evidence failed")


def stable(sha, report):
    # The existing candidate gate chooses the latest runs. A concurrent rerun
    # must not silently replace the attempts checked by this coordinator.
    for name in JOBS:
        run = latest(name, sha)
        require(run is not None, "missing producer")
        bind(name, sha, run, report[name]["run"])
        require(run["run_attempt"] == report[name]["attempt"] and run["conclusion"] == "success",
                "producer attempt changed")
    current(sha)


def external():
    register = Path("docs/engineering/REMAINING_WORK.md").read_text(encoding="utf-8")
    return dict(re.findall(r"^\| (E\d\d) \| E \| ([^|\n]+) \|", register, re.M))


def outstanding():
    register = Path("docs/engineering/REMAINING_WORK.md").read_text(encoding="utf-8")
    rows = re.findall(r"^\| ([A-Z]\d\d) \| ([PND]) \|", register.split("## Acceptance evidence")[0], re.M)
    return {state: sorted({key for key, value in rows if value == state}) for state in "PND"}


def save(data):
    Path("full-ci.json").write_text(json.dumps(data, indent=2, ensure_ascii=False), encoding="utf-8")
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"## Hosted engineering checks · {data['status']}\n\n`{data['revision']}`", file=out)
        print("\n| Suite | Run | Source | Status |\n|---|---|---|---|", file=out)
        for name in (*JOBS, *FINAL):
            row = data["runs"].get(name, {})
            rid = row.get("run")
            link = f"[{rid}](https://github.com/{REPO}/actions/runs/{rid})" if rid else "—"
            print(f"| {name} | {link} | {row.get('source','—')} | {row.get('status','not run')} |", file=out)
        print("\n### Engineering work still open\n", file=out)
        for state, label in (("P", "Partial"), ("N", "Open"), ("D", "Deferred")):
            ids = data["outstanding"][state]
            print(f"- **{label} ({len(ids)})** {', '.join(ids) or '—'}", file=out)
        print("\n### External checks still open\n", file=out)
        for gate, detail in data["external"].items():
            print(f"- **{gate}** {detail}", file=out)
        print("\nReview visual differences and individual game builds separately. No release authorization.", file=out)


def main():
    sha = os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPO and os.environ["GITHUB_REF"] == "refs/heads/main"
            and os.environ["GITHUB_EVENT_NAME"] == "workflow_dispatch"
            and os.environ["RUNNER_ENVIRONMENT"] == "github-hosted", "manual hosted main required")
    data = dict(revision=sha, status="incomplete", runs={}, external=external(), outstanding=outstanding())
    try:
        current(sha)
        batch(JOBS, sha, data["runs"], 65)
        stable(sha, data["runs"])
        batch(FINAL, sha, data["runs"], 45)
        stable(sha, data["runs"])
        data["status"] = "passed"
    finally:
        save(data)


if __name__ == "__main__":
    main()
