#!/usr/bin/env bash
# No link leaves the three test namespaces. Only the authenticated exit
# namespace has a route to the game. Do not edit the host NAT table.
set -euo pipefail
umask 077
[[ "${RX_RUNNER:-}" == github-hosted && "${RX_CERTS:?}" == "$RUNNER_TEMP"/udp.* ]]
player=rx-dtls-client
nat=rx-dtls-nat
exit_ns=rx-dtls-exit
created=()
cleanup() {
  local ns
  for ns in "${created[@]}"; do
    sudo ip netns del "$ns"
  done
}
trap cleanup EXIT
for ns in "$player" "$nat" "$exit_ns"; do
  sudo ip netns add "$ns"
  created+=("$ns")
  sudo ip -n "$ns" link set lo up
done
sudo ip -n "$nat" link add lan type veth peer name player netns "$player"
sudo ip -n "$nat" link add wan type veth peer name entry netns "$exit_ns"
attach() {
  sudo ip -n "$1" addr add "$3/30" dev "$2"
  sudo ip -n "$1" link set "$2" up
}
attach "$player" player 203.0.113.1
attach "$nat" lan 203.0.113.2
attach "$nat" wan 198.51.100.9
attach "$exit_ns" entry 198.51.100.10
sudo ip -n "$player" route add 198.51.100.10/32 via 203.0.113.2
sudo ip -n "$exit_ns" addr add 192.0.2.1/32 dev lo
sudo ip netns exec "$nat" sysctl -qw net.ipv4.ip_forward=1
if sudo ip -n "$player" route get 192.0.2.1 2>/dev/null; then
  echo 'Direct game route must be absent' >&2
  exit 1
fi

mkdir "$RX_CERTS/client" "$RX_CERTS/server" "$RX_CERTS/quic"
cp "$RX_CERTS/client.leaf" "$RX_CERTS/client/leaf.der"
"$RUNNER_TEMP/labgrant" "$RX_CERTS" udp 192.0.2.1:49100
cp "$RX_CERTS/server/"{game.grant,authority.pub} "$RX_CERTS/quic/"
"$RUNNER_TEMP/labgrant" "$RX_CERTS" dtls 192.0.2.1:49100
cp "$RX_CERTS/server.leaf" "$RX_CERTS/server/leaf.der"
cp "$RX_CERTS/server.pk8" "$RX_CERTS/server/key.der"
cp "$RX_CERTS/client.der" "$RX_CERTS/server/trust.der"
echo '198.51.100.10:4433' > "$RX_CERTS/server/bind"

user=$(id -un)
endpoint() {
  sudo ip netns exec "$1" runuser -u "$user" -- env RX_RUNNER="$RX_RUNNER" RX_CERTS="$RX_CERTS" \
    timeout 12s "$PWD/target/debug/examples/nat" "$2" "$3"
}
for round in 1 2; do
  echo "198.51.100.9:$((50000+round))" > "$RX_CERTS/server/peer"
  sudo ip netns exec "$nat" iptables -t nat -A POSTROUTING -o wan -p udp \
    -s 203.0.113.1 --sport "$((41000+round))" -d 198.51.100.10 --dport 4433 \
    -j SNAT --to-source "198.51.100.9:$((50000+round))"
  endpoint "$exit_ns" relay "$round" &
  relay=$!
  for _ in {1..50}; do
    if [[ -f "$RX_CERTS/ready-$round" ]]; then break; fi
    sleep .05
  done
  [[ -f "$RX_CERTS/ready-$round" ]]
  endpoint "$player" client "$round"
  wait "$relay"
done
