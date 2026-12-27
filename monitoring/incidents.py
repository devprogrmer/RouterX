"""Single-observer incident delivery. This process cannot change game routing."""
import http.client
import json
import math
import os
from pathlib import Path
import re
import secrets
import ssl
import subprocess
import sys
import time
from urllib.parse import urlencode

MAX_ATTEMPTS = 4
ALERTS = frozenset({
    "RouterXPlatformScrapeUnavailable", "RouterXTopologyUnavailable",
    "RouterXTopologyExpiring", "RouterXIncidentUnresolved", "RouterXNodeCertificateExpiring",
    "RouterXLinkReportsMissing", "RouterXWireLinkDrift",
})
CRITICAL = {"RouterXWireLinkDrift", "RouterXPlatformScrapeUnavailable",
            "RouterXTopologyUnavailable", "unavailable", "missing", "credential"}
REASONS = ALERTS | CRITICAL | {"degraded"}


def query(expr):
    conn = http.client.HTTPConnection("127.0.0.1", 9090, timeout=1)
    try:
        conn.request("GET", "/api/v1/query?" + urlencode({"query":expr}))
        response = conn.getresponse()
        data = response.read(65537)
        if response.status != 200 or len(data) > 65536:
            raise ValueError("observer unavailable")
        result = json.loads(data)
        if result["status"] != "success" or result["data"]["resultType"] != "vector":
            raise ValueError("invalid observer response")
        rows = result["data"]["result"]
        if not isinstance(rows, list) or len(rows) > 32:
            raise ValueError("invalid cardinality")
        return rows
    finally:
        conn.close()


def inspect_source(now, read=query):
    """One dedicated target. Never interpret missing or ambiguous data as recovery."""
    causes = set()

    def scalar(expr):
        rows = read(expr)
        if len(rows) != 1:
            raise ValueError("missing observation")
        value = float(rows[0]["value"][1])
        if not math.isfinite(value):
            raise ValueError("invalid observation")
        return value

    try:
        up = 'up{job="routerx-platform"}'
        stamp = scalar("timestamp(" + up + ")")
        if scalar(up) != 1:
            causes.add("unavailable")
        for row in read('ALERTS{job="routerx-platform",alertstate="firing"}'):
            name = row["metric"]["alertname"]
            if name not in ALERTS:
                raise ValueError("unknown alarm")
            causes.add(name)
        observed = scalar('timestamp(routerx_desired_nodes{job="routerx-platform"})')
        duration = "routerx:scrape_duration_seconds:p95_5m"
        success = "routerx:scrape_success:ratio5m"
        samples = (stamp, observed, scalar(f"timestamp({duration})"), scalar(f"timestamp({success})"))
        if any(not -2 <= now - t <= 45 for t in samples):
            causes.add("missing")
        if scalar(duration) >= 2 or scalar(success) < 0.95:
            causes.add("degraded")
        return causes, min(samples)
    except (OSError, ValueError, KeyError, TypeError, IndexError, OverflowError,
            RecursionError, http.client.HTTPException):
        return causes | {"missing"}, 0


def client_context(credentials, channel):
    ctx = ssl.create_default_context(cafile=str(credentials / "ca.pem"))
    ctx.minimum_version = ssl.TLSVersion.TLSv1_3
    ctx.load_cert_chain(credentials / f"client{channel}.pem", credentials / f"client{channel}.key",
                        password=lambda: b"")
    return ctx


def notify(ctx, channel, payload):
    """Only two local mTLS receivers. Never accept a URL or command from an alert."""
    if ctx is None:
        return False
    try:
        conn = http.client.HTTPSConnection("localhost", 9443 + channel, timeout=1, context=ctx)
        try:
            conn.request("POST", "/v1/incidents", json.dumps(payload, sort_keys=True).encode(),
                         {"Content-Type":"application/json", "Idempotency-Key":payload["key"]})
            reply = conn.getresponse()
            return reply.status == 204 and reply.getheader("Idempotency-Key") == payload["key"]
        finally:
            conn.close()
    except (OSError, ValueError, http.client.HTTPException):
        return False


