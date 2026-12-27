# Sourced by enrollment.sh with the original enrolled identities at generation 3.
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
pair="rxpair-$$"
owned=()
nsrun(){ sudo ip netns exec "$pair-$1" "${@:2}"; }
pair_cleanup(){
  local ns pids
  for ns in "${owned[@]}"; do
    pids=$(sudo ip netns pids "$ns")
    if [[ -n $pids ]]; then xargs -r sudo kill -TERM <<< "$pids" || true; fi
    for _ in {1..100}; do
      pids=$(sudo ip netns pids "$ns")
      if [[ -z $pids ]]; then break; fi
      sleep .05
    done
    [[ -z $pids ]]
    sudo ip netns del "$ns"
    [[ ! -e /run/netns/$ns ]]
  done
}
trap 'pair_cleanup; kill "$owner" || true' EXIT
for i in 1 2; do
  sudo ip netns add "$pair-$i"
  owned+=("$pair-$i")
  sudo ip -n "$pair-$i" link set lo up
done
sudo ip link add leg1 netns "$pair-1" type veth peer name leg2 netns "$pair-2"
for i in 1 2; do
  sudo ip -n "$pair-$i" addr add "192.0.2.$i/30" dev "leg$i"
  sudo ip -n "$pair-$i" link set "leg$i" up
done
nsrun 1 runuser -u "$USER" -- "$enroll/control" 192.0.2.1:39519 "$enroll/fleet" &
nsrun 1 "$enroll/agent" "$enroll/client" "$enroll/pair-state" ci 192.0.2.1:39519 relay.routerx.test --watch &
nsrun 2 "$enroll/agent" "$enroll/managed" "$enroll/managed-state" auto-ci 192.0.2.1:39519 relay.routerx.test --watch &
for i in 1 2; do
  for _ in {1..120}; do
    if sudo ip -n "$pair-$i" route show dev rxwg0 2>/dev/null | grep -q '10.48.0.'; then break; fi
    sleep .1
  done
  sudo ip -n "$pair-$i" route show dev rxwg0 | grep -F "10.48.0.$((3-i))"
done
nsrun 2 python3 - <<'PY' &
import socket
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
    sock.bind(("10.48.0.2", 39099))
    sock.settimeout(10)
    for seq in range(32):
        body, peer = sock.recvfrom(128)
        if peer[0] != "10.48.0.1" or body != bytes([seq]):
            raise SystemExit("unexpected peer or game packet")
        sock.sendto(b"ack" + body, peer)
PY
game=$!
for _ in {1..50}; do
  if nsrun 2 ss -H -lun | grep -Fq '10.48.0.2:39099'; then break; fi
  sleep .05
done
nsrun 1 python3 - <<'PY'
import socket
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
    sock.bind(("10.48.0.1", 0))
    sock.settimeout(5)
    target = ("10.48.0.2", 39099)
    for seq in range(32):
        sock.sendto(bytes([seq]), target)
        if sock.recvfrom(128) != (b"ack" + bytes([seq]), target):
            raise SystemExit("incorrect game response")
PY
wait "$game"
echo 'L05 enrolled ingress and egress delivered 32 authenticated path replies'
pair_drained(){
  [[ $1 == false && -z $2 && -z $3 ]]
}
# The actuator deletes the device before deleting its firewall table.
# Neither this intermediate state nor a surviving route counts as withdrawal.
if pair_drained false '' 'table inet routerx_wg' ||
   pair_drained false '10.48.0.2' '' || pair_drained true '' ''; then
  exit 1
fi
pair_drained false '' ''
withdraw_pair(){
  local i state routes tables links present
  for state in "$enroll/pair-state" "$enroll/managed-state"; do
    for _ in {1..120}; do
      if [[ $(sudo od -An -N8 -tx1 "$state/generation" | tr -d '[:space:]') == 0000000000000004 ]]; then break; fi
      sleep .1
    done
    [[ $(sudo od -An -N8 -tx1 "$state/generation" | tr -d '[:space:]') == 0000000000000004 ]]
  done
  for i in 1 2; do
    for _ in {1..50}; do
      links=$(sudo ip -n "$pair-$i" -j link show)
      present=$(jq -r 'any(.[]; .ifname == "rxwg0")' <<< "$links")
      routes=$(sudo ip -n "$pair-$i" -4 route show root 10.48.0.0/24)
      tables=$(nsrun "$i" nft list tables)
      if pair_drained "$present" "$routes" "$tables"; then break; fi
      if [[ $present == false ]]; then
        echo "L05 node $i link gone, routes=${#routes} table output=${#tables} bytes"
      fi
      sleep .1
    done
    if ! pair_drained "$present" "$routes" "$tables"; then
      echo "L05 node $i withdrawal incomplete, link=$present routes=${#routes} tables=${#tables}" >&2
      exit 1
    fi
  done
  pair_cleanup
  trap 'kill "$owner" || true' EXIT
  echo 'L05 generation four withdrew both enrolled links and cleared both namespaces'
}
