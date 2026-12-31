"""Cross-check the public RouterX acceptance register. Run only in hosted CI."""
import json
import os
import re
import subprocess
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from datetime import date
from pathlib import Path
import release_scope as scope
import android_jobs
import acceptance_levels as levels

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
    if key in levels.PATHS:
        return " ".join(levels.PATHS[key])
    if key in scope.ITEMS:
        return scope.ITEMS[key][2].replace(",", " ")
    # Infrastructure performance and platform compatibility have distinct acceptance jobs.
    return {
        "V06": "qualification",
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


def comment_lookup(number):
    return json.loads(subprocess.check_output(["gh", "api", f"repos/{REPO}/comments/{number}"]))


def owner_review(key, sha, ref, detail, lookup=comment_lookup):
    scope_text = levels.SCOPES[key]
    check(re.fullmatch(re.escape(scope_text) + r" [0-9a-f]{64}", detail), "owner evidence scope")
    number = int(ref.removeprefix("review-"), 16)
    comment = lookup(number)
    check(comment["id"] == number and comment["commit_id"] == sha and
          comment["user"]["type"] == "User" and comment["user"]["login"] == REPO.split("/")[0] and
          comment["created_at"] == comment["updated_at"] and
          comment["body"] == f"RouterX {key} approved {sha} {detail}", "unconfirmed owner approval")


def appended(old, new):
    history, current = old.splitlines(), new.splitlines()
    check(current[:len(history)] == history, "history rewritten")
    return current[len(history):]


def current_candidate(sha):
    check(not git("diff", "--name-only", sha, "HEAD", "--", ".",
                  ":(exclude)docs/engineering/**", ":(exclude)tasks/**"),
          "stale Windows candidate")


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
    check([line for line in body.splitlines() if line.startswith("| **Total**")] ==
          ["| **Total** | | " + " | ".join(f"**{n}**" for n in numbers) + " |"], "total")
    check(body.count("**Engineering requires ") == 1, "duplicate headline")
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
    if suite == "ci-coverage" and outcome == "success":
        from ci_coverage import STAGES
        expected = ["coverage", "required", *(f"{stage} / check" for stage in STAGES)]
        check(Counter(j["name"] for j in jobs["jobs"]) == Counter(expected),
              "distribution matrix incomplete")
    if suite == "qualification" and outcome == "success":
        check(Counter(j["name"] for j in jobs["jobs"]) == Counter([
            "matrix (linux)", "matrix (windows)", "matrix (android)",
            "pixels / compare", "required",
        ]), "candidate matrix incomplete")
    records = jobs["jobs"]
    # Replay exactly the producer generation at the tested revision. U07
    # introduced the two comparison jobs with the shared reference reader.
    comparison = (suite in ("desktop", "android") and outcome == "success"
                  and git("ls-tree", "--name-only", sha, "--", "tools/frame_review.py")
                  == "tools/frame_review.py")
    if comparison:
        required = (set(android_jobs.JOBS) if suite == "android"
                    else {"package", "installed-player", "frame-review"})
        check(Counter(j["name"] for j in records) == Counter(required),
              "Frame comparison matrix incomplete")
        review = next(j for j in records if j["name"] == "frame-review")
        check(review["labels"] == ["ubuntu-24.04"] and
              [s["conclusion"] for s in review["steps"]
               if s["name"] == "Compare native captures to U06"] == ["success"],
              "missing successful Frame comparison")
    if suite == "android" and outcome == "success" and any(
            j["name"] == "mobile-build" or j["name"].startswith(("qualify", "screens")) for j in records):
        # Replay the exact workflow at the ledger revision. UX1 predates the
        # separate Frame producer. New candidate and inventory checks require it.
        expected = set(android_jobs.JOBS)
        if not comparison:
            expected.remove("frame-review")
        if not git("ls-tree", "--name-only", sha, "--", "android/frame_captures.py"):
            expected.remove("frame")
        check(Counter(j["name"] for j in records) == Counter(expected),
              "Android parallel matrix incomplete")
    elif suite == "android" and any(j.get("name", "").startswith("migration") for j in records):
        names = Counter(j["name"] for j in records)
        if outcome == "success":
            check(names == Counter(["mobile", *(f"migration ({i})" for i in range(29, 36))]),
                  "Android migration matrix incomplete")
        elif outcome == "failure" and names == Counter(["mobile", "migration"]):
            # GitHub emits one unexpanded, unassigned matrix after a failed
            # dependency. It has no runner and cannot provide execution evidence.
            build = next(j for j in records if j["name"] == "mobile")
            matrix = next(j for j in records if j["name"] == "migration")
            check(build["conclusion"] == "failure" and build["labels"] == ["ubuntu-24.04"]
                  and build.get("steps") and build.get("runner_id")
                  and matrix.get("status") == "completed" and matrix["conclusion"] == "skipped"
                  and matrix["labels"] == ["ubuntu-24.04"] and matrix.get("steps") == []
                  and all(k in matrix and matrix[k] is None for k in
                          ("runner_id", "runner_name", "runner_group_id", "runner_group_name")),
                  "invalid Android build failure or assigned migration")
            records = [build]
    for job in records:
        check(job["labels"] in (["ubuntu-24.04"], ["windows-2025"]) and
              job["runner_group_name"] == "GitHub Actions", f"unexpected runner {run}")
        if outcome == "success":
            check(job["conclusion"] == "success", f"incomplete jobs {run}")


def reconcile(original, body, state, summaries, lookup=hosted, *, fresh=None):
    current, ledger = body.split(LEDGER)
    legacy, marker, _ = current.partition(scope.TITLE)
    current = legacy
    before, rows = criteria(original), criteria(current)
    check(len(before) == 99 and rows.keys() == before.keys(), "missing or extra ID")
    for key, row in rows.items():
        check(row[:2] == before[key][:2], f"scope changed for {key}")
    if marker:
        base_count = sum(row[-1] in ("N", "P") for row in rows.values())
        totals(current, rows, state | {"engineering_remaining": base_count}, [])
    else:
        check("register_version" not in state, "missing release scope")
        remaining = totals(current, rows, state, summaries)
    accepted = {}
    evidence = {}
    reviews = {}
    clients = {}
    seen = set()
    for line in ledger.strip().splitlines():
        if not line.strip():
            continue
        key, when, result, sha, suite, ref, test, detail = map(str.strip, line.strip("|").split("|"))
        child = marker and key in scope.ITEMS
        check((key in rows or child) and date.fromisoformat(when) <= date.today(), "unknown task or future date")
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
        if marker and (child or key in scope.NATIVE or key == "T04"):
            if result == "success":
                if key in scope.NATIVE:
                    paths = {"windows": "windows/service/qualify.ps1", "desktop": "desktop/qualify.ps1",
                             "driver": ("windows/driver/maintenance/qualify.ps1" if key == "W06"
                                        else "windows/driver/build.ps1")}
                    check(test == paths[suite], "wrong Windows qualification path")
                identity = key, suite, ref
                check(identity not in seen, "replayed run")
                seen.add(identity)
            scope.record(evidence, key, result, suite, sha, detail)
        if key in levels.PATHS:
            if result == "success":
                check((key, ref) not in seen, "replayed client evidence")
                seen.add((key, ref))
            levels.record(clients, key, result, sha, suite, ref, test)
        if key in levels.SCOPES:
            if result == "approved":
                check(ref not in seen and key not in reviews, "duplicate approval")
                seen.add(ref)
                owner_review(key, sha, ref, detail)
                reviews[key] = sha
            else:
                reviews.pop(key, None)
        if not child:
            accepted[key] = result in ("success", "approved")
    for key, row in rows.items():
        check((row[-1] == "V") == accepted.get(key, False), f"status and last evidence disagree for {key}")
    if marker:
        done = evidence.keys() & scope.ITEMS.keys()
        native_reviews = {k: v for k, v in reviews.items() if k in scope.MIXED}
        approved = scope.transition(rows, evidence, native_reviews)
        if approved:
            check(scope.QUALIFIED, "P02 hosted qualification pending")
            lookup(*scope.QUALIFIED, "work-register", "success")
        for sha in set(reviews.values()):
            current_candidate(sha)
        block, expected, summary = scope.render(rows, done, approved)
        check(body.split(LEDGER)[0] == legacy + block, "release rows or totals")
        check(all(type(state.get(k)) is int and state[k] == v for k, v in expected.items()), "release state")
        for text in summaries:
            first = re.search(r"\d+ engineering tasks and \d+ external gates\. \d+ active, \d+ future\.", text)
            check(first and first.group() == summary, "release summaries")
        # Migration rehearsals also replay snapshots predating the Frame policy.
        if fresh is not None or clients or "client_acceptance" in state or "E08" in reviews:
            actual = levels.verify(rows, clients, reviews, state, fresh or set(), current_candidate)
            lines = [line for line in current.splitlines() if line.startswith(("**U02**", "**U03**"))]
            check(lines == levels.register_lines(actual), "stale Frame register")
        return expected["engineering_remaining"], expected["external_remaining"]
    return remaining


def verify_runs(requests, verify):
    """Validate every distinct run contract within this invocation only."""
    distinct = dict.fromkeys(requests)
    print(f"Hosted evidence: {len(requests)} references, {len(distinct)} distinct contracts", flush=True)
    with ThreadPoolExecutor(max_workers=3) as pool:
        futures = [pool.submit(verify, *contract) for contract in distinct]
        try:
            for result in futures:
                result.result()
        except BaseException:
            for pending in futures:
                pending.cancel()
            raise


def main():
    check(os.getenv("RUNNER_ENVIRONMENT") == "github-hosted", "hosted runners only")
    from review_status import report
    notice = report(json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text(encoding="utf-8")))
    print(f"::notice::Advisory only, {notice}")
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"**Review advisory** — {notice}. This job cannot authorize a merge.\n", file=out)
    original = git("show", f"{BASE}:{REGISTER}")
    def read(name):
        return (ROOT / name).read_text(encoding="utf-8")

    body = read(REGISTER.name)
    check(scope.TITLE in body.split(LEDGER)[0], "versioned register required")
    previous = os.environ.get("PRIOR") or "HEAD^1"
    old = git("show", f"{previous}:{REGISTER}")
    additions = appended(old.split(LEDGER)[1], body.split(LEDGER)[1])
    fresh = set()
    for line in additions:
        if line.strip():
            key, _, result, _, _, ref, _, _ = map(str.strip, line.strip("|").split("|"))
            if key in levels.PATHS and result == "success":
                fresh.add((key, ref))
    state = json.loads(read("STATE.json"))
    # A rejected direct push must not become the new trusted history on retry.
    anchor = "1e68748ba485d72fa6c0c68594f6dd310cac2186"
    appended(git("show", f"{anchor}:{REGISTER}").split(LEDGER)[1], body.split(LEDGER)[1])
    check(not git("diff", "--no-renames", "--name-only", "--diff-filter=a", anchor, "HEAD",
                  "--", str(ROOT / "skill-evidence"), str(ROOT / "SKILL_RECEIPT_BASELINE.json")),
          "P02 receipt history changed")
    # routerx-skill-receipt-v1:start
    from skill_receipt_gate import require_skill_receipts
    receipt_count = require_skill_receipts(body, previous, git, REGISTER, LEDGER)
    print(f"Skill receipts checked: {receipt_count}")
    # routerx-skill-receipt-v1:end
    requests = []
    eng, ext = reconcile(original, body, state, [read("HANDOVER.md"), read("TASKS.md")],
                         lookup=lambda *contract: requests.append(contract), fresh=fresh)
    verify_runs(requests, hosted)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as out:
        print(f"**{eng} engineering tasks and {ext} external gates open**\n", file=out)
        print("| Client | Engineering | Tested revision | Release | Candidate |", file=out)
        print("|---|---|---|---|---|", file=out)
        for key, status in state["client_acceptance"].items():
            print(f"| {key} | {status['engineering']} | {status['tested_revision'] or '—'} "
                  f"| {status['release']} | {status['candidate'] or '—'} |", file=out)
        print("\nRelease qualification never authorizes publication.\n", file=out)
        print("| ID | State | Acceptance | Relevant suites |\n|---|---|---|---|", file=out)
        legacy, release = body.split(LEDGER)[0].split(scope.TITLE)
        for key, (_, desc, status) in criteria(legacy).items():
            print(f"| {key} | {status} | {desc} | {suites_for(key)} |", file=out)
        print("\n" + scope.TITLE + release, file=out)


if __name__ == "__main__":
    main()
