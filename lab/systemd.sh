#!/usr/bin/env bash
# Isolated standard hosted VM only. Never invoke against an existing installation.
set -Eeuo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
[[ -d /run/systemd/system ]]
for file in /opt/routerx /etc/routerx /etc/systemd/system/routerx-control.service /etc/systemd/system/routerx-relay.service /etc/systemd/system/routerx-platform.service; do
  if sudo test -e "$file"; then echo "refusing existing installation"; exit 1; fi
done
trap 'sudo journalctl -u routerx-control -u routerx-relay --no-pager -n 40' ERR
work=$(mktemp -d)
bash lab/pki.sh "$work"
(cd control && go run ./cmd/labsnapshot "$work")
mkdir "$work/state"
openssl genpkey -algorithm ED25519 -out "$work/key"
openssl pkey -in "$work/key" -pubout -outform DER | tail -c 32 > "$work/pub"
sudo install -d -m700 /etc/routerx /etc/routerx/inbox /etc/routerx/relay
sudo install -m600 "$work/pub" /etc/routerx/release.pub
sudo install -m600 "$work/server.crt" "$work"/server/{trust.der,leaf.pem,key.pem,fabric.pub,snapshot.signed} /etc/routerx/inbox/
bootstrap(){
  sudo ip netns exec rx-bootstrap bash "$PWD/deploy/bootstrap.sh" control relay.routerx.test 39500 "$1" "$(sha256sum "$work/server/trust.der" | cut -d' ' -f1)"
}
sudo ip netns add rx-bootstrap
if bootstrap "$(printf '%064d' 0)"; then exit 1; fi
sudo test ! -e /etc/routerx/control
[[ -z $(sudo ip netns exec rx-bootstrap nft list tables) ]]
bootstrap "$(sha256sum "$work/server.crt" | cut -d' ' -f1)"
sudo ip netns exec rx-bootstrap nft list chain inet routerx_control input | grep -F '39500 drop'
sudo ip netns delete rx-bootstrap
sudo rm -r /etc/routerx/inbox
echo 127.0.0.1:39501 > "$work/relay.bind"
sudo install -m600 "$work/relay.bind" /etc/routerx/relay/bind
sign_bundle(){
  (cd "$1" && sha256sum routerx-* revision > SHA256SUMS)
  openssl pkeyutl -sign -inkey "$work/key" -rawin -in "$1/SHA256SUMS" -out "$1/SHA256SUMS.sig"
}
cp -r out "$work/good"
sign_bundle "$work/good"
installer="$PWD/out/routerx-install"
run_installer(){
  sudo "$installer" "$@"
}
check_service(){
  local unit="routerx-$1.service" main
  main=$(systemctl show -p MainPID --value "$unit")
  [[ $main =~ ^[1-9][0-9]*$ ]]
  [[ $(systemctl show -p DynamicUser --value "$unit") == yes ]]
  [[ $(systemctl show -p NoNewPrivileges --value "$unit") == yes ]]
  [[ $(systemctl show -p ProtectSystem --value "$unit") == strict ]]
  sudo awk '/^Uid:/ {ok=($2 > 0 && $3 > 0)} END {exit !ok}' "/proc/$main/status"
  printf 'native role=%s privilege-check=passed\n' "$1"
}
repair_service(){
  local role=$1
  check_service "$role"
  sudo systemctl stop "routerx-$role"
  run_installer install "$role" "$work/good" "$GITHUB_SHA" </dev/null
  check_service "$role"
}
check_removed(){
  run_installer uninstall "$1"
  sudo test ! -L "/opt/routerx/$1/current"
  sudo test ! -e "/etc/systemd/system/routerx-$1.service"
  if systemctl is-active --quiet "routerx-$1"; then exit 1; fi
}
sync_node(){
  out/routerx-node-agent "$work/client" "$work/state" ci 127.0.0.1:39500 relay.routerx.test
}
must_reject(){
  if run_installer "$@"; then echo "accepted invalid deployment"; exit 1; fi
}
verify_source(){
  "$installer" verify-bundle "$1" "$work/pub" "$2"
}
verify_source "$work/good" "$GITHUB_SHA"
if verify_source "$work/good" 0000000000000000000000000000000000000000; then exit 1;fi
cp -r "$work/good" "$work/preflight"
printf x >> "$work/preflight/routerx-link"
if verify_source "$work/preflight" "$GITHUB_SHA";then exit 1;fi
cp "$work/good/routerx-link" "$work/preflight/"
ln -s "$work/good/routerx-link" "$work/preflight/extra"
if verify_source "$work/preflight" "$GITHUB_SHA";then exit 1;fi
cp -r "$work/good" "$work/partial"
mv "$work/partial/routerx-link" "$work/isolated-link"
sign_bundle "$work/partial"
if verify_source "$work/partial" "$GITHUB_SHA";then exit 1;fi
echo 'Complete native bundle verified and wrong revision, altered role, extra entry and signed partial set rejected'
must_reject publish relay "$work/server/snapshot.signed"
run_installer publish control "$work/server/snapshot.signed"
run_installer dry-run control "$work/good" "$GITHUB_SHA" | grep -Fx 'routerx-plan routerx-control.service revision=install unit=create'
python3 lab/capacity.py "$installer" "$work/good"
if sudo test -e /opt/routerx; then exit 1; fi
must_reject install control "$work/good" 0000000000000000000000000000000000000000
cp -r "$work/good" "$work/invalid"
printf x >> "$work/invalid/routerx-control"
must_reject install control "$work/invalid" "$GITHUB_SHA"
cp "$work/good/routerx-control" "$work/invalid/"
printf x >> "$work/invalid/SHA256SUMS.sig"
must_reject install control "$work/invalid" "$GITHUB_SHA"
policy_override=/run/systemd/system/routerx-control.service.d
sudo mkdir "$policy_override"
printf '[Service]\nProtectSystem=full\n' | sudo tee "$policy_override/fixture.conf" >/dev/null
if run_installer install control "$work/good" "$GITHUB_SHA" > "$work/preactivation.log" 2>&1; then
  echo 'L01 conflicting declaration accepted' >&2
  exit 1
