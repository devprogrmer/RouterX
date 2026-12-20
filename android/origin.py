import os
from pathlib import Path
import socket
import subprocess as sp
import sys
import time

def verify_pair(home, role):
    host,port={'gameplay':('192.0.2.1',49101),'authentication':('192.0.2.3',49103),
               'matchmaking':('192.0.2.4',49104)}[role]
    with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as origin, (home/'relay-status').open('xb') as log:
        origin.bind((host,49100))
        origin.settimeout(90)
        relay=sp.Popen(['target/debug/routerx-relay',f'10.123.191.2:{port}',home],
                       stderr=log,env=dict(os.environ,ROUTERX_MANAGED_UDP='1'))
        try:
            (home/'pair-ready').touch()
            request,peer=origin.recvfrom(1024)
            if request!=role.encode():
                raise RuntimeError('Unexpected destination or category')
            origin.sendto(request+b'-confirmed',peer)
            origin.settimeout(.2)
            deadline=time.monotonic()+60
            while not (home/'pair-done').exists():
                if relay.poll() is not None or time.monotonic()>deadline:
                    raise RuntimeError('Paired relay did not finish normally')
                try:
                    origin.recvfrom(1024)
                except socket.timeout:
                    continue
                raise RuntimeError('Unexpected extra game packet')
            if (home/'relay-status').read_bytes().splitlines().count(b'authenticated UDP disconnect')!=2:
                raise RuntimeError('Wrong number of released slots for '+role)
        finally:
            relay.terminate()
            relay.wait(timeout=10)

if sys.argv[3:]==['paired']:
    verify_pair(Path(sys.argv[1]),sys.argv[2])
    sys.exit(0)

# Only reachable in the namespace of the real relay.
target = sys.argv[2]
dual=sys.argv[3:]==['dual']
transit=sys.argv[3:]==['transit']
second=target=='192.0.2.2'
slots=range(2,4) if second else range(2 if dual else 4)
required=7 if dual else 9  # Two extra closes per destination on split replacement.
compare=not (dual or transit) and target=='192.0.2.1'
if compare:
    required+=1
if target not in ('192.0.2.1','192.0.2.2','2001:db8:90::2'):
    raise ValueError("Unexpected qualification target")
with socket.socket(socket.AF_INET6 if ':' in target else socket.AF_INET,socket.SOCK_DGRAM) as origin:
    origin.bind((target,49100))
    origin.settimeout(120)
    log=Path(sys.argv[1])/'relay-status'
    status=log.open('xb')
    bind='10.123.191.6:49101' if transit else '10.123.191.2:49102' if second else '10.123.191.2:49101'
    relay=sp.Popen(['target/debug/routerx-relay',bind,sys.argv[1]],stderr=status,
                   env=dict(os.environ,ROUTERX_MANAGED_UDP="1" if dual else "0"))
    try:
        peers={}
        tags=set()
        comparison_peer=None
        for i in range(10):
            expected={f'net.routerx.probe-{k}-{i}'.encode(): k for k in slots}
            batch=[]
            while expected:
                data,addr=origin.recvfrom(1024)
                if compare and data.startswith(b'RXG1'):
                    if len(data)!=20 or data in tags or len(tags)>=8 or addr in peers.values():
                        raise RuntimeError('Invalid routed comparison')
                    if comparison_peer is not None and addr!=comparison_peer:
                        raise RuntimeError('Comparison changed egress')
                    comparison_peer=addr
                    tags.add(data)
                    if len(tags)==8:
                        print('Eight distinct authenticated relay game probes',flush=True)
                    origin.sendto(data,addr)
                    continue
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
        if compare and len(tags)!=8:
            raise RuntimeError('Missing matched relay probes')
        print(f'Android VpnService confirmed {10*len(slots)} echoes across migration for {target}, {len(slots)} distinct stable mappings, fifth and excluded app denied',flush=True)
        deadline=time.monotonic()+120
        origin.settimeout(.5)
        while time.monotonic()<deadline:
            try:
                origin.recvfrom(1024)
            except socket.timeout:
                pass
            else:
                raise RuntimeError('Unexpected game traffic after forwarding')
            lines=log.read_bytes().splitlines()
            closes=lines.count(b'authenticated UDP disconnect')
            if b'flow ended with error' in lines or closes>required:
                raise RuntimeError('Abnormal flow termination after forwarding')
            # The first nine closes have their own deadline. Require four
            # more authenticated disconnects after the short mobile grant.
            if required==9+int(compare) and target=='192.0.2.1' and closes==required:
                if (Path(sys.argv[1])/'expiry').exists():
                    required+=4
                    deadline=time.monotonic()+60
                continue
            if (Path(sys.argv[1])/'done').exists() and closes==required:
                print(f'All {required} authenticated slots closed across disconnect and withdrawal',flush=True)
                break
        else:
            raise TimeoutError(f'Observed {closes}/{required} authenticated disconnects')
    finally:
        relay.terminate()
        relay.wait(timeout=10)
        status.close()
