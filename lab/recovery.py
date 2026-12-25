"""V02 continuous probes inside one disposable managed ingress namespace."""
import errno
import os
from pathlib import Path
import socket
import sys
import time


def main(root, node):
    if (os.getenv("GITHUB_ACTIONS") != "true" or os.getenv("RUNNER_ENVIRONMENT") != "github-hosted"
            or os.geteuid() == 0 or node not in (1, 2, 5)):
        raise SystemExit("hosted managed ingress required")

    def address(i):
        return f"10.78.0.{i}", 39100

    red = node != 5
    primary = 3 if red else 6
    foreign = 6 if red else 3
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        sock.bind((address(node)[0], 0))
        start = time.monotonic_ns()
        last_service = start
        last_primary = None
        max_gap = interrupted = recovered = failed_over = 0
        attempts = alternate = late = 0
        phase = None
        consecutive = 0
        served = 0

        def exchange(dst, seq):
            nonlocal late
            body = bytes([node, dst]) + seq.to_bytes(4, "big")
            sock.sendto(body, address(dst))
            until = time.monotonic() + .12
            while (remaining := until - time.monotonic()) > 0:
                sock.settimeout(remaining)
                try:
                    data, peer = sock.recvfrom(128)
                except socket.timeout:
                    break
                if data == bytes([dst]) + body and peer == address(dst):
                    return True
                # A queued primary can arrive after fallback. Never credit it.
                if (red and peer == address(3) and len(data) == 7
                        and data[:3] == bytes([3, node, 3])
                        and int.from_bytes(data[3:], "big") <= seq):
                    late += 1
                    continue
                raise RuntimeError("wrong route, session or payload")
            return False

        while time.monotonic_ns() - start < 75_000_000_000:
            stage, stamp = (root / "phase").read_text().split()
            if stage == "stop":
                break
            if stage != phase:
                phase = stage
                consecutive = 0
                try:
                    sock.sendto(b"blocked", address(foreign))
                except OSError as exc:
                    if exc.errno != errno.ENETUNREACH:
                        raise
                else:
                    raise RuntimeError("unexpected cross-pool route")

            attempts += 1
            ok = exchange(primary, attempts)
            if not ok:
                if not red or not exchange(4, attempts):
                    raise RuntimeError(f"surviving route unavailable node={node} phase={phase}")
                alternate += 1
            now = time.monotonic_ns()
            served += 1
            max_gap = max(max_gap, now - last_service)
            last_service = now
            if red and not ok and phase == "partition" and not failed_over:
                failed_over = now - int(stamp)
            if ok:
                if red and phase == "restore" and not recovered:
                    recovered = now - int(stamp)
                    interrupted = now - last_primary
                last_primary = now
            expected = not red or phase in ("baseline", "restore")
            consecutive = consecutive + 1 if ok == expected else 0
            if consecutive == (32 if phase == "restore" else 4):
                (root / f"{phase}-{node}").touch()
            time.sleep(.04)
        else:
            raise TimeoutError("coordinator deadline exceeded")
        if red and not (0 < failed_over < 3_000_000_000 and 0 < recovered < 12_000_000_000):
            raise RuntimeError("missing or late failover or recovery")
        print(f"V02 node={node} served={served}/{attempts} primary={served-alternate} "
              f"alternate={alternate} late={late} max_service_gap_ms={max_gap/1e6:.1f} "
              f"first_alternate_ms={failed_over/1e6:.1f} primary_gap_ms={interrupted/1e6:.1f} "
              f"restore_ms={recovered/1e6:.1f}", flush=True)


if __name__ == "__main__":
    main(Path(sys.argv[1]), int(sys.argv[2]))