fi
grep -Fq 'unsafe effective service policy' "$work/preactivation.log"
if grep -Fq 'conflicting unit declaration' "$work/preactivation.log"; then
  echo 'L01 effective settings passed but conflicting unit declaration refused'
fi
sudo test ! -L /opt/routerx/control/current
if systemctl is-active --quiet routerx-control; then exit 1; fi
sudo rm "$policy_override/fixture.conf"
sudo rmdir "$policy_override"
sudo systemctl daemon-reload
run_installer install control "$work/good" "$GITHUB_SHA"
check_service control
run_installer dry-run control "$work/good" "$GITHUB_SHA" | grep -Fx 'routerx-plan routerx-control.service revision=unchanged unit=unchanged'
sync_node
pid=$(systemctl show -p MainPID --value routerx-control)
run_installer install control "$work/good" "$GITHUB_SHA"
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-control)" ]]
cp "$work/second.signed" "$work/truncated"
truncate -s -1 "$work/truncated"
must_reject publish control "$work/truncated"
run_installer publish control < "$work/second.signed"
sync_node
[[ "$(od -An -N8 -tx1 "$work/state/generation" | tr -d '[:space:]')" == 0000000000000002 ]]
must_reject publish control "$work/server/snapshot.signed"
must_reject publish control "$work/conflict.signed"
must_reject publish control "$work/expired.signed"
run_installer publish control "$work/second.signed"
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-control)" ]]
sudo cmp /etc/routerx/control/plans/snapshot.signed "$work/second.signed"
echo "Installed mTLS controller published generation two without restart and refused rollback, conflict, expiration and truncation"
sudo systemctl restart routerx-control
sync_node
cp -r "$work/good" "$work/upgrade"
next=$(printf '%s' "$GITHUB_SHA" | sha1sum | cut -d' ' -f1)
echo "$next" > "$work/upgrade/revision"
sign_bundle "$work/upgrade"
run_installer install control "$work/upgrade" "$next"
sync_node
# Interrupt the actual installer after switching to a different unit and
# before it can commit the candidate. Keep the existing revision trusted.
base=/opt/routerx/control
record=$base/.activation-pending
old=$(sudo readlink "$base/current")
echo 127.0.0.1:39504 | sudo tee /etc/routerx/control/bind >/dev/null
sudo sh -c 'echo $$ > /opt/routerx/control/installer.pid; exec "$@"' sh "$installer" install control "$work/good" "$GITHUB_SHA" &
worker=$!
for i in {1..300}; do
  if sudo grep -q '127.0.0.1:39504' /etc/systemd/system/routerx-control.service; then break; fi
  sleep .02