def load(path):
    if not path.exists():
        return {}
    with path.open("rb") as src:
        body = src.read(8193)
    if len(body) > 8192:
        raise ValueError("incident state exceeds budget")
    value = json.loads(body)
    if value == {}:
        return value
    if not isinstance(value, dict) or set(value) != {
            "id", "revision", "opened", "causes", "healthy", "closing",
            "escalated", "exhausted", "outbox"}:
        raise ValueError("invalid incident state")
    def timestamp(t):
        return type(t) in (float, int) and 0 <= t < 1e12

    causes = value["causes"]
    revision = value["revision"]
    if (not isinstance(value["id"], str) or not re.fullmatch("[a-f0-9]{32}", value["id"])
            or type(revision) is not int or not 1 <= revision < 2**63
            or not timestamp(value["opened"])
            or value["healthy"] is not None and not timestamp(value["healthy"])
            or any(type(value[k]) is not bool for k in ("closing", "escalated", "exhausted"))
            or not causes or causes != sorted(REASONS.intersection(causes))
            or not isinstance(value["outbox"], dict)):
        raise ValueError("invalid incident metadata")
    for channel, job in value["outbox"].items():
        if (channel not in ("0", "1") or channel == "1" and not value["escalated"]
                or not isinstance(job, dict) or set(job) != {"tries", "next", "body"}
                or type(job["tries"]) is not int or not 0 <= job["tries"] <= MAX_ATTEMPTS
                or not timestamp(job["next"]) or not isinstance(job["body"], dict)):
            raise ValueError("invalid retry")
        phase = job["body"].get("phase")
        phases = ("resolved",) if value["closing"] else ("open", "updated", "reopened", "escalated")
        if phase not in phases or job["body"] != {
                "incident":value["id"], "key":f'{value["id"]}-{revision}-{channel}',
                "phase":phase, "revision":revision, "opened":value["opened"], "causes":causes}:
            raise ValueError("invalid retry payload")
    return value


def store(path, state):
    tmp = path.with_suffix(".tmp")
    with tmp.open("w") as out:
        json.dump(state, out, sort_keys=True, allow_nan=False)
        out.flush()
        os.fsync(out.fileno())
    os.replace(tmp, path)
    fd = os.open(path.parent, os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def advance(path, now, causes, stamp, send):
    state = load(path)
    if causes - REASONS:
        raise ValueError("unknown incident class")
    if not state and not causes:
        return

    def schedule(index, phase):
        key = f'{state["id"]}-{state["revision"]}-{index}'
        state["outbox"][str(index)] = {
            "tries":0, "next":now,
            "body":{"incident":state["id"], "key":key, "phase":phase,
                    "revision":state["revision"], "opened":state["opened"],
                    "causes":state["causes"]},
        }

    def transition(phase, channels):
        state.update(revision=state["revision"]+1, outbox={}, exhausted=False,
                     closing=phase=="resolved")
        for channel in channels:
            schedule(channel, phase)

    if not state:
        state = dict(id=secrets.token_hex(16), opened=now, revision=0,
                     causes=sorted(causes), healthy=None, escalated=False)
        transition("open", [0])
    elif causes:
        state["healthy"] = None
        added = causes - set(state["causes"])
        state["causes"] = sorted(set(state["causes"]) | causes)
        if state["closing"]:
            transition("reopened", [0, 1] if state["escalated"] else [0])
        elif added:
            # At most one update per previously unseen approved cause.
            transition("updated", [0, 1] if state["escalated"] else [0])
    elif not state["closing"]:
        if state["healthy"] is None or stamp < state["healthy"]:
            state["healthy"] = stamp
        elif stamp >= state["healthy"] + 15:
            transition("resolved", [0, 1] if state["escalated"] else [0])

    def deliver(index):
        job = state["outbox"].get(str(index))
        if not job or job["tries"] >= MAX_ATTEMPTS or now < job["next"]:
            return
        job["tries"] += 1
        job["next"] = now + 15 * 2 ** (job["tries"] - 1)
        # A crash after remote acceptance replays the same key, never a new page.
        store(path, state)
        ok = send(index, job["body"])
        if ok:
            del state["outbox"][str(index)]
        print(json.dumps({"incident":state["id"], "phase":job["body"]["phase"],
                          "channel":index, "attempt":job["tries"], "accepted":ok}))
        store(path, state)

    deliver(0)
    if not state["closing"] and not state["escalated"] and (
            "0" in state["outbox"] or causes & CRITICAL or (causes and now-state["opened"] >= 60)):
        state["escalated"] = True
        schedule(1, "escalated")
    deliver(1)
    state["exhausted"] = any(job["tries"] >= MAX_ATTEMPTS for job in state["outbox"].values())
    if state["closing"] and not state["outbox"]:
        state = {}
    store(path, state)
    return state


def main():
    directory = Path(os.environ["STATE_DIRECTORY"])
    creds = Path(os.environ["CREDENTIALS_DIRECTORY"])
    now = time.time()
    causes, stamp = inspect_source(now)
    for name in ("monitor.pem", "client0.pem", "client1.pem"):
        status = subprocess.run(["/usr/bin/openssl","x509","-noout","-checkend","300",
                                 "-in",str(creds / name)], timeout=1,
                                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        if status.returncode:
            causes.add("credential")
    contexts = {}
    for channel in (0, 1):
        try:
            contexts[channel] = client_context(creds, channel)
        except (OSError, ValueError):
            causes.add("credential")
    state = advance(directory / "current.json", now, causes, stamp,
                    lambda channel, payload: notify(contexts.get(channel), channel, payload))
    if state and state["exhausted"]:
        print("RouterX incident delivery exhausted. Check both receivers.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Exception:
        sys.exit("RouterX incident state unavailable. Inspect the protected service.")
