#!/usr/bin/env bash
# Disposable Actions-only kernel integration. The namespaces have no external route.
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work=$(mktemp -d "$RUNNER_TEMP/wire6.XXXXXXXX")
a="rx6a-$$"
b="rx6b-$$"
created=()
cleanup() {
  for ns in "${created[@]}"; do
    sudo ip netns pids "$ns" | xargs -r sudo kill -TERM || true
    sudo ip netns del "$ns"
  done
}
trap cleanup EXIT
for ns in "$a" "$b"; do
  sudo ip netns add "$ns"
  created+=("$ns")
  sudo ip -n "$ns" link set lo up
done
sudo ip link add ethx netns "$a" type veth peer name ethx netns "$b"
sudo ip -n "$a" addr add 10.46.0.1/24 dev ethx
sudo ip -n "$b" addr add 10.46.0.2/24 dev ethx
for ns in "$a" "$b"; do sudo ip -n "$ns" link set ethx up; done

# Verify the exact signed port in both directions. A connected UDP socket
# on the permitted port must never authorize the adjacent destination.
exchange() {
  local ready="$work/ready-$1"
  sudo ip netns exec "$b" python3 - "$ready" <<'PY' &
from pathlib import Path
import socket, sys, select
with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as good, socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as denied:
    good.bind(("fd47:48::2",39100))
    denied.bind(("fd47:48::2",39101))
    Path(sys.argv[1]).touch()
    good.settimeout(6)
    data, peer = good.recvfrom(1280)
    if data != b"approved"*154 or peer[0] != "fd47:48::1":
        raise SystemExit("unexpected overlay sender")
    good.sendto(b"received", peer)
    if select.select([denied], [], [], .45)[0]:
        raise SystemExit("unapproved port delivered")
PY
  local receiver=$!
  for _ in {1..50}; do [[ -f "$ready" ]] && break; sleep .1; done
  [[ -f "$ready" ]]
  sudo ip netns exec "$a" python3 - <<'PY'
import socket
with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as sock:
    sock.bind(("fd47:48::1",0))
    sock.settimeout(5)
    sock.sendto(b"approved"*154,("fd47:48::2",39100))
    data, peer = sock.recvfrom(128)
    if data != b"received" or peer[:2] != ("fd47:48::2",39100):
        raise SystemExit("missing signed overlay reply")
    try:
        sock.sendto(b"denied",("fd47:48::2",39101))
    except PermissionError:
        pass
PY
  wait "$receiver"
}
previous=""
for round in 1 2 3 4; do
  root="$work/$round"
  mkdir "$root"
  bash lab/pki.sh "$root"
  (cd control && go run -mod=readonly ./cmd/labwire "$root" ipv6)
  jobs=()
  for ns in "$a" "$b"; do
    role=rxrelay
    if [[ "$ns" == "$b" ]]; then role=rxexit; fi
    sudo ip netns exec "$ns" "$RUNNER_TEMP/routerx-link" "$root/$role" &
    jobs+=("$!")
  done
  for ns in "$a" "$b"; do
    for _ in {1..80}; do
      if sudo ip -n "$ns" -6 route show dev rxwg0 2>/dev/null | grep -q 'fd47:48:'; then break; fi
      sleep .1
    done
    sudo ip -n "$ns" -6 route show dev rxwg0 | grep -q 'fd47:48:'
    sudo ip netns exec "$ns" wg show rxwg0 allowed-ips | grep -qE 'fd47:48::[12]/128$'
  done
  # An installed route proves only local configuration. The first
  # keepalive may have raced peer creation. Require fresh key agreement
  # at both ends before measuring delivery. Never retry a game datagram.
  deadline=$((SECONDS + 15))
  for ns in "$a" "$b"; do
    until sudo ip netns exec "$ns" wg show rxwg0 latest-handshakes |
      awk '$2 > 0 {ok++} END {exit !(NR == 1 && ok == 1)}'; do
      if (( SECONDS >= deadline )); then
        echo "No authenticated IPv6 peer in key generation $round" >&2
        exit 1
      fi
      sleep .2
    done
  done
  # Both peers must eventually maintain the NAT binding. Never log keys.
  for ns in "$a" "$b"; do
    until sudo ip netns exec "$ns" wg show rxwg0 persistent-keepalive |
      awk '$2 == 20 {ok++} END {exit !(NR == 1 && ok == 1)}'; do
      if (( SECONDS >= deadline )); then echo 'Missing peer keepalive' >&2; exit 1; fi
      sleep .2
    done
  done
  echo "Authenticated both ends of IPv6 generation $round"
  current=$(sudo ip netns exec "$a" wg show rxwg0 public-key)
  [[ -n "$current" && "$current" != "$previous" ]]
  previous="$current"
  exchange "$round"
  if [[ "$round" == 1 ]]; then
    # Keep one interface and lease through a smaller path, an unsupported
    # path and recovery. The signed UDP payload fills a 1280-byte IPv6 packet.
    index=$(sudo ip -n "$a" -o link show dev rxwg0 | cut -d: -f1)
    await_size() {
      for _ in {1..70}; do
        if sudo ip -n "$a" -o link show dev rxwg0 | grep -q "^$index: .*mtu $1 "; then return 0; fi
        sleep .1
      done
      return 1
    }
    sudo ip -n "$a" route add 10.46.0.2/32 dev ethx mtu 1340
    await_size 1280
    exchange reduced
    sudo ip -n "$a" route replace 10.46.0.2/32 dev ethx mtu 1339
    for _ in {1..70}; do
      if sudo ip netns exec "$a" nft list chain inet routerx_wg path | grep -Fq 'daddr fd47:48::2 drop'; then break; fi
      sleep .1
    done
    sudo ip netns exec "$a" nft list chain inet routerx_wg path | grep -Fq 'daddr fd47:48::2 drop'
    sudo ip netns exec "$b" python3 - "$work/closed" <<'PY' &
