"""Additional Frame evidence requirements. No dispatch, upload or promotion."""
from collections import Counter

import ci_coverage
import full_ci
from game_review import CHECKS, QUICK
from qualification import JOBS, REPO, page, require, validate_jobs

COMMON = {
    "transport": "control/internal/platform/support_test.go",
    "benchmark": "tools/v05_relay.py",
    "ci-coverage": "tools/test_work_distribution.py",
}
PATHS = {
    "U02": {
        **COMMON,
        "desktop": "desktop/installed-controls.ps1",
        "desktop-quick": "desktop/identity/platform.spec.ts",
        "windows": "windows/service/qualify.ps1",
    },
    "U03": {
        **COMMON,
        "android": "android/qualification.py",
        "android-ui": "android/app/src/androidTest/java/net/routerx/mobile/PlayerIntegrationTest.kt",
    },
}
# Exact scope of the private owner evidence package. The public comment
# contains the scope, commit and digest only. No private records in Git.
SCOPES = {
    "E01": "Native+Standard+Android signing",
    "E02": "Native+Standard Windows10+11 physical",
    "E03": "Android physical OEM keys consent radio notifications battery data",
    "E04": "Authorized staging fleet failover rotation and disaster recovery",
    "E05": "Consenting Iranian ISP game trials continuity and overhead",
    "E06": "Merchant settlement reversal reconciliation and onboarding",
    "E07": "Independent security privacy redistribution artwork rights and commercial game compatibility",
    "E08": "Final signed release canary rollback on-call and owner authorization",
}
ENGINEERING = "Engineering Verified"
QUALIFIED = "Release Qualified"


def record(runs, task, result, sha, suite, ref, test):
    if result != "success":
        runs.pop(task, None)
        return
    require(PATHS[task].get(suite) == test, f"{task} wrong acceptance test")
    group = runs.setdefault(task, {})
    require(suite not in group, f"{task} duplicate suite")
    group[suite] = (sha, ref)


def engineering(task, runs, verified):
    if task not in verified:
        require(task not in runs, f"{task} unregistered success")
        return None
    required = {"U01", "G02", "G03", "B01", "B05"}
    required.update({"W03", "W04", "W05"} if task == "U02" else
                    {"U02", "D01", "D02", "D03", "D04", "D05"})
    require(required <= verified, f"{task} missing prerequisite")
    group = runs.get(task, {})
    require(group.keys() == PATHS[task].keys(), f"{task} missing required suite")
    revisions = {sha for sha, _ in group.values()}
    require(len(revisions) == 1 and len({run for _, run in group.values()}) == len(group),
            f"{task} mixed revisions or reused run")
    return revisions.pop()


def archived_contract(suite, sha, contract):
    # U02 and U03 were accepted before U07 added comparison jobs.
    legacy = (suite in ("desktop", "android")
              and sha == "69fe75e665ea8e19c7990ef617620c6bb8672a0b")
    return {job: () for job in contract if not (legacy and job == "frame-review")}


def producer(suite, sha, ref, live):
    """Match the latest successful attempt, including native backend steps.

    Historical acceptance retains job/step checks after short-lived artifacts
    expire. New submissions and final qualification also check live artifacts.
    """
    run = full_ci.latest(suite, sha)
    require(run and str(run["id"]) == ref and run["repository"]["full_name"] == REPO,
            f"missing or superseded {suite} run")
    full_ci.bind(suite, sha, run, run["id"])
    require(run["status"] == "completed" and run["conclusion"] == "success",
            f"incomplete {suite} run")
    jobs = page(f"runs/{ref}/attempts/{run['run_attempt']}/jobs?", "jobs")
    if suite in full_ci.FINAL:
        full_ci.final_jobs(suite, run, jobs)
        return
    if suite == "ci-coverage":
        expected = ["coverage", "required", *(f"{stage} / check" for stage in ci_coverage.STAGES)]
        require(Counter(j["name"] for j in jobs) == Counter(expected), "missing lifecycle job")
        for job in jobs:
            full_ci.check_attempt(run, job)
            require(job["status"] == "completed" and job["conclusion"] == "success"
                    and job["runner_group_name"] == "GitHub Actions"
                    and job["labels"] in (["ubuntu-24.04"], ["windows-2025"]), "lifecycle job")
        return
    contract = QUICK[suite] if suite in QUICK else JOBS[suite]
    assets = []
    if not live:
        contract = archived_contract(suite, sha, contract)
    elif any(contract.values()):
        assets = page(f"runs/{ref}/artifacts?", "artifacts")
    validate_jobs(suite, sha, run, jobs, assets, contract, CHECKS)


def release(approvals, revisions, active, current):
    if "E08" not in approvals:
        return None
    require(approvals.keys() == SCOPES.keys() and len(set(approvals.values())) == 1,
            "all eight approvals must cover one candidate")
    require(active == 0 and all(revisions.get(key) for key in PATHS),
            "release requires both clients and all active engineering")
    candidate = approvals["E08"]
    current(candidate)
    # The final candidate can be later than the initial client acceptances.
    # Require fresh client, lifecycle, complete candidate and inventory checks.
    for suite in sorted(PATHS["U02"].keys() | PATHS["U03"].keys() | full_ci.FINAL.keys()):
        run = full_ci.latest(suite, candidate)
        require(run, f"missing release producer {suite}")
        producer(suite, candidate, str(run["id"]), live=True)
    return candidate


def register_lines(status):
    return [f"**{key}** · {value['engineering']} · {value['release'] if value['candidate'] else 'Release blocked'}"
            for key, value in status.items()]


def verify(rows, runs, approvals, state, fresh, current):
    verified = {k for k, row in rows.items() if row[-1] == "V"}
    revisions = {task: engineering(task, runs, verified) for task in PATHS}
    for task, group in runs.items():
        for suite, (sha, ref) in group.items():
            live = (task, ref) in fresh
            if live:
                current(sha)
            producer(suite, sha, ref, live)
    candidate = release(approvals, revisions, state["active_engineering"], current)
    expected = {key: {
        "engineering": ENGINEERING if revision else "Partial",
        "tested_revision": revision,
        "release": QUALIFIED if candidate else "Blocked",
        "candidate": candidate,
    } for key, revision in revisions.items()}
    require(state.get("client_acceptance") == expected, "client acceptance disagrees with evidence")
    return expected
