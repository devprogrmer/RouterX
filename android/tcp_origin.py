"""Isolated D01 game. Only the authenticated relay shares this namespace."""
import socket
import struct
import subprocess
import sys
import time

with socket.socket() as listener:
    listener.bind(('192.0.2.1',49100))
    listener.listen(4)
    listener.settimeout(75)
    relay = subprocess.Popen(['target/debug/routerx-relay','10.123.191.2:49101',sys.argv[1]])
    try:
        for index in range(4):
            with listener.accept()[0] as stream:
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
        relay.terminate()
        relay.wait(timeout=5)
