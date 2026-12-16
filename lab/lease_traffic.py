"""Synthetic game traffic on the two isolated hosted WireGuard peers."""
import os
from pathlib import Path
import socket
import sys
import time

if os.getenv("GITHUB_ACTIONS") != "true" or os.getenv("RUNNER_ENVIRONMENT") != "github-hosted":
    raise SystemExit("requires an isolated hosted runner")

root = Path(sys.argv[2])
server = ("10.48.0.2", 39100)
client = ("10.48.0.1", 39321)
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as game:
    if sys.argv[1] == "origin":
        game.bind(server)
        game.connect(client)
        game.settimeout(8)
        (root / "listening").touch()
        expected = 0
        while True:
            data = game.recv(64)
            if data != expected.to_bytes(4, "big"):
                raise RuntimeError("unexpected source sequence during renewal")
            game.send(data)
            expected += 1
            if (root / "finished").exists():
                break
    elif sys.argv[1] == "player":
        game.bind(client)
        game.connect(server)
        game.settimeout(1)
        deadline = time.monotonic() + 30
        for seq in range(1200):
            if time.monotonic() >= deadline:
                raise TimeoutError("no renewal confirmation")
            if seq == 10:
                (root / "playing").touch()
            done = (root / "renewed").exists() and seq >= 99
            if done:
                (root / "finished").touch()
            payload = seq.to_bytes(4, "big")
            game.send(payload)
            if game.recv(64) != payload:
                raise RuntimeError("renewal interrupted ordered delivery")
            if done:
                print(f"Renewed live WireGuard pair with {seq+1}/{seq+1} ordered UDP exchanges")
                break
            time.sleep(.04)
        else:
            raise TimeoutError("missing renewal")
    else:
        raise ValueError("unexpected endpoint role")
