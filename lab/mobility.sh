#!/usr/bin/env bash
# Two disposable access networks terminate at one authenticated service address.
# No default route or general forwarding through either ingress.
[[ ${GITHUB_ACTIONS:-} == true && ${RUNNER_ENVIRONMENT:-} == github-hosted ]] || exit 1
mobile_created=()
remove_mobile_gateways() {
    local n
    for n in "${mobile_created[@]}"; do
        sudo ip rule del from "198.18.$n.1" to 198.18.96.254 lookup "42$n" 2>/dev/null || true
        sudo ip netns del "rxgate$n" || true
    done
    mobile_created=()
}

create_mobile_gateways() {
    local n ns
    sudo ip -n rxrelay addr add 198.18.96.254/32 dev lo
    for n in 94 95; do
        ns="rxgate$n"
        sudo ip netns add "$ns"
        mobile_created+=("$n")
        sudo ip link add "rxaccess$n" type veth peer name access netns "$ns"
        sudo ip addr add "198.18.$n.1/30" dev "rxaccess$n"
        sudo ip link set "rxaccess$n" up
        sudo ip -n "$ns" addr add "198.18.$n.2/30" dev access
        sudo ip -n "$ns" link set access up
        sudo ip -n "$ns" link add uplink type veth peer name "ingress$n" netns rxrelay
        sudo ip -n "$ns" addr add "198.18.$n.5/30" dev uplink
        sudo ip -n "$ns" link set uplink up
        sudo ip -n rxrelay addr add "198.18.$n.6/30" dev "ingress$n"
        sudo ip -n rxrelay link set "ingress$n" up
        sudo ip -n "$ns" route add 198.18.96.254/32 via "198.18.$n.6"
        sudo ip netns exec "$ns" nft -f - <<RULES
table ip mobile {
  chain forward {
    type filter hook forward priority filter; policy drop;
    iifname "access" oifname "uplink" ip saddr 198.18.$n.1 ip daddr 198.18.96.254 udp dport { 39300, 39301 } accept
    iifname "uplink" oifname "access" ip saddr 198.18.96.254 udp sport { 39300, 39301 } ct state established accept
  }
  chain post {
    type nat hook postrouting priority srcnat; policy accept;
    oifname "uplink" udp dport 39300 snat to 198.18.$n.5:43000
    oifname "uplink" udp dport 39301 snat to 198.18.$n.5:43001
  }
}
RULES
        sudo ip netns exec "$ns" sysctl -qw net.ipv4.ip_forward=1
        sudo ip route add 198.18.96.254/32 via "198.18.$n.2" dev "rxaccess$n" onlink table "42$n"
        sudo ip rule add from "198.18.$n.1" to 198.18.96.254 lookup "42$n"
        sudo ip route get 198.18.96.254 from "198.18.$n.1" | grep -F "rxaccess$n"
    done
}
