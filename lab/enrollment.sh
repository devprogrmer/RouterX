#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work="$1"
enroll="$work/enrollment"
mkdir -p "$enroll"/{client,other,operator,server,state}
(cd control && go build -o "$enroll/agent" ./cmd/routerx-node-agent && go build -o "$enroll/control" ./cmd/routerx-control)
for side in client other;do
  dir="$enroll/$side"
  echo ci > "$dir/node.id"
  echo https://127.0.0.1:39509/v1/enroll > "$dir/enroll.url"
  cp "$work/server/node-ca.pem" "$dir/"
  cp "$work/web.crt" "$dir/join-ca.pem"
  "$enroll/agent" --prepare "$dir"
  [[ $(stat -c %a "$dir/key.pem") == 600 && $(stat -c %a "$dir/wire.key") == 600 ]]
  if "$enroll/agent" --prepare "$dir";then exit 1;fi
done
cp "$work/server/database" "$enroll/operator/"
cp "$enroll"/client/{join.csr,node.id} "$enroll/operator/"
"$work/platform" invite "$enroll/operator"
cp "$enroll/operator/invite.once" "$enroll/other/"
cp "$enroll/operator/invite.once" "$enroll/client/"
if "$enroll/agent" --enroll "$enroll/other";then exit 1;fi
"$enroll/agent" --enroll "$enroll/client"
[[ ! -e "$enroll/client/invite.once" ]]
"$enroll/agent" --check-identity "$enroll/client"
echo changed > "$enroll/client/node.id"
if "$enroll/agent" --check-identity "$enroll/client";then exit 1;fi
echo ci > "$enroll/client/node.id"
openssl verify -purpose sslclient -CAfile "$work/server/node-ca.pem" "$enroll/client/leaf.pem"
mv "$enroll/client/leaf.pem" "$enroll/client/issued.pem"
cp "$enroll/operator/invite.once" "$enroll/client/"
if "$enroll/agent" --enroll "$enroll/client";then exit 1;fi
[[ ! -e "$enroll/client/leaf.pem" ]]
mv "$enroll/client/issued.pem" "$enroll/client/leaf.pem"
openssl x509 -in "$enroll/client/leaf.pem" -outform DER -out "$enroll/client/leaf.der"
# Only a separately signed assignment can authorize this enrolled identity.
cp "$work/server"/{key.pem,leaf.pem} "$enroll/server/"
openssl x509 -in "$work/web.crt" -outform DER -out "$enroll/client/trust.der"
openssl x509 -in "$work/server/node-ca.pem" -outform DER -out "$enroll/server/trust.der"
(cd control && go run ./cmd/labsnapshot "$enroll")
"$enroll/control" 127.0.0.1:39519 "$enroll/server" &
owner=$!
trap 'kill "$owner" || true' EXIT
for i in {1..15};do
  if "$enroll/agent" "$enroll/client" "$enroll/state" ci 127.0.0.1:39519 relay.routerx.test; then break;fi
  sleep .2
done
[[ -s "$enroll/state/generation" ]]
if "$enroll/agent" "$enroll/client" "$enroll/state" other 127.0.0.1:39519 relay.routerx.test;then exit 1;fi
echo 'Enrolled node verified via mTLS. Different CSR, replay and wrong assignment rejected'
# Advance just the disposable leaf. Keep the original Fabric key and fence.
(cd control && go run ../lab/shortleaf.go "$work")
printf "UPDATE rx_enrollment SET current_leaf=decode('%s','hex'),valid_until=now()+interval '90 minutes' WHERE node='ci';\n" "$(od -An -v -tx1 "$enroll/client/short.der" | tr -d ' \n')" | psql -v ON_ERROR_STOP=1 -d routerx_portal >/dev/null
curl -fsS --noproxy '*' --cacert "$work/web.crt" --cert "$work/client/leaf.pem" --key "$work/client/key.pem" https://127.0.0.1:39509/metrics | grep -Fx 'routerx_node_certificates_at_risk 1'
"$work/platform" enable-renewal "$enroll/operator"
cp "$enroll/state/generation" "$enroll/fence"
"$enroll/agent" "$enroll/client" "$enroll/state" ci 127.0.0.1:39519 relay.routerx.test --watch &
watcher=$!
trap 'kill "$owner" "$watcher" 2>/dev/null || true' EXIT
for i in {1..50};do
  if [[ -s "$enroll/state/renewed.pem" ]];then break;fi
  sleep .2
