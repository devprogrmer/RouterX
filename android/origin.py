import os
from pathlib import Path
import socket
import subprocess as sp
import sys
import time

# Only reachable in the namespace of the real relay.
target = sys.argv[2]
dual=len(sys.argv)>3
second=target=='192.0.2.2'
slots=range(2,4) if second else range(2 if dual else 4)
required=5 if dual else 9
if target not in ('192.0.2.1','192.0.2.2','2001:db8:90::2'):
    raise ValueError("Unexpected qualification target")
with socket.socket(socket.AF_INET6 if ':' in target else socket.AF_INET,socket.SOCK_DGRAM) as origin:
    origin.bind((target,49100))
    origin.settimeout(120)
    log=Path(sys.argv[1])/'relay-status'
    status=log.open('xb')
    relay=sp.Popen(['target/debug/routerx-relay','10.123.191.2:49102' if second else '10.123.191.2:49101',sys.argv[1]],stderr=status,
                   env=dict(os.environ,ROUTERX_MANAGED_UDP="1" if dual else "0"))
    try:
        peers={}
        for i in range(10):
            expected={f'net.routerx.probe-{k}-{i}'.encode(): k for k in slots}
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
            if len(set(peers.values()))!=len(slots):
                raise RuntimeError('Flows shared an egress mapping')
            # Force out-of-order replies across sockets.
            if i==4:
                paused=time.monotonic()
            if i==5 and time.monotonic()-paused<35:
                raise RuntimeError('Missing game idle interval')
            for data,addr in reversed(batch):
                origin.sendto(data,addr)
        print(f'Android VpnService confirmed {10*len(slots)} echoes across migration for {target}, {len(slots)} distinct stable mappings, fifth and excluded app denied',flush=True)
        for _ in range(240):
            lines=log.read_bytes().splitlines()
            if b'flow ended with error' in lines:
                raise RuntimeError('Abnormal flow termination after forwarding')
            closes=lines.count(b'authenticated UDP disconnect')
            if (Path(sys.argv[1])/'done').exists() and closes==required:
                print(f'All {required} authenticated slots closed across disconnect and withdrawal',flush=True)
                break
            time.sleep(.5)
        else:
            raise TimeoutError(f'Observed {closes}/{required} authenticated disconnects')
    finally:
        relay.terminate()
        relay.wait(timeout=10)
        status.close()
