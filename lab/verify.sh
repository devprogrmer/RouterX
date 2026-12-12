#!/usr/bin/env bash
set -euo pipefail
export ROUTERX_FIXTURE
ROUTERX_FIXTURE=$(mktemp -d)
trap 'sudo ip netns pids rxexit | xargs -r sudo kill || true; sudo ip netns del rxexit; sudo ip netns pids rxrelay | xargs -r sudo kill || true; sudo ip netns del rxrelay; sudo ip link del rxhost 2>/dev/null || true' EXIT
bash lab/pki.sh "$ROUTERX_FIXTURE"
sudo ip netns add rxrelay
sudo ip link add rxhost type veth peer name rxedge netns rxrelay
sudo ip link set rxhost up
sudo ip addr add 192.0.2.1/30 dev rxhost
sudo ip -6 addr add fd42:7::1/64 dev rxhost nodad
sudo ip -n rxrelay link set lo up
sudo ip -n rxrelay link set rxedge up
sudo ip -n rxrelay addr add 192.0.2.2/30 dev rxedge
sudo ip -n rxrelay -6 addr add fd42:7::2/64 dev rxedge nodad
sudo ip netns exec rxrelay tc qdisc add dev rxedge root netem delay 5ms 1ms
for pair in "backup 198.51.100" "origin 203.0.113"; do
  read -r link subnet <<< "$pair"
  sudo ip link add "h$link" type veth peer name "r$link" netns rxrelay
  sudo ip link set "h$link" up
  sudo ip addr add "$subnet.1/30" dev "h$link"
  sudo ip -n rxrelay link set "r$link" up
  sudo ip -n rxrelay addr add "$subnet.2/30" dev "r$link"
done
mkdir "$ROUTERX_FIXTURE/server/hop"
cp "$ROUTERX_FIXTURE"/unrelated/*.der "$ROUTERX_FIXTURE/server/hop/"
echo relay.routerx.test > "$ROUTERX_FIXTURE/server/hop/server-name"
sudo ip netns add rxexit
sudo ip -n rxexit link set lo up
sudo ip -n rxrelay link add transit type veth peer name entry netns rxexit
sudo ip -n rxrelay link set transit up
sudo ip -n rxrelay addr add 10.46.0.1/30 dev transit
sudo ip -n rxexit link set entry up
sudo ip -n rxexit addr add 10.46.0.2/30 dev entry
sudo ip link add rxgame type veth peer name origin netns rxexit
sudo ip link set rxgame up
sudo ip addr add 10.47.0.1/30 dev rxgame
sudo ip -n rxexit link set origin up
sudo ip -n rxexit addr add 10.47.0.2/30 dev origin
source lab/wireguard.sh
cargo test --locked --all-targets -- --nocapture

for ns in rxrelay rxexit; do
  sudo ip netns exec "$ns" wg show rxwg0 transfer | awk '{ if ($2>0 && $3>0) ok=1 } END { exit !ok }'
  sudo ip netns pids "$ns" | xargs -r sudo kill -TERM
  for i in {1..50}; do
    if ! sudo ip -n "$ns" link show rxwg0 >/dev/null 2>&1; then break; fi
    sleep .1
  done
  if sudo ip -n "$ns" link show rxwg0 >/dev/null 2>&1; then exit 1; fi
  if sudo ip netns exec "$ns" nft list tables | grep -Fq routerx_wg; then exit 1; fi
done
echo 'WireGuard encrypted counters, port exclusion and cleanup passed'
