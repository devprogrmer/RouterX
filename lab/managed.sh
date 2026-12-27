#!/usr/bin/env bash
# Two disjoint pools on one disposable underlay, with no host uplink.
set -euo pipefail
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
umask 077
root=$(mktemp -d "$RUNNER_TEMP/managed.XXXXXXXX")
bash lab/pki.sh "$root" managed
mesh="rxm-$$"
names=()
cleanup(){
  for ns in "${names[@]}"; do
    sudo ip netns pids "$ns" | xargs -r sudo kill -TERM || true
  done
  for ns in "${names[@]}"; do
    for _ in {1..40}; do
      remaining=$(sudo ip netns pids "$ns")
      if [[ -z "$remaining" ]]; then break; fi
      sleep .05
    done
    [[ -z "$remaining" ]]
    sudo ip netns del "$ns"
    [[ ! -e /run/netns/$ns ]]
  done
  echo "V02 drained and removed ${#names[@]} owned namespaces"
}
trap cleanup EXIT
for i in {0..6}; do
  ns="$mesh-$i"
  sudo ip netns add "$ns"
  names+=("$ns")
  sudo ip -n "$ns" link set lo up
  if (( i == 0 )); then
    sudo ip -n "$ns" link add br0 type bridge
    sudo ip -n "$ns" addr add 10.77.0.254/24 dev br0
    sudo ip -n "$ns" link set br0 up
    continue
  fi
  sudo ip link add "leg$i" netns "$mesh-0" type veth peer name eth0 netns "$ns"
  sudo ip -n "$mesh-0" link set "leg$i" master br0 up
  sudo ip -n "$ns" addr add "10.77.0.$i/24" dev eth0
  sudo ip -n "$ns" link set eth0 up
  dir="$root/node$i"
  mkdir "$dir/state"
  wg genkey > "$dir/wire.key"
  wg pubkey < "$dir/wire.key" > "$dir/wire.pub"
  openssl x509 -in "$dir/leaf.pem" -pubkey -noout | openssl pkey -pubin -outform DER > "$dir/identity"
done
openssl genpkey -algorithm ED25519 -out "$root/issuer"
openssl pkey -in "$root/issuer" -pubout -outform DER | tail -c 32 > "$root/server/fabric.pub"
python3 - "$root" <<'PY'
import base64, hashlib, json, pathlib, sys, time
root = pathlib.Path(sys.argv[1])
members = []
for i in range(1,7):
    name = f"node{i}"
    d = root / name
    key = hashlib.sha256((d/"identity").read_bytes()).digest()
    wire = base64.b64decode((d/"wire.pub").read_text().strip(), validate=True)
    node = dict(ID=name,Region="west" if i%2 else "east",
                Role="ingress" if i in (1,2,5) else "egress",
                PublicKey=list(key),State="active",MaxLinks=2 if i<=4 else 1)
    members.append(dict(Node=node,Pool="red" if i<=4 else "blue",WireKey=list(wire),
                        Overlay=f"10.78.0.{i}",Underlay=f"10.77.0.{i}:39155"))
now = int(time.time())
request = dict(Generation=1,NotBefore=now-1,Expires=now+360,Port=39100,Members=members)
(root/"request").write_text(json.dumps(request,separators=(",",":")))
PY
openssl pkey -in "$root/issuer" -outform DER | tail -c 32 |
  "$RUNNER_TEMP/routerx-control" plan "$root/request" "$root/server/fabric.pub" "$root/server/snapshot.signed"
