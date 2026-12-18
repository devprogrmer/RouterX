#!/usr/bin/env bash
# Continue the isolated portal enrollment after its browser and metric checks.
set -Eeuo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work=$1
base="$work/enrollment"
dir="$base/retirement"
mkdir -p "$dir"/{ci,auto-ci,rotation,server}
agent="$base/agent"
platform="$work/platform"
a="rx-revoke-a-$$"
b="rx-revoke-b-$$"
names=()
cleanup(){
  if [[ -n ${issuer:-} ]]; then kill "$issuer" || true; fi
  for ns in "${names[@]}"; do
    sudo ip netns pids "$ns" | xargs -r sudo kill -TERM || true
    sudo ip netns del "$ns"
  done
}
trap cleanup EXIT
for ns in "$a" "$b"; do
  sudo ip netns add "$ns"
  names+=("$ns")
  sudo ip -n "$ns" link set lo up
done
sudo ip -n "$a" link add eth0 type veth peer name eth1 netns "$b"
sudo ip -n "$a" addr add 192.0.2.1/30 dev eth0
sudo ip -n "$b" addr add 192.0.2.2/30 dev eth1
sudo ip -n "$a" link set eth0 up
sudo ip -n "$b" link set eth1 up
run(){ sudo ip netns exec "$@"; }
# The actuator deletes the link before removing its firewall table. A
# missing link alone can be observed while the second command is running.
withdrawn(){
  local links tables
  links=$(sudo ip -n "$1" -o link show) || return 1
  [[ $links == *' lo:'* && $links != *' rxwg0:'* ]] || return 1
  tables=$(run "$1" nft list tables) || return 1
  [[ $tables != *'table inet routerx_wg'* ]]
}
cp "$base/fleet"/{trust.der,key.pem,leaf.pem,fabric.pub,enrollment.database} "$dir/server/"
cp "$base/state/renewed.pem" "$dir/ci/"
# Give the disconnected side a short, real kernel lease. No product clock changes.
start=$(date +%s)
expiry=$((start+24))
jq -c --argjson start "$start" --argjson end "$expiry" \
  '.NotBefore=$start | .Expires=$end | .Generation=1' "$base/discovery/pairs.json" > "$dir/pairs"
jq -e '.Enrolled==true' "$dir/pairs" >/dev/null
openssl pkey -in "$base/signing.pem" -outform DER | tail -c 32 |
  "$base/control" plan "$dir/pairs" "$dir/server/fabric.pub" "$dir/server/snapshot.signed"
addr=192.0.2.2:39519
run "$b" runuser -u "$USER" -- "$base/control" "$addr" "$dir/server" &
run "$a" "$agent" "$base/client" "$dir/ci" ci "$addr" relay.routerx.test --watch &
run "$b" "$agent" "$base/managed" "$dir/auto-ci" auto-ci "$addr" relay.routerx.test --watch &
for ns in "$a" "$b"; do
  for _ in {1..70}; do
    if sudo ip -n "$ns" link show rxwg0 2>/dev/null | grep -q '<.*UP'; then break; fi
    sleep .1
  done
  sudo ip -n "$ns" link show rxwg0 | grep -q '<.*UP'
done
run "$b" python3 - <<'PY' &
import socket
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
    sock.bind(("10.48.0.2",39100))
    sock.settimeout(8)
    data, addr = sock.recvfrom(64)
    assert data == b"approved" and addr[0] == "10.48.0.1"
    sock.sendto(b"ack",addr)
PY
echo_pid=$!
sleep .4
run "$a" python3 - <<'PY'
import socket
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
    sock.settimeout(5)
    sock.connect(("10.48.0.2",39100))
    sock.send(b"approved")
    assert sock.recv(64) == b"ack"
PY
wait "$echo_pid"
# Partition only the control port. The revoked agent cannot cooperate.
run "$a" nft -f - <<'NFT'
add table inet isolated
add chain inet isolated out { type filter hook output priority -20; policy accept; }
add rule inet isolated out tcp dport 39519 reject
NFT
cp "$work/server/database" "$base/other/"
if "$platform" revoke-node "$base/other"; then exit 1; fi
stamp=$(date +%s%3N)
"$platform" revoke-node "$base/operator"
"$platform" revoke-node "$base/operator"
for _ in {1..70}; do
  if withdrawn "$b"; then break; fi
  sleep .1
