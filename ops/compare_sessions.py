"""Offline comparison of opt-in, paired end-to-end game measurements.

Read a single bounded JSON document on stdin. Never upload samples or emit
raw events, identifiers, network addresses or a production routing decision.
"""
from collections import Counter
import json
import sys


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
                results=dict(Counter(w["result"] for w in windows)), windows=windows)


if __name__ == "__main__":
    try:
        raw = sys.stdin.buffer.read(8*1024*1024+1)
        require(len(raw)<=8*1024*1024)
        result = compare(json.loads(raw,object_pairs_hook=unique))
    except (ValueError,TypeError,RecursionError,OverflowError):
        raise SystemExit("Invalid paired game measurements")
    print(json.dumps(result,indent=2))
