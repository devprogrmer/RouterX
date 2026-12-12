#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work=$(mktemp -d)
bash lab/pki.sh "$work"
# Web PKI uses an ephemeral browser-compatible P-256 chain.
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 1 -subj /CN=portal-ca -keyout "$work/web.key" -out "$work/web.crt"
openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -subj /CN=relay.routerx.test -keyout "$work/server/key.pem" -out "$work/web.csr"
printf "extendedKeyUsage=serverAuth\nsubjectAltName=DNS:relay.routerx.test,IP:127.0.0.1\n" > "$work/web.ext"
openssl x509 -req -in "$work/web.csr" -CA "$work/web.crt" -CAkey "$work/web.key" -CAcreateserial -days 1 -extfile "$work/web.ext" -out "$work/server/leaf.pem"
sudo -u postgres createdb -O "$USER" routerx_portal
echo 'host=/var/run/postgresql dbname=routerx_portal sslmode=disable' > "$work/server/database"
(cd control && go build -mod=readonly -o "$work/platform" ./cmd/routerx-platform)
"$work/platform" migrate "$work/server"
export OPERATOR_PASS=$(openssl rand -hex 32)
echo "::add-mask::$OPERATOR_PASS"
printf 'operator\n%s\n' "$OPERATOR_PASS" | "$work/platform" bootstrap "$work/server"
"$work/platform" 127.0.0.1:39509 "$work/server" &
pid=$!
trap 'kill "$pid" || true' EXIT
curl -fsS --noproxy '*' --cacert "$work/web.crt" --retry 5 --retry-connrefused --resolve relay.routerx.test:39509:127.0.0.1 https://relay.routerx.test:39509/health
(cd web && ./node_modules/.bin/playwright test portal.spec.ts --workers=1 --reporter=list)

