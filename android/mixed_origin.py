"""Disposable D02 namespace. Only scoped relays can reach these sockets."""
import contextlib
from pathlib import Path
import socket
import subprocess
import sys
import time

root = Path(sys.argv[1])
with contextlib.ExitStack() as stack:
    def relay(port, directory):
        proc = stack.enter_context(subprocess.Popen(
            ['target/debug/routerx-relay', f'10.123.191.2:{port}', directory]))
        stack.callback(proc.terminate)

    listener = stack.enter_context(socket.socket())
    listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    listener.bind(('192.0.2.1', 49100))
    listener.listen(1)
    listener.settimeout(60)
    relay(49101, sys.argv[2])
    origins = []
    for i, host in enumerate(['192.0.2.1', '2001:db8:90::2', '192.0.2.1']):
        family = socket.AF_INET6 if ':' in host else socket.AF_INET
        sock = stack.enter_context(socket.socket(family, socket.SOCK_DGRAM))
        sock.bind((host, 49110+i))
        sock.settimeout(15)
        origins.append(sock)
        relay(49110+i, root/f'mixed{i}')
    with listener.accept()[0] as stream:
        stream.settimeout(15)
        stream.sendall(b'A')
        for i, sock in enumerate(origins):
            data, peer = sock.recvfrom(1151)
            if data != bytes([70+i])*1150:
                raise RuntimeError('wrong UDP tuple or payload')
            sock.sendto(bytes([71+i])+data[1:], peer)
        if stream.recv(1) != b'B':
            raise RuntimeError('TCP stream lost during UDP exchange')
        stream.sendall(b'C')
    for _ in range(1200):
        if (root/'mixed.done').exists():
            break
        time.sleep(.1)
    else:
        raise TimeoutError('mixed disconnect')