done
withdrawn "$b"
elapsed=$(( $(date +%s%3N) - stamp ))
[[ $elapsed -le 10000 ]]
if sudo ip -n "$b" link show rxwg0 2>/dev/null || sudo ip -n "$b" route get 10.48.0.1 2>/dev/null; then exit 1; fi
sudo ip -n "$a" link show rxwg0 | grep -q '<.*UP'
# Reach the same controller from the unpartitioned namespace with the stolen identity.
if run "$b" "$agent" "$base/client" "$dir/ci" ci "$addr" relay.routerx.test; then exit 1; fi
if "$platform" enable-renewal "$base/operator"; then exit 1; fi
if "$agent" --announce "$base/client" "$dir/ci"; then exit 1; fi
mkdir "$dir/replay"
cp "$base/operator"/{join.csr,database,node.id} "$dir/replay/"
if "$platform" invite "$dir/replay"; then exit 1; fi
while (( $(date +%s) <= expiry+2 )); do
  if withdrawn "$a"; then break; fi
  sleep .2
done
withdrawn "$a"
(( $(date +%s%3N) <= (expiry+3)*1000 ))
if sudo ip -n "$a" link show rxwg0 2>/dev/null || run "$a" nft list table inet routerx_wg 2>/dev/null; then exit 1; fi
echo "F06 verified UDP before revocation, healthy peer withdrawal in ${elapsed}ms, new access denied and partitioned worker removed by 24s lease plus 3s tolerance"

# Rotate the issuer while its old process is still serving requests.
rot="$dir/rotation"
cp "$work/server"/{key.pem,leaf.pem,trust.der,database} "$rot/"
cp "$work/server/node-ca.pem" "$rot/previous-node-ca.pem"
openssl req -x509 -newkey ed25519 -nodes -days 2 -subj /CN=replacement \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign" \
  -keyout "$rot/node-ca.key" -out "$rot/node-ca.pem"
"$platform" rotate-node-ca "$rot"
if "$platform" rotate-node-ca "$rot"; then exit 1; fi
[[ $(psql -X -At -v ON_ERROR_STOP=1 -d routerx_portal -c 'SELECT count(*) FROM rx_enrollment') == 0 ]]
[[ $(psql -X -At -v ON_ERROR_STOP=1 -d routerx_portal -c 'SELECT count(*) FROM rx_retired_nodes') == 2 ]]
mv "$base/other/invite.once" "$base/other/rejected.once"
cp "$rot/node-ca.pem" "$base/other/"
"$platform" invite "$base/other"
if "$agent" --enroll "$base/other"; then exit 1; fi
[[ $(psql -X -At -v ON_ERROR_STOP=1 -d routerx_portal -c 'SELECT count(*) FROM rx_enrollment WHERE used IS NULL') == 1 ]]
"$platform" 127.0.0.1:39529 "$rot" &
issuer=$!
curl -fsS --noproxy '*' --cacert "$work/web.crt" --retry 5 --retry-connrefused https://127.0.0.1:39529/health
echo https://127.0.0.1:39529/v1/enroll > "$base/other/enroll.url"
"$agent" --enroll "$base/other"
"$platform" revoke-node "$base/operator"
"$agent" --check-identity "$base/other"
"$agent" --announce "$base/other" "$dir"
if openssl verify -purpose sslclient -CAfile "$rot/previous-node-ca.pem" "$base/other/leaf.pem"; then exit 1; fi
cp "$rot/node-ca.pem" "$dir/previous-node-ca.pem"
cp "$rot/previous-node-ca.pem" "$dir/node-ca.pem"
cp "$rot/database" "$dir/"
if "$platform" rotate-node-ca "$dir"; then exit 1; fi
"$platform" enable-renewal "$base/other"
echo 'F06 verified CA cutover, stale issuer refusal, same-name recovery on fresh keys, stale revoke safety and rollback refusal'
