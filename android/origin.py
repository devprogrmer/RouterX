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
        peers={}
        for i in range(10):
            expected={f'net.routerx.probe-{k}-{i}'.encode(): k for k in range(4)}
            batch=[]
            while expected:
                data,addr=origin.recvfrom(1024)
                if data not in expected:
                    raise RuntimeError('Duplicate, unexpected socket, excluded app or out of sequence')
                slot=expected.pop(data)
                print(f'origin round={i} slot={slot}',flush=True)
                if peers.setdefault(slot,addr)!=addr:
                    raise RuntimeError('Egress mapping changed')
                batch.append((data,addr))
            if len(set(peers.values()))!=4:
                raise RuntimeError('Flows shared an egress mapping')
            # Force out-of-order replies across sockets.
            for data,addr in reversed(batch):
                origin.sendto(data,addr)
        print('Android VpnService confirmed 40/40 across migration, four distinct stable mappings, fifth and excluded app denied',flush=True)
        for _ in range(240):
            if (Path(sys.argv[1])/'done').exists():
                break
            time.sleep(.5)
        else:
            raise TimeoutError('Client did not disconnect')
    finally:
        relay.terminate()
        relay.wait(timeout=10)
