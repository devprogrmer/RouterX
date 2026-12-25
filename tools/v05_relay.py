"""Run paired authenticated local QUIC exchanges on one allowed CPU."""
import json
import os
import select
import signal
import socket
import statistics
import subprocess
import sys
import tempfile
from pathlib import Path

PAIRS = 4
ABSOLUTE = {"setup_p95_ns": 10**9, "rebind_p95_ns": 10**9, "echo_p99_ns": 20_000_000,
            "peak_kib": 65_536, "growth_kib": 8192, "cpu_us": 250}
NOISE = {"setup_p95_ns": (1.35, 2_000_000), "rebind_p95_ns": (1.35, 2_000_000),
         "echo_p99_ns": (1.50, 1_000_000), "cpu_us": (1.25, 10),
         "peak_kib": (1.30, 1024), "bytes_per_exchange": (1.05, 1)}


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def open_resources(pid):
    fds = list(Path(f"/proc/{pid}/fd").iterdir())
    return len(fds), sum(os.readlink(fd).startswith("socket:") for fd in fds)


def measure(build, root):
    subprocess.run(["bash", "lab/pki.sh", root], check=True, timeout=15)
    subprocess.run([os.environ["LAB_GRANT"], root, "udp", "192.0.2.1:49100"], check=True, timeout=5)
    with subprocess.Popen([build / "routerx-relay", "127.0.0.1:49101", root / "server"],
                          stderr=subprocess.PIPE) as relay:
        try:
            require(select.select([relay.stderr], [], [], 5)[0]
                    and relay.stderr.readline().strip() == b"listening", "relay failed to listen")
            before = open_resources(relay.pid)
            result = subprocess.run([build / "examples/v05_echo", root / "client", str(relay.pid)],
                                    text=True, stdout=subprocess.PIPE, timeout=52)
            print(result.stdout, flush=True)
            result.check_returncode()
            row = {k: int(v) for k, v in (line.split() for line in result.stdout.splitlines())}
            require(row["setup_count"] == row["rebind_count"] == row["cleanup_count"] == 20
                    and row["echo_count"] == 120_000, "incomplete sample")
            row["cpu_us"] = row["ticks"] * 1e6 / os.sysconf("SC_CLK_TCK") / row["echo_count"]
            row["throughput"] = row["echo_count"] * 1e9 / row["elapsed_ns"]
            row["bytes_per_exchange"] = row["wire_bytes"] / row["echo_count"]
            require(row["ticks"] > 0 and row["wire_bytes"] > row["payload_bytes"] == 117_440_000,
                    "invalid CPU or bandwidth accounting")
            row["overhead_pct"] = 100 * (row["wire_bytes"] / row["payload_bytes"] - 1)
            row["growth_kib"] = max(row[f"rss_{n}"] for n in range(0, 120001, 10000)) - row["rss_0"]
            status = Path(f"/proc/{relay.pid}/status").read_text()
            row["peak_kib"] = int(status.split("VmHWM:")[1].split()[0])
            row["threads"] = int(status.split("Threads:")[1].split()[0])
            row["fd_before"], row["sockets_before"] = before
            row["fd_after"], row["sockets_after"] = open_resources(relay.pid)
            require(row["sockets_before"] == row["sockets_after"] and row["fd_after"] <= row["fd_before"],
                    "relay resources remained after authenticated close")
            relay.send_signal(signal.SIGINT)
            require(relay.wait(timeout=5) == 0, "unclean relay shutdown")
        finally:
            if relay.poll() is None:
                relay.kill()
    for endpoint in [("127.0.0.1", 49101), ("192.0.2.1", 49100)]:
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as probe:
            probe.bind(endpoint)
    return row


def main():
    require(os.environ["RUNNER_ENVIRONMENT"] == "github-hosted", "hosted only")
    os.sched_setaffinity(0, {min(os.sched_getaffinity(0))})
    builds = dict(zip(("baseline", "candidate"), map(Path, sys.argv[1:]), strict=True))
    samples = {key: [] for key in builds}
    report = dict(reference=os.environ["PIN"], candidate=os.environ["GITHUB_SHA"],
                  tick_hz=os.sysconf("SC_CLK_TCK"), samples=samples, failures=[])
    output = Path("v05-relay.json")
    try:
        for i in range(PAIRS):
            for key in (builds if i % 2 == 0 else reversed(builds)):
                print(f"V05 pair {i + 1} {key}", flush=True)
                with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as folder:
                    row = measure(builds[key], Path(folder))
                samples[key].append(row)
                for name, ceiling in ABSOLUTE.items():
                    if row[name] > ceiling:
                        report["failures"].append([key, i + 1, name, row[name], ceiling])
        medians = {k: {m: statistics.median(row[m] for row in rows) for m in rows[0]}
                   for k, rows in samples.items()}
        report["medians"] = medians
        for name, (ratio, delta) in NOISE.items():
            baseline = medians["baseline"][name]
            limit = max(baseline * ratio, baseline + delta)
            if medians["candidate"][name] > limit:
                report["failures"].append(["paired", name, medians["candidate"][name], limit])
        print("V05 medians", json.dumps(medians))
        require(not report["failures"], str(report["failures"]))
    finally:
        output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
