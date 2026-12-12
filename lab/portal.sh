#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work=$(mktemp -d)
bash lab/pki.sh "$work"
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
curl -fsS --noproxy '*' --cacert "$work/server.crt" --retry 5 --retry-connrefused --resolve relay.routerx.test:39509:127.0.0.1 https://relay.routerx.test:39509/health
(cd web && ./node_modules/.bin/playwright test portal.spec.ts --workers=1 --reporter=list)
