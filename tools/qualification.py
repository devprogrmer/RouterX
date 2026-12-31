"""Read-only, same-revision candidate gate. Never download or execute producer code."""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

from package_evidence import REQUIRED, check_attempt, check_job
import android_jobs

REPO = "devprogrmer/RouterX"
GROUPS = {
    "linux": ("work-register", "transport", "benchmark", "assurance", "monitoring",
              "wireguard", "fabric-bindings"),
    "windows": ("windows", "desktop", "driver", "checkpoint"),
    "android": ("android",),
}
# Job names and artifacts from that job. A successful empty workflow is insufficient.
JOBS = {
    "work-register": {"trace": ()},
    "transport": {"verify": ("portal-ui", "portal-inputs", "linux-x86_64-engineering-{sha}"),
                  "native-udp / resolve": ("native-udp-linux-x86_64-engineering-{sha}",),
                  "fabric-comparison": ()},
    "benchmark": {"benchmark": ("frame-cost",), "relay": ("v05-paired-cost",)},
    "assurance": {"audit": ("source-sbom",)},
    "monitoring": {"verify": (), "incidents": ()},
    "wireguard": {"peers": ()},
    "fabric-bindings": {"generate": ("fabric-bindings",)},
    "windows": {"verify": ("windows-service-engineering",)},
    "desktop": {"package": ("desktop-ui", "desktop-engineering-nsis", "desktop-startup", "desktop-webview", "desktop-setup-window",
                           "desktop-installed-frame", "desktop-frame", "desktop-frame-fixtures"),
                "installed-player": (), "frame-review": ("desktop-frame-comparison",)},
    "driver": {"compile": ()},
    "checkpoint": {"checkpoint": ()},
    "android": android_jobs.JOBS,
}
STEPS = {
    **android_jobs.STEPS,
    "incidents": REQUIRED["monitoring-incidents"],
    "trace": ("Fast qualification policy", "Reject premature engineering verification and release qualification",
              "Verify skill receipt enforcement", "Reconcile all acceptance criteria with hosted evidence"),
    "native-udp / resolve": ("Check native datagrams with short-lived runner identities",),
    "fabric-comparison": ("Measure verified setup, payload and reconvergence",),
    "relay": ("Compare V05 decoder costs", "Compare one-core authenticated QUIC sessions"),
    "peers": ("Test two independent peers through rekey and link churn",
              "Check four cold key generations and path changes"),
    "generate": ("Generate Go bindings from the fabric contract",),
    "installed-player": ("Installed player via Windows TLS and loopback PostgreSQL",),
    "package": ("Check all native Frame views", "Retain the actual installer window", "Compare offline renderer readiness after uninstall",
                "Build a separate unbundled capture with the measured frontend",
                "Capture the offline Tauri WebView after timing"),
    "checkpoint": ("Validate Windows file contention and recovery",),
    "compile": ("Qualify Native maintenance without installing a driver",),
}


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def validate(suite, sha, run, jobs, assets):
    require(run["head_sha"] == sha and run["head_branch"] == "main"
            and run["head_repository"]["full_name"] == REPO
            and run["event"] in ("push", "workflow_dispatch")
            and run["path"] == f".github/workflows/{suite}.yml"
            and run["status"] == "completed" and run["conclusion"] == "success",
            "wrong origin, revision or result")
    return validate_jobs(suite, sha, run, jobs, assets, JOBS[suite], STEPS)


def validate_jobs(suite, sha, run, jobs, assets, contract, steps):
    """Shared mechanics only. Callers must validate the run origin first."""
    require(sorted(j["name"] for j in jobs) == sorted(contract), "job matrix mismatch")
    default_label = "windows-2025" if suite in GROUPS["windows"] else "ubuntu-24.04"
    evidence = {}
    for job in jobs:
        name = job["name"]
        label = "ubuntu-24.04" if suite == "desktop" and name == "frame-review" else default_label
        check_attempt(run, job)
        require(job["labels"] == [label] and job["runner_group_name"] == "GitHub Actions"
                and job["status"] == "completed" and job["conclusion"] == "success",
                f"{name} runner or outcome")
        if suite in REQUIRED and name == next(iter(contract)):
            check_job(suite, job, "success")
        for step in steps.get(name, ()):
            require([s["conclusion"] for s in job["steps"] if s["name"] == step] == ["success"],
                    f"required step missing or unsuccessful: {step}")
        for step in job["steps"]:
            # The diagnostic upload runs exclusively after a failed package.
            if suite == "desktop" and name == "package" and step["name"] == "Retain partial captures only for diagnosis":
                require(step["conclusion"] == "skipped", "unexpected diagnostic result on successful package")
                continue
            if suite == "transport" and step["name"] == "Retain numeric contract counterexamples":
                continue
            require(step["conclusion"] == "success", f"{name} incomplete step {step['number']}" if "number" in step else name)
        files = {}
        for template in contract[name]:
            key = template.format(sha=sha)
            matches = [a for a in assets if a["name"] == key]
            require(len(matches) == 1, f"missing or duplicate {key}")
            asset = matches[0]
            check_attempt(run, job, asset)
            require(not asset["expired"] and asset["size_in_bytes"] > 0
                    and re.fullmatch("sha256:[a-f0-9]{64}", asset["digest"] or ""), f"invalid {key}")
            files[key] = {k: asset[k] for k in ("id", "digest", "size_in_bytes")}
        evidence[name] = dict(id=job["id"], runner=label, artifacts=files)
    return evidence


def page(route, field):
    data = json.loads(subprocess.check_output(
        ["gh", "api", f"repos/{REPO}/actions/{route}per_page=100"], timeout=45))
    require(data["total_count"] == len(data[field]), "incomplete Actions response")
    return data[field]


def main(platform):
    sha = os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPO and os.environ["GITHUB_REF"] == "refs/heads/main"
            and os.environ["RUNNER_ENVIRONMENT"] == "github-hosted", "hosted main required")
    report = dict(revision=sha, platform=platform, runs={}, failures={})
    for suite in GROUPS[platform]:
        try:
            runs = page(f"workflows/{suite}.yml/runs?branch=main&head_sha={sha}&", "workflow_runs")
            require(runs, "no same-revision run")
            run = max(runs, key=lambda r: r["run_number"])
            rid, attempt = run["id"], run["run_attempt"]
            entry = dict(run=rid, attempt=attempt, result=run["conclusion"])
            report["runs"][suite] = entry
            jobs = page(f"runs/{rid}/attempts/{attempt}/jobs?", "jobs")
            assets = page(f"runs/{rid}/artifacts?", "artifacts") if any(JOBS[suite].values()) else []
            entry["jobs"] = validate(suite, sha, run, jobs, assets)
            if suite in ("transport", "desktop", "android"):
                with open(os.environ["GITHUB_OUTPUT"], "a") as out:
                    print(f"{suite}={rid}", file=out)
        except (ValueError, KeyError, TypeError, subprocess.SubprocessError) as exc:
            reason = str(exc) if type(exc) is ValueError else type(exc).__name__
            report["failures"][suite] = reason
            print(f"::error::{suite} {reason}")
    payload = json.dumps(report, indent=2)
    Path("qualification.json").write_text(payload + "\n")
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
        print("~~~json", payload, "~~~", sep="\n", file=summary)
    return int(bool(report["failures"]))


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
