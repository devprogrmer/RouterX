"""Isolated D01 game. Only the authenticated relay shares this namespace."""
import socket
import struct
import subprocess
import sys
import time

with socket.socket() as listener:
    listener.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
    listener.bind(('192.0.2.1',49100))
    listener.listen(4)
    listener.settimeout(75)
    address=('10.123.191.2',49101)
    command=['target/debug/routerx-relay','10.123.191.2:49101']
    blocked=len(sys.argv)==3
    if blocked:
        sink=socket.socket(socket.AF_INET,socket.SOCK_DGRAM)
        sink.settimeout(15)
        sink.bind(address)
    relay = subprocess.Popen(command+[sys.argv[-1]])
    recovered=None
    try:
        for index in range(4):
            if blocked and index==0:
                sink.recvfrom(2048)
                started=time.monotonic()
            with listener.accept()[0] as stream:
                if blocked and index==0:
                    print(f'T04 UDP sink first packet to TLS origin {(time.monotonic()-started)*1000:.1f} ms',flush=True)
                    sink.close()
                    recovered=subprocess.Popen(command+[sys.argv[1]])
                if blocked and index==1:
                    # The next connect proves the phone received the entire
                    # first reply. Stop TLS before sending the next greeting.
                    relay.terminate()
                    relay.wait(timeout=5)
                    relay=recovered
                    recovered=None
                stream.settimeout(25)
                stream.sendall(bytes([41+index]))
                if index == 0:
                    time.sleep(.25)
                    expected = bytes((n*31) % 256 for n in range(256))*2048
                    with stream.makefile('rb') as reader:
                        if reader.read(len(expected)+1) != expected:
                            raise RuntimeError('invalid upload or missing FIN')
                    stream.sendall(expected)
                    stream.shutdown(socket.SHUT_WR)
                    print('D01 server-first and delayed 512 KiB each way, upload FIN first',flush=True)
                elif index == 1:
                    stream.shutdown(socket.SHUT_WR)
                    if stream.recv(1) != b'M' or stream.recv(1):
                        raise RuntimeError('server FIN suppressed upload')
                    print('D01 upload after server FIN',flush=True)
                    if blocked:
                        print('T04 fresh QUIC exchanged data with TLS stopped',flush=True)
                elif index == 2:
                    if stream.recv(1) != b'N':
                        raise RuntimeError('missing reset handshake')
                    stream.setsockopt(socket.SOL_SOCKET,socket.SO_LINGER,struct.pack('ii',1,0))
                    print('D01 resetting origin before fresh connection',flush=True)
                else:
                    try:
                        if stream.recv(1):
                            raise RuntimeError('unexpected payload')
                    except ConnectionResetError:
                        pass
                    print('D01 active stream released on disconnect',flush=True)
    finally:
        if recovered is not None:
            recovered.terminate()
            recovered.wait(timeout=5)
        relay.terminate()
        relay.wait(timeout=5)