done
openssl verify -purpose sslclient -CAfile "$work/server/node-ca.pem" "$enroll/state/renewed.pem"
openssl x509 -in "$enroll/state/renewed.pem" -checkend 43200 -noout
kill -TERM "$watcher"
wait "$watcher"
trap 'kill "$owner" || true' EXIT
mv "$enroll/client/leaf.pem" "$enroll/client/expired-bootstrap.pem"
"$enroll/agent" "$enroll/client" "$enroll/state" ci 127.0.0.1:39519 relay.routerx.test
cmp "$enroll/state/generation" "$enroll/fence"
"$work/platform" stop-renewal "$enroll/operator"
echo 'Automatic renewal, restart without bootstrap leaf and unchanged signed generation verified'
# Use a second approved identity to exercise actual unattended provisioning.
mkdir -p "$enroll/identity/node-agent"
live="$enroll/live"
mkdir -p "$live/roles"/{ci,auto-ci} "$live/state"
echo auto-ci > "$enroll/identity/node-agent/node.id"
sudo install -d -m700 "$enroll/managed"
sudo install -m600 "$enroll/identity/node-agent/node.id" "$enroll"/client/{join-ca.pem,node-ca.pem,enroll.url} "$enroll/managed/"
auto_join(){
 /usr/bin/ansible-playbook -i localhost, lab/enrollment.yml \
  -e rx_authorize_renewal=true -e "rx_identity=$enroll/identity" -e "rx_join_path=$enroll/managed" \
  -e "rx_fabric_role_dir=$live/roles/auto-ci" \
  -e "rx_join_agent=$enroll/agent" -e "rx_join_authority=$work/platform" \
  -e "rx_join_database=$work/server/database" \
  -e "rx_agent_sha256=$(sha256sum "$enroll/agent" | cut -d' ' -f1)" \
  -e "rx_authority_sha256=$(sha256sum "$work/platform" | cut -d' ' -f1)"
}
auto_join
sudo test -s "$enroll/managed/leaf.pem"
if sudo test -e "$enroll/managed/invite.once";then exit 1;fi
auto_join | tee "$enroll/repeated"
grep -Eq 'changed=0[[:space:]]' "$enroll/repeated"
[[ $(psql -d routerx_portal -Atc "select count(*) from rx_enrollment where node='auto-ci' and renew_until>now() and current_leaf is not null") == 1 ]]
echo 'Automated enrollment and idempotent retry passed'
# The platform resolves the approved IDs against the current certified records.
# No node secret or fabric signing seed is passed to the discovery process.
mkdir "$enroll/discovery"
cp "$work/server"/{database,node-ca.pem} "$enroll/discovery/"
start=$(date +%s)
cat > "$enroll/approved" <<EOF
{"Generation":2,"NotBefore":$start,"Expires":$((start+360)),"Port":39100,"Members":[{"ID":"ci","Region":"lab","Role":"ingress","State":"active","Pool":"lab","Overlay":"10.48.0.1","Underlay":"192.0.2.1:39155"},{"ID":"auto-ci","Region":"lab","Role":"egress","State":"active","Pool":"lab","Overlay":"10.48.0.2","Underlay":"192.0.2.2:39155"}]}
EOF
discover(){
  "$work/platform" discover "$enroll/discovery"
}
sed 's/"auto-ci"/"unknown"/' "$enroll/approved" > "$enroll/bad"
if discover < "$enroll/bad";then exit 1;fi
sed 's/"auto-ci"/"ci"/' "$enroll/approved" > "$enroll/bad"
if discover < "$enroll/bad";then exit 1;fi
sed 's/"Pool"/"WireKey":[],"Pool"/' "$enroll/approved" > "$enroll/bad"
if discover < "$enroll/bad";then exit 1;fi
cp "$work/web.crt" "$enroll/discovery/node-ca.pem"
if discover < "$enroll/approved";then exit 1;fi
[[ ! -e "$enroll/discovery/pairs.json" ]]
cp "$work/server/node-ca.pem" "$enroll/discovery/"
discover < "$enroll/approved"
[[ $(stat -c %a "$enroll/discovery/pairs.json") == 600 ]]
if discover < "$enroll/approved";then exit 1;fi
# Retain one independent authorization per enrolled identity. No peer
# identifiers or keys appear in the generation request.
cp "$work/server"/{database,node-ca.pem} "$live/"
cp "$enroll/operator/join.csr" "$live/roles/ci/"
sudo cmp "$enroll/managed/join.csr" "$live/roles/auto-ci/join.csr"
for id in ci auto-ci; do
  jq -c --arg id "$id" '.Members[] | select(.ID==$id)' "$enroll/approved" > "$live/roles/$id/role.json"
