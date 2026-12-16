#!/usr/bin/env bash
# Sourced in the disposable network lab after creating both namespaces.
set -euo pipefail
(cd control && go build -mod=readonly -o "$RUNNER_TEMP/" ./cmd/routerx-link ./cmd/routerx-control ./cmd/routerx-node-agent ./cmd/routerx-platform && go run ./cmd/labwire "$ROUTERX_FIXTURE")
# Exercise the packaged command with disposable keys before the two
# authenticated agents consume the centrally generated topology.
(
  cd "$ROUTERX_FIXTURE"
  if "$RUNNER_TEMP/routerx-control" plan pair.json server/leaf.der refused < ephemeral.seed; then exit 1; fi
  [[ ! -e refused ]]
  "$RUNNER_TEMP/routerx-control" plan pair.json server/fabric.pub server/staged < ephemeral.seed
  cmp server/staged server/old.signed
  if "$RUNNER_TEMP/routerx-control" plan pair.json server/fabric.pub server/staged < ephemeral.seed; then exit 1; fi
  [[ $(stat -c %a server/staged) == 600 ]]
  mv server/staged server/snapshot.signed
)
echo 'Native pair planner checked signing identity, exact generation and overwrite refusal'
# The optional reporting service deliberately starts offline. It must not
# prevent assignment, drift recovery or renewal under traffic.
sudo -u postgres createdb -O "$USER" routerx_observations
echo 'host=/var/run/postgresql dbname=routerx_observations sslmode=disable' > "$ROUTERX_FIXTURE/server/database"
"$RUNNER_TEMP/routerx-platform" migrate "$ROUTERX_FIXTURE/server"
declare -A link_jobs
controllers=()
for ns in rxrelay rxexit; do
  host=192.0.2.1
  if [[ "$ns" == rxexit ]]; then host=10.47.0.1; fi
  "$RUNNER_TEMP/routerx-control" "$host:39170" "$ROUTERX_FIXTURE/server" &
  controllers+=($!)
  dir="$ROUTERX_FIXTURE/$ns"
  [[ ! -e "$dir/wire.signed" ]]
  echo "$host:39171" > "$dir/health.addr"
  sudo ip netns exec "$ns" "$RUNNER_TEMP/routerx-node-agent" "$dir" "$dir/state" "$ns" "$host:39170" relay.routerx.test --watch &
  link_jobs[$ns]=$!
done
for ns in rxrelay rxexit; do
  for i in {1..120}; do
    if sudo ip -n "$ns" link show rxwg0 2>/dev/null | grep -q "<.*UP"; then break; fi
    sleep .1
  done
  sudo ip -n "$ns" route show dev rxwg0 | grep -F "10.48.0."
  if sudo ip -n "$ns" route show default | grep -q .; then exit 1; fi
done
sudo ip -n rxrelay link set rxwg0 mtu 1280
for i in {1..100}; do
  if sudo ip -n rxrelay link show rxwg0 2>/dev/null | grep -q "mtu 1320"; then break; fi
  sleep .15
done
sudo ip -n rxrelay link show rxwg0 | grep -F "mtu 1320"
echo "mTLS node assignments and automatic MTU drift repair passed"
# A new, alphabetically earlier spare would replace the current egress if
# the planner ignored the signed previous generation.
remaining_lease(){
  sudo ip netns exec "$1" nft -j list set inet routerx_wg ports | jq -er '[.. | objects | .expires? // empty] | max // error("missing kernel lease")'
}
declare -A before_index before_ttl
for ns in rxrelay rxexit; do
  before_ttl[$ns]=$(remaining_lease "$ns")
  [[ "${before_ttl[$ns]}" -gt 0 ]]
  before_index[$ns]=$(sudo ip -n "$ns" -o link show dev rxwg0 | cut -d: -f1)
