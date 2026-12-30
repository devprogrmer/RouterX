"""Read-only W01, W02 and W06 diagnostics for a single tested main revision."""
import json
import os
from pathlib import Path
import re

import full_ci
import game_qualification as game
from qualification import REPO, page, require, validate

MARKERS = {
    "driver": (
        "Successful unload released both IDs.",
        "Rejected altered redirect contexts and ordinary TCP connection",
        "Native service accepted the network driver version, refused incompatible metadata and rejected unsigned trust",
        "TCP and UDP redirect filters validated and rolled back for IPv4 and IPv6",
        "Same executable under LocalService denied control pipe and TCP/UDP v4/v6.",
        "Unsigned demand-start driver package validated.",
        "Native journal passed install failure, repair, rollback, boot fence, interrupted removal, downgrade and retained revocation",
    ),
    "desktop": (
        "Native same-revision inventory, role, profile, ABI, floor, unsigned publisher and altered INF checks passed",
        "Native journal restored pinned NSIS predecessor and enrolled identity after post-install failure",
        "Native journal drove real NSIS install, missing-service repair and removal with retained revoked identity and simulated driver",
        "Service registration, binary integrity, restart and removal verified",
    ),
}
PRIMARY = {"windows": "verify", "driver": "compile", "desktop": "package"}


def evaluate(logs):
    require(logs.keys() == PRIMARY.keys(), "Incomplete producer set")
    for suite, markers in MARKERS.items():
        for marker in markers:
            require(marker in logs[suite], f"{suite} missing {marker}")
    counts = game.windows(logs["windows"])
    for address in ("127.0.0.1", "[::1]"):
        for phase in ("active", "stopped"):
            prefix = f"{phase} game and excluded image retained direct UDP updates and 64 KiB TCP downloads on "
            require(re.search(re.escape(prefix + address) + r":\d+\b", logs["windows"]),
                    f"missing {phase} direct traffic on {address}")
    return {
        "W01": "Hosted ABI, trust rejection, registration and rollback checks",
        "W02": f"Configured TCP/UDP both families, {counts['excluded_direct']} direct peer observations",
        "W06": "Installed NSIS repair, rollback and removal with simulated driver",
    }


def read(suite, sha):
    require(re.fullmatch("[0-9a-f]{40}", sha), "Full commit SHA required")
    run = full_ci.latest(suite, sha)
    require(run and run["repository"]["full_name"] == REPO, f"Missing main producer {suite}")
    ref = run["id"]
    full_ci.bind(suite, sha, run, ref)
    attempt = run["run_attempt"]
    jobs = page(f"runs/{ref}/attempts/{attempt}/jobs?", "jobs")
    assets = page(f"runs/{ref}/artifacts?", "artifacts")
    evidence = validate(suite, sha, run, jobs, assets)
    return {"run": ref, "attempt": attempt, "jobs": evidence}, game.logs(evidence[PRIMARY[suite]]["id"])


def main():
    sha = os.environ["LAB_TARGET"] or os.environ["GITHUB_SHA"]
    require(os.environ["GITHUB_REPOSITORY"] == REPO, "Unexpected repository")
    sources, logs = {}, {}
    for suite in PRIMARY:
        sources[suite], logs[suite] = read(suite, sha)
    results = evaluate(logs)
    for suite in PRIMARY:
        game.checked_run(suite, sha, sources[suite])
    data = dict(tested_sha=sha, workflow_sha=os.environ["GITHUB_SHA"], sources=sources,
                hosted_checks=results, acceptance=False, kernel_loaded=False,
                outstanding=["E01 signed package", "E02 physical isolation and lifecycle", "P02 receipts and register"])
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"## Hosted Windows checks at `{sha}`\n", file=out)
        for task, value in results.items():
            print(f"- {task} — {value}", file=out)
        for suite, source in sources.items():
            print(f"- [{suite}](https://github.com/{REPO}/actions/runs/{source['run']})", file=out)
        print("\nNo kernel load or V decision. Outstanding " + ", ".join(data["outstanding"]), file=out)
    Path("native-evidence.json").write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