import socket, sys, pathlib, select
with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as receiver:
    receiver.bind(("fd47:48::2",39100))
    pathlib.Path(sys.argv[1]).touch()
    if select.select([receiver], [], [], 1.5)[0]:
        raise SystemExit("game packet escaped across undersized path")
PY
    denied_pid=$!
    for _ in {1..50}; do [[ -f "$work/closed" ]] && break; sleep .1; done
    [[ -f "$work/closed" ]]
    sudo ip netns exec "$a" python3 - <<'PY'
import socket
with socket.socket(socket.AF_INET6,socket.SOCK_DGRAM) as client:
    client.bind(("fd47:48::1",0))
    try:
        client.sendto(b"blocked",("fd47:48::2",39100))
    except PermissionError:
        pass
    else:
        raise SystemExit("expected local deny")
PY
    wait "$denied_pid"
    sudo ip -n "$a" route del 10.46.0.2/32 dev ethx
    for _ in {1..70}; do
      if ! sudo ip netns exec "$a" nft list chain inet routerx_wg path | grep -Fq 'daddr fd47:48::2 drop'; then break; fi
      sleep .1
    done
    await_size 1320
    exchange recovered
    echo "WireGuard 1280-byte IPv6, below-minimum denial and in-place restoration passed"
    # Force authenticated endpoint roaming without changing either signed overlay.
    sudo ip -n "$a" addr del 10.46.0.1/24 dev ethx
    sudo ip -n "$a" addr add 10.46.0.9/24 dev ethx
    exchange roam
    sudo ip netns exec "$b" wg show rxwg0 endpoints | grep -Fq '10.46.0.9:39155'
    sudo ip -n "$a" addr del 10.46.0.9/24 dev ethx
    sudo ip -n "$a" addr add 10.46.0.1/24 dev ethx
  fi
  for ns in "$a" "$b"; do
    sudo ip netns pids "$ns" | xargs -r sudo kill -TERM
  done
  for pid in "${jobs[@]}"; do wait "$pid"; done
  for ns in "$a" "$b"; do
    if sudo ip -n "$ns" link show rxwg0 2>/dev/null; then exit 1; fi
    if sudo ip netns exec "$ns" nft list table inet routerx_wg 2>/dev/null; then exit 1; fi
  done
done
echo 'Signed IPv6 traffic, port isolation, endpoint roaming, cold key replacement and teardown passed'
