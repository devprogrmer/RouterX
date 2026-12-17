"""Offline comparison of opt-in, paired end-to-end game measurements.

Read a single bounded JSON document on stdin. Never upload samples or emit
raw events, identifiers, network addresses or a production routing decision.
"""
from collections import Counter
import json
import sys
from statistics import median


def require(condition):
    if not condition:
        raise ValueError("invalid paired measurement")


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs))
    return result


def integer(value, low, high):
    require(type(value) is int and low <= value <= high)
    return value


def percentile(values, p):
    if not values:
        return None
    return sorted(values)[(len(values)*p + 99)//100 - 1]


def measure(leg, count):
    require(type(leg) is dict and set(leg) == {"rtt_us","wire_bytes","disconnects","egress_changes"})
    times = leg["rtt_us"]
    require(type(times) is list and len(times) == count)
    valid, changes = [], []
    longest = burst = 0
    previous = None
    for sample in times:
        if sample is None:
            burst += 1
            longest = max(longest, burst)
            previous = None
            continue
        valid.append(integer(sample, 1, 60_000_000))
        if previous is not None:
            changes.append(abs(sample-previous))
        previous = sample
        burst = 0
    return dict(sent=count, received=len(valid), lost=count-len(valid), longest_loss_run=longest,
                median_us=percentile(valid,50), p95_us=percentile(valid,95), p99_us=percentile(valid,99),
                p95_adjacent_change_us=percentile(changes,95),
                wire_bytes=integer(leg["wire_bytes"],1,10**12),
                disconnects=integer(leg["disconnects"],0,count),
                egress_changes=integer(leg["egress_changes"],0,count))


def summarize(windows):
    # Compare like-for-like windows only. Do not pool RTTs or discard
    # adverse outcomes when summarizing complete matched windows.
    groups = {}
    for w in windows:
        key = w["interval_ms"], w["payload_bytes"], w["direct"]["sent"]
        groups.setdefault(key, []).append(w)
    reports = []
    for (interval, payload, count), rows in sorted(groups.items()):
        orders = {}
        for first in ("direct","routed"):
            subset = [w for w in rows if w["first"] == first]
            comparable = [w for w in subset if min(w["direct"]["received"],w["routed"]["received"]) >= 100]
            deltas = [w["routed_minus_direct"]["p95_us"] for w in comparable]
            totals = {}
            for mode in ("direct","routed"):
                totals[mode] = {k:sum(w[mode][k] for w in subset)
                                for k in ("sent","lost","disconnects","egress_changes","wire_bytes")}
            orders[first] = dict(pairs=len(subset), comparable_pairs=len(deltas),
                                 outcomes=dict(Counter(w["result"] for w in subset)),
                                 median_p95_delta_us=median(deltas) if deltas else None,
                                 totals=totals)
        a,b = orders["direct"],orders["routed"]
        if a["pairs"] != b["pairs"]:
            status = "unbalanced"
        elif any(v["pairs"] != v["comparable_pairs"] for v in orders.values()):
            status = "incomplete"
        else:
            x,y = a["median_p95_delta_us"],b["median_p95_delta_us"]
            if x*y < 0:
                status = "opposite_signs"
            elif x*y == 0:
                status = "includes_tie"
            else:
                status = "same_sign"
        reports.append(dict(interval_ms=interval, payload_bytes=payload, requests_per_leg=count,
                            p95_direction_by_order=status, by_first=orders,
                            reliability_regressions=sum(w["result"]=="reliability_regression" for w in rows)))
    return reports


def compare(document):
    require(type(document) is dict and set(document) == {"version","consent","scope","matched","pairs"})
    require(document["version"] == "routerx/paired/1" and document["consent"] is True
            and document["scope"] == "game-round-trip" and document["matched"] is True)
    pairs = document["pairs"]
    require(type(pairs) is list and 2 <= len(pairs) <= 24 and len(pairs)%2 == 0)
    windows = []
    order = Counter()
    for pair in pairs:
        require(type(pair) is dict and set(pair) == {"first","interval_ms","payload_bytes","direct","routed"})
        require(pair["first"] in ("direct","routed"))
        order[pair["first"]] += 1
        interval = integer(pair["interval_ms"],10,10000)
        payload = integer(pair["payload_bytes"],1,65535)
        require(type(pair["direct"]) is dict and type(pair["direct"].get("rtt_us")) is list)
        count = integer(len(pair["direct"]["rtt_us"]),100,10000)
        direct, routed = (measure(pair[name],count) for name in ("direct","routed"))
        require(min(direct["wire_bytes"],routed["wire_bytes"]) >= payload*count)
        differences = {k:routed[k]-direct[k] if None not in (routed[k], direct[k]) else None for k in direct}
        # A lower RTT with more dropped responses is not a reliable improvement.
        # Evaluate each matched pair independently and retain contradictory results.
        risks = [k for k in ("disconnects","egress_changes","lost","longest_loss_run")
                 if routed[k] > direct[k]]
        if risks:
            result = "reliability_regression"
        elif min(direct["received"],routed["received"]) < 100 or differences["p95_adjacent_change_us"] is None:
            result = "insufficient_responses"
        elif differences["p95_us"] < 0 and all(differences[k] <= 0 for k in
                ("median_us","p99_us","p95_adjacent_change_us")):
            result = "lower_routed_tail"
        elif all(differences[k] >= 0 for k in ("median_us","p95_us","p99_us","p95_adjacent_change_us")):
            result = "no_latency_gain"
        else:
            result = "mixed"
        windows.append(dict(first=pair["first"], interval_ms=interval, payload_bytes=payload,
                            direct=direct,routed=routed,routed_minus_direct=differences,
                            wire_change_percent=round(100*differences["wire_bytes"]/direct["wire_bytes"],2),
                            result=result))
    require(order["direct"] == order["routed"])
    return dict(version="routerx/comparison/1", release_qualified=False,
                results=dict(Counter(w["result"] for w in windows)), windows=windows, groups=summarize(windows))


if __name__ == "__main__":
    try:
        raw = sys.stdin.buffer.read(8*1024*1024+1)
        require(len(raw)<=8*1024*1024)
        result = compare(json.loads(raw,object_pairs_hook=unique))
    except (ValueError,TypeError,RecursionError,OverflowError):
        raise SystemExit("Invalid paired game measurements")
    print(json.dumps(result,indent=2))
