#!/usr/bin/env bash
# Sourced in the disposable network lab after creating both namespaces.
set -euo pipefail
(cd control && go build -mod=readonly -o "$RUNNER_TEMP/" ./cmd/routerx-link ./cmd/routerx-control ./cmd/routerx-node-agent && go run ./cmd/labwire "$ROUTERX_FIXTURE")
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
declare -A link_jobs
controllers=()
for ns in rxrelay rxexit; do
  host=192.0.2.1
  if [[ "$ns" == rxexit ]]; then host=10.47.0.1; fi
  "$RUNNER_TEMP/routerx-control" "$host:39170" "$ROUTERX_FIXTURE/server" &
  controllers+=($!)
  dir="$ROUTERX_FIXTURE/$ns"
  [[ ! -e "$dir/wire.signed" ]]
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