done
lease_work=$(mktemp -d)
lease_peer(){
  sudo ip netns exec "$1" runuser -u "$USER" -- env GITHUB_ACTIONS="$GITHUB_ACTIONS" RUNNER_ENVIRONMENT="$RUNNER_ENVIRONMENT" python3 lab/lease_traffic.py "$2" "$lease_work"
}
lease_peer rxexit origin &
lease_server=$!
for i in {1..100}; do if [[ -f "$lease_work/listening" ]]; then break; fi; sleep .05; done
[[ -f "$lease_work/listening" ]]
lease_peer rxrelay player &
lease_player=$!
for i in {1..100}; do if [[ -f "$lease_work/playing" ]]; then break; fi; sleep .05; done
[[ -f "$lease_work/playing" ]]
(
  cd "$ROUTERX_FIXTURE"
  if "$RUNNER_TEMP/routerx-control" plan expanded.json server/fabric.pub missing < ephemeral.seed; then exit 1; fi
  [[ ! -e missing ]]
  "$RUNNER_TEMP/routerx-control" plan expanded.json server/fabric.pub expanded server/snapshot.signed < ephemeral.seed
  mv expanded server/snapshot.signed
)
for ns in rxrelay rxexit; do
  for i in {1..100}; do
    generation=$(sudo od -An -N8 -tx1 "$ROUTERX_FIXTURE/$ns/state/generation" | tr -d '[:space:]')
    if [[ "$generation" == 0000000000000002 ]]; then break; fi
    sleep .15
  done
  [[ "$generation" == 0000000000000002 ]]
done
sleep 1
for ns in rxrelay rxexit; do
  # Compare relative lifetimes without depending on nft JSON time units.
  minimum=$(( before_ttl[$ns] * 13 / 10 ))
  for i in {1..30}; do
    if [[ $(remaining_lease "$ns") -gt "$minimum" ]]; then break; fi
    sleep .1
  done
  [[ $(remaining_lease "$ns") -gt "$minimum" ]]
  [[ "$(sudo ip -n "$ns" -o link show dev rxwg0 | cut -d: -f1)" == "${before_index[$ns]}" ]]
done
touch "$lease_work/renewed"
wait "$lease_player"
wait "$lease_server"
echo "Both agents accepted generation 2 and extended the kernel lease without replacing either WireGuard interface"
"$RUNNER_TEMP/routerx-platform" 192.0.2.1:39171 "$ROUTERX_FIXTURE/server" &
relay_health=$!
"$RUNNER_TEMP/routerx-platform" 10.47.0.1:39171 "$ROUTERX_FIXTURE/server" &
exit_health=$!
fresh_nodes(){
  psql -X -At -v ON_ERROR_STOP=1 -d routerx_observations -c "SELECT coalesce(string_agg(node,',' ORDER BY node),'') FROM rx_link_reports WHERE link='recent' AND observed+15>extract(epoch FROM clock_timestamp())"
}
await_reports(){
  for i in {1..100}; do
    if [[ "$(fresh_nodes)" == "$1" ]]; then return 0; fi
    sleep .25
  done
  echo "Expected authenticated observations missing"
  return 1
}
await_reports 'rxexit,rxrelay'
kill -TERM "$relay_health"
wait "$relay_health"
await_reports rxexit
"$RUNNER_TEMP/routerx-platform" 192.0.2.1:39171 "$ROUTERX_FIXTURE/server" &
relay_health=$!
await_reports 'rxexit,rxrelay'
for ns in rxrelay rxexit; do
  [[ "$(sudo ip -n "$ns" -o link show dev rxwg0 | cut -d: -f1)" == "${before_index[$ns]}" ]]
done
kill -TERM "$relay_health" "$exit_health"
wait "$relay_health"
wait "$exit_health"
echo "Two mTLS WireGuard observations verified, one reporter expired and recovered without interface replacement"
# A listening disallowed UDP port must see no application bytes.
sudo ip netns exec rxexit python3 -c '
import socket
s = socket.socket(socket.AF_INET,socket.SOCK_DGRAM)
s.bind(("10.48.0.2",39199))
s.settimeout(1)
try:
    s.recv(64)
except TimeoutError:
    exit(0)
raise SystemExit("unapproved port received data")
' &
listener=$!
sleep .2
sudo ip netns exec rxrelay python3 -c '
import socket
s = socket.socket(socket.AF_INET,socket.SOCK_DGRAM)
s.bind(("10.48.0.1",0))
try:
    s.sendto(b"denied",("10.48.0.2",39199))
except PermissionError:
    pass
'
wait "$listener"
