#!/usr/bin/env bash
# Sourced in the disposable network lab after creating both namespaces.
set -euo pipefail
export RX_LINK="$RUNNER_TEMP/routerx-link"
(cd control && go build -mod=readonly -o "$RX_LINK" ./cmd/routerx-link && go run ./cmd/labwire "$ROUTERX_FIXTURE")
declare -A link_jobs
for ns in rxrelay rxexit; do
  sudo ip netns exec "$ns" "$RX_LINK" "$ROUTERX_FIXTURE/$ns" &
  link_jobs[$ns]=$!
done
for ns in rxrelay rxexit; do
  for i in {1..50}; do
    if sudo ip -n "$ns" link show rxwg0 2>/dev/null | grep -q '<.*UP'; then break; fi
    sleep .1
  done
  sudo ip -n "$ns" route show dev rxwg0 | grep -F '10.48.0.'
  if sudo ip -n "$ns" route show default | grep -q .; then exit 1; fi
done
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

