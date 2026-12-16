"""Compare two locked framing harnesses on the same hosted CPU, without network I/O."""
import json
import os
import pathlib
import statistics
import subprocess
import sys
import tempfile

MODES = ("economy", "shared", "correlated", "diverse")
SIZES = (64, 256, 1148)
PAIRS = 9


def parse(text):
    rows = {}
    for line in text.splitlines():
        if not line.startswith("| "):
            continue
        fields = [v.strip() for v in line.strip("|").split("|")]
        if fields[0] == "Mode":
            continue
        mode, size, delivered, framed, extra, p50, p95, p99 = fields
        n = int(size)
        name = f"{mode}-{n}"
        if mode not in MODES or n not in SIZES or name in rows:
            raise ValueError("unexpected framing scenario")
        if delivered != ("40000/40000" if mode == "diverse" else "37500/40000"):
            raise ValueError("delivery regression")
        overhead = (n + 10) * 10000 if mode in ("correlated", "diverse") else 0
        if int(framed) != (n + 8) * 40000 or int(extra) != overhead:
            raise ValueError("unexpected wire cost")
        if not 0 < int(p50) <= int(p95) <= int(p99):
            raise ValueError("invalid percentiles")
        rows[name] = dict(p50_ns=int(p50), p95_ns=int(p95), p99_ns=int(p99))
    if len(rows) != len(MODES) * len(SIZES):
        raise ValueError("incomplete framing matrix")
    return rows


def sample(exe):
    with tempfile.TemporaryDirectory() as work:
        cost = pathlib.Path(work, "cost")
        out = subprocess.check_output(
            ["/usr/bin/time", "-f", "%U %S %M", "-o", cost, exe],
            text=True, timeout=30, env={**os.environ, "LC_ALL": "C"})
        user, kernel, rss = cost.read_text().split()
        rows = parse(out)
        cpu = round((float(user) + float(kernel)) * 1000)
        if cpu <= 0 or int(rss) <= 0:
            raise ValueError("missing process costs")
        rows["process"] = dict(cpu_ms=cpu, rss_kib=int(rss))
        return rows


def compare(reference, candidate):
    if len(reference) != PAIRS or len(candidate) != PAIRS:
        raise ValueError("incomplete sample series")
    # Require both a relative and an absolute increase to allow for VM noise.
    budgets = {"p50_ns": (1.25, 150), "p95_ns": (1.35, 250),
               "p99_ns": (1.70, 800), "cpu_ms": (1.25, 40), "rss_kib": (1.30, 1024)}
    table = []
    for case, values in reference[0].items():
        for metric in values:
            baseline, current = (statistics.median(r[case][metric] for r in runs)
                                 for runs in (reference, candidate))
            ratio, delta = budgets[metric]
            ceiling = max(round(baseline * ratio), baseline + delta)
            table.append(dict(case=case, metric=metric, baseline=baseline,
                              current=current, ceiling=ceiling, passed=current <= ceiling))
    return table


def main():
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
        raise SystemExit("requires standard hosted benchmark environment")
    _, before, after = sys.argv
    # Warm each executable, then reverse the order on alternate pairs.
    sample(before)
    sample(after)
    data = {"baseline": [], "candidate": []}
    order = (("baseline", before), ("candidate", after))
    for i in range(PAIRS):
        for label, exe in (order if i % 2 == 0 else reversed(order)):
            data[label].append(sample(exe))
    checks = compare(*data.values())
    record = dict(reference=os.environ["REFERENCE"], revision=os.environ["GITHUB_SHA"],
                  samples=data, checks=checks)
    pathlib.Path("frame-cost.json").write_text(json.dumps(record, indent=2) + "\n")
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
        def emit(line):
            print(line)
            print(line, file=summary)
        emit("### Nine paired runs against " + record["reference"])
        emit("Median of per-run percentiles for one four-frame group. CPU and peak RSS cover a full matrix.")
        emit("\n| Case | Metric | Reference | Current | Ceiling | Result |")
        emit("|---|---|---:|---:|---:|---|")
        for r in checks:
            emit("| {case} | {metric} | {baseline} | {current} | {ceiling} | ".format(**r)
                 + ("pass" if r["passed"] else "FAIL") + " |")
    if not all(r["passed"] for r in checks):
        raise SystemExit("framing budget exceeded")


if __name__ == "__main__":
    main()
