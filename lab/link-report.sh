#!/usr/bin/env bash
# The browser fixture's ci identity has a signed egress role and no WireGuard assignment.
set -euo pipefail
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
cd "$1"
digest=$(head -c -64 server/snapshot.signed | sha256sum | cut -d' ' -f1)
now=$(date +%s)
# Ensure two invocations in the same wall-clock second use distinct observation times.
sleep 1
post_link(){
  local cert=$1 node=$2 generation=$3 stamp=$4 link=$5 expected=$6
  local body code
  printf -v body '{"Node":"%s","Generation":%s,"Digest":"%s","Observed":%s,"Link":"%s"}' "$node" "$generation" "$digest" "$stamp" "$link"
  code=$(curl -sS --max-time 4 --noproxy '*' --cacert web.crt --cert "$cert/leaf.pem" --key "$cert/key.pem" \
    -H 'Content-Type: application/json' --data-binary "$body" -o /dev/null -w '%{http_code}' https://127.0.0.1:39509/v1/link-report)
  [[ "$code" == "$expected" ]] || { echo "unexpected observation response $code, expected $expected"; exit 1; }
}
post_link unrelated ci 1 "$now" unassigned 403
post_link client entry 1 "$now" unassigned 403
post_link client ci 2 "$now" unassigned 403
post_link client ci 1 "$((now-60))" unassigned 400
post_link client ci 1 "$((now+60))" unassigned 400
post_link client ci 1 "$now" recent 403
post_link client ci 1 "$now" unassigned 204
post_link client ci 1 "$now" unassigned 409
digest=$(printf '%064d' 0)
post_link client ci 1 "$now" unassigned 403
curl -fsS --noproxy '*' --cacert web.crt --cert client/leaf.pem --key client/key.pem https://127.0.0.1:39509/metrics | grep -Fx 'routerx_fresh_link_reports 1'
