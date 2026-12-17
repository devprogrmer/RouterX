#!/usr/bin/env bash
# The two recipients use only stock Linux WireGuard. All addresses are
# confined to isolated, disposable namespaces without default routes.
set -euo pipefail
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
umask 077
root=$(mktemp -d "$RUNNER_TEMP/rx-peers.XXXXXXXX")
hub=rxhub-$$
names=()
cleanup() {
  for n in "${names[@]}"; do
    sudo ip netns pids "$n" | xargs -r sudo kill -TERM || true
    sudo ip netns del "$n"
  done
}
trap cleanup EXIT
new_ns() {
  sudo ip netns add "$1"
  names+=("$1")
  sudo ip -n "$1" link set lo up
}
new_ns "$hub"
wg genkey > "$root/wire.key"
wg pubkey < "$root/wire.key" > "$root/local.pub"
openssl genpkey -algorithm ED25519 -out "$root/issuer"
openssl pkey -in "$root/issuer" -outform DER | tail -c 32 > "$root/seed"
openssl pkey -in "$root/issuer" -pubout -outform DER | tail -c 32 > "$root/fabric.pub"

for i in 2 3; do
  node="rxpeer$i-$$"
  new_ns "$node"
  sudo ip link add "leg$i" netns "$hub" type veth peer name ethp netns "$node"
  sudo ip -n "$hub" addr add "10.46.$i.1/30" dev "leg$i"
  sudo ip -n "$hub" link set "leg$i" up
  sudo ip -n "$node" addr add "10.46.$i.2/30" dev ethp
  sudo ip -n "$node" link set ethp up
  wg genkey > "$root/$i.key"
  wg pubkey < "$root/$i.key" > "$root/$i.pub"
  sudo ip -n "$node" link add peer0 type wireguard
  sudo ip netns exec "$node" wg set peer0 private-key "$root/$i.key" listen-port 39155 \
    peer "$(cat "$root/local.pub")" allowed-ips fd47:48::1/128
  sudo ip -n "$node" -6 addr add "fd47:48::$i/128" dev peer0 nodad
  sudo ip -n "$node" link set peer0 mtu 1320 up
  sudo ip -n "$node" -6 route add fd47:48::1/128 dev peer0
  sudo ip netns exec "$node" python3 - "$i" <<'PY' &
import socket, sys
with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as server:
    server.bind(("fd47:48::" + sys.argv[1], 39100))
    server.settimeout(45)
    while True:
        payload, source = server.recvfrom(128)
        if source[0] != "fd47:48::1":
            raise SystemExit("unexpected source")
        server.sendto(sys.argv[1].encode() + payload, source)
PY
done

python3 - "$root" <<'PY'
from pathlib import Path
import base64, json, sys, time
root = Path(sys.argv[1])
def key(name):
    return list(base64.b64decode((root / (name + ".pub")).read_text().strip(), validate=True))
end = int(time.time()) + 360
peers = [dict(LocalKey=key("local"), PeerKey=key(str(i)), Local="fd47:48::1",
              Remote=f"fd47:48::{i}", Underlay=f"10.46.{i}.2:39155",
              Listen=39155, Port=39100, Ingress=True, Expires=end) for i in (2, 3)]
(root / "request").write_text(json.dumps({"Peers": peers}, separators=(",", ":")))
PY
"$RUNNER_TEMP/routerx-control" wire-set "$root/request" "$root/fabric.pub" "$root/wire.signed" < "$root/seed"
sudo ip netns exec "$hub" "$RUNNER_TEMP/routerx-link" "$root" &
worker=$!
for _ in {1..100}; do
  if sudo ip -n "$hub" -6 route show dev rxwg0 2>/dev/null | grep -q 'fd47:48::3'; then break; fi
  sleep .1
done
sudo ip netns exec "$hub" python3 - <<'PY'
import socket, subprocess, time

def handshakes():
    rows = subprocess.check_output(["wg","show","rxwg0","latest-handshakes"], text=True).splitlines()
    values = {key:int(stamp) for key,stamp in (row.split() for row in rows)}
    if len(values) != 2 or min(values.values()) <= 0:
        raise SystemExit("missing authenticated peer")
    return values

def link(action):
    subprocess.run(["ip","link","set","leg2",action], check=True)

with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as sock:
    sock.bind(("fd47:48::1",0))
    sock.settimeout(4)
    serial = 0
    def exchange(peer):
        global serial
        serial += 1
        addr = "fd47:48::" + str(peer)
        data = str(serial).encode()
        sock.sendto(data, (addr,39100))
        reply, source = sock.recvfrom(128)
        if reply != str(peer).encode() + data or source[:2] != (addr,39100):
            raise SystemExit("peer isolation failed")
    exchange(2)
    exchange(3)
    first = handshakes()
    link("down")
    exchange(3)
    link("up")
    exchange(2)
    end = time.monotonic() + 205
    while time.monotonic() < end:
        exchange(2)
        exchange(3)
        current = handshakes()
        if first.keys() == current.keys() and all(current[k] >= first[k]+100 for k in first):
            print(f"Two peer identities retained across link churn and fresh handshakes, {serial} verified replies")
            break
        time.sleep(2)
    else:
        raise SystemExit("live rekey not observed for both peers")
PY
sudo ip netns pids "$hub" | xargs -r sudo kill -TERM
wait "$worker"
if sudo ip -n "$hub" link show rxwg0 2>/dev/null; then exit 1; fi
if sudo ip netns exec "$hub" nft list table inet routerx_wg 2>/dev/null; then exit 1; fi
echo 'Native peer-set teardown passed'
