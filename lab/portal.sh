#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work=$(mktemp -d)
bash lab/pki.sh "$work"
(cd control && go run ./cmd/labsnapshot "$work" portal && go build -mod=readonly -o "$work/control-offline" ./cmd/routerx-control)
bash lab/catalog.sh "$work/control-offline" "$work"
openssl dgst -sha256 -binary "$work/client/leaf.der" > "$work/server/monitor.sha256"
openssl req -x509 -newkey ed25519 -nodes -days 2 -subj /CN=isolated-enrollment -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign" -keyout "$work/server/node-ca.key" -out "$work/server/node-ca.pem"
# Web PKI uses an ephemeral browser-compatible P-256 chain.
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 1 -subj /CN=portal-ca -keyout "$work/web.key" -out "$work/web.crt"
openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -subj /CN=relay.routerx.test -keyout "$work/server/key.pem" -out "$work/web.csr"
printf "extendedKeyUsage=serverAuth\nsubjectAltName=DNS:relay.routerx.test,DNS:localhost,IP:127.0.0.1\n" > "$work/web.ext"
openssl x509 -req -in "$work/web.csr" -CA "$work/web.crt" -CAkey "$work/web.key" -CAcreateserial -days 1 -extfile "$work/web.ext" -out "$work/server/leaf.pem"
sudo -u postgres createdb -O "$USER" routerx_portal
echo 'host=/var/run/postgresql dbname=routerx_portal sslmode=disable' > "$work/server/database"
(cd control && go build -mod=readonly -o "$work/platform" ./cmd/routerx-platform && go build -mod=readonly -o "$work/routerx-pair" ./cmd/routerx-pair)
"$work/platform" migrate "$work/server"
export OPERATOR_PASS=$(openssl rand -hex 32)
echo "::add-mask::$OPERATOR_PASS"
printf 'operator\n%s\n' "$OPERATOR_PASS" | "$work/platform" bootstrap "$work/server"
(cd control && go test -c -tags hosted_staff -o "$work/staff.test" ./internal/platform)
RX_STAFF_LAB="$work" RX_STAFF_ACTOR=portal "$work/staff.test" -test.run '^TestHostedStaffSetup$'
export RX_PRIVILEGED_ORIGIN=https://localhost:39509
node lab/release-fixture.mjs "$work/server"
"$work/platform" 127.0.0.1:39509 "$work/server" &
pid=$!
trap 'kill "$pid" || true' EXIT
curl -fsS --noproxy '*' --cacert "$work/web.crt" --retry 5 --retry-connrefused --resolve relay.routerx.test:39509:127.0.0.1 https://relay.routerx.test:39509/health
scrape(){
 curl -sS --max-time 5 --noproxy '*' --cacert "$work/web.crt" "$@" https://127.0.0.1:39509/metrics
}
[[ $(scrape -o /dev/null -w '%{http_code}') == 403 ]]
[[ $(scrape --cert "$work/unrelated/leaf.pem" --key "$work/unrelated/key.pem" -o /dev/null -w '%{http_code}') == 403 ]]
scrape -f --cert "$work/client/leaf.pem" --key "$work/client/key.pem" > "$work/metrics"
grep -Fx 'routerx_desired_nodes 4' "$work/metrics"
grep -Fx 'routerx_incidents 0' "$work/metrics"
if grep -E 'operator|peer|public_key|127[.]0[.]0[.]1' "$work/metrics";then exit 1;fi
cp "$work/metrics" "$RUNNER_TEMP/platform.prom"
echo 'Pinned monitoring client authenticated, anonymous and unrelated clients rejected'
bash lab/enrollment.sh "$work"
scrape -f --cert "$work/client/leaf.pem" --key "$work/client/key.pem" > "$RUNNER_TEMP/platform.prom"
grep -Fx 'routerx_node_certificates 2' "$RUNNER_TEMP/platform.prom"
grep -Fx 'routerx_node_certificates_at_risk 0' "$RUNNER_TEMP/platform.prom"
grep -Fx 'routerx_node_renewals_enabled 1' "$RUNNER_TEMP/platform.prom"
if grep -E 'auto-ci|wire_key|public_key|current_leaf' "$RUNNER_TEMP/platform.prom";then exit 1;fi
cp "$work/server/database" "$work/database"
export RX_PAYMENT_FIXTURE="$work"
(cd web && ./node_modules/.bin/playwright test portal.spec.ts --workers=1 --reporter=list)
scrape -f --cert "$work/client/leaf.pem" --key "$work/client/key.pem" | grep -Fx 'routerx_node_renewals_enabled 0'
bash lab/revocation.sh "$work"