done
jq -c 'del(.Members)' "$enroll/approved" > "$live/header"
discover_live(){
  "$work/platform" discover-live "$live" < "$live/header"
}
if discover_live;then exit 1;fi
# The watch loop announces independently of its first controller assignment.
"$enroll/agent" "$enroll/client" "$enroll/state" ci 127.0.0.1:39519 relay.routerx.test --watch &
watcher=$!
trap 'kill "$owner" "$watcher" 2>/dev/null || true' EXIT
for i in {1..50};do
  if [[ $(psql -d routerx_portal -Atc "select count(*) from rx_node_capabilities where node='ci' and observed>=extract(epoch from now())-5") == 1 ]];then break;fi
  sleep .2
done
kill -TERM "$watcher"
wait "$watcher"
trap 'kill "$owner" || true' EXIT
if discover_live;then exit 1;fi
sudo "$enroll/agent" --announce "$enroll/managed" "$live/state"
if "$work/platform" discover-live "$live" < "$enroll/approved";then exit 1;fi
cp "$enroll/other/join.csr" "$live/roles/ci/join.csr"
if discover_live;then exit 1;fi
cp "$enroll/operator/join.csr" "$live/roles/ci/join.csr"
[[ ! -e "$live/pairs.json" ]]
discover_live
cmp <(jq -c '.Members|sort_by(.Node.ID)' "$enroll/discovery/pairs.json") <(jq -c '.Members|sort_by(.Node.ID)' "$live/pairs.json")
echo 'Fresh capability discovery matched both operator-approved roles and rejected missing offers, peer injection and a same-name CSR swap'
# Independent ephemeral authority and isolated generation fence for this pair.
mkdir "$enroll/fleet" "$enroll/pair-state" "$enroll/managed-state"
cp "$enroll/server"/{trust.der,leaf.pem,key.pem} "$enroll/fleet/"
openssl genpkey -algorithm ED25519 -out "$enroll/signing.pem"
openssl pkey -in "$enroll/signing.pem" -pubout -outform DER | tail -c 32 > "$enroll/fleet/fabric.pub"
openssl pkey -in "$enroll/signing.pem" -outform DER | tail -c 32 | "$enroll/control" plan "$live/pairs.json" "$enroll/fleet/fabric.pub" "$enroll/fleet/snapshot.signed"
kill -TERM "$owner"
wait "$owner" || [[ $? == 143 ]]
trap - EXIT
cp "$enroll/fleet/fabric.pub" "$enroll/client/"
cp "$enroll/state/renewed.pem" "$enroll/pair-state/"
sudo install -m600 "$enroll/client/trust.der" "$enroll/fleet/fabric.pub" "$enroll/managed/"
"$enroll/control" 127.0.0.1:39519 "$enroll/fleet" &
owner=$!
trap 'kill "$owner" || true' EXIT
for i in {1..20};do
  if "$enroll/agent" "$enroll/client" "$enroll/pair-state" ci 127.0.0.1:39519 relay.routerx.test; then break;fi
  sleep .2
done
sudo "$enroll/agent" "$enroll/managed" "$enroll/managed-state" auto-ci 127.0.0.1:39519 relay.routerx.test
sudo cmp "$enroll/pair-state/generation" "$enroll/managed-state/generation"
[[ "$(od -An -N8 -tx1 "$enroll/pair-state/generation" | tr -d '[:space:]')" == 0000000000000002 ]]
echo 'Discovered independently certified identities from enrollment, signed the pair and verified both mTLS assignments'
