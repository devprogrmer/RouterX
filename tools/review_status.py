"""Read-only, advisory GitHub review snapshot. Never grants acceptance."""
import json
import re
import subprocess


def flags(sha, pr):
    issues = []
    current = (isinstance(sha, str) and re.fullmatch("[0-9a-f]{40}", sha)
               and pr.get("headRefOid") == sha and pr.get("baseRefName") == "main")
    if not current or pr.get("reviewDecision") != "APPROVED" or pr.get("isDraft") is not False:
        issues.append("review unconfirmed")
    checks = pr.get("statusCheckRollup") or []
    trace = [c for c in checks if c.get("name") == "trace"]
    if (not current or len(trace) != 1 or trace[0].get("workflowName") != "Acceptance register"
            or any(c.get("status") != "COMPLETED" or c.get("conclusion") != "SUCCESS"
                   for c in checks)):
        issues.append("check evidence incomplete")
    return issues


def query_pr(number):
    fields = "baseRefName,headRefOid,reviewDecision,isDraft,statusCheckRollup"
    data = subprocess.check_output(
        ["gh", "pr", "view", str(number), "--repo", "devprogrmer/RouterX", "--json", fields],
        stderr=subprocess.DEVNULL, timeout=15)
    return json.loads(data)


def report(event, query=query_pr):
    pr = event.get("pull_request") or {}
    number = pr.get("number")
    sha = (pr.get("head") or {}).get("sha")
    if type(number) is not int or number < 1:
        return "review unconfirmed (no PR context)"
    try:
        issues = flags(sha, query(number))
    except (OSError, ValueError, TypeError, AttributeError, subprocess.SubprocessError):
        return "review unconfirmed (metadata unavailable)"
    return ", ".join(issues) if issues else "snapshot only, recheck before merge"
