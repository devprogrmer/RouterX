"""Cross-check the public RouterX acceptance register. Run only in hosted CI."""
import json
import os
import re
import subprocess
from collections import Counter
from datetime import date
from pathlib import Path

ROOT = Path("docs/engineering")
REGISTER = ROOT / "REMAINING_WORK.md"
BASE = "bcd29d3a7efbf8284edffe7e3aa3997d90a7ef30"
REPO = "devprogrmer/RouterX"
LEDGER = "## Acceptance evidence"
SUITES = {
    "A": "work-register checkpoint", "C": "transport windows android",
    "T": "transport windows android benchmark", "F": "transport monitoring",
    "M": "transport benchmark windows android", "S": "transport windows android",
    "R": "transport benchmark android windows", "G": "transport windows android",
    "W": "windows desktop driver", "D": "android transport",
    "B": "transport android desktop", "I": "transport monitoring",
    "U": "desktop android transport", "H": "transport monitoring",
    "L": "transport monitoring inventory", "O": "monitoring transport",
    "X": "assurance inventory", "V": "transport benchmark windows desktop android",
    "Z": "inventory evidence assurance", "E": "owner",
}


def suites_for(key):
    # Infrastructure performance and platform compatibility have distinct acceptance jobs.
    return {
        "T03": "transport wireguard",
        "A03": "work-register transport",
        "A04": "work-register transport desktop windows driver android assurance",
    }.get(key, SUITES[key[0]])


def check(ok, message):
    if not ok:
        raise ValueError(message)


def git(*args):
    return subprocess.check_output(["git", *args], encoding="utf-8").strip()


def api(path):
    return json.loads(subprocess.check_output(["gh", "api", f"repos/{REPO}/actions/{path}"]))


def criteria(body):
    result = {}
    group = None
    for line in body.splitlines():
        if line.startswith("Directive §§"):
            group = line
        if re.match(r"^\|\s*[A-Z]\d", line):
            key, status, description = (s.strip() for s in line.strip("|").split("|"))
            check(group and key not in result and status in ("P", "N", "E", "V"), line)
            check((key.startswith("E") and status in ("E", "V")) or
                  (not key.startswith("E") and status != "E"), key)
            result[key] = (group, description, status)
    return result


def totals(body, rows, state, summaries):
    counts = Counter(row[-1] for row in rows.values())
    eng, ext = counts["P"] + counts["N"], counts["E"]
    numbers = [counts[s] for s in "PNE"] + [eng + ext]
    check("| **Total** | | " + " | ".join(f"**{n}**" for n in numbers) + " |" in body, "total")
    check(f"**Engineering requires {eng} packages. Production requires those {eng} plus {ext} external gates.**" in body, "headline")
    check((state["engineering_remaining"], state["external_remaining"]) == (eng, ext), "state")
    for summary in summaries:
        check(f"{eng} engineering tasks and {ext} external gates" in summary, "stale handover or registry")
    for group, suites in SUITES.items():
        parts = [line for line in body.splitlines() if f"](#{group.lower()})" in line]
        subtotal = Counter(v[-1] for k, v in rows.items() if k[0] == group)
        values = [subtotal[s] for s in "PNE"]
        check(len(parts) == 1 and parts[0].endswith("| " + " | ".join(map(str, values + [sum(values)])) + " |"), group)
        for suite in suites.split():
            check(suite == "owner" or Path(f".github/workflows/{suite}.yml").is_file(), suite)
    return eng, ext


