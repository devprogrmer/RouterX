"""F01. Disposable hosted namespaces only. See docs/FABRIC_COMPARISON.md."""
import json
import os
from pathlib import Path
import pwd
import select
import socket
import statistics
import subprocess as sp
import sys
import tempfile
import time

INGRESS, EGRESS = "rxrelay", "rxexit"
PLAYER, GAME = ("10.48.0.1", 39321), ("10.48.0.2", 39100)
CONTROL = "10.46.0.2:39170"
COUNT, SIZE, WINDOW = 4096, 1024, 8
PROFILES = ("concurrent", "guided", "managed", "partition")


def payload(role):
    # Connected endpoints only. Sequence and body must both match.
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        server = role == "origin"
        sock.bind(GAME if server else PLAYER)
        sock.connect(PLAYER if server else GAME)
        sock.settimeout(4)
        if server:
            print("ready", flush=True)
            for _ in range(COUNT + 1):
                data = sock.recv(SIZE + 1)
                if len(data) != SIZE:
                    raise ValueError("unexpected datagram size")
                sock.send(data)
            return
        frames = [i.to_bytes(4, "big") + bytes([i % 251]) * (SIZE - 4)
                  for i in range(COUNT + 1)]
        sock.send(frames[0])
        if sock.recv(SIZE + 1) != frames[0]:
            raise ValueError("setup echo mismatch")
        start = time.monotonic_ns()
        for i in range(1, COUNT + 1, WINDOW):
            expected = frames[i:i + WINDOW]
            for data in expected:
                sock.send(data)
            if sorted(sock.recv(SIZE + 1) for _ in expected) != expected:
                raise ValueError("missing, corrupt or duplicate echo")
        print(start, time.monotonic_ns() - start)


def run(*cmd):
    return sp.check_output(cmd, text=True, timeout=15).strip()


def inside(ns, *args, user=False):
    drop = ["runuser", "-u", pwd.getpwuid(os.getuid()).pw_name, "--"] if user else []
    return ["sudo", "-n", "ip", "netns", "exec", ns, *drop, *args]


def probe(start):
    def peer(ns, role):
        return inside(ns, "env", "GITHUB_ACTIONS=true", "RUNNER_ENVIRONMENT=github-hosted",
                      "python3", __file__, role, user=True)

    with sp.Popen(peer(EGRESS, "origin"), stdout=sp.PIPE, text=True) as server:
        if not select.select([server.stdout], [], [], 5)[0] or server.stdout.readline() != "ready\n":
            raise TimeoutError("origin did not bind")
        first, elapsed = map(int, run(*peer(INGRESS, "player")).split())
        if server.wait(5) or elapsed <= 0 or first <= start:
            raise RuntimeError("invalid delivery interval")
        return (first - start) / 1e6, COUNT * SIZE * 8000 / elapsed


def interface(ns):
    # Only a missing device is treated as absent.
    links = json.loads(run("sudo", "-n", "ip", "-n", ns, "-j", "link", "show"))
    return next((link for link in links if link["ifname"] == "rxwg0"), None)


def ready(ns, previous=None):
    until = time.monotonic() + 16
    while time.monotonic() < until:
        link = interface(ns)
        if (link and link["ifindex"] != previous and link["mtu"] == 1320
                and "UP" in link["flags"]):
            routes = run("sudo", "-n", "ip", "-n", ns, "route", "show", "dev", "rxwg0")
            if ("10.48.0.2" if ns == INGRESS else "10.48.0.1") in routes:
                return link["ifindex"]
        time.sleep(.05)
    raise TimeoutError(f"{ns} link failed to converge")