run(){ sudo ip netns exec "$mesh-$1" "${@:2}"; }
# Record only the exact exec owner in each disposable namespace.
owner(){
  run "$1" bash -c 'echo "$$" > "$1"; shift; exec "$@"' _ "$root/owner-$1" "${@:2}"
}
start_control(){
  owner 0 "$RUNNER_TEMP/routerx-control" 10.77.0.254:39519 "$root/server" &
}
start_agent(){
  local dir="$root/node$1"
  owner "$1" "$RUNNER_TEMP/routerx-node-agent" "$dir" "$dir/state" "node$1" 10.77.0.254:39519 relay.routerx.test --watch &
}
start_control
for i in {1..6}; do
  if (( i == 6 )); then
    for _ in {1..100}; do
      if sudo test -s "$root/node5/state/generation"; then break; fi
      sleep .1
    done
    sudo test -s "$root/node5/state/generation"
    sudo cp "$root/node5/state/generation" "$root/peer-before"
    openssl rand 32 > "$root/node6/fabric.pub"
    if run 6 "$RUNNER_TEMP/routerx-node-agent" "$root/node6" "$root/node6/state" node6 10.77.0.254:39519 relay.routerx.test > "$root/refusal" 2>&1; then exit 1; fi
    grep -Fq 'assignment refused' "$root/refusal"
    sudo test ! -e "$root/node6/state/generation"
    if sudo ip -n "$mesh-6" link show rxwg0 2>/dev/null; then exit 1; fi
    [[ -z $(run 6 nft list tables) ]]
    routes=$(sudo ip -n "$mesh-6" -4 route show root 10.78.0.0/24)
    [[ -z $routes ]]
  fi
  cp "$root/server/fabric.pub" "$root/node$i/"
  start_agent "$i"
done
check_mesh(){
  local i count foreign
  for i in {1..6}; do
    count=2
    if (( i > 4 )); then count=1; fi
    for _ in {1..60}; do
      if [[ $(run "$i" wg show rxwg0 peers 2>/dev/null | wc -l) == "$count" ]]; then break; fi
      sleep .2
    done
    [[ $(run "$i" wg show rxwg0 peers | wc -l) == "$count" ]]
    [[ $(sudo ip -n "$mesh-$i" -4 route show dev rxwg0 | wc -l) == "$count" ]]
    foreign=6
    if (( i > 4 )); then foreign=3; fi
    if sudo ip -n "$mesh-$i" route get "10.78.0.$foreign" 2>/dev/null; then exit 1; fi
  done
}
check_mesh
sudo cmp "$root/peer-before" "$root/node5/state/generation"
sudo cmp "$root/peer-before" "$root/node6/state/generation"
echo 'L05 rejected wrong authority without state, retried sixth node at unchanged peer generation'
for i in 3 4 6; do
  run "$i" python3 - "$i" <<'PY' &
import socket, sys
i = int(sys.argv[1])
with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as sock:
    sock.bind((f"10.78.0.{i}",39100))
    sock.settimeout(90)
    while True:
        data,peer = sock.recvfrom(128)
        allowed = {1,2} if i!=6 else {5}
        if peer[0] not in {f"10.78.0.{n}" for n in allowed}:
            raise SystemExit("unexpected tenant")
        sock.sendto(bytes([i])+data,peer)
PY
done
sleep 1
exchange(){
  run "$1" python3 - "$@" <<'PY'
import socket, sys
i,j = map(int,sys.argv[1:])
with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as sock:
    sock.bind((f"10.78.0.{i}",0))
    sock.settimeout(4)
    target = (f"10.78.0.{j}",39100)
    for seq in range(32):
        body = bytes([i,j,seq])
        sock.sendto(body,target)
        data,peer = sock.recvfrom(128)
        if peer != target or data != bytes([j])+body:
            raise SystemExit("wrong adjacency")
PY
}
jobs=()
for i in 1 2; do
  for j in 3 4; do exchange "$i" "$j" & jobs+=("$!"); done
done
exchange 5 6 & jobs+=("$!")
for pid in "${jobs[@]}"; do wait "$pid"; done
echo 'F04 verified 160 replies on five negotiated links across two pools, with exact route counts and no cross-pool routes'
index=$(sudo ip -n "$mesh-1" -o link show rxwg0 | cut -d: -f1)
for round in 1 2 3; do
  sudo ip -n "$mesh-1" route del 10.78.0.3/32 dev rxwg0
  exchange 1 4
  for _ in {1..40}; do
    if sudo ip -n "$mesh-1" route get 10.78.0.3 2>/dev/null | grep -q 'dev rxwg0'; then break; fi
    sleep .1
  done
  exchange 1 3
  [[ $(sudo ip -n "$mesh-1" -o link show rxwg0 | cut -d: -f1) == "$index" ]]
  if sudo ip -n "$mesh-1" route get 10.78.0.6 2>/dev/null; then exit 1; fi
done
echo 'F05 repaired three removed signed routes without replacing the interface, verified 192 replies and preserved pool isolation'
source lab/recovery.sh