done
sudo grep -q '127.0.0.1:39504' /etc/systemd/system/routerx-control.service
installer_pid=$(sudo cat "$base/installer.pid")
[[ "$(sudo readlink "/proc/$installer_pid/exe")" == "$installer" ]]
sudo kill -KILL "$installer_pid"
if wait "$worker"; then exit 1; fi
[[ "$(sudo stat -c %a "$record")" == 600 ]]
[[ "$(sudo readlink "$base/current")" == "$GITHUB_SHA-"* ]]
must_reject uninstall control
must_reject install control "$work/invalid" "$GITHUB_SHA"
sudo test -s "$record"
echo 127.0.0.1:39500 | sudo tee /etc/routerx/control/bind >/dev/null
run_installer install control "$work/upgrade" "$next" | grep -F 'routerx-recovered routerx-control.service'
[[ "$(sudo readlink "$base/current")" == "$old" ]]
sudo test ! -e "$record"
sync_node
echo 'Interrupted activation recovered the previous control revision, bind and authenticated assignment'
cp /usr/bin/false "$work/invalid/routerx-control"
sign_bundle "$work/invalid"
must_reject install control "$work/invalid" "$GITHUB_SHA"
[[ "$(sudo readlink /opt/routerx/control/current)" == "$next-"* ]]
sync_node
sudo systemctl stop routerx-control
run_installer install control "$work/upgrade" "$next"
sync_node
# Issue the one-minute admission only when the relay exercise starts.
# Keep controller setup and its package reconciliation outside that lease.
"$LAB_GRANT" "$work" udp 192.0.2.1:5000
sudo install -m600 "$work"/server/{trust.der,leaf.der,key.der,authority.pub,game.grant} /etc/routerx/relay/
run_installer dry-run relay "$work/good" "$GITHUB_SHA"
sudo test ! -e /opt/routerx/relay/current
run_installer install relay "$work/good" "$GITHUB_SHA"
repair_service relay
sudo ss -lun | grep -F '127.0.0.1:39501'
source lab/fleet.sh
locked_role(){
  local role=$1 revision=$2 bundle=$3 input=$4
  shift 4
  local target="$work/role-$role" package version
  mkdir -p "$target/$role"
  cp "$work/pub" "$target/release.pub"
  cp "$input"/* "$target/$role/"
  printf '[routerx]\nlocalhost ansible_connection=local ansible_python_interpreter=/usr/bin/python3\n' > "$target/hosts"
  printf '{}\n' > "$target/versions"
  for package in "$@"; do
    version=$(dpkg-query -W -f='${Version}' "$package")
    jq --arg pkg "$package" --arg version "$version" '.[$pkg]=$version' "$target/versions" > "$target/next"
    mv "$target/next" "$target/versions"
  done
  jq '{rx_package_versions:.}' "$target/versions" > "$target/lock.json"
  /usr/bin/ansible-playbook -i "$target/hosts" deploy/native.yml -e "@$target/lock.json" \
    -e "rx_role=$role" -e "rx_identity=$target" -e "rx_bundle=$bundle" -e "rx_revision=$revision" \
    -e "rx_key_sha256=$(sha256sum "$work/pub" | cut -d' ' -f1)" \
    -e "rx_installer_sha256=$(sha256sum "$installer" | cut -d' ' -f1)"
  check_service "$role"
}
mkdir "$work/control-input" "$work/relay-input"
cp "$work"/server/{trust.der,leaf.pem,key.pem,fabric.pub,snapshot.signed} "$work/control-input/"
cp "$work"/server/{trust.der,leaf.der,key.der,authority.pub,game.grant} "$work/relay-input/"
echo 127.0.0.1:39500 > "$work/control-input/bind"
echo 127.0.0.1:39501 > "$work/relay-input/bind"
locked_role relay "$GITHUB_SHA" "$work/good" "$work/relay-input" ca-certificates
sudo ss -lun | grep -F '127.0.0.1:39501'
run_installer uninstall relay
locked_role control "$next" "$work/upgrade" "$work/control-input" ca-certificates openssl nftables util-linux
sync_node
run_installer uninstall control
for role in relay control; do
  check_removed "$role"
  if systemctl is-active --quiet "routerx-$role" || sudo test -e "/etc/systemd/system/routerx-$role.service"; then exit 1; fi
  sudo test -s "/etc/routerx/$role/key.$([[ $role == control ]] && echo pem || echo der)"
done
echo "systemd fresh install, idempotency, mTLS pull, revision switch, failure rollback, restart repair and removal passed"
# New isolated database and a one-time operator on this ephemeral VM.
sudo -u postgres createuser --no-createdb --no-superuser --no-createrole rx_fixture
sudo -u postgres createdb -O rx_fixture rx_fixture
dbpass=$(openssl rand -hex 32)
printf "ALTER ROLE rx_fixture PASSWORD '%s';\n" "$dbpass" | sudo -u postgres psql -v ON_ERROR_STOP=1 >/dev/null
mkdir "$work/platform"
printf 'host=127.0.0.1 dbname=rx_fixture user=rx_fixture password=%s sslmode=disable\n' "$dbpass" > "$work/platform/database"
unset dbpass
out/routerx-platform migrate "$work/platform"
out/routerx-platform migrate "$work/platform"
bash deploy/administrator.sh "$PWD/out/routerx-platform" "$work/platform" operator
if bash deploy/administrator.sh "$PWD/out/routerx-platform" "$work/platform" operator; then exit 1; fi
mv "$work/platform/initial-password" "$work/checkout-pass"
(cd control && go test -c -tags hosted_staff -o "$work/staff.test" ./internal/platform)
RX_STAFF_LAB="$work" RX_STAFF_ACTOR=checkout "$work/staff.test" -test.run '^TestHostedStaffSetup$'
[[ $(stat -c %a "$work/platform/initial-recovery") == 600 ]]
if { printf 'operator\n'; cat "$work/checkout-pass"; } | out/routerx-platform bootstrap "$work/platform"; then exit 1; fi
sudo install -d -m700 /etc/routerx/platform
mkdir -p "$work/checkout/server"
bash lab/catalog.sh "$PWD/out/routerx-control" "$work/checkout"
python3 lab/checkout.py "$work" setup
sudo install -m600 "$work"/checkout/server/{issuer.seed,catalog.pub,catalog.version,catalog.signed,delivery.json,mobile.seed,mobile.pub,mobile.json} /etc/routerx/platform/
sudo install -m600 "$work"/server/{trust.der,leaf.pem,key.pem} "$work/platform/database" /etc/routerx/platform/
echo 127.0.0.1:39502 | sudo tee /etc/routerx/platform/bind >/dev/null
# A valid release signature cannot authorize using its key for admission.
sudo install -m600 "$work/pub" /etc/routerx/platform/catalog.pub
must_reject dry-run platform "$work/good" "$GITHUB_SHA"
sudo install -m600 "$work/checkout/server/catalog.pub" /etc/routerx/platform/catalog.pub
openssl pkey -in "$work/key" -outform DER | tail -c 32 > "$work/shared.seed"
sudo install -m600 "$work/shared.seed" /etc/routerx/platform/issuer.seed
must_reject dry-run platform "$work/good" "$GITHUB_SHA"
sudo install -m644 "$work/checkout/issuer.pub" /etc/routerx/platform/issuer.seed
must_reject dry-run platform "$work/good" "$GITHUB_SHA"
sudo install -m600 "$work/checkout/server/issuer.seed" /etc/routerx/platform/issuer.seed
run_installer dry-run platform "$work/good" "$GITHUB_SHA"
echo 'X05 rejected release pin and seed reuse and unsafe credential permissions'
# Fixture-only inference endpoint. The platform must remain independently usable.
override=/run/systemd/system/routerx-platform.service.d
sudo mkdir "$override"
printf "%s\n" "[Service]" "Environment=RX_PRIVILEGED_ORIGIN=https://relay.routerx.test:39502 RX_MODEL_PROVIDER=local RX_MODEL_URL=http://127.0.0.1:39548 RX_MODEL_NAME=outage" | sudo tee "$override/fixture.conf" >/dev/null
run_installer install platform "$work/good" "$GITHUB_SHA"
repair_service platform
probe_platform(){
  [[ $(curl -sS --fail --max-time 5 --noproxy '*' --cacert "$work/server.crt" --resolve relay.routerx.test:39502:127.0.0.1 -o /dev/null -w '%{http_code}' https://relay.routerx.test:39502/health) == 204 ]]
}
probe_platform
# Start a fresh relay role on the disposable hosted VM. No startup grant is
# copied from a test issuer. The unprivileged supervisor retrieves the committed admission.
sudo mv /etc/routerx/relay "$work/prior-relay"
sudo install -d -m700 /etc/routerx/relay
sudo install -m600 "$work"/server/{trust.der,leaf.der,key.der} /etc/routerx/relay/
sudo install -m600 "$work"/checkout/relay/* /etc/routerx/relay/
must_reject receive relay
run_installer install relay "$work/good" "$GITHUB_SHA"
paid_pid=$(systemctl show -p MainPID --value routerx-relay)
[[ "$paid_pid" -gt 1 ]]
[[ "$(ps -o uid= -p "$paid_pid")" -ne 0 ]]
wait_relay(){
  local count
  for i in {1..100}; do
    count=$(sudo ss -H -lun 'sport = :39501' | wc -l)
    if [[ "$count" == "$1" ]];then return 0;fi
    sleep .2
  done
  sudo journalctl -u routerx-relay -n 25 --no-pager
  return 1
}
wait_relay 0
python3 lab/checkout.py "$work" purchase
wait_relay 1
sudo cmp "$work/checkout/expected" /run/routerx-relay/game.grant
sudo test ! -e /etc/routerx/relay/game.grant
run_installer install relay "$work/good" "$GITHUB_SHA"
[[ "$paid_pid" == "$(systemctl show -p MainPID --value routerx-relay)" ]]
sudo ip addr add 192.0.2.1/32 dev lo
cargo build --locked --example paid_flow
python3 lab/checkout.py "$work" provider-outage
sudo unlink "$override/fixture.conf"
sudo rmdir "$override"
sudo systemctl daemon-reload
# Wait for the managed worker snapshot, without replaying the game flow.
for i in {1..40}; do
  totals=$(sudo -u postgres psql -d rx_fixture -Atc 'SELECT sum(received),sum(sent) FROM rx_leases')
  if [[ "$totals" == '3072|3072' ]]; then break; fi
  sleep .25
done
[[ "$totals" == '3072|3072' ]]
echo 'B02 installed relay accounted 3072 bytes each way, rejected peer contributed zero'
original_pid=$(pgrep -P "$paid_pid" -x routerx-relay)
python3 lab/checkout.py "$work" replace
wait_grant(){
  for i in {1..80};do
    if sudo cmp -s "$work/checkout/expected" /run/routerx-relay/game.grant;then return 0;fi
    sleep .2
  done
  return 1
}
wait_grant
wait_relay 1
worker_pid=$(pgrep -P "$paid_pid" -x routerx-relay)
[[ "$worker_pid" != "$original_pid" ]]
python3 lab/checkout.py "$work" renew
wait_grant
for i in {1..30}; do
  if sudo journalctl -u routerx-relay --no-pager -o cat | grep -Fx 'renewed UDP grant';then break;fi
  sleep .2
done
sudo journalctl -u routerx-relay --no-pager -o cat | grep -Fx 'renewed UDP grant'
[[ "$worker_pid" == "$(pgrep -P "$paid_pid" -x routerx-relay)" ]]
cargo run --locked --example paid_flow -- "$work"
echo 'New lease replaced worker, renewal retained PID, replay denied and traffic passed'
sudo systemctl stop routerx-platform
sleep 5
[[ "$worker_pid" == "$(pgrep -P "$paid_pid" -x routerx-relay)" ]]
cargo run --locked --example paid_flow -- "$work"
sudo systemctl start routerx-platform
sleep 1
probe_platform
[[ "$worker_pid" -gt 1 && "$worker_pid" == "$(pgrep -P "$paid_pid" -x routerx-relay)" ]]
sudo kill -KILL "$worker_pid"
for i in {1..80};do
  replacement=$(pgrep -P "$paid_pid" -x routerx-relay || true)
  if [[ -n "$replacement" && "$replacement" != "$worker_pid" ]];then break;fi
  sleep .2
done
[[ -n "$replacement" && "$replacement" != "$worker_pid" ]]
wait_relay 1
cargo run --locked --example paid_flow -- "$work"
# Revoke with a running worker. Confirm withdrawal before replacing the trust pins.
root_pin="$work/checkout/server/catalog.pub"
old_pin="$work/checkout/issuer.pub"
cat "$root_pin" "$old_pin" | out/routerx-platform revoke-issuer "$work/platform"
wait_relay 0
sudo systemctl stop routerx-relay routerx-platform
openssl genpkey -algorithm ED25519 -out "$work/replacement.pem"
openssl pkey -in "$work/replacement.pem" -pubout -outform DER | tail -c 32 > "$work/new.pub"
openssl pkey -in "$work/replacement.pem" -outform DER | tail -c 32 > "$work/new.seed"
cat "$root_pin" "$old_pin" "$work/new.pub" | out/routerx-platform recover-issuer "$work/platform"
if cat "$root_pin" "$work/new.pub" "$old_pin" | out/routerx-platform rotate-issuer "$work/platform"; then exit 1; fi
sudo install -m600 "$work/new.seed" /etc/routerx/platform/issuer.seed
sudo install -m600 "$work/new.pub" /etc/routerx/relay/authority.pub
sudo systemctl start routerx-platform
for i in {1..40}; do if probe_platform; then break; fi; sleep .25; done
probe_platform
python3 lab/checkout.py "$work" recover-issuer
sudo systemctl start routerx-relay
paid_pid=$(systemctl show -p MainPID --value routerx-relay)
wait_grant
wait_relay 1
cargo run --locked --example paid_flow -- "$work"
echo 'X05 live relay withdrawn, retired issuer refused, signed revision 41 retained and fresh game echo passed'
sudo ip addr del 192.0.2.1/32 dev lo
python3 lab/checkout.py "$work" reverse
must_reject receive relay
wait_relay 0
for i in {1..20};do sudo test -e /run/routerx-relay/game.grant || break; sleep .1;done
sudo test ! -e /run/routerx-relay/game.grant
[[ "$paid_pid" == "$(systemctl show -p MainPID --value routerx-relay)" ]]
run_installer uninstall relay
sudo test ! -e /run/routerx-relay
echo 'Unprivileged relay activated after admission, retained its worker through platform downtime, recovered after worker loss and withdrew on reversal'
echo 'Commerce, certificate-bound grant delivery, native relay, game echo and withdrawal of future delivery passed'
run_installer install platform "$work/upgrade" "$next"
probe_platform
cp /usr/bin/false "$work/invalid/routerx-platform"
sign_bundle "$work/invalid"
echo 127.0.0.1:39504 | sudo tee /etc/routerx/platform/bind >/dev/null
must_reject install platform "$work/invalid" "$GITHUB_SHA"
sudo test ! -e /opt/routerx/platform/.activation-pending
[[ "$(sudo readlink /opt/routerx/platform/current)" == "$next-"* ]]
probe_platform
echo 127.0.0.1:39502 | sudo tee /etc/routerx/platform/bind >/dev/null
echo 'Previous platform TLS endpoint healthy after rejected activation on another port'
run_installer uninstall platform
if systemctl is-active --quiet routerx-platform || sudo test -e /etc/systemd/system/routerx-platform.service; then exit 1; fi
echo 'PostgreSQL bootstrap, operator recovery file, systemd platform install, verified TLS health, upgrade and removal passed'

# Exercise automatic peer provisioning from a clean host, then verify the
# pre-upgrade dump in another PostgreSQL database on this disposable VM.
sudo mv /etc/routerx/platform/database "$work/external-db"
must_reject provision platform "$work/good" "$next"
if sudo test -e /etc/routerx/platform/database; then exit 1;fi
# Deploy only to this Actions VM. Credentials and inventory stay in temporary storage.
mkdir -p "$work/identity/platform" "$work/catalog/server"
bash lab/catalog.sh "$PWD/out/routerx-control" "$work/catalog"
cp "$work"/catalog/server/{issuer.seed,catalog.pub,catalog.version,catalog.signed} "$work/identity/platform/"
cp "$work/pub" "$work/identity/release.pub"
cp "$work"/server/{trust.der,leaf.pem,key.pem,fabric.pub,snapshot.signed} "$work/identity/platform/"
openssl dgst -sha256 -binary "$work/client/leaf.der" > "$work/identity/platform/monitor.sha256"
node_count(){
  curl -fsS --noproxy '*' --cacert "$work/server.crt" --resolve relay.routerx.test:39502:127.0.0.1 \
    --cert "$work/client/leaf.pem" --key "$work/client/key.pem" https://relay.routerx.test:39502/metrics | grep -Fx "routerx_desired_nodes $1"
}
echo 127.0.0.1:39502 > "$work/identity/platform/bind"
sudo mv /etc/routerx/platform "$work/prior-platform"
printf '[routerx]\nlocalhost ansible_connection=local ansible_python_interpreter=/usr/bin/python3\n' > "$work/inventory"
export ANSIBLE_NOCOLOR=1 ANSIBLE_RETRY_FILES_ENABLED=False
archive_args=()
candidate(){
  LC_ALL=C apt-cache policy "$1" | awk '/Candidate:/ {print $2}'
}
printf '{"rx_package_versions":{"postgresql":"%s","postgresql-client":"%s","openssl":"%s","gpg":"%s","gpg-agent":"%s","util-linux":"%s"}}\n' \
  "$(candidate postgresql)" "$(candidate postgresql-client)" \
  "$(dpkg-query -W -f='${Version}' openssl)" "$(dpkg-query -W -f='${Version}' gpg)" \
  "$(dpkg-query -W -f='${Version}' gpg-agent)" "$(dpkg-query -W -f='${Version}' util-linux)" > "$work/packages.json"
deploy(){
  /usr/bin/ansible-playbook -i "$work/inventory" deploy/native.yml -e "@$work/packages.json" \
    -e rx_role=platform -e rx_live_plan=true -e rx_monitoring=true -e rx_admission=true -e "rx_identity=$work/identity" -e "rx_bundle=${2:-$work/good}" \
    -e "rx_revision=$GITHUB_SHA" -e "rx_key_sha256=$(sha256sum "$work/pub" | cut -d' ' -f1)" \
    -e "rx_installer_sha256=$1" "${archive_args[@]}"
}
installer_hash=$(sha256sum "$installer" | cut -d' ' -f1)
if deploy "$(printf '%064d' 0)" > "$work/pin-test" 2>&1; then exit 1;fi
grep -q 'Validate controller inputs' "$work/pin-test"
if deploy "$installer_hash" "$work/partial" > "$work/preflight-test" 2>&1; then exit 1; fi
grep -q 'Authenticate the complete signed bundle' "$work/preflight-test"
if sudo test -e /etc/routerx/platform;then exit 1;fi
mkdir -m 700 "$work/reviewed"
tar -czf "$work/native.tar.gz" -C out .
cmp out/SHA256SUMS "$work/good/SHA256SUMS"
archive_args=(-e rx_prepare_archive=true -e "rx_archive=$work/native.tar.gz"
              -e "rx_bundle=$work/reviewed/$GITHUB_SHA" -e "rx_archive_signature=$work/good/SHA256SUMS.sig")
archive_args+=(-e "rx_archive_sha256=$(printf '%064d' 0)")
if deploy "$installer_hash" > "$work/invalid-archive" 2>&1;then exit 1;fi
grep -q 'Verify and prepare signed controller archive' "$work/invalid-archive"
if [[ -e "$work/reviewed/$GITHUB_SHA" ]] || sudo test -e /etc/routerx/platform;then exit 1;fi
archive_args[-1]="rx_archive_sha256=$(sha256sum "$work/native.tar.gz" | cut -d' ' -f1)"
deploy "$installer_hash"
verify_source "$work/reviewed/$GITHUB_SHA" "$GITHUB_SHA"
echo "Verified automatic native archive preparation before platform activation"
probe_platform
pid=$(systemctl show -p MainPID --value routerx-platform)
node_count 1
[[ "$(sudo -u postgres psql -d routerx_platform -Atc 'SELECT revision FROM rx_catalog')" == 41 ]]
echo 'Native admission bootstrap persisted the signed catalog under systemd'
cp "$work/second.signed" "$work/identity/platform/snapshot.signed"
deploy "$installer_hash"
node_count 2
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-platform)" ]]
echo "Ansible published a second generation to the running platform with verified mTLS metrics and unchanged PID"
deploy "$installer_hash" | tee "$work/repeat.log"
grep -Eq 'changed=0[[:space:]]' "$work/repeat.log"
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-platform)" ]]
echo 127.0.0.1:39507 > "$work/identity/platform/bind"
if deploy "$installer_hash" > "$work/drift-test" 2>&1; then exit 1;fi
grep -q 'Reject identity drift' "$work/drift-test"
probe_platform
echo 'Ansible native rollout, installer pin rejection, idempotency and credential drift refusal passed'
run_installer provision platform "$work/good" "$GITHUB_SHA"
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-platform)" ]]
sudo -u postgres psql -d routerx_platform -v ON_ERROR_STOP=1 -c 'CREATE TABLE restore_marker AS SELECT 73 AS value'
run_installer provision platform "$work/upgrade" "$next"
probe_platform
backup=$(sudo find /var/backups/routerx -name 'platform-*.dump' -type f)
[[ $(sudo stat -c %a "$backup") == 600 ]]
run_installer verify-backup platform "$backup"
broken=/var/backups/routerx/platform-12345.dump
sudo install -m 600 /dev/null "$broken"
sudo head -c 100 "$backup" | sudo tee "$broken" >/dev/null
must_reject verify-backup platform "$broken"
sudo ln -s "$backup" /var/backups/routerx/platform-23456.dump
must_reject verify-backup platform /var/backups/routerx/platform-23456.dump
must_reject verify-backup platform "$work/upgrade/revision"
echo 'Verified archive decode and rejected truncated, symlink and foreign paths'
archive=/var/backups/routerx
vault(){
  sudo bash deploy/vault.sh "$@" < "$work/escrow"
}
openssl rand -hex 32 > "$work/escrow"
vault seal "${backup##*/}" platform.gpg
sudo install -m600 /etc/routerx/platform/issuer.seed "$archive/issuer"
vault seal issuer issuer.gpg
sudo rm "$archive/issuer"
sudo install -m600 "$archive/platform.gpg" "$archive/incomplete.gpg"
sudo truncate -s -16 "$archive/incomplete.gpg"
if vault open incomplete.gpg rejected; then exit 1; fi
sudo test ! -e "$archive/rejected"
monotonic(){ python3 -c 'import time; print(time.monotonic_ns())'; }
started=$(monotonic)
vault open issuer.gpg recovered.seed
sudo cmp "$archive/recovered.seed" /etc/routerx/platform/issuer.seed
sudo rm "$archive/recovered.seed"
vault open platform.gpg restored.dump
sudo cmp "$backup" "$archive/restored.dump"
backup="$archive/restored.dump"
sudo -u postgres createdb routerx_restored
# Open the verified root-only archive before dropping privileges. A custom
# archive reader may finish before a pipe producer writes the trailing bytes.
sudo sh -c 'exec runuser -u postgres -- pg_restore --exit-on-error --no-owner --dbname=routerx_restored < "$1"' sh "$backup"
[[ $(sudo -u postgres psql -d routerx_restored -Atc 'SELECT count(*) FROM rx_meter_worker') == 0 ]]
[[ $(sudo -u postgres psql -d routerx_restored -Atc 'SELECT value FROM restore_marker') == 73 ]]
[[ $(sudo -u postgres psql -d routerx_restored -Atc 'SELECT max(version) FROM rx_schema') == 1 ]]
restored(){ sudo -u postgres psql -X -v ON_ERROR_STOP=1 -d routerx_restored -Atc "$1"; }
[[ $(restored 'SELECT revision FROM rx_catalog') == 41 ]]
echo "L04 encrypted restore and issuer recovery ms=$(( ($(monotonic) - started) / 1000000 ))"
index_count(){
  restored "SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname IN ('rx_active_devices','rx_fabric_lease','rx_reports_digest','rx_delivery_lease')"
}
catalog_digest(){
  restored 'SELECT row_to_json(c)::text FROM rx_catalog c ORDER BY revision' | sha256sum
}
prior_digest=$(catalog_digest)
[[ $(index_count) == 4 ]]
started=$(monotonic)
# Disconnect the real reverse migration immediately before its commit.
sed '/^COMMIT;$/d' deploy/reverse-indexes.sql | sudo -u postgres psql -X -v ON_ERROR_STOP=1 -d routerx_restored
[[ $(index_count) == 4 ]]
sudo -u postgres psql -X -v ON_ERROR_STOP=1 -d routerx_restored -f - < deploy/reverse-indexes.sql
[[ $(index_count) == 0 ]]
sudo -u postgres psql -X -1 -v ON_ERROR_STOP=1 -d routerx_restored -f - < control/internal/platform/002.sql
[[ $(index_count) == 4 && $(catalog_digest) == "$prior_digest" ]]
[[ $(restored 'SELECT value FROM restore_marker') == 73 ]]
echo "L04 interrupted transaction, reverse index migration and replay ms=$(( ($(monotonic) - started) / 1000000 ))"
sudo rm "$backup" "$archive/incomplete.gpg"
run_installer uninstall platform
echo 'Managed peer database provision, migration, TLS readiness and verified restore passed'
check_removed platform
# Confirm the installed agent can affect only its dedicated network namespace.
node="$work/managed"
mkdir "$node"
bash lab/pki.sh "$node"
(cd control && go run ./cmd/labwire "$node")
sudo install -d -m700 /etc/routerx/node-agent
mkdir "$work/node-input"
cp "$node"/rxrelay/{trust.der,leaf.pem,key.pem,wire.key,fabric.pub} "$work/node-input/"
echo rxrelay > "$work/node-input/node.id"
echo relay.routerx.test > "$work/node-input/tls.name"
echo 127.0.0.1:39503 > "$work/node-input/controller"
sudo install -m600 "$work/node-input"/* /etc/routerx/node-agent/
must_reject dry-run node-agent "$work/good" "$GITHUB_SHA"
sudo ip netns add routerx-fabric
sudo ip -n routerx-fabric link set lo up
sudo ip netns exec routerx-fabric runuser -u "$USER" -- "$PWD/out/routerx-control" 127.0.0.1:39503 "$node/server" &
owner=$!
trap 'sudo journalctl -u routerx-node-agent --no-pager -n 40' ERR
run_installer dry-run node-agent "$work/good" "$GITHUB_SHA"
locked_role node-agent "$GITHUB_SHA" "$work/good" "$work/node-input" iproute2 nftables wireguard-tools
run_installer install node-agent "$work/good" "$GITHUB_SHA"
repair_service node-agent
for i in {1..100}; do
  if sudo ip -n routerx-fabric link show rxwg0 2>/dev/null | grep -q 'mtu 1320';then break;fi
  sleep .15
done
sudo ip -n routerx-fabric route show dev rxwg0 | grep -F '10.48.0.2'
if ip link show rxwg0 2>/dev/null; then exit 1;fi
pid=$(systemctl show -p MainPID --value routerx-node-agent)
run_installer install node-agent "$work/good" "$GITHUB_SHA"
[[ "$pid" == "$(systemctl show -p MainPID --value routerx-node-agent)" ]]
run_installer install node-agent "$work/upgrade" "$next"
node_version=$(sudo readlink /opt/routerx/node-agent/current)
[[ $node_version == "$next-"* ]]
cp /usr/bin/false "$work/invalid/routerx-node-agent"
sign_bundle "$work/invalid"
if run_installer install node-agent "$work/invalid" "$GITHUB_SHA" </dev/null > "$work/node-recovery.log" 2>&1; then exit 1; fi
[[ $(stat -c %a "$work/node-recovery.log") == 600 ]]
grep -Fxq 'activation failed, reverting' "$work/node-recovery.log"
grep -Fxq 'routerx-recovered routerx-node-agent.service' "$work/node-recovery.log"
if grep -Fqf "$node/rxrelay/wire.key" "$work/node-recovery.log"; then exit 1; fi
sudo test ! -e /opt/routerx/node-agent/.activation-pending
[[ $(sudo readlink /opt/routerx/node-agent/current) == "$node_version" ]]
check_service node-agent
for _ in {1..100}; do
  if sudo ip -n routerx-fabric route show dev rxwg0 2>/dev/null | grep -q '10.48.0.2'; then break; fi
  sleep .15
done
sudo ip -n routerx-fabric route show dev rxwg0 | grep -F '10.48.0.2'
echo 'L03 node upgrade and failed signed activation restored the authorized route'
run_installer uninstall node-agent
check_removed node-agent
if sudo ip -n routerx-fabric link show rxwg0 2>/dev/null; then exit 1;fi
if sudo ip netns exec routerx-fabric nft list table inet routerx_wg 2>/dev/null; then exit 1;fi
sudo ip netns pids routerx-fabric | xargs -r sudo kill -TERM
wait "$owner" || [[ $? == 143 ]]
sudo ip netns del routerx-fabric
echo 'Managed node verified mTLS assignment, namespace isolation, idempotent install and link cleanup'
