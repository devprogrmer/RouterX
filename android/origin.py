from pathlib import Path
import socket
import subprocess as sp
import sys
import time

# Only reachable in the namespace of the real relay.
target = sys.argv[2]
if target not in ('192.0.2.1','2001:db8:90::2'):
    raise ValueError("Unexpected qualification target")
with socket.socket(socket.AF_INET6 if ':' in target else socket.AF_INET,socket.SOCK_DGRAM) as origin:
    origin.bind((target,49100))
    origin.settimeout(120)
    relay=sp.Popen(['target/debug/routerx-relay','10.123.191.2:49101',sys.argv[1]])
    try:
        peers=set()
        for i in range(10):
            data,addr=origin.recvfrom(1024)
            if data!=f'net.routerx.probe-{i}'.encode():
                raise RuntimeError('Unexpected packet or an excluded app entered the relay')
            peers.add(addr)
            origin.sendto(data,addr)
        if len(peers)!=1:
            raise RuntimeError('Egress mapping changed')
        print('Android VpnService confirmed 10/10 over protected socket migration, wrong package excluded, stable mapping',flush=True)
        for _ in range(240):
            if (Path(sys.argv[1])/'done').exists():
                break
            time.sleep(.5)
        else:
            raise TimeoutError('Client did not disconnect')
    finally:
        relay.terminate()
        relay.wait(timeout=10)