def hosted(run, sha, suite, outcome):
    git("merge-base", "--is-ancestor", sha, "HEAD")
    data = api(f"runs/{run}")
    check(data["head_sha"] == sha and data["head_branch"] == "main" and
          data["head_repository"]["full_name"] == REPO and
          data["event"] in ("push", "workflow_dispatch") and
          data["path"] == f".github/workflows/{suite}.yml" and
          data["conclusion"] == outcome, f"unmatched run {run}")
    jobs = api(f"runs/{run}/attempts/{data['run_attempt']}/jobs?per_page=100")
    check(0 < len(jobs["jobs"]) == jobs["total_count"], "missing jobs")
    for job in jobs["jobs"]:
        check(job["labels"] in (["ubuntu-24.04"], ["windows-2025"]) and
              job["runner_group_name"] == "GitHub Actions", f"unexpected runner {run}")
        if outcome == "success":
            check(job["conclusion"] == "success", f"incomplete jobs {run}")


def reconcile(original, body, state, summaries, lookup=hosted):
    current, ledger = body.split(LEDGER)
    before, rows = criteria(original), criteria(current)
    check(len(before) == 99 and rows.keys() == before.keys(), "missing or extra ID")
    for key, row in rows.items():
        check(row[:2] == before[key][:2], f"scope changed for {key}")
    remaining = totals(current, rows, state, summaries)
    accepted = {}
    for line in ledger.strip().splitlines():
        if not line.strip():
            continue
        key, when, result, sha, suite, ref, test, detail = map(str.strip, line.strip("|").split("|"))
        check(key in rows and date.fromisoformat(when) <= date.today(), "unknown task or future date")
        check(re.fullmatch("[0-9a-f]{40}", sha) and len(detail) >= 20, "revision and scope required")
        # The installed catalog replay runs in Desktop. Keep this supplemental
        # evidence separate from the suites allowed to close G02.
        installed_catalog = (key == "G02" and suite == "desktop" and
                             test == "desktop/installed-controls.ps1" and result in ("partial", "failure"))
        check(suite in suites_for(key).split() or installed_catalog, f"unrelated suite {suite}")
        if suite == "owner":
            check(result in ("approved", "rejected") and re.fullmatch(r"review-[0-9a-f]{16}", ref)
                  and test == "RELEASE_GATES.md", "private review reference required")
            git("merge-base", "--is-ancestor", sha, "HEAD")
        else:
            check(result in ("success", "failure", "partial") and re.fullmatch("[0-9]+", ref), "invalid run")
            check(re.fullmatch(r"[\w./-]+", test) and not test.startswith(("/", "-")) and
                  ".." not in test and git("ls-tree", "--name-only", sha, "--", test) == test,
                  "test missing at revision")
            lookup(ref, sha, suite, "success" if result == "partial" else result)
        accepted[key] = result in ("success", "approved")
    for key, row in rows.items():
        check((row[-1] == "V") == accepted.get(key, False), f"status and last evidence disagree for {key}")
    return remaining


def main():
    check(os.getenv("RUNNER_ENVIRONMENT") == "github-hosted", "hosted runners only")
    original = git("show", f"{BASE}:{REGISTER}")
    def read(name):
        return (ROOT / name).read_text(encoding="utf-8")

    body = read(REGISTER.name)
    eng, ext = reconcile(original, body, json.loads(read("STATE.json")),
                         [read("HANDOVER.md"), read("TASKS.md")])
    previous = os.environ.get("PRIOR") or "HEAD^1"
    old = git("show", f"{previous}:{REGISTER}")
    if LEDGER in old:
        check(body.split(LEDGER)[1].startswith(old.split(LEDGER)[1].rstrip()), "history rewritten")
    # routerx-skill-receipt-v1:start
    from skill_receipt_gate import require_skill_receipts
    receipt_count = require_skill_receipts(body, previous, git, REGISTER, LEDGER)
    print(f"Skill receipts checked: {receipt_count}")
    # routerx-skill-receipt-v1:end
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"**{eng} engineering tasks and {ext} external gates open**\n", file=out)
        print("| ID | State | Acceptance | Relevant suites |\n|---|---|---|---|", file=out)
        for key, (_, desc, status) in criteria(body.split(LEDGER)[0]).items():
            print(f"| {key} | {status} | {desc} | {suites_for(key)} |", file=out)


if __name__ == "__main__":
    main()
