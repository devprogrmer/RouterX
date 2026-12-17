#!/usr/bin/env bash
# Sourced after creating the disposable relay. Only the two client veths
# can reach a single UDP port through this private gateway.
set -euo pipefail
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
sudo ip netns add rxnat
nat_created=1
for offset in 1 5; do
  sudo ip link add "rxlan$offset" type veth peer name "inside$offset" netns rxnat
  sudo ip addr add "198.18.92.$offset/30" dev "rxlan$offset"
  sudo ip link set "rxlan$offset" up
  sudo ip -n rxnat addr add "198.18.92.$((offset+1))/30" dev "inside$offset"
  sudo ip -n rxnat link set "inside$offset" up
done
sudo ip -n rxnat link add external type veth peer name gateway netns rxrelay
sudo ip -n rxnat addr add 198.18.92.9/30 dev external
sudo ip -n rxnat link set external up
sudo ip -n rxrelay addr add 198.18.92.10/30 dev gateway
sudo ip -n rxrelay link set gateway up
sudo ip netns exec rxnat nft -f - <<'RULES'
table ip test_nat {
  chain forward {
    type filter hook forward priority filter; policy drop;
    iifname { "inside1", "inside5" } oifname "external" ip daddr 198.18.92.10 udp dport 39091 accept
    iifname "external" ip saddr 198.18.92.10 udp sport 39091 ct state established accept
  }
  chain post {
    type nat hook postrouting priority srcnat; policy accept;
    oifname "external" udp dport 39091 snat to 198.18.92.9:42001
  }
}
RULES
sudo ip netns exec rxnat sysctl -qw net.ipv4.ip_forward=1 \
    net.netfilter.nf_conntrack_udp_timeout=3 net.netfilter.nf_conntrack_udp_timeout_stream=3
sudo ip route add 198.18.92.10/32 via 198.18.92.2 dev rxlan1
