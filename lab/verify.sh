#!/usr/bin/env bash
set -euo pipefail
export ROUTERX_FIXTURE
ROUTERX_FIXTURE=$(mktemp -d)
nat_created=0
second_created=0
source lab/mobility.sh
trap 'remove_mobile_gateways; if [[ $second_created == 1 ]]; then sudo ip netns pids rxsecond | xargs -r sudo kill || true; sudo ip netns del rxsecond; fi; if [[ $nat_created == 1 ]]; then sudo ip netns del rxnat; fi; sudo ip netns pids rxexit | xargs -r sudo kill || true; sudo ip netns del rxexit; sudo ip netns pids rxrelay | xargs -r sudo kill || true; sudo ip link del rxhost 2>/dev/null || true' EXIT
bash lab/pki.sh "$ROUTERX_FIXTURE"
sudo ip netns add rxrelay
sudo ip link add rxhost type veth peer name rxedge netns rxrelay
sudo ip link set rxhost up
sudo ip addr add 192.0.2.1/30 dev rxhost
sudo ip -6 addr add fd42:7::1/64 dev rxhost nodad
sudo ip -n rxrelay link set lo up
sudo ip -n rxrelay link set rxedge up
# On this isolated veth the MTU fixture must see individual UDP packets.
# A coalesced buffer can exceed 1280 even when every wire packet fits.
sudo ethtool -K rxhost tx-udp-segmentation off
sudo ip netns exec rxrelay ethtool -K rxedge gro off
sudo ethtool -k rxhost | grep -E '^tx-udp-segmentation: off'
sudo ip netns exec rxrelay ethtool -k rxedge | grep -E '^generic-receive-offload: off'
sudo ip -n rxrelay addr add 192.0.2.2/30 dev rxedge
sudo ip -n rxrelay -6 addr add fd42:7::2/64 dev rxedge nodad
# A smaller native TCP leg must negotiate MSS independently of the QUIC leg.
sudo ip -6 addr add fd42:7::3/64 dev rxhost nodad
sudo ip -n rxrelay -6 route add fd42:7::3/128 dev rxedge mtu 1280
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
source lab/nat.sh
source lab/wireguard.sh
[[ $(psql -X -At -v ON_ERROR_STOP=1 -d routerx_observations -c "SELECT count(*) FROM rx_link_reports WHERE node IN ('rxrelay','rxexit') AND load_pct BETWEEN 0 AND 100 AND stable_since<=observed") == 2 ]]
echo 'F05 received bounded load and health over mTLS from both native agents'
# A second ingress owns a separate access link and a separate link to the exit.
sudo ip netns add rxsecond
second_created=1
sudo ip -n rxsecond link set lo up
sudo ip link add rxother type veth peer name access netns rxsecond
sudo ip addr add 10.49.0.1/30 dev rxother
sudo ip link set rxother up
sudo ip -n rxsecond addr add 10.49.0.2/30 dev access
sudo ip -n rxsecond link set access up
sudo ip -n rxsecond link add backhaul type veth peer name other netns rxexit
sudo ip -n rxsecond addr add 10.146.0.1/30 dev backhaul
sudo ip -n rxsecond link set backhaul up
sudo ip -n rxexit addr add 10.146.0.2/30 dev other
sudo ip -n rxexit link set other up
create_mobile_gateways
cargo test --locked --all-targets -- --nocapture
python3 lab/v04_peer.py
remove_mobile_gateways

for ns in rxrelay rxexit; do
  echo "Checking $ns WireGuard traffic"
  sudo ip netns exec "$ns" wg show rxwg0 transfer | awk '{ print "rx", $2, "tx", $3; if ($2>0 && $3>0) ok=1 } END { exit !ok }'
done
# Replace desired state on the controller alone. Both agents must converge.
server="$ROUTERX_FIXTURE/server"
mv "$server/quarantine.signed" "$server/snapshot.signed"
for ns in rxrelay rxexit; do
  for i in {1..100}; do
    if ! sudo ip -n "$ns" link show rxwg0 2>/dev/null && ! sudo ip netns exec "$ns" nft list table inet routerx_wg 2>/dev/null; then break; fi
    sleep .15
  done
  sudo test -s "$ROUTERX_FIXTURE/$ns/state/generation"
  if sudo ip -n "$ns" link show rxwg0 2>/dev/null; then exit 1; fi
done
mv "$server/old.signed" "$server/snapshot.signed"
sleep 5
for ns in rxrelay rxexit; do
  kill -0 "${link_jobs[$ns]}"
  if sudo ip -n "$ns" link show rxwg0 2>/dev/null; then exit 1; fi
done
echo "Central quarantine and old snapshot rejection passed"
kill "${controllers[@]}"
for ns in rxrelay rxexit; do
  echo "Stopping $ns link agent"
  sudo ip netns pids "$ns" | xargs -r sudo kill -TERM
  wait "${link_jobs[$ns]}"
  links=$(sudo ip -n "$ns" -o link show)
  tables=$(sudo ip netns exec "$ns" nft list tables)
  if grep -Fq 'rxwg0' <<<"$links"; then echo "$ns leaked device"; exit 1; fi
  if grep -Fq routerx_wg <<<"$tables"; then echo "$ns leaked firewall table"; exit 1; fi
  echo "$ns cleaned up"
done
echo 'WireGuard encrypted counters, port exclusion and cleanup passed'

bash lab/wireguard6.sh
bash lab/managed.sh
