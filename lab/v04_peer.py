"""Independently negotiate with the actual relay on the hosted lab interfaces."""
import os
import select
import socket
import ssl
import subprocess
import tempfile
from pathlib import Path

V1 = "routerx/stream/1"
V2 = "routerx/stream/2"


def address(host, port):
    return f"[{host}]:{port}" if ":" in host else f"{host}:{port}"


def exchange(root, endpoint, origin, protocols, identity, allowed):
    ctx = ssl.create_default_context(cafile=str(root / "server.crt"))
    ctx.minimum_version = ssl.TLSVersion.TLSv1_3
    ctx.load_cert_chain(root / identity / "leaf.pem", root / identity / "key.pem")
    if protocols:
        ctx.set_alpn_protocols(protocols)
    with socket.create_connection(endpoint, timeout=3) as raw:
        if protocols == [V2]:
            # Python may expose no reason string for a rejected ALPN. Let OpenSSL
            # produce the ClientHello and inspect the server's fatal alert directly.
            outgoing = ssl.MemoryBIO()
            tls = ctx.wrap_bio(ssl.MemoryBIO(), outgoing, server_hostname="relay.routerx.test")
            try:
                tls.do_handshake()
            except ssl.SSLWantReadError:
                raw.sendall(outgoing.read())
            alert = raw.recv(7, socket.MSG_WAITALL)
            if alert != bytes.fromhex("15 0303 0002 02 78"):
                raise AssertionError(f"expected fatal no_application_protocol, received {alert.hex()}")
        else:
            send_game(ctx, raw, origin, allowed)
    if not allowed and select.select([origin], [], [], 0.25)[0]:
        raise AssertionError("denied session reached origin")


def send_game(ctx, raw, origin, allowed):
    try:
        with ctx.wrap_socket(raw, server_hostname="relay.routerx.test") as peer:
            if allowed and (peer.version(), peer.selected_alpn_protocol()) != ("TLSv1.3", V1):
                raise AssertionError("incorrect negotiation")
            peer.sendall(b"play")
            if allowed:
                with origin.accept()[0] as game:
                    game.settimeout(3)
                    if game.recv(4, socket.MSG_WAITALL) != b"play":
                        raise AssertionError("payload mismatch")
                    game.sendall(b"!")
            if peer.recv(1) != (b"!" if allowed else b""):
                raise AssertionError("unexpected peer response")
    except (ssl.SSLEOFError, ConnectionResetError, BrokenPipeError):
        if allowed:
            raise


def exercise(root, family, host):
    with socket.socket(family) as origin:
        origin.bind((host, 0))
        origin.listen()
        origin.settimeout(3)
        subprocess.run([os.environ["LAB_GRANT"], root, "tls",
                        address(host, origin.getsockname()[1])], check=True, timeout=5)
        with socket.socket(family) as reserve:
            reserve.bind((host, 0))
            port = reserve.getsockname()[1]
        with subprocess.Popen(["target/debug/routerx-relay", address(host, port), root / "server"],
                              stderr=subprocess.PIPE) as relay:
            try:
                if not select.select([relay.stderr], [], [], 5)[0] or relay.stderr.readline().strip() != b"listening":
                    raise RuntimeError("relay startup failed")
                for protocols, identity, allowed in [
                    ([V1], "client", True), ([V2], "client", False),
                    ([], "client", False), ([V1], "unrelated", False),
                    ([V2, V1], "client", True),
                ]:
                    exchange(root, (host, port), origin, protocols, identity, allowed)
                print(f"V04 {family.name}: v1 and mixed peer round trips, future-only, absent and unrelated denied")
            finally:
                relay.kill()


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(dir=os.environ["RUNNER_TEMP"]) as folder:
        subprocess.run(["bash", "lab/pki.sh", folder], check=True, timeout=15)
        exercise(Path(folder), socket.AF_INET, "192.0.2.1")
        exercise(Path(folder), socket.AF_INET6, "fd42:7::1")
