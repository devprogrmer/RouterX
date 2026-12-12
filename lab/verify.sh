#!/usr/bin/env bash
set -euo pipefail
export ROUTERX_FIXTURE
ROUTERX_FIXTURE=$(mktemp -d)
trap 'sudo ip netns pids rxrelay | xargs -r sudo kill || true; sudo ip netns del rxrelay; sudo ip link del rxhost 2>/dev/null || true' EXIT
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
cargo test --locked --all-targets -- --nocapture