def sample(root, profile):
    binary = Path(os.environ["RUNNER_TEMP"])
    managed = profile in ("managed", "partition")
    run("bash", "lab/pki.sh", root)
    run(binary / "labwire", root, *([] if managed else ["standalone"]))
    spaces, jobs = [], []

    def launch(ns, *args, user=False):
        proc = sp.Popen(inside(ns, *args, user=user), stdin=sp.DEVNULL)
        jobs.append(proc)
        return proc

    def start_peer(ns):
        directory = root / ns
        if managed:
            if (directory / "wire.signed").exists():
                raise RuntimeError("managed assignment must come from controller")
            return launch(ns, binary / "routerx-node-agent", directory, directory / "state",
                          ns, CONTROL, "relay.routerx.test", "--watch")
        return launch(ns, binary / "routerx-link", directory)

    try:
        for ns in (INGRESS, EGRESS):
            run("sudo", "-n", "ip", "netns", "add", ns)
            spaces.append(ns)
            run("sudo", "-n", "ip", "-n", ns, "link", "set", "lo", "up")
        run("sudo", "-n", "ip", "-n", INGRESS, "link", "add", "left", "type", "veth",
            "peer", "name", "right", "netns", EGRESS)
        for ns, dev, ip in [(INGRESS, "left", "10.46.0.1/30"), (EGRESS, "right", "10.46.0.2/30")]:
            run("sudo", "-n", "ip", "-n", ns, "addr", "add", ip, "dev", dev)
            run("sudo", "-n", "ip", "-n", ns, "link", "set", dev, "up")
            if run("sudo", "-n", "ip", "-n", ns, "route", "show", "default"):
                raise RuntimeError("unexpected default route")
        if managed:
            launch(EGRESS, binary / "routerx-control", CONTROL, root / "server", user=True)
            for _ in range(50):
                if CONTROL in run(*inside(EGRESS, "ss", "-lnt")):
                    break
                time.sleep(.05)
            else:
                raise TimeoutError("controller unavailable")
        start = time.monotonic_ns()
        start_peer(EGRESS)
        if profile == "guided":
            ready(EGRESS)
        owner = start_peer(INGRESS)
        ready(EGRESS)
        old = ready(INGRESS)
        setup, before = probe(start)
        if profile == "partition":
            # Interrupt only controller pulls, leaving the UDP underlay available.
            run(*inside(INGRESS, "nft", "add", "table", "inet", "fault"))
            run(*inside(INGRESS, "nft", "add chain inet fault out { type filter hook output priority -20; }"))
            run(*inside(INGRESS, "nft", "add rule inet fault out tcp dport 39170 reject with tcp reset"))
        fault = time.monotonic_ns()
        run("sudo", "-n", "ip", "-n", INGRESS, "link", "set", "rxwg0", "mtu", "1280")
        if not managed:
            if owner.wait(6) or interface(INGRESS) is not None:
                raise RuntimeError("standalone owner failed to withdraw")
            owner = start_peer(INGRESS)
        elif profile == "partition":
            time.sleep(4)
            if interface(INGRESS) is not None:
                raise RuntimeError("isolated node restored without authorization")
            run(*inside(INGRESS, "nft", "delete", "table", "inet", "fault"))
        ready(INGRESS, old)
        recovery, after = probe(fault)
        if owner.poll() is not None:
            raise RuntimeError("owner lost after repair")
        return setup, before, recovery, after
    finally:
        # Only namespaces successfully created by this invocation are owned.
        for ns in spaces:
            pids = run("sudo", "-n", "ip", "netns", "pids", ns).split()
            if pids:
                sp.run(["sudo", "-n", "kill", "-TERM", *pids], timeout=5, check=False)
        for proc in jobs:
            proc.wait(8)
        for ns in spaces:
            if interface(ns) or run("sudo", "-n", "ip", "netns", "pids", ns):
                raise RuntimeError("namespace not drained")
            run("sudo", "-n", "ip", "netns", "del", ns)


def main():
    results = {profile: [] for profile in PROFILES}
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as summary:
        def report(line):
            print(line, flush=True)
            print(line, file=summary, flush=True)

        report("| Round | RouterX profile | Setup ms | Payload Mbit/s | Recovery ms | Recovered Mbit/s |")
        report("|---|---|---:|---:|---:|---:|")
        for i in range(len(PROFILES)):
            for profile in PROFILES[i:] + PROFILES[:i]:
                print(f"Starting sample {i + 1} {profile}", flush=True)
                with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as tmp:
                    row = sample(Path(tmp), profile)
                results[profile].append(row)
                report(f"| {i + 1} | {profile} | " + " | ".join(f"{x:.3f}" for x in row) + " |")
        for profile, rows in results.items():
            medians = map(statistics.median, zip(*rows, strict=True))
            report(f"| Median | {profile} | " + " | ".join(f"{x:.3f}" for x in medians) + " |")


if __name__ == "__main__":
    if (os.getenv("GITHUB_ACTIONS") != "true" or os.getenv("RUNNER_ENVIRONMENT") != "github-hosted"
            or os.geteuid() == 0):
        raise SystemExit("requires an unprivileged user on a disposable standard hosted runner")
    if len(sys.argv) == 1:
        main()
    elif sys.argv[1:] in (["player"], ["origin"]):
        payload(sys.argv[1])
    else:
        raise SystemExit("invalid role")
