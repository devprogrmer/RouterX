"""Static ownership and dispatch checks. Runtime success is verified independently."""
import os
import re
import subprocess
from pathlib import Path

STAGES = ("installer", "updater", "uninstaller", "repair-recovery", "upgrade-matrix",
          "distribution-security", "installer-visual")
ROOT = Path(".github/workflows")
# A shared input can require more than one producer. Unknown roots must be mapped.
RULES = {
    ".github/dependabot.yml": "auth-dependencies:modules ci-coverage:coverage",
    ".github/workflows/auth-dependencies.yml": "auth-dependencies:modules",
    "control/go.mod": "auth-dependencies:modules",
    "control/go.sum": "auth-dependencies:modules",
    "tools/frame_review.py": "desktop:frame-review android:frame-review",
    "tools/frame_review.html": "desktop:frame-review android:frame-review",
    "docs/engineering/visual-references/u06": "desktop:frame-review android:frame-review",
    "desktop": "desktop:package desktop:installed-player ci-coverage:required",
    "desktop/src": "desktop-quick:browser",
    "desktop/tests": "desktop-quick:browser",
    "control": "transport:verify desktop:package desktop:installed-player desktop-quick:browser",
    "windows/driver": "driver:compile desktop:package",
    "windows/service": "windows:verify desktop:package",
    "android": "android:mobile android:qualify android:migration android:screens android:frame",
    "android/app": "android-ui:compose android-ui:player",
    "android/ci_offline_restart.sh": "android-ui:player",
    "android/test_frame_directory.py": "android-ui:compose",
    "android/frame_captures.py": "android-ui:compose",
    "control/registry/directory.json": "android-ui:compose android:frame",
    "control/internal/platform": "account:postgres android:mobile android:qualify android-ui:player",
    "api": "transport:verify",
    "web": "transport:verify", "deploy": "transport:verify",
    "lab/staff_assertion.py": "transport:verify android:qualify",
    "lab": "transport:verify", "examples": "transport:verify",
    "ops": "transport:verify", "tests": "transport:verify", "transports": "transport:native-udp",
    "monitoring": "monitoring:verify", "studies/U01": "visual:compare",
    "tools/game_review.py": "game-qualification:policy game-qualification:review",
    "tools/android_jobs.py": "game-qualification:policy qualification:matrix inventory:inventory",
    "tools/acceptance_levels.py": "work-register:trace",
    "tools/test_acceptance_levels.py": "work-register:trace",
    ".github/workflows/work-register.yml": "work-register:trace",
    ".github/workflows/android-ui.yml": "android-ui:compose android-ui:player",
    "tools/test_work_game_review.py": "game-qualification:policy",
    "tools/game_qualification.py": "game-qualification:policy game-qualification:qualify game-qualification:review",
    "tools/qualification.py": "game-qualification:policy game-qualification:review qualification:matrix",
    ".github/workflows/game-qualification.yml": "game-qualification:policy game-qualification:review game-qualification:qualify",
    "tools": "work-register:trace", ".github/workflows": "ci-coverage:coverage",
    "docs": "work-register:trace", "tasks": "work-register:trace",
    ".agents/skills": "work-register:trace", ".gitattributes": "work-register:trace",
    ".gitignore": "work-register:trace", ".graphifyignore": "work-register:trace",
    "START_AGENT.txt": "work-register:trace",
}
for root in ("src", "Cargo.toml", "Cargo.lock", "rust-toolchain.toml"):
    RULES[root] = "transport:verify windows:verify android:qualify desktop:package benchmark:benchmark"


def owners(path):
    if "/" not in path and path.endswith(".md"):
        return {"work-register:trace"}
    jobs = {job for root, values in RULES.items()
            if path == root or path.startswith(root + "/") for job in values.split()}
    if not jobs:
        raise ValueError(f"No CI owner for {path!r}")
    return jobs


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def validate(paths, root=ROOT):
    jobs = set()
    for path in paths:
        jobs.update(owners(path))
    for item in sorted(jobs):
        suite, job = item.split(":")
        data = (root / f"{suite}.yml").read_text(encoding="utf-8")
        require(re.search(rf"^  {re.escape(job)}:\s*$", data.partition("\njobs:\n")[2], re.M),
                f"Missing job {item}")
    parent = (root / "ci-coverage.yml").read_text(encoding="utf-8")
    for stage in STAGES:
        workflow = (root / f"{stage}.yml").read_text(encoding="utf-8")
        require(f"uses: ./.github/workflows/{stage}.yml" in parent and
                "  workflow_call:" in workflow and "  check:" in workflow and
                "timeout-minutes:" in workflow and "contents: read" in workflow,
                f"incomplete distribution job {stage}")
        require("continue-on-error:" not in workflow, f"optional check {stage}")
        if stage in ("installer", "uninstaller", "repair-recovery"):
            tests = Path("desktop/maintenance/policy.test.mjs").read_text(encoding="utf-8")
            require(f"test('{stage} " in tests and f'--test-name-pattern="^{stage} "' in workflow,
                    f"missing named test {stage}")
        elif stage == "installer-visual":
            require("playwright test" in workflow and "if-no-files-found: error" in workflow,
                    "visual evidence absent")
        else:
            require(f"release-test.ps1 -Suite {stage}" in workflow, f"wrong test {stage}")
    return jobs


def affected(changes):
    # A missing base, manual qualification, or a new branch requires the full matrix.
    if changes is None:
        return True
    for path in changes:
        if path.startswith((".github/", "control/", "tools/", "lab/", "tasks/", "api/")):
            return True
        if "desktop:package" in owners(path):
            return True
    return False


def git_paths(*args):
    return subprocess.check_output(["git", *args, "-z"]).decode().rstrip("\0").split("\0")


if __name__ == "__main__":
    jobs = validate(git_paths("ls-files"))
    before = os.environ.get("BEFORE", "")
    changes = None
    if re.fullmatch("[0-9a-f]{40}", before) and before != "0"*40:
        try:
            changes = list(filter(None, git_paths("diff", "--no-renames", "--name-only", before, "HEAD")))
        except subprocess.CalledProcessError:
            print("Base unavailable, running complete distribution matrix")
    run = affected(changes)
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as out:
        print(f"affected={str(run).lower()}", file=out)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"### CI mapping · {len(jobs)} job references\n", file=out)
        print(f"Windows lifecycle selected: **{run}**. Mapping is not execution evidence.", file=out)
        targets = jobs if changes is None else {j for p in changes for j in owners(p)}
        for job in sorted(targets):
            print(f"- \x60{job}\x60", file=out)
